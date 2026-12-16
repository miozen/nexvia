package iplist

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestMultiLibraryValidationAndAbnormalCoverage(t *testing.T) {
	if _, _, _, err := ValidateLibraryPayload("0.0.0.0/0\n", "ipv4"); err == nil {
		t.Fatal("expected 0.0.0.0/0 to be rejected")
	}
	if _, _, _, err := ValidateLibraryPayload("1.0.0.0/2\n", "ipv4"); err == nil {
		t.Fatal("expected over-broad IPv4 /2 to be rejected")
	}
	if _, _, _, err := ValidateLibraryPayload("240e::/20\n", "ipv4"); err == nil {
		t.Fatal("expected IPv6 CIDR inside ipv4 library to be rejected")
	}
	if _, _, _, err := ValidateLibraryPayload("1.1.8.0/24\n", "ipv6"); err == nil {
		t.Fatal("expected IPv4 CIDR inside ipv6 library to be rejected")
	}
	v4, v6, sha, err := ValidateLibraryPayload("# comment\n1.1.8.1/24\n1.1.8.0/24\n", "ipv4")
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if len(v4) != 1 || v4[0] != "1.1.8.0/24" || len(v6) != 0 || sha == "" {
		t.Fatalf("unexpected canonical result: v4=%v v6=%v sha=%q", v4, v6, sha)
	}
}

func TestPerSourceOutboundFailClosedAndBackupFallback(t *testing.T) {
	mgr := &Manager{Dir: t.TempDir()}
	var seen []string

	// 1. Primary strict_proxy fails closed -> backup direct_wan succeeds with exact URL preserved
	if _, err := mgr.UpsertLibrary(LibraryConfig{
		ID:      "cn_ipv4",
		Name:    "国内 IPv4 地址库",
		Kind:    "domestic",
		Family:  "ipv4",
		Enabled: true,
		PrimarySource: SourceEntry{
			URL:      "https://primary.example/china.txt",
			Outbound: "strict_proxy",
		},
		BackupSources: []SourceEntry{
			{
				URL:      "https://backup.example/china.txt",
				Outbound: "direct_wan",
			},
		},
	}); err != nil {
		t.Fatalf("upsert failed: %v", err)
	}

	fakeFetch := func(ctx context.Context, exactURL string, outbound string) ([]byte, int, error) {
		seen = append(seen, outbound+"|"+exactURL)
		if outbound == "strict_proxy" {
			return nil, 0, errors.New("strict_proxy_unavailable: proxy not installed")
		}
		return []byte("1.1.8.0/24\n223.5.5.0/24\n"), 200, nil
	}

	var syncedSnap *Snapshot
	res, err := mgr.UpdateLibrary(context.Background(), "cn_ipv4", fakeFetch, func(s Snapshot) error {
		cp := s
		syncedSnap = &cp
		return nil
	})
	if err != nil {
		t.Fatalf("expected backup source to succeed, got err: %v", err)
	}
	if res.Status != "OK" || res.SourceUsed != "https://backup.example/china.txt" || res.OutboundUsed != "direct_wan" {
		t.Fatalf("unexpected update result: %+v", res)
	}
	if len(seen) != 2 || seen[0] != "strict_proxy|https://primary.example/china.txt" || seen[1] != "direct_wan|https://backup.example/china.txt" {
		t.Fatalf("exact URL or per-source outbound mismatch: %v", seen)
	}
	if syncedSnap == nil || len(syncedSnap.IPv4) != 2 {
		t.Fatalf("expected merged domestic snapshot synced, got: %+v", syncedSnap)
	}

	// 2. Unchanged content MUST NOT generate duplicate version (D86)
	res2, err := mgr.UpdateLibrary(context.Background(), "cn_ipv4", fakeFetch, nil)
	if err != nil {
		t.Fatalf("second update failed: %v", err)
	}
	if !res2.Unchanged || res2.Status != "UNCHANGED" {
		t.Fatalf("expected UNCHANGED dedup, got: %+v", res2)
	}
	reg, _ := mgr.GetRegistry()
	for _, lib := range reg.Libraries {
		if lib.ID == "cn_ipv4" && len(lib.Versions) != 1 {
			t.Fatalf("expected exactly 1 version after unchanged update, got %d", len(lib.Versions))
		}
	}
}

func TestStrictProxyNeverFallsBackToDirectInDefaultFetcher(t *testing.T) {
	fetch := DefaultHTTPFetch(func(ctx context.Context) (string, error) {
		return "", errors.New("omnia not running")
	})
	_, _, err := fetch(context.Background(), "https://example.com/list.txt", "strict_proxy")
	if err == nil || !strings.Contains(err.Error(), "strict_proxy_unavailable") {
		t.Fatalf("expected strict_proxy_unavailable fail-closed error, got: %v", err)
	}
}

func TestUpstreamDigestVerificationAndSingleLibraryFailureIsolation(t *testing.T) {
	mgr := &Manager{Dir: t.TempDir()}
	goodPayload := []byte("240e::/20\n")
	goodSum := sha256.Sum256(goodPayload)
	goodHex := hex.EncodeToString(goodSum[:])

	// Configure cn_ipv4 with bad digest, cn_ipv6 with matching digest
	_, _ = mgr.UpsertLibrary(LibraryConfig{
		ID:            "cn_ipv4",
		Name:          "国内 IPv4",
		Family:        "ipv4",
		Enabled:       true,
		PrimarySource: SourceEntry{URL: "https://example.test/v4.txt", Outbound: "direct_wan", ExpectedSHA256: strings.Repeat("0", 64)},
	})
	_, _ = mgr.UpsertLibrary(LibraryConfig{
		ID:            "cn_ipv6",
		Name:          "国内 IPv6",
		Family:        "ipv6",
		Enabled:       true,
		PrimarySource: SourceEntry{URL: "https://example.test/v6.txt", Outbound: "direct_wan", ExpectedSHA256: goodHex},
	})

	fakeFetch := func(ctx context.Context, exactURL string, outbound string) ([]byte, int, error) {
		if strings.HasSuffix(exactURL, "v4.txt") {
			return []byte("1.1.8.0/24\n"), 200, nil
		}
		return goodPayload, 200, nil
	}

	allRes, err := mgr.UpdateAll(context.Background(), fakeFetch, nil)
	if err != nil {
		t.Fatalf("UpdateAll returned error: %v", err)
	}
	if allRes.Failed != 1 || allRes.Succeeded != 1 {
		t.Fatalf("expected 1 failed + 1 succeeded (fault isolation), got: %+v", allRes)
	}
	var v6Meta *LibraryVersionMeta
	for _, r := range allRes.Results {
		if r.LibraryID == "cn_ipv6" {
			v6Meta = r.Meta
		}
	}
	if v6Meta == nil || !v6Meta.UpstreamDigestVerified {
		t.Fatalf("expected cn_ipv6 upstream digest verified=true, got: %+v", v6Meta)
	}
}

func TestCustomLibraryCRUDResetAndScheduleDedup(t *testing.T) {
	mgr := &Manager{Dir: t.TempDir()}
	if _, err := mgr.UpsertLibrary(LibraryConfig{
		ID:            "custom_office",
		Name:          "办公白名单",
		Kind:          "custom",
		Family:        "dual",
		Enabled:       true,
		PrimarySource: SourceEntry{URL: "https://office.example/list.txt", Outbound: "direct_wan"},
	}); err != nil {
		t.Fatalf("create custom library failed: %v", err)
	}
	if err := mgr.DeleteCustomLibrary("cn_ipv4"); err == nil {
		t.Fatal("expected built-in library delete to be rejected")
	}
	if err := mgr.DeleteCustomLibrary("custom_office"); err != nil {
		t.Fatalf("delete custom library failed: %v", err)
	}
	if _, err := mgr.ResetLibraryDefault("cn_ipv4"); err != nil {
		t.Fatalf("reset default failed: %v", err)
	}

	sched := DefaultSchedule()
	// Monday 04:15 Asia/Shanghai == Sunday 20:15 UTC
	t1 := time.Date(2026, 12, 14, 4, 15, 0, 0, time.FixedZone("CST", 8*3600)).UTC()
	if !ShouldRunScheduledUpdate(sched, t1) {
		t.Fatal("expected schedule to match Monday 04:15 Asia/Shanghai")
	}
	sched.LastAutoRunUTC = t1.Format(time.RFC3339)
	if ShouldRunScheduledUpdate(sched, t1.Add(30*time.Minute)) {
		t.Fatal("expected schedule dedup to prevent duplicate trigger in same window")
	}
}
