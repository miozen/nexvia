package appplatform

import (
	"testing"
)

func TestBuiltinComposeTemplatesListAndSecurityPolicy(t *testing.T) {
	list := BuiltinComposeTemplateList()
	if len(list) < 2 {
		t.Fatalf("expected at least 2 built-in compose templates, got %d", len(list))
	}
	seen := map[string]ComposeTemplate{}
	for _, tpl := range list {
		seen[tpl.AppID] = tpl
		if tpl.ComposeYAML == "" || tpl.TemplateYAML == "" {
			t.Fatalf("template %q has empty YAML", tpl.AppID)
		}
		if tpl.ImageSource == "" || tpl.VersionNote == "" || tpl.Summary == "" {
			t.Fatalf("template %q missing metadata fields", tpl.AppID)
		}
	}
	if _, ok := seen["paopaodns"]; !ok {
		t.Fatalf("missing paopaodns template")
	}
	if _, ok := seen["substore"]; !ok {
		t.Fatalf("missing substore template")
	}

	// Verify both templates' resolved JSON equivalent passes Compose security policy (official :latest with AllowMutableTag + loopback/LAN ports)
	paopaoResolved := []byte(`{
		"services": {
			"paopaodns": {
				"image": "sliamb/paopaodns:latest",
				"ports": [
					{"host_ip": "127.0.0.1", "published": "5353", "target": 53, "protocol": "udp"},
					{"host_ip": "127.0.0.1", "published": "5353", "target": 53, "protocol": "tcp"}
				],
				"volumes": [{"type": "bind", "source": "/var/lib/nexvia/apps/paopaodns/data", "target": "/data"}]
			}
		}
	}`)
	if rep, err := InspectResolvedComposeJSON(paopaoResolved, ComposePolicyOptions{AppID: "paopaodns", AllowMutableTag: true}); err != nil || !rep.Admitted {
		t.Fatalf("paopaodns template must pass security policy: rep=%+v err=%v", rep, err)
	}

	substoreResolved := []byte(`{
		"services": {
			"substore": {
				"image": "xream/sub-store:latest",
				"ports": [
					{"host_ip": "127.0.0.1", "published": "3001", "target": 3001, "protocol": "tcp"}
				],
				"volumes": [{"type": "bind", "source": "/var/lib/nexvia/apps/substore/data", "target": "/opt/app/data"}]
			}
		}
	}`)
	if rep, err := InspectResolvedComposeJSON(substoreResolved, ComposePolicyOptions{AppID: "substore", AllowMutableTag: true}); err != nil || !rep.Admitted {
		t.Fatalf("substore template must pass security policy: rep=%+v err=%v", rep, err)
	}
}
