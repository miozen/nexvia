package omnia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/miozen/nexvia/internal/contract"
)

// SingBoxCandidate describes an online official release or ISO offline snapshot.
type SingBoxCandidate struct {
	Version         string                  `json:"version"`
	Channel         contract.SingBoxChannel `json:"channel"` // stable (recommended) | beta
	Source          contract.ArtifactSource `json:"source"`  // online_official | iso_snapshot
	SHA256          string                  `json:"sha256"`
	SnapshotDateUTC string                  `json:"snapshot_date_utc,omitempty"`
}

// SelectSingBox validates 3-way compatibility (Nexvia contract, Omnia, sing-box)
// without bundling lifecycles.
func SelectSingBox(st *State, cand SingBoxCandidate) error {
	meta := contract.ComponentLifecycleMeta{
		NexviaVersion:   st.Lifecycle.NexviaVersion,
		ContractVersion: contract.ContractVersion,
		OmniaVersion:    OmniaVersion,
		SingBoxVersion:  cand.Version,
		SingBoxChannel:  cand.Channel,
		SingBoxSource:   cand.Source,
		SingBoxSHA256:   cand.SHA256,
		SnapshotDateUTC: cand.SnapshotDateUTC,
	}
	if meta.NexviaVersion == "" {
		meta.NexviaVersion = "0.3.0"
	}
	if err := meta.ValidateCompatibility(); err != nil {
		return err
	}
	if cand.Source == contract.SourceISOSnapshot && cand.SnapshotDateUTC == "" {
		return errors.New("iso_snapshot source requires explicit snapshot_date_utc")
	}
	st.Lifecycle = meta
	return nil
}

// RenderRuntimeProfile strips Omnia-specific x_rule metadata for sing-box runtime
// while keeping the original profile intact, and enforces sing-box 1.15+
// route.default_domain_resolver when non-local DNS servers are present.
func RenderRuntimeProfile(rawProfile []byte, defaultResolver string) ([]byte, []any, error) {
	var doc map[string]any
	if err := json.Unmarshal(rawProfile, &doc); err != nil {
		return nil, nil, fmt.Errorf("invalid profile json: %w", err)
	}
	var preserved []any
	if route, ok := doc["route"].(map[string]any); ok {
		if rules, ok := route["rules"].([]any); ok {
			for _, item := range rules {
				if rm, ok := item.(map[string]any); ok {
					if xr, exists := rm["x_rule"]; exists {
						preserved = append(preserved, xr)
						delete(rm, "x_rule")
					}
				}
			}
		}
		if _, hasRes := route["default_domain_resolver"]; !hasRes && defaultResolver != "" {
			route["default_domain_resolver"] = defaultResolver
		}
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	return out, preserved, err
}

// CheckWithSingBox runs `sing-box check -c <rendered>` when a sing-box binary is available.
func CheckWithSingBox(ctx context.Context, singBoxBin string, renderedProfile []byte) error {
	if singBoxBin == "" {
		return errors.New("sing-box binary path not configured")
	}
	if _, err := os.Stat(singBoxBin); err != nil {
		return fmt.Errorf("sing-box binary unavailable: %w", err)
	}
	dir, err := os.MkdirTemp("", "nexvia-omnia-check-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cfgPath := filepath.Join(dir, "runtime.json")
	if err := os.WriteFile(cfgPath, renderedProfile, 0o600); err != nil {
		return err
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, singBoxBin, "check", "-c", cfgPath).CombinedOutput()
	if err != nil {
		return fmt.Errorf("sing-box check failed: %w: %s", err, string(out))
	}
	return nil
}
