// Package convert implements Omnia's pure-Go native subscription conversion
// engine (OM-2, zero OpenWrt dependencies), replacing legacy ucode/sub-store
// parsing with deterministic IR -> operators -> sing-box 1.15 outbounds.
package convert

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// NodeIR is the canonical protocol-agnostic intermediate representation.
type NodeIR struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Type   string            `json:"type"` // shadowsocks | vless | trojan | vmess | hysteria2
	Server string            `json:"server"`
	Port   int               `json:"port"`
	Params map[string]string `json:"params"`
	Source string            `json:"source"`
	Tags   []string          `json:"tags,omitempty"`
}

// ComputeID derives a deterministic short ID from endpoint + auth material.
func (n *NodeIR) ComputeID() {
	cred := n.Params["password"]
	if cred == "" {
		cred = n.Params["uuid"]
	}
	raw := fmt.Sprintf("%s|%s|%d|%s|%s",
		strings.ToLower(n.Type),
		strings.ToLower(n.Server),
		n.Port,
		n.Params["method"],
		cred,
	)
	sum := sha256.Sum256([]byte(raw))
	n.ID = hex.EncodeToString(sum[:8])
}

func (n NodeIR) Validate() error {
	if n.Type == "" || n.Server == "" || n.Port <= 0 || n.Port > 65535 {
		return fmt.Errorf("invalid node IR: type=%q server=%q port=%d", n.Type, n.Server, n.Port)
	}
	if n.Name == "" {
		return fmt.Errorf("node %s:%d missing name", n.Server, n.Port)
	}
	return nil
}
