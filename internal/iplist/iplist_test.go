package iplist

import (
	"strings"
	"testing"
)

func TestOBJ08ImportRetentionCorruptRejectAndRollback(t *testing.T) {
	mgr := &Manager{Dir: t.TempDir()}

	// Import 4 versions -> only latest 3 retained (D24)
	var ids []string
	samples := []string{
		"1.0.1.0/24\n240e::/20\n",
		"1.0.1.0/24\n114.114.114.0/24\n240e::/20\n",
		"1.0.1.0/24\n223.5.5.0/24\n2408::/20\n",
		"114.114.114.0/24\n223.5.5.0/24\n2409::/20\n",
	}
	for _, s := range samples {
		m, err := mgr.Import(s, "cn-feed", "direct_wan")
		if err != nil {
			t.Fatalf("import failed: %v", err)
		}
		ids = append(ids, m.VersionID)
	}

	cat, err := mgr.Status()
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if len(cat.Versions) != MaxRetainedVersions {
		t.Fatalf("expected %d retained versions, got %d", MaxRetainedVersions, len(cat.Versions))
	}
	if cat.ActiveID != ids[3] {
		t.Fatalf("expected active %s, got %s", ids[3], cat.ActiveID)
	}

	// Corrupt payload rejected while preserving active version
	if _, err := mgr.Import("1.2.3.4/24\nnot-a-cidr\n", "bad-feed", "direct_wan"); err == nil {
		t.Fatal("expected corrupt CIDR list to be rejected")
	}
	catAfterBad, _ := mgr.Status()
	if catAfterBad.ActiveID != ids[3] {
		t.Fatalf("active version must remain %s after corrupt import", ids[3])
	}

	// Rollback to previous retained version
	if _, err := mgr.Rollback(ids[2]); err != nil {
		t.Fatalf("rollback failed: %v", err)
	}
	snap, err := mgr.ActiveSnapshot()
	if err != nil {
		t.Fatalf("active snapshot: %v", err)
	}
	nft := RenderNftablesSets(snap)
	if !strings.Contains(nft, "223.5.5.0/24") || !strings.Contains(nft, "2408::/20") {
		t.Fatalf("rendered nftables sets missing expected CIDRs:\n%s", nft)
	}
}
