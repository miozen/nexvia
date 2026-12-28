package adapter

import (
	"github.com/miozen/nexvia/internal/domain"
	"strings"
	"testing"
)

func TestTaggedWANAndDisabledVLANRender(t *testing.T) {
	cfg := basePRF02Config()
	cfg.VLANs = append(cfg.VLANs, domain.VLANConfig{ParentIface: "eth4", VID: 100, Mode: "trunk"}, domain.VLANConfig{ParentIface: "eth4", VID: 200, Mode: "trunk", LANName: "lan2", Disabled: true})
	cfg.WANs[1].Interface = "eth4.100"
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	files := RenderNetworkd(cfg)
	if !strings.Contains(files["15-nexvia-port-eth4.network"], "VLAN=eth4.100") || !strings.Contains(files["25-nexvia-wan-wan2.network"], "Name=eth4.100") {
		t.Fatal("WAN VLAN attachment missing")
	}
	if _, ok := files["16-nexvia-vlan-eth4-100.network"]; ok {
		t.Fatal("WAN VLAN has competing LAN config")
	}
	if !strings.Contains(files["15-nexvia-port-eth4.network"], "IPv6AcceptRA=no") {
		t.Fatal("tag-only parent allows untagged RA")
	}
	if _, ok := files["12-nexvia-vlan-eth4-200.netdev"]; ok {
		t.Fatal("disabled VLAN generates netdev")
	}
}

func TestUnboundVLANKeepsLayer2Only(t *testing.T) {
	cfg := basePRF02Config()
	cfg.VLANs = append(cfg.VLANs, domain.VLANConfig{ParentIface: "eth4", VID: 100, Mode: "trunk"})
	files := RenderNetworkd(cfg)
	for _, name := range []string{"15-nexvia-port-eth4.network", "16-nexvia-vlan-eth4-100.network"} {
		for _, option := range []string{"DHCP=no", "IPv6AcceptRA=no", "LinkLocalAddressing=no"} {
			if !strings.Contains(files[name], option) {
				t.Fatalf("%s missing %s", name, option)
			}
		}
	}
}
