package omnia

import (
	"fmt"
	"testing"
)

func TestStrictMixedProxyRejectsSelectableDirectOrConditionalRoute(t *testing.T) {
	config := func(members, rule string) []byte {
		return []byte(fmt.Sprintf(`{
		  "inbounds":[{"type":"mixed","tag":"control","listen":"127.0.0.1","listen_port":7890}],
		  "outbounds":[
		    {"type":"selector","tag":"main","outbounds":%s},
		    {"type":"urltest","tag":"region","outbounds":["node"]},
		    {"type":"trojan","tag":"node","server":"proxy.example.test","server_port":443},
		    {"type":"direct","tag":"direct"},
		    {"type":"selector","tag":"cycle","outbounds":["main"]}
		  ],
		  "route":{"rules":[%s]}
		}`, members, rule))
	}
	rule := `{"inbound":"control","action":"route","outbound":"main"}`
	if endpoint, err := strictMixedProxyEndpoint(config(`["region","node"]`, rule)); err != nil || endpoint != "http://127.0.0.1:7890" {
		t.Fatalf("proxy-only selection rejected: %s %v", endpoint, err)
	}
	for _, members := range []string{`["node","direct"]`, `["cycle"]`, `[]`, `["unknown"]`} {
		if _, err := strictMixedProxyEndpoint(config(members, rule)); err == nil {
			t.Fatalf("unsafe selector accepted: %s", members)
		}
	}
	if _, err := strictMixedProxyEndpoint(config(`["node"]`, `{"inbound":"control","action":"route","outbound":"main","domain":"example.test"}`)); err == nil {
		t.Fatal("conditional first route accepted")
	}
}
