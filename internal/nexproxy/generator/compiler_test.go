package generator

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/coremgr"
	npprof "github.com/miozen/nexvia/internal/nexproxy/profile"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func TestTemplateDrivenCompileAndAutoRollback(t *testing.T) {
	dir := t.TempDir()
	cacheDir := filepath.Join(dir, "rulesets")
	_ = os.MkdirAll(cacheDir, 0o750)
	_ = os.WriteFile(filepath.Join(cacheDir, "geosite-cn.srs"), []byte("srs-binary-data"), 0o644)

	mgr := NewManager(dir, storage.NewDomainStore(dir))

	nodes := []convert.NodeIR{
		{ID: "1", Source: "s1", Name: "香港 01", Type: "vless", Server: "hk1.example.com", Port: 443, Params: map[string]string{"uuid": "11111111-1111-1111-1111-111111111111", "security": "tls"}},
		{ID: "2", Source: "s1", Name: "香港 2x 高倍率", Type: "vless", Server: "hk2.example.com", Port: 443, Params: map[string]string{"uuid": "11111111-1111-1111-1111-111111111111", "security": "tls"}},
		{ID: "3", Source: "s1", Name: "剩余流量: 99GB", Type: "vless", Server: "info.example.com", Port: 443, Params: map[string]string{"uuid": "11111111-1111-1111-1111-111111111111", "security": "tls"}},
	}

	in := TemplateCompileInput{
		ProfileJSON:     npprof.DefaultMainProfileJSON,
		Nodes:           nodes,
		SourceNames:     map[string]string{"s1": "SubA"},
		Matrix:          DefaultRegionMatrixPolicy(),
		Panel:           coremgr.DefaultPanelSettings(),
		RuleSetMode:     "auto",
		RuleSetCacheDir: cacheDir,
	}

	out1, st1, err := mgr.OneClickApply(context.Background(), in, "nonexistent-sing-box", nil)
	if err != nil {
		t.Fatalf("OneClickApply v1 failed: %v", err)
	}
	if out1.NodeCount != 1 || out1.SkippedHighRate != 1 || out1.SkippedBanned != 1 {
		t.Fatalf("unexpected filter counts: %+v", out1)
	}
	if out1.RuleSetLocalized != 1 || out1.RuleSetMissing < 20 {
		t.Fatalf("expected 1 localized + >=20 missing rulesets, got %+v", out1)
	}
	if strings.Contains(out1.ConfigJSON, `"x_rule"`) {
		t.Fatalf("x_rule should be stripped from compiled JSON")
	}
	if !strings.Contains(out1.ConfigJSON, "🇭🇰 HK-SubA") || !strings.Contains(out1.ConfigJSON, `"auto_redirect": true`) {
		t.Fatalf("expected generated region group and preserved template TUN fields: %s", out1.ConfigJSON)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(out1.ConfigJSON), &parsed); err != nil {
		t.Fatalf("invalid compiled JSON: %v", err)
	}

	// Simulate restart failure on v2 -> must auto-rollback to v1 active.json!
	in2 := in
	in2.ProfileJSON = strings.Replace(npprof.DefaultMainProfileJSON, `"level": "info"`, `"level": "debug"`, 1)
	_, err = mgr.GenerateCandidate(in2)
	if err != nil {
		t.Fatal(err)
	}
	failFirst := true
	_, applyErr := mgr.ApplyCandidate(context.Background(), "nonexistent-sing-box", func(ctx context.Context, activePath string) error {
		if failFirst {
			failFirst = false
			return fmt.Errorf("simulated sing-box boot failure")
		}
		return nil
	})
	if applyErr == nil {
		t.Fatalf("expected simulated restart failure to return error")
	}
	if stAfter := mgr.Status(); stAfter.ActiveSHA256 != st1.ActiveSHA256 || stAfter.LastApplyResult != "rolled_back" {
		t.Fatalf("expected auto-rollback to v1 SHA %s, got %+v", st1.ActiveSHA256, stAfter)
	}
}
