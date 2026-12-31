package selector

import (
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func TestRegionGroupsAndDynamicSelectorResolution(t *testing.T) {
	nodes := []convert.NodeIR{
		{ID: "1", Name: "🇭🇰 香港 01", Type: "vless", Server: "hk1.example.com", Port: 443},
		{ID: "2", Name: "🇯🇵 日本东京 01", Type: "trojan", Server: "jp1.example.com", Port: 443},
		{ID: "3", Name: "🇺🇸 美国洛杉矶 01", Type: "vless", Server: "us1.example.com", Port: 443},
		{ID: "4", Name: "自建私有节点", Type: "hysteria2", Server: "priv.example.com", Port: 8443},
	}

	mgr := NewManager(storage.NewDomainStore(t.TempDir()))
	rgs, resolved, unmatched := mgr.ResolveAll(nodes)
	if len(rgs) != 3 {
		t.Fatalf("expected 3 auto region groups (HK/JP/US), got %d: %+v", len(rgs), rgs)
	}
	if len(unmatched) != 1 || unmatched[0] != "自建私有节点" {
		t.Fatalf("expected 1 unmatched node, got %+v", unmatched)
	}
	if len(resolved) < 2 {
		t.Fatalf("expected default Proxy and Auto groups, got %+v", resolved)
	}

	// Custom regex group (OpenAI US/JP only)
	saved, err := mgr.Save(PolicyGroup{
		Tag:          "AI-Service",
		Type:         "selector",
		Mode:         "dynamic",
		IncludeRegex: "美国|日本",
		Enabled:      true,
	})
	if err != nil || saved.ID == "" {
		t.Fatalf("Save custom group failed: %v", err)
	}
	_, resolved2, _ := mgr.ResolveAll(nodes)
	var aiGroup *ResolvedGroup
	for i := range resolved2 {
		if resolved2[i].Tag == "AI-Service" {
			aiGroup = &resolved2[i]
		}
	}
	if aiGroup == nil || len(aiGroup.Members) != 2 {
		t.Fatalf("expected AI-Service to match 2 nodes (JP + US), got %+v", aiGroup)
	}
}
