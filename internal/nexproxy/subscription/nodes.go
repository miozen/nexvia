package subscription

import (
	"fmt"
	"sort"
	"strings"

	"github.com/miozen/nexvia/internal/nexproxy/convert"
)

type manualNodesDoc struct {
	Nodes []convert.NodeIR `json:"nodes"`
}

// ListManualNodes returns all manually configured nodes stored in manual_nodes.json.
func (m *Manager) ListManualNodes() ([]convert.NodeIR, error) {
	var doc manualNodesDoc
	_, err := m.Store.Load("manual_nodes", &doc)
	if err != nil {
		return nil, err
	}
	if doc.Nodes == nil {
		return []convert.NodeIR{}, nil
	}
	return doc.Nodes, nil
}

// SaveManualNode creates or updates one manual node in manual_nodes.json (isolated from subscription snapshots).
func (m *Manager) SaveManualNode(n convert.NodeIR) (convert.NodeIR, error) {
	n.Name = strings.TrimSpace(n.Name)
	n.Type = strings.ToLower(strings.TrimSpace(n.Type))
	n.Server = strings.TrimSpace(n.Server)
	if n.Params == nil {
		n.Params = map[string]string{}
	}
	if err := n.Validate(); err != nil {
		return convert.NodeIR{}, err
	}
	n.Source = "manual"
	if strings.TrimSpace(n.ID) == "" {
		n.ComputeID()
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	var doc manualNodesDoc
	_, _ = m.Store.Load("manual_nodes", &doc)
	updated := false
	for i := range doc.Nodes {
		if doc.Nodes[i].ID == n.ID {
			doc.Nodes[i] = n
			updated = true
			break
		}
	}
	if !updated {
		doc.Nodes = append(doc.Nodes, n)
	}
	if err := m.Store.Save("manual_nodes", doc); err != nil {
		return convert.NodeIR{}, err
	}
	return n, nil
}

// DeleteManualNode removes one manual node by ID.
func (m *Manager) DeleteManualNode(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("node id is required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var doc manualNodesDoc
	_, _ = m.Store.Load("manual_nodes", &doc)
	var next []convert.NodeIR
	for _, n := range doc.Nodes {
		if n.ID != id {
			next = append(next, n)
		}
	}
	doc.Nodes = next
	return m.Store.Save("manual_nodes", doc)
}

// ImportManualURIs parses one or more proxy URIs (or Base64/Clash/sing-box snippet) and saves them as manual nodes.
func (m *Manager) ImportManualURIs(raw string) ([]convert.NodeIR, error) {
	rep, err := convert.RunPipeline(raw, "manual", nil, false)
	if err != nil {
		return nil, err
	}
	if len(rep.Nodes) == 0 {
		return nil, fmt.Errorf("no valid proxy nodes found in input")
	}
	var saved []convert.NodeIR
	for _, n := range rep.Nodes {
		s, err := m.SaveManualNode(n)
		if err != nil {
			return saved, err
		}
		saved = append(saved, s)
	}
	return saved, nil
}

// ListAllMergedNodes returns all manual nodes followed by all subscription snapshot nodes in deterministic order.
func (m *Manager) ListAllMergedNodes() []convert.NodeIR {
	manual, _ := m.ListManualNodes()
	subNodes := m.ListAllNodes()
	out := make([]convert.NodeIR, 0, len(manual)+len(subNodes))
	out = append(out, manual...)
	out = append(out, subNodes...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Source != out[j].Source {
			if out[i].Source == "manual" {
				return true
			}
			if out[j].Source == "manual" {
				return false
			}
			return out[i].Source < out[j].Source
		}
		return out[i].Name < out[j].Name
	})
	return out
}
