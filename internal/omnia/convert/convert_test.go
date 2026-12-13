package convert

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestGoldenSubscriptionConvertPipeline(t *testing.T) {
	// Golden URI fixture covering ss, vless, trojan, vmess, hysteria2 + duplicate + excluded node
	vmessJSON := `{"v":"2","ps":"US-VMess-01","add":"us1.example.test","port":"443","id":"11111111-2222-3333-4444-555555555555","scy":"auto","net":"tcp"}`
	vmessURI := "vmess://" + base64.StdEncoding.EncodeToString([]byte(vmessJSON))
	ssCred := base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:secret-pass"))

	rawURIs := "" +
		"ss://" + ssCred + "@hk1.example.test:8388#HK-SS-01\n" +
		"ss://" + ssCred + "@hk1.example.test:8388#HK-SS-01-Dup\n" +
		"vless://aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee@jp1.example.test:443?security=tls&sni=jp1.example.test#JP-VLESS-01\n" +
		"trojan://tr-pass@sg1.example.test:443?sni=sg1.example.test#SG-Trojan-01\n" +
		vmessURI + "\n" +
		"hysteria2://hy2-pass@de1.example.test:8443?sni=de1.example.test#DE-Hy2-01\n" +
		"trojan://ignore@expire.example.test:443#Expire-Info\n"

	// Test base64 subscription decoding + operators (exclude, rename, dedup, region-tag, sort)
	b64Sub := base64.StdEncoding.EncodeToString([]byte(rawURIs))
	res, err := Convert(b64Sub, "sub-main", OperatorConfig{
		ExcludeRegex:  `Expire`,
		RenameRules:   []RenameRule{{Find: "-01", Replace: "-A"}},
		Deduplicate:   true,
		AutoTagRegion: true,
		SortByName:    true,
	})
	if err != nil {
		t.Fatalf("Convert failed: %v", err)
	}
	if len(res.Nodes) != 5 {
		t.Fatalf("expected 5 deduplicated/filtered nodes, got %d: %+v", len(res.Nodes), res.Nodes)
	}
	if res.Nodes[0].Name != "DE-Hy2-A" || len(res.Nodes[0].Tags) == 0 || res.Nodes[0].Tags[0] != "DE" {
		t.Fatalf("unexpected first sorted node: %+v", res.Nodes[0])
	}
	// Selector + 5 nodes + direct = 7 outbounds
	if len(res.Outbounds) != 7 {
		t.Fatalf("expected 7 sing-box outbounds, got %d", len(res.Outbounds))
	}

	// Render full sing-box 1.15 check config and verify valid JSON + default_domain_resolver
	cfgBytes, err := RenderSingBoxCheckConfig(res.Nodes)
	if err != nil {
		t.Fatalf("RenderSingBoxCheckConfig failed: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(cfgBytes, &parsed); err != nil {
		t.Fatalf("invalid sing-box JSON: %v", err)
	}
	route := parsed["route"].(map[string]any)
	if route["default_domain_resolver"] != "base_dns" {
		t.Fatalf("missing default_domain_resolver in rendered sing-box config")
	}

	// Test Clash YAML flow-style parser
	clashYAML := `proxies:
  - {name: "香港节点01", type: ss, server: hk2.example.test, port: 8388, cipher: aes-256-gcm, password: "p1"}
  - {name: "日本节点02", type: trojan, server: jp2.example.test, port: 443, password: "p2", sni: "jp2.example.test"}
`
	clashRes, err := Convert(clashYAML, "sub-clash", OperatorConfig{AutoTagRegion: true})
	if err != nil || len(clashRes.Nodes) != 2 {
		t.Fatalf("Clash YAML convert failed: res=%+v err=%v", clashRes, err)
	}
	if clashRes.Nodes[0].Tags[0] != "HK" || clashRes.Nodes[1].Tags[0] != "JP" {
		t.Fatalf("unexpected Chinese region tags: %+v", clashRes.Nodes)
	}

	// Test sing-box JSON parser
	sbJSON := `{"outbounds":[{"type":"shadowsocks","tag":"TW-SB","server":"tw1.example.test","server_port":8388,"method":"aes-256-gcm","password":"p3"}]}`
	sbRes, err := Convert(sbJSON, "sub-sb", OperatorConfig{AutoTagRegion: true})
	if err != nil || len(sbRes.Nodes) != 1 || sbRes.Nodes[0].Name != "TW-SB" {
		t.Fatalf("sing-box JSON convert failed: res=%+v err=%v", sbRes, err)
	}

	// Test structured form node
	fn, err := ParseFormNode("SG-Manual", "trojan", "sg-man.example.test", 443, map[string]string{"password": "pw"}, "manual")
	if err != nil || fn.ID == "" {
		t.Fatalf("ParseFormNode failed: %v", err)
	}
}
