package convert

import (
	"encoding/json"
	"errors"
	"fmt"
)

type PipelineResult struct {
	Nodes     []NodeIR         `json:"nodes"`
	Outbounds []map[string]any `json:"outbounds"`
}

// Convert runs ParseInput -> ApplyOperators -> RenderSingBoxOutbounds.
func Convert(raw string, source string, ops OperatorConfig) (PipelineResult, error) {
	parsed, err := ParseInput(raw, source)
	if err != nil {
		return PipelineResult{}, err
	}
	processed, err := ApplyOperators(parsed, ops)
	if err != nil {
		return PipelineResult{}, err
	}
	if len(processed) == 0 {
		return PipelineResult{}, errors.New("all nodes filtered out by operators")
	}
	outbounds, err := RenderSingBoxOutbounds(processed)
	if err != nil {
		return PipelineResult{}, err
	}
	return PipelineResult{Nodes: processed, Outbounds: outbounds}, nil
}

// RenderSingBoxOutbounds produces valid sing-box 1.15 outbounds + selector group + direct.
func RenderSingBoxOutbounds(nodes []NodeIR) ([]map[string]any, error) {
	if len(nodes) == 0 {
		return nil, errors.New("cannot render empty node list")
	}
	var outbounds []map[string]any
	var tags []string

	for _, n := range nodes {
		ob, err := nodeToSingBoxOutbound(n)
		if err != nil {
			return nil, err
		}
		outbounds = append(outbounds, ob)
		tags = append(tags, n.Name)
	}

	selector := map[string]any{
		"type":      "selector",
		"tag":       "proxy-select",
		"outbounds": tags,
		"default":   tags[0],
	}
	direct := map[string]any{
		"type": "direct",
		"tag":  "direct",
	}
	return append([]map[string]any{selector}, append(outbounds, direct)...), nil
}

func nodeToSingBoxOutbound(n NodeIR) (map[string]any, error) {
	switch n.Type {
	case "shadowsocks":
		method := n.Params["method"]
		if method == "" {
			method = "aes-256-gcm"
		}
		return map[string]any{
			"type":        "shadowsocks",
			"tag":         n.Name,
			"server":      n.Server,
			"server_port": n.Port,
			"method":      method,
			"password":    n.Params["password"],
		}, nil
	case "vless":
		ob := map[string]any{
			"type":        "vless",
			"tag":         n.Name,
			"server":      n.Server,
			"server_port": n.Port,
			"uuid":        n.Params["uuid"],
		}
		if n.Params["flow"] != "" {
			ob["flow"] = n.Params["flow"]
		}
		if n.Params["security"] == "tls" || n.Params["sni"] != "" {
			sni := n.Params["sni"]
			if sni == "" {
				sni = n.Server
			}
			ob["tls"] = map[string]any{"enabled": true, "server_name": sni}
		}
		return ob, nil
	case "trojan":
		sni := n.Params["sni"]
		if sni == "" {
			sni = n.Server
		}
		return map[string]any{
			"type":        "trojan",
			"tag":         n.Name,
			"server":      n.Server,
			"server_port": n.Port,
			"password":    n.Params["password"],
			"tls":         map[string]any{"enabled": true, "server_name": sni},
		}, nil
	case "vmess":
		sec := n.Params["security"]
		if sec == "" {
			sec = "auto"
		}
		return map[string]any{
			"type":        "vmess",
			"tag":         n.Name,
			"server":      n.Server,
			"server_port": n.Port,
			"uuid":        n.Params["uuid"],
			"security":    sec,
		}, nil
	case "hysteria2":
		sni := n.Params["sni"]
		if sni == "" {
			sni = n.Server
		}
		return map[string]any{
			"type":        "hysteria2",
			"tag":         n.Name,
			"server":      n.Server,
			"server_port": n.Port,
			"password":    n.Params["password"],
			"tls":         map[string]any{"enabled": true, "server_name": sni},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported node type %q", n.Type)
	}
}

// RenderSingBoxCheckConfig wraps converted outbounds into a complete minimal
// sing-box 1.15 config (including default_domain_resolver) suitable for `sing-box check`.
func RenderSingBoxCheckConfig(nodes []NodeIR) ([]byte, error) {
	outbounds, err := RenderSingBoxOutbounds(nodes)
	if err != nil {
		return nil, err
	}
	cfg := map[string]any{
		"log": map[string]any{"level": "warn"},
		"dns": map[string]any{
			"servers": []map[string]any{
				{"type": "local", "tag": "base_dns"},
			},
		},
		"outbounds": outbounds,
		"route": map[string]any{
			"final":                   "proxy-select",
			"default_domain_resolver": "base_dns",
		},
	}
	return json.MarshalIndent(cfg, "", "  ")
}
