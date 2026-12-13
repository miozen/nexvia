package initwizard

import "testing"

func TestInitWizardOfflineFirstBootInvariants(t *testing.T) {
	m := NewMachine()

	// Weak/default password rejected
	if _, err := m.Apply(InitRequest{
		AdminUsername: "admin",
		AdminPassword: "admin",
	}); err == nil {
		t.Fatal("expected weak/default password to fail")
	}

	// Optional components forbidden during base first-boot
	if _, err := m.Apply(InitRequest{
		AdminUsername:      "admin",
		AdminPassword:      "StrongOfflinePass2026!",
		InstallOptionalNow: []string{"omnia"},
	}); err == nil {
		t.Fatal("expected optional component during first-boot to fail")
	}

	// WAN/LAN subnet conflict rejected
	if _, err := m.Apply(InitRequest{
		AdminUsername: "admin",
		AdminPassword: "StrongOfflinePass2026!",
		LANPrefix:     "10.10.10.1/24",
		WANPrefix:     "10.10.10.107/24",
	}); err == nil {
		t.Fatal("expected WAN/LAN subnet conflict to fail")
	}

	// Valid offline initialization succeeds with unbound ports kept silent
	res, err := m.Apply(InitRequest{
		AdminUsername:    "admin",
		AdminPassword:    "StrongOfflinePass2026!",
		WANPrefix:        "172.31.1.2/24",
		BoundPorts:       []string{"enp1s0", "enp2s0"},
		AllPhysicalPorts: []string{"enp1s0", "enp2s0", "enp3s0", "enp4s0"},
	})
	if err != nil {
		t.Fatalf("valid init failed: %v", err)
	}
	if res.LANPrefix != DefaultLANSubnet || len(res.SilentUnboundPorts) != 2 || len(res.OptionalInstalled) != 0 {
		t.Fatalf("unexpected init result: %+v", res)
	}
}
