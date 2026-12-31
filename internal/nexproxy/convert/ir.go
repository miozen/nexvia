package convert

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// NodeIR is the canonical protocol-agnostic intermediate representation for NexProxy nodes.
type NodeIR struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Type   string            `json:"type"` // vless | vmess | trojan | shadowsocks | hysteria2 | tuic | anytls | socks | http
	Server string            `json:"server"`
	Port   int               `json:"port"`
	Params map[string]string `json:"params"`
	Source string            `json:"source,omitempty"`
	Tags   []string          `json:"tags,omitempty"`
}

// ComputeID derives a deterministic short ID from protocol, server, port, and auth material.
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
	if strings.TrimSpace(n.Type) == "" || strings.TrimSpace(n.Server) == "" || n.Port <= 0 || n.Port > 65535 {
		return fmt.Errorf("invalid node: type=%q server=%q port=%d", n.Type, n.Server, n.Port)
	}
	if strings.TrimSpace(n.Name) == "" {
		return fmt.Errorf("node %s:%d missing name", n.Server, n.Port)
	}
	return nil
}

// TrafficInfo holds parsed Subscription-Userinfo quota and expiration metadata.
type TrafficInfo struct {
	Upload    int64 `json:"upload"`
	Download  int64 `json:"download"`
	Used      int64 `json:"used"`
	Total     int64 `json:"total"`
	Remaining int64 `json:"remaining"`
	Expire    int64 `json:"expire"` // Unix timestamp in seconds (0 if unlimited/unset)
}

// ParseSubscriptionUserinfo parses an HTTP Subscription-Userinfo header value.
// Example: "upload=1073741824; download=5368709120; total=107374182400; expire=1798761600"
func ParseSubscriptionUserinfo(raw string) *TrafficInfo {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil
	}
	var info TrafficInfo
	hasField := false
	for _, part := range strings.Split(text, ";") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		k, v, ok := strings.Cut(p, "=")
		if !ok {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(k))
		valStr := strings.TrimSpace(v)
		// Some providers emit scientific notation or float bytes; parse as int64 or float64 fallback.
		num, err := strconv.ParseInt(valStr, 10, 64)
		if err != nil {
			if f, ferr := strconv.ParseFloat(valStr, 64); ferr == nil {
				num = int64(f)
			} else {
				continue
			}
		}
		switch key {
		case "upload":
			info.Upload = num
			hasField = true
		case "download":
			info.Download = num
			hasField = true
		case "total":
			info.Total = num
			hasField = true
		case "expire":
			info.Expire = num
			hasField = true
		}
	}
	if !hasField {
		return nil
	}
	info.Used = info.Upload + info.Download
	if info.Total > 0 {
		if info.Total > info.Used {
			info.Remaining = info.Total - info.Used
		} else {
			info.Remaining = 0
		}
	}
	return &info
}
