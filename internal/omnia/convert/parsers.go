package convert

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ParseInput auto-detects sing-box JSON, Clash YAML/JSON, base64-encoded URI
// subscriptions, or plain multi-line URI lists and returns canonical NodeIRs.
func ParseInput(raw string, source string) ([]NodeIR, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("empty subscription input")
	}

	// 1. JSON (sing-box outbounds or Clash JSON)
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		if nodes, err := parseJSONInput(trimmed, source); err == nil && len(nodes) > 0 {
			return nodes, nil
		}
	}

	// 2. Clash YAML proxies block
	if strings.Contains(trimmed, "proxies:") {
		if nodes, err := parseClashYAML(trimmed, source); err == nil && len(nodes) > 0 {
			return nodes, nil
		}
	}

	// 3. Base64-encoded URI list (common subscription format)
	if !strings.Contains(trimmed, "://") {
		if decoded, err := decodeBase64Flexible(trimmed); err == nil && strings.Contains(decoded, "://") {
			trimmed = decoded
		}
	}

	// 4. Plain URI list
	var nodes []NodeIR
	for _, line := range strings.Split(trimmed, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		n, err := parseSingleURI(line, source)
		if err != nil {
			continue
		}
		n.ComputeID()
		nodes = append(nodes, n)
	}
	if len(nodes) == 0 {
		return nil, errors.New("no valid proxy nodes parsed from input")
	}
	return nodes, nil
}

// ParseFormNode builds a NodeIR from structured Web UI form fields.
func ParseFormNode(name, typ, server string, port int, params map[string]string, source string) (NodeIR, error) {
	p := make(map[string]string, len(params))
	for k, v := range params {
		p[k] = v
	}
	n := NodeIR{
		Name:   strings.TrimSpace(name),
		Type:   normalizeType(typ),
		Server: strings.TrimSpace(server),
		Port:   port,
		Params: p,
		Source: source,
	}
	if err := n.Validate(); err != nil {
		return NodeIR{}, err
	}
	n.ComputeID()
	return n, nil
}

func normalizeType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "ss", "shadowsocks":
		return "shadowsocks"
	case "vless":
		return "vless"
	case "trojan":
		return "trojan"
	case "vmess":
		return "vmess"
	case "hy2", "hysteria2":
		return "hysteria2"
	default:
		return strings.ToLower(strings.TrimSpace(t))
	}
}

func decodeBase64Flexible(s string) (string, error) {
	clean := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r", ""), "\n", ""))
	if m := len(clean) % 4; m != 0 {
		clean += strings.Repeat("=", 4-m)
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding} {
		if b, err := enc.DecodeString(clean); err == nil {
			return string(b), nil
		}
	}
	return "", errors.New("invalid base64")
}

func parseSingleURI(raw, source string) (NodeIR, error) {
	switch {
	case strings.HasPrefix(raw, "ss://"):
		return parseSSURI(raw, source)
	case strings.HasPrefix(raw, "vless://"):
		return parseVLESSURI(raw, source)
	case strings.HasPrefix(raw, "trojan://"):
		return parseTrojanURI(raw, source)
	case strings.HasPrefix(raw, "vmess://"):
		return parseVMessURI(raw, source)
	case strings.HasPrefix(raw, "hysteria2://"), strings.HasPrefix(raw, "hy2://"):
		return parseHysteria2URI(raw, source)
	default:
		return NodeIR{}, fmt.Errorf("unsupported scheme: %s", raw)
	}
}

func parseSSURI(raw, source string) (NodeIR, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return NodeIR{}, err
	}
	name, _ := url.QueryUnescape(u.Fragment)
	if name == "" {
		name = "ss-" + u.Hostname()
	}
	var method, password, server string
	var port int

	if u.User != nil && u.Hostname() != "" && u.Port() != "" {
		server = u.Hostname()
		port, _ = strconv.Atoi(u.Port())
		if pwd, ok := u.User.Password(); ok {
			method = u.User.Username()
			password = pwd
		} else if dec, err := decodeBase64Flexible(u.User.Username()); err == nil {
			parts := strings.SplitN(dec, ":", 2)
			if len(parts) == 2 {
				method, password = parts[0], parts[1]
			}
		}
	} else {
		// Legacy ss://base64(method:password@host:port)#name
		body := strings.TrimPrefix(raw, "ss://")
		if idx := strings.IndexByte(body, '#'); idx >= 0 {
			body = body[:idx]
		}
		dec, err := decodeBase64Flexible(body)
		if err != nil {
			return NodeIR{}, err
		}
		at := strings.LastIndex(dec, "@")
		if at < 0 {
			return NodeIR{}, errors.New("invalid legacy ss URI")
		}
		mp := strings.SplitN(dec[:at], ":", 2)
		hp := strings.SplitN(dec[at+1:], ":", 2)
		if len(mp) != 2 || len(hp) != 2 {
			return NodeIR{}, errors.New("malformed legacy ss URI")
		}
		method, password, server = mp[0], mp[1], hp[0]
		port, _ = strconv.Atoi(hp[1])
	}

	n := NodeIR{
		Name:   name,
		Type:   "shadowsocks",
		Server: server,
		Port:   port,
		Params: map[string]string{"method": method, "password": password},
		Source: source,
	}
	return n, n.Validate()
}

func parseVLESSURI(raw, source string) (NodeIR, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return NodeIR{}, err
	}
	port, _ := strconv.Atoi(u.Port())
	name, _ := url.QueryUnescape(u.Fragment)
	if name == "" {
		name = "vless-" + u.Hostname()
	}
	q := u.Query()
	params := map[string]string{
		"uuid":     u.User.Username(),
		"security": q.Get("security"),
		"sni":      q.Get("sni"),
		"flow":     q.Get("flow"),
		"network":  q.Get("type"),
		"path":     q.Get("path"),
	}
	n := NodeIR{Name: name, Type: "vless", Server: u.Hostname(), Port: port, Params: params, Source: source}
	return n, n.Validate()
}

func parseTrojanURI(raw, source string) (NodeIR, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return NodeIR{}, err
	}
	port, _ := strconv.Atoi(u.Port())
	name, _ := url.QueryUnescape(u.Fragment)
	if name == "" {
		name = "trojan-" + u.Hostname()
	}
	q := u.Query()
	params := map[string]string{
		"password": u.User.Username(),
		"sni":      q.Get("sni"),
		"network":  q.Get("type"),
		"path":     q.Get("path"),
	}
	n := NodeIR{Name: name, Type: "trojan", Server: u.Hostname(), Port: port, Params: params, Source: source}
	return n, n.Validate()
}

func parseVMessURI(raw, source string) (NodeIR, error) {
	body := strings.TrimPrefix(raw, "vmess://")
	dec, err := decodeBase64Flexible(body)
	if err != nil {
		return NodeIR{}, err
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(dec), &obj); err != nil {
		return NodeIR{}, err
	}
	port := intFromAny(obj["port"])
	name := strFromAny(obj["ps"])
	server := strFromAny(obj["add"])
	if name == "" {
		name = "vmess-" + server
	}
	params := map[string]string{
		"uuid":     strFromAny(obj["id"]),
		"security": strFromAny(obj["scy"]),
		"network":  strFromAny(obj["net"]),
		"sni":      strFromAny(obj["sni"]),
		"path":     strFromAny(obj["path"]),
	}
	if params["security"] == "" {
		params["security"] = "auto"
	}
	n := NodeIR{Name: name, Type: "vmess", Server: server, Port: port, Params: params, Source: source}
	return n, n.Validate()
}

func parseHysteria2URI(raw, source string) (NodeIR, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return NodeIR{}, err
	}
	port, _ := strconv.Atoi(u.Port())
	name, _ := url.QueryUnescape(u.Fragment)
	if name == "" {
		name = "hy2-" + u.Hostname()
	}
	q := u.Query()
	params := map[string]string{
		"password": u.User.Username(),
		"sni":      q.Get("sni"),
		"obfs":     q.Get("obfs"),
	}
	n := NodeIR{Name: name, Type: "hysteria2", Server: u.Hostname(), Port: port, Params: params, Source: source}
	return n, n.Validate()
}

func parseJSONInput(raw, source string) ([]NodeIR, error) {
	var wrapper struct {
		Outbounds []map[string]any `json:"outbounds"`
		Proxies   []map[string]any `json:"proxies"`
	}
	if err := json.Unmarshal([]byte(raw), &wrapper); err != nil {
		return nil, err
	}
	items := wrapper.Outbounds
	if len(items) == 0 {
		items = wrapper.Proxies
	}
	var nodes []NodeIR
	for _, it := range items {
		typ := normalizeType(strFromAny(it["type"]))
		if typ != "shadowsocks" && typ != "vless" && typ != "trojan" && typ != "vmess" && typ != "hysteria2" {
			continue
		}
		name := strFromAny(it["tag"])
		if name == "" {
			name = strFromAny(it["name"])
		}
		port := intFromAny(it["server_port"])
		if port == 0 {
			port = intFromAny(it["port"])
		}
		params := map[string]string{
			"method":   strFromAny(it["method"]),
			"password": strFromAny(it["password"]),
			"uuid":     strFromAny(it["uuid"]),
			"sni":      strFromAny(it["sni"]),
		}
		if params["method"] == "" {
			params["method"] = strFromAny(it["cipher"])
		}
		n := NodeIR{
			Name:   name,
			Type:   typ,
			Server: strFromAny(it["server"]),
			Port:   port,
			Params: params,
			Source: source,
		}
		if err := n.Validate(); err == nil {
			n.ComputeID()
			nodes = append(nodes, n)
		}
	}
	return nodes, nil
}

// parseClashYAML parses inline flow-style Clash YAML proxy lists (`- {name: ..., type: ..., server: ..., port: ...}`).
func parseClashYAML(raw, source string) ([]NodeIR, error) {
	var nodes []NodeIR
	inProxies := false
	for _, line := range strings.Split(raw, "\n") {
		tr := strings.TrimSpace(line)
		if tr == "proxies:" {
			inProxies = true
			continue
		}
		if !inProxies {
			continue
		}
		if tr == "" || strings.HasPrefix(tr, "#") {
			continue
		}
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && !strings.HasPrefix(tr, "-") {
			break
		}
		if strings.HasPrefix(tr, "- {") && strings.HasSuffix(tr, "}") {
			inner := strings.TrimSuffix(strings.TrimPrefix(tr, "- {"), "}")
			kv := make(map[string]string)
			for _, part := range strings.Split(inner, ",") {
				pair := strings.SplitN(part, ":", 2)
				if len(pair) != 2 {
					continue
				}
				k := strings.Trim(strings.TrimSpace(pair[0]), `"'`)
				v := strings.Trim(strings.TrimSpace(pair[1]), `"'`)
				kv[k] = v
			}
			port, _ := strconv.Atoi(kv["port"])
			method := kv["cipher"]
			if method == "" {
				method = kv["method"]
			}
			n := NodeIR{
				Name:   kv["name"],
				Type:   normalizeType(kv["type"]),
				Server: kv["server"],
				Port:   port,
				Params: map[string]string{
					"method":   method,
					"password": kv["password"],
					"uuid":     kv["uuid"],
					"sni":      kv["sni"],
				},
				Source: source,
			}
			if err := n.Validate(); err == nil {
				n.ComputeID()
				nodes = append(nodes, n)
			}
		}
	}
	return nodes, nil
}

func strFromAny(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func intFromAny(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case string:
		i, _ := strconv.Atoi(x)
		return i
	default:
		return 0
	}
}
