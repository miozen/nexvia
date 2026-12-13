package runtime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

const MaxRuleSetBytes = 16 * 1024 * 1024 // 16 MiB cap for J4125 16GB SSD safety

type RuleSetMeta struct {
	Tag        string `json:"tag"`
	Format     string `json:"format"` // "source" (JSON) | "binary" (SRS)
	SHA256     string `json:"sha256"`
	SizeBytes  int    `json:"size_bytes"`
	UpdatedUTC string `json:"updated_utc"`
}

// RuleSetManager stores verified rule-set snapshots under /var/lib/nexvia-omnia/rulesets/
// and preserves last-good snapshots whenever a refresh payload is corrupt or mismatched (PRO-05).
type RuleSetManager struct {
	mu      sync.Mutex
	DataDir string
}

func (r *RuleSetManager) dir() string { return filepath.Join(r.DataDir, "rulesets") }

func (r *RuleSetManager) SyncRuleSet(tag, format string, payload []byte, expectedSHA256 string) (RuleSetMeta, error) {
	if tag == "" || strings.ContainsAny(tag, "/\\..") {
		return RuleSetMeta{}, fmt.Errorf("invalid ruleset tag %q", tag)
	}
	if len(payload) == 0 || len(payload) > MaxRuleSetBytes {
		return RuleSetMeta{}, fmt.Errorf("ruleset %q payload size %d out of bounds", tag, len(payload))
	}
	if format == "source" {
		var js map[string]any
		if err := json.Unmarshal(payload, &js); err != nil {
			return RuleSetMeta{}, fmt.Errorf("corrupt JSON ruleset %q (last-good preserved): %w", tag, err)
		}
	} else if format != "binary" {
		return RuleSetMeta{}, fmt.Errorf("unsupported ruleset format %q", format)
	}

	sum := sha256.Sum256(payload)
	got := hex.EncodeToString(sum[:])
	if expectedSHA256 != "" && !strings.EqualFold(got, expectedSHA256) {
		return RuleSetMeta{}, fmt.Errorf("ruleset %q sha256 mismatch (got=%s expected=%s; last-good preserved)", tag, got, expectedSHA256)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if err := os.MkdirAll(r.dir(), 0o700); err != nil {
		return RuleSetMeta{}, err
	}
	ext := ".json"
	if format == "binary" {
		ext = ".srs"
	}
	target := filepath.Join(r.dir(), tag+ext)
	if err := store.AtomicWriteFile(target, payload, 0o600); err != nil {
		return RuleSetMeta{}, err
	}
	meta := RuleSetMeta{
		Tag:        tag,
		Format:     format,
		SHA256:     got,
		SizeBytes:  len(payload),
		UpdatedUTC: time.Now().UTC().Format(time.RFC3339),
	}
	mb, _ := json.MarshalIndent(meta, "", "  ")
	_ = store.AtomicWriteFile(filepath.Join(r.dir(), tag+".meta.json"), mb, 0o600)
	return meta, nil
}

func (r *RuleSetManager) ReadRuleSet(tag, format string) ([]byte, error) {
	if tag == "" || strings.ContainsAny(tag, "/\\..") {
		return nil, errors.New("invalid tag")
	}
	ext := ".json"
	if format == "binary" {
		ext = ".srs"
	}
	return os.ReadFile(filepath.Join(r.dir(), tag+ext))
}
