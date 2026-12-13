// Package omnia implements the independent Debian Go rewrite of Omnia
// (replacing OpenWrt ucode/procd/UCI/rpcd while preserving miozen/Omnia dev
// 78ad0860 business semantics, independent /var/lib/nexvia-omnia storage, and
// D75 independent backup ownership).
package omnia

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/omnia/convert"
	"github.com/miozen/nexvia/internal/store"
)

const OmniaVersion = "0.3.0-om3"

// State is persisted independently under /var/lib/nexvia-omnia/state.json (never in Nexvia config.db).
type State struct {
	UpdatedUTC      string                          `json:"updated_utc"`
	ManualStopped   bool                            `json:"manual_stopped"`
	Lifecycle       contract.ComponentLifecycleMeta `json:"lifecycle"`
	LastHandoff     *contract.TrafficHandoffSpec    `json:"last_handoff,omitempty"`
	LastDualStack   *contract.DualStackSpec         `json:"last_dualstack,omitempty"`
	LastDNSDir      *contract.DNSServiceDirectory   `json:"last_dns_dir,omitempty"`
}

type DataStore struct {
	mu      sync.Mutex
	DataDir string
}

func (d *DataStore) StatePath() string { return filepath.Join(d.DataDir, "state.json") }
func (d *DataStore) NodesPath() string { return filepath.Join(d.DataDir, "nodes.json") }

// NodeSnapshot persists converted subscription nodes independently under /var/lib/nexvia-omnia/nodes.json.
type NodeSnapshot struct {
	UpdatedUTC string           `json:"updated_utc"`
	Source     string           `json:"source"`
	Nodes      []convert.NodeIR `json:"nodes"`
}

func (d *DataStore) SaveNodes(source string, nodes []convert.NodeIR) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	snap := NodeSnapshot{
		UpdatedUTC: time.Now().UTC().Format(time.RFC3339),
		Source:     source,
		Nodes:      nodes,
	}
	b, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(d.NodesPath(), b, 0o600)
}

func (d *DataStore) LoadNodes() (NodeSnapshot, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	b, err := os.ReadFile(d.NodesPath())
	if os.IsNotExist(err) {
		return NodeSnapshot{Nodes: []convert.NodeIR{}}, nil
	}
	if err != nil {
		return NodeSnapshot{}, err
	}
	var snap NodeSnapshot
	if err := json.Unmarshal(b, &snap); err != nil {
		return NodeSnapshot{}, err
	}
	return snap, nil
}

func (d *DataStore) Load() (State, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	b, err := os.ReadFile(d.StatePath())
	if os.IsNotExist(err) {
		return State{
			Lifecycle: contract.ComponentLifecycleMeta{
				NexviaVersion:   "0.3.0",
				ContractVersion: contract.ContractVersion,
				OmniaVersion:    OmniaVersion,
				SingBoxChannel:  contract.ChannelStable, // Recommended default
				SingBoxSource:   contract.SourceISOSnapshot,
			},
		}, nil
	}
	if err != nil {
		return State{}, err
	}
	var st State
	if err := json.Unmarshal(b, &st); err != nil {
		return State{}, err
	}
	return st, nil
}

func (d *DataStore) Save(st State) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	st.UpdatedUTC = time.Now().UTC().Format(time.RFC3339)
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(d.StatePath(), b, 0o600)
}

// ExportIndependentBackup writes an independent D75 JSON snapshot + SHA256.
func (d *DataStore) ExportIndependentBackup(destPath string) (string, error) {
	st, err := d.Load()
	if err != nil {
		return "", err
	}
	b, err := json.MarshalIndent(map[string]any{
		"boundary":         "omnia_independent_d75",
		"contract_version": contract.ContractVersion,
		"omnia_version":    OmniaVersion,
		"state":            st,
	}, "", "  ")
	if err != nil {
		return "", err
	}
	if err := store.AtomicWriteFile(destPath, b, 0o600); err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
