//go:build audit_repro

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/miozen/nexvia/internal/ops"
)

// t6helper invokes real ops.ApplyMaintSSH in the full T6 sequence:
//   1. Save pubkey while Enabled=false (verifies authorized_keys is preserved with 0600)
//   2. Enable with BOTH pubkey & password authentication (Enabled=true)
func main() {
	if len(os.Args) < 5 {
		fmt.Fprintf(os.Stderr, "usage: t6helper <statefile> <user> <pubkey> <password>\n")
		os.Exit(2)
	}
	paths := ops.DefaultMaintSSHPaths()
	paths.StateFile = os.Args[1]
	user := os.Args[2]
	pubkey := os.Args[3]
	pass := os.Args[4]

	// Step 1: Save pubkey while disabled (must NOT delete authorized_keys)
	disCfg := ops.MaintSSHConfig{
		Enabled:             false,
		Username:            user,
		PubkeyAuthEnabled:   true,
		PasswordAuthEnabled: false,
		AuthorizedKeys:      []string{pubkey},
		SudoEnabled:         false,
		ListenLANOnly:       true,
	}
	resDis, err := ops.ApplyMaintSSH(context.Background(), paths, disCfg, true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Step1 ApplyMaintSSH(enabled=false) failed: %v\n", err)
		os.Exit(1)
	}
	if len(resDis.AuthorizedKeys) != 1 {
		fmt.Fprintf(os.Stderr, "Step1 expected 1 preserved key while disabled, got %d\n", len(resDis.AuthorizedKeys))
		os.Exit(1)
	}
	fmt.Printf("Step1 ApplyMaintSSH(disabled) OK: user=%s preserved_keys=%d\n", resDis.Username, len(resDis.AuthorizedKeys))

	// Step 2: Enable with BOTH pubkey and password authentication
	enCfg := ops.MaintSSHConfig{
		Enabled:             true,
		Username:            user,
		PubkeyAuthEnabled:   true,
		PasswordAuthEnabled: true,
		NewPassword:         pass,
		AuthorizedKeys:      []string{pubkey},
		SudoEnabled:         false,
		ListenLANOnly:       true,
	}
	resEn, err := ops.ApplyMaintSSH(context.Background(), paths, enCfg, true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Step2 ApplyMaintSSH(enabled=true) failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Step2 ApplyMaintSSH(enabled) OK: user=%s keys=%d pwd_set=%v\n", resEn.Username, len(resEn.AuthorizedKeys), resEn.PasswordSet)
}
