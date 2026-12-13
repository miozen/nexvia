package store

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/miozen/nexvia/internal/domain"
)

func validBase() domain.BaseConfig {
	return domain.BaseConfig{
		WANs: []domain.WANConfig{{Name: "wan1", Interface: "enp1s0", Mode: domain.WANModeDHCP, MTU: 1500, RouteTable: 201}},
		LANs: []domain.LANConfig{{Name: "lan1", BridgeName: "br_lan1", CIDR: "10.10.10.1/24", IsManagement: true}},
		Policy: domain.PolicyConfig{
			DefaultWAN:        "wan1",
			PreserveNAT66Zero: true,
			DisableBridgeNF:   true,
		},
		Security: domain.SecurityConfig{WANDefaultDrop: true, CrossLANIsolated: true},
		DNS: domain.BaseDNSConfig{
			LocalDomain:      "lan",
			ListenAddrs:      []string{"10.10.10.1"},
			UnboundConfigDir: "/etc/unbound/nexvia",
			Upstreams:        []domain.UpstreamDNS{{Name: "u1", Address: "1.1.1.1", Port: 853, DoT: true}},
		},
	}
}

func TestConfigStoreOptimisticLockIdempotencyAndBackup(t *testing.T) {
	dir := t.TempDir()
	st, err := OpenConfigStore(filepath.Join(dir, "config.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer st.Close()

	cfg := validBase()
	v1, err := st.CommitConfig(0, "op-1", cfg)
	if err != nil || v1 != 1 {
		t.Fatalf("expected v1=1, got %d err=%v", v1, err)
	}

	// Duplicate op-1 must be idempotent
	vDup, err := st.CommitConfig(0, "op-1", cfg)
	if err != nil || vDup != 1 {
		t.Fatalf("expected idempotent v=1, got %d err=%v", vDup, err)
	}

	// Stale expected version must fail with ErrVersionConflict
	if _, err := st.CommitConfig(0, "op-2", cfg); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("expected ErrVersionConflict, got %v", err)
	}

	// Online backup via VACUUM INTO
	bk := filepath.Join(dir, "backup.db")
	if err := st.OnlineBackup(bk); err != nil {
		t.Fatalf("online backup failed: %v", err)
	}

	// Standalone artifact store save & integrity verify
	art := ArtifactStore{Dir: filepath.Join(dir, "artifacts")}
	cfg.Version = v1
	if _, err := art.SaveLastGood(cfg); err != nil {
		t.Fatalf("save last good: %v", err)
	}
	loaded, err := art.LoadVerifiedLastGood()
	if err != nil || loaded.Version != 1 {
		t.Fatalf("load verified last good failed: %+v err=%v", loaded, err)
	}
}
