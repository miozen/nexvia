package runtime

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/miozen/nexvia/internal/contract"
)

func TestOM3ProfileRuleSetDiagnosticsAndNotify(t *testing.T) {
	dir := t.TempDir()

	// 1. Profile save + activate + rollback preservation on bad check
	pm := &ProfileManager{DataDir: dir}
	goodRaw := []byte(`{"route":{"rules":[{"x_rule":"custom-1","outbound":"direct"}]}}`)
	rec, err := pm.SaveProfile("p1", "Main Profile", goodRaw)
	if err != nil || rec.XRuleCount != 1 {
		t.Fatalf("SaveProfile failed: rec=%+v err=%v", rec, err)
	}
	if _, err := pm.ActivateProfile("p1", func(rendered []byte) error {
		if !strings.Contains(string(rendered), `"default_domain_resolver"`) {
			return errors.New("missing default_domain_resolver")
		}
		return nil
	}); err != nil {
		t.Fatalf("ActivateProfile p1 failed: %v", err)
	}
	_, _ = pm.SaveProfile("p2", "Broken Profile", goodRaw)
	if _, err := pm.ActivateProfile("p2", func([]byte) error {
		return errors.New("simulated sing-box check error")
	}); err == nil {
		t.Fatal("expected broken profile activation to fail")
	}
	active, _ := pm.ActiveID()
	if active != "p1" {
		t.Fatalf("expected previous active p1 preserved, got %q", active)
	}

	// 2. RuleSet last-good preservation on corrupt refresh
	rm := &RuleSetManager{DataDir: dir}
	goodRS := []byte(`{"version":2,"rules":[{"domain_suffix":[".cn"]}]}`)
	meta, err := rm.SyncRuleSet("geosite-cn", "source", goodRS, "")
	if err != nil || len(meta.SHA256) != 64 {
		t.Fatalf("SyncRuleSet good failed: %v", err)
	}
	if _, err := rm.SyncRuleSet("geosite-cn", "source", []byte(`{corrupt`), ""); err == nil {
		t.Fatal("expected corrupt JSON ruleset to fail")
	}
	stored, err := rm.ReadRuleSet("geosite-cn", "source")
	if err != nil || string(stored) != string(goodRS) {
		t.Fatalf("expected last-good ruleset preserved, got %q err=%v", string(stored), err)
	}

	// 3. Fault semantics D56/D79 (frozen contract v1.0.0 FaultState)
	if d := DiagnoseFault(false, true, false); d.FaultState != contract.FaultUnknown || d.BaseWANReachable {
		t.Fatalf("expected base WAN access fault, got %+v", d)
	}
	if d := DiagnoseFault(true, false, false); d.FaultState != contract.FaultTUNUnavailable {
		t.Fatalf("expected FaultTUNUnavailable, got %+v", d)
	}
	if d := DiagnoseFault(true, true, false); d.FaultState != contract.FaultTUNHealthyNodesDead {
		t.Fatalf("expected FaultTUNHealthyNodesDead, got %+v", d)
	}
	if d := DiagnoseFault(true, true, true); d.FaultState != contract.FaultNone {
		t.Fatalf("expected FaultNone, got %+v", d)
	}

	// 4. Notification dedup + secret redaction
	nd := NewNotifyDispatcher(5 * time.Minute)
	t0 := time.Now().UTC()
	ev, ok := nd.Emit("node-down", "warn", "node failed with token=supersecret123", t0)
	if !ok || strings.Contains(ev.Message, "supersecret123") || !strings.Contains(ev.Message, "[REDACTED]") {
		t.Fatalf("expected redacted notification, got %+v ok=%v", ev, ok)
	}
	if _, ok2 := nd.Emit("node-down", "warn", "duplicate", t0.Add(time.Minute)); ok2 {
		t.Fatal("expected duplicate alert inside window to be suppressed")
	}
}
