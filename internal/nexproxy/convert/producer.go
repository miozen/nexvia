package convert

import "strings"

// PipelineReport summarizes a pure subscription conversion run.
type PipelineReport struct {
	Format     string           `json:"format"`
	RawCount   int              `json:"raw_count"`
	FinalCount int              `json:"final_count"`
	Skipped    int              `json:"skipped"`
	Nodes      []NodeIR         `json:"nodes"`
	Outbounds  []map[string]any `json:"outbounds,omitempty"`
}

// RunPipeline parses raw subscription text, runs ordered operators, and compiles sing-box outbounds.
func RunPipeline(raw, source string, ops []OperatorSpec, includeOutbounds bool) (PipelineReport, error) {
	if err := ValidateOperators(ops); err != nil {
		return PipelineReport{}, err
	}
	format, parsed, skipped, err := ParseAuto(raw, source)
	if err != nil {
		return PipelineReport{}, err
	}
	processed := ApplyOperators(parsed, ops)
	rep := PipelineReport{
		Format:     format,
		RawCount:   len(parsed),
		FinalCount: len(processed),
		Skipped:    skipped,
		Nodes:      processed,
	}
	if includeOutbounds {
		rep.Outbounds = make([]map[string]any, 0, len(processed))
		for _, n := range processed {
			rep.Outbounds = append(rep.Outbounds, ToSingBoxOutbound(n))
		}
	}
	return rep, nil
}

// ToSingBoxOutbound compiles a canonical NodeIR into a sing-box outbound JSON object.
func ToSingBoxOutbound(n NodeIR) map[string]any {
	ob := map[string]any{
		"type":        n.Type,
		"tag":         n.Name,
		"server":      n.Server,
		"server_port": n.Port,
	}
	switch n.Type {
	case "vless":
		ob["uuid"] = n.Params["uuid"]
		if v := n.Params["flow"]; v != "" {
			ob["flow"] = v
		}
		if v := n.Params["packet_encoding"]; v != "" {
			ob["packet_encoding"] = v
		}
	case "vmess":
		ob["uuid"] = n.Params["uuid"]
		if v := n.Params["security"]; v != "" {
			ob["security"] = v
		} else {
			ob["security"] = "auto"
		}
	case "trojan", "anytls":
		ob["password"] = n.Params["password"]
	case "shadowsocks":
		ob["method"] = n.Params["method"]
		ob["password"] = n.Params["password"]
	case "hysteria2":
		ob["password"] = n.Params["password"]
		if n.Params["obfs"] != "" {
			ob["obfs"] = map[string]any{
				"type":     n.Params["obfs"],
				"password": n.Params["obfs_pass"],
			}
		}
	case "tuic":
		ob["uuid"] = n.Params["uuid"]
		ob["password"] = n.Params["password"]
		if v := n.Params["congestion_control"]; v != "" {
			ob["congestion_control"] = v
		}
	}

	// TLS / Reality block
	needTLS := n.Type == "trojan" || n.Type == "hysteria2" || n.Type == "tuic" || n.Type == "anytls" ||
		n.Params["security"] == "tls" || n.Params["security"] == "reality" || n.Params["tls"] == "true"
	if needTLS {
		tlsObj := map[string]any{"enabled": true}
		if sni := n.Params["sni"]; sni != "" {
			tlsObj["server_name"] = sni
		}
		if n.Params["skip_cert_verify"] == "true" {
			tlsObj["insecure"] = true
		}
		if fp := n.Params["fp"]; fp != "" {
			tlsObj["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
		}
		if n.Params["security"] == "reality" && n.Params["pbk"] != "" {
			tlsObj["reality"] = map[string]any{
				"enabled":    true,
				"public_key": n.Params["pbk"],
				"short_id":   n.Params["sid"],
			}
		}
		ob["tls"] = tlsObj
	}

	// Transport block (WS / gRPC / HTTPUpgrade)
	switch strings.ToLower(n.Params["transport"]) {
	case "ws":
		tr := map[string]any{"type": "ws", "path": n.Params["ws_path"]}
		if h := n.Params["ws_host"]; h != "" {
			tr["headers"] = map[string]any{"Host": h}
		}
		ob["transport"] = tr
	case "grpc":
		ob["transport"] = map[string]any{"type": "grpc", "service_name": n.Params["grpc_service"]}
	case "httpupgrade":
		tr := map[string]any{"type": "httpupgrade", "path": n.Params["ws_path"]}
		if h := n.Params["ws_host"]; h != "" {
			tr["host"] = h
		}
		ob["transport"] = tr
	}

	return ob
}
