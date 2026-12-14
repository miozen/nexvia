package iplist

import (
	"errors"
	"strings"
	"testing"
)

func TestV02AndL02SameTableAndFailPreservesActive(t *testing.T) {
	mgr := &Manager{Dir: t.TempDir()}

	// V02: default route 0.0.0.0/0 and ::/0 must be rejected
	if _, err := mgr.Import("0.0.0.0/0\n", "test", "direct_wan"); err == nil {
		t.Fatalf("V02 violation: 0.0.0.0/0 should be rejected")
	}
	if _, err := mgr.Import("::/0\n", "test", "direct_wan"); err == nil {
		t.Fatalf("V02 violation: ::/0 should be rejected")
	}

	// Import v1 cleanly
	m1, err := mgr.ImportWithActivate("1.0.1.0/24\n2400:3200::/32\n", "manual", "direct_wan", func(s Snapshot) error {
		nft := RenderNftablesSets(s)
		if !strings.Contains(nft, "table inet nexvia_base {") || !strings.Contains(nft, "add element inet nexvia_base cn_ip_v4 { 1.0.1.0/24 }") {
			t.Fatalf("L02 violation: RenderNftablesSets must populate table inet nexvia_base:\n%s", nft)
		}
		if strings.Contains(nft, "nexvia_cn_ip") {
			t.Fatalf("L02 violation: RenderNftablesSets still references separate table nexvia_cn_ip:\n%s", nft)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("v1 import failed: %v", err)
	}

	// V02: Failed activation on v2 MUST preserve v1 as ActiveID
	_, err = mgr.ImportWithActivate("2.0.2.0/24\n", "manual", "direct_wan", func(s Snapshot) error {
		return errors.New("simulated nft -f failure")
	})
	if err == nil {
		t.Fatalf("expected activation failure error")
	}
	cat, err := mgr.Status()
	if err != nil {
		t.Fatal(err)
	}
	if cat.ActiveID != m1.VersionID {
		t.Fatalf("V02 violation: ActiveID changed to %s after failed activation (want %s)", cat.ActiveID, m1.VersionID)
	}
}
