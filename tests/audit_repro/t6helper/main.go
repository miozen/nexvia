//go:build audit_repro

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/miozen/nexvia/internal/ops"
)

func main() {
	if len(os.Args) < 5 {
		fmt.Fprintf(os.Stderr, "usage: t6helper <statefile> <user> <pubkey> <password>\n")
		os.Exit(2)
	}
	paths := ops.DefaultMaintSSHPaths()
	paths.StateFile = os.Args[1]
	cfg := ops.MaintSSHConfig{
		Enabled:             true,
		Username:            os.Args[2],
		PubkeyAuthEnabled:   true,
		PasswordAuthEnabled: true,
		NewPassword:         os.Args[4],
		AuthorizedKeys:      []string{os.Args[3]},
		SudoEnabled:         false,
		ListenLANOnly:       true,
	}
	res, err := ops.ApplyMaintSSH(context.Background(), paths, cfg, true)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ApplyMaintSSH failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("ApplyMaintSSH OK: user=%s keys=%d pwd_set=%v\n", res.Username, len(res.AuthorizedKeys), res.PasswordSet)
}
