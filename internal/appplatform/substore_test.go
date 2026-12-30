package appplatform

import (
	"context"
	"strings"
	"testing"
)

func TestSubStoreTemplateRandomPathAndSecurityPolicy(t *testing.T) {
	p1 := GenerateSubStoreBackendPath()
	p2 := GenerateSubStoreBackendPath()
	if !strings.HasPrefix(p1, "/") || len(p1) < 33 || p1 == p2 {
		t.Fatalf("expected distinct random secret paths, got %q and %q", p1, p2)
	}

	yml := RenderSubStoreTemplate("10.10.20.1", p1)
	if !strings.Contains(yml, "xream/sub-store:http-meta") || !strings.Contains(yml, "10.10.20.1:3001:3001/tcp") {
		t.Fatalf("unexpected rendered substore YAML:\n%s", yml)
	}
	if strings.Contains(yml, "network_mode: host") {
		t.Fatalf("substore template must NOT use network_mode: host")
	}
	if got := ExtractSubStoreBackendPath(yml); got != p1 {
		t.Fatalf("ExtractSubStoreBackendPath got %q, want %q", got, p1)
	}

	// Secret path redaction in logs
	redacted := RedactSubStoreSecret("GET "+p1+"/download/my-sub 200 OK", p1)
	if strings.Contains(redacted, p1) || !strings.Contains(redacted, "***REDACTED_PATH***") {
		t.Fatalf("secret path leaked in redacted log: %q", redacted)
	}

	// Resolved JSON with http-meta tag + loopback & LAN bind must pass Compose security policy
	resolved := []byte(`{
		"services": {
			"sub-store": {
				"image": "xream/sub-store:http-meta",
				"ports": [
					{"host_ip": "127.0.0.1", "published": "3001", "target": 3001, "protocol": "tcp"},
					{"host_ip": "10.10.20.1", "published": "3001", "target": 3001, "protocol": "tcp"}
				],
				"volumes": [{"type": "bind", "source": "/var/lib/nexvia/apps/substore/data", "target": "/opt/app/data"}]
			}
		}
	}`)
	if rep, err := InspectResolvedComposeJSON(resolved, ComposePolicyOptions{
		AppID:             "substore",
		AllowMutableTag:   true,
		AllowedLANBindIPs: []string{"10.10.20.1"},
	}); err != nil || !rep.Admitted {
		t.Fatalf("expected substore http-meta admitted, got rep=%+v err=%v", rep, err)
	}

	// Reject bad diagnostic inputs
	if _, err := RunSubStoreDiag(context.Background(), SubStoreDiagRequest{Action: "unknown"}, t.TempDir()); err == nil {
		t.Fatalf("expected unknown action rejected")
	}
	if _, err := RunSubStoreDiag(context.Background(), SubStoreDiagRequest{Action: "probe", Endpoint: "badhost:3001"}, t.TempDir()); err == nil {
		t.Fatalf("expected invalid probe endpoint rejected")
	}
}
