package domain

import "testing"

func TestVLANValidationAndManagementProtection(t *testing.T) {
	base := sampleValidConfig()
	base.VLANs = []VLANConfig{
		{ParentIface: "enp2s0", VID: 20, Mode: "trunk", LANName: "lan1"},
		{ParentIface: "enp3s0", VID: 100, Mode: "trunk"},
	}
	base.WANs[0].Interface = "enp3s0.100"
	if err := base.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		change func(*BaseConfig)
	}{
		{"disabled WAN VLAN", func(c *BaseConfig) { c.VLANs[1].Disabled = true }},
		{"missing WAN VLAN", func(c *BaseConfig) { c.VLANs = c.VLANs[:1] }},
		{"mixed WAN LAN", func(c *BaseConfig) { c.VLANs[1].LANName = "lan1" }},
		{"parent bridge", func(c *BaseConfig) { c.VLANs[0].ParentIface = "br_lan1" }},
		{"long generated name", func(c *BaseConfig) { c.VLANs[0].ParentIface = "enp123456789012" }},
		{"duplicate VID", func(c *BaseConfig) { c.VLANs = append(c.VLANs, c.VLANs[0]) }},
		{"invalid PVID", func(c *BaseConfig) { c.VLANs[0].PVID = 21 }},
		{"direct bridge member", func(c *BaseConfig) { c.LANs[0].Members = append(c.LANs[0].Members, "enp2s0.20") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := base
			c.VLANs = append([]VLANConfig(nil), base.VLANs...)
			c.LANs = append([]LANConfig(nil), base.LANs...)
			c.WANs = append([]WANConfig(nil), base.WANs...)
			tc.change(&c)
			if c.Validate() == nil {
				t.Fatal("invalid VLAN accepted")
			}
		})
	}
	metadata := base
	metadata.VLANs = append([]VLANConfig(nil), base.VLANs...)
	metadata.VLANs[0].Name = "Office"
	if high, _ := IsHighRiskChange(base, metadata); high {
		t.Fatal("display name change unnecessarily requires trial")
	}
	metadata.VLANs[0].Disabled = true
	if high, _ := IsHighRiskChange(base, metadata); !high {
		t.Fatal("management VLAN disable bypasses trial")
	}
}
