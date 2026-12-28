package adapter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/miozen/nexvia/internal/iplist"
	"github.com/miozen/nexvia/internal/store"
)

// ApplyIPListNft restores active Level-1 IP sets after applying base nft policy.
func ApplyIPListNft(ctx context.Context, applier *SystemApplier, nftDir string, snap iplist.Snapshot) error {
	return ApplyAllIPListsNft(ctx, applier, nftDir, snap, nil)
}

// ApplyAllIPListsNft atomically updates cn_ip_v4/v6 and any OBJ-08 library sets referenced by POL-03/POL-04.
func ApplyAllIPListsNft(ctx context.Context, applier *SystemApplier, nftDir string, snap iplist.Snapshot, extras map[string]iplist.LibrarySnapshot) error {
	if nftDir == "" {
		return errors.New("nftables directory not configured")
	}
	nftContent := iplist.RenderNftablesSetsWithExtras(snap, extras)
	target := filepath.Join(nftDir, "nexvia_cn_ip.nft")
	if !applier.ApplySystem {
		return store.AtomicWriteFile(target, []byte(nftContent), 0o644)
	}
	if _, err := applier.Runner.LookPath("nft"); err != nil {
		return fmt.Errorf("required binary nft missing: %w", err)
	}
	// V02: Stage & preflight nft -c -f BEFORE overwriting target file on disk
	stageDir, err := os.MkdirTemp("", "nexvia-iplist-stage-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stageDir)
	staged := filepath.Join(stageDir, "nexvia_cn_ip.nft")
	if err := os.WriteFile(staged, []byte(nftContent), 0o644); err != nil {
		return err
	}
	if out, err := applier.Runner.Run(ctx, "nft", "-c", "-f", staged); err != nil {
		return fmt.Errorf("nft preflight failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	if err := store.AtomicWriteFile(target, []byte(nftContent), 0o644); err != nil {
		return err
	}
	if out, err := applier.Runner.Run(ctx, "nft", "-f", target); err != nil {
		return fmt.Errorf("nft apply failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
