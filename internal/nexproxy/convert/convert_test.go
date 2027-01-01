package convert

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestParseSubscriptionUserinfo(t *testing.T) {
	info := ParseSubscriptionUserinfo("upload=1073741824; download=2147483648; total=10737418240; expire=1798761600")
	if info == nil {
		t.Fatalf("expected non-nil TrafficInfo")
	}
	if info.Used != 3221225472 || info.Remaining != 7516192768 || info.Expire != 1798761600 {
		t.Fatalf("unexpected TrafficInfo: %+v", info)
	}
	if ParseSubscriptionUserinfo("") != nil {
		t.Fatalf("expected empty header to return nil")
	}
}

func TestParseAutoURIBase64ClashAndOperators(t *testing.T) {
	uriLines := strings.Join([]string{
		"vless://11111111-1111-1111-1111-111111111111@hk.example.com:443?security=reality&sni=www.apple.com&fp=chrome&pbk=PUBKEY123&sid=ab12&flow=xtls-rprx-vision#HK%20Node%2001",
		"trojan://pass123@jp.example.com:443?sni=jp.example.com&allowInsecure=1#Japan-Tokyo",
		"hysteria2://hy2pass@us.example.com:8443?sni=us.example.com&insecure=1#US-LA",
		"trojan://pass123@hk2.example.com:443#Expired-Info",
	}, "\n")
	b64 := base64.StdEncoding.EncodeToString([]byte(uriLines))

	rep, err := RunPipeline(b64, "sub-1", []OperatorSpec{
		{Type: "regex_filter", Pattern: "/expired/i", Inverse: true},
		{Type: "flag", Mode: "add"},
		{Type: "sort", Mode: "region", Values: []string{"HK", "Japan", "US"}},
	}, true)
	if err != nil {
		t.Fatalf("RunPipeline failed: %v", err)
	}
	if rep.Format != "base64_uri" || rep.RawCount != 4 || rep.FinalCount != 3 {
		t.Fatalf("unexpected pipeline counts: %+v", rep)
	}
	if !strings.HasPrefix(rep.Nodes[0].Name, "🇭🇰") || !strings.HasPrefix(rep.Nodes[1].Name, "🇯🇵") || !strings.HasPrefix(rep.Nodes[2].Name, "🇺🇸") {
		t.Fatalf("expected regional flags & sort order, got: %v, %v, %v", rep.Nodes[0].Name, rep.Nodes[1].Name, rep.Nodes[2].Name)
	}
	if len(rep.Outbounds) != 3 || rep.Outbounds[0]["type"] != "vless" {
		t.Fatalf("unexpected sing-box outbounds: %+v", rep.Outbounds)
	}

	clashYAML := `proxies:
  - name: "Singapore 01"
    type: vless
    server: sg.example.com
    port: 443
    uuid: 22222222-2222-2222-2222-222222222222
    servername: sg.example.com
    reality-opts:
      public-key: PK_SG
      short-id: "01"
`
	clashRep, err := RunPipeline(clashYAML, "sub-clash", []OperatorSpec{{Type: "flag", Mode: "add"}}, true)
	if err != nil || clashRep.Format != "clash_yaml" || clashRep.FinalCount != 1 {
		t.Fatalf("clash parse failed: rep=%+v err=%v", clashRep, err)
	}
	if !strings.HasPrefix(clashRep.Nodes[0].Name, "🇸🇬") {
		t.Fatalf("expected SG flag on clash node, got %q", clashRep.Nodes[0].Name)
	}
}

func TestConditionalFilterAndUnsupportedOperatorFailsClosed(t *testing.T) {
	source := "trojan://pass@hk.example.com:443#HK\ntrojan://pass@jp.example.com:443#JP"
	rep, err := RunPipeline(source, "sub", []OperatorSpec{{Type: "conditional_filter", Conditions: []OperatorCondition{{Field: "name", Op: "EQUALS", Value: "HK"}}}}, false)
	if err != nil || rep.FinalCount != 1 || rep.Nodes[0].Name != "HK" {
		t.Fatalf("conditional filter %+v %v", rep, err)
	}
	if _, err := RunPipeline(source, "sub", []OperatorSpec{{Type: "script"}}, false); err == nil {
		t.Fatal("unsupported script silently ignored")
	}
}
