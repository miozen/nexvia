package convert

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ParseAuto sniffs subscription payload format (sing-box JSON, Clash YAML, URI list, or Base64 URI list)
// and parses all supported nodes into canonical NodeIR.
func ParseAuto(raw, source string) (format string, nodes []NodeIR, skipped int, err error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "empty", nil, 0, fmt.Errorf("empty subscription payload")
	}

	// 1. sing-box JSON
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		if ns, sk, ok := parseSingBoxJSON(trimmed, source); ok {
			return "singbox_json", ns, sk, nil
		}
	}

	// 2. Clash YAML (contains proxies:)
	if strings.Contains(trimmed, "proxies:") {
		if ns, sk, ok := parseClashYAML(trimmed, source); ok {
			return "clash_yaml", ns, sk, nil
		}
	}

	// 3. Plain URI list
	if hasProxyURI(trimmed) {
		ns, sk := parseURIList(trimmed, source)
		return "uri_list", ns, sk, nil
	}

	// 4. Base64-encoded URI list
	if dec, ok := tryDecodeBase64(trimmed); ok && hasProxyURI(dec) {
		ns, sk := parseURIList(dec, source)
		return "base64_uri", ns, sk, nil
	}

	return "unknown", nil, 0, fmt.Errorf("unrecognized subscription format")
}

func hasProxyURI(s string) bool {
	for _, pfx := range []string{"vless://", "vmess://", "trojan://", "ss://", "hysteria2://", "hy2://", "tuic://", "anytls://"} {
		if strings.Contains(s, pfx) {
			return true
		}
	}
	return false
}

func tryDecodeBase64(s string) (string, bool) {
	clean := strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, s)
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if b, err := enc.DecodeString(clean); err == nil && len(b) > 0 {
			return string(b), true
		}
	}
	return "", false
}

func parseURIList(raw, source string) ([]NodeIR, int) {
	var out []NodeIR
	skipped := 0
	for _, line := range strings.Split(raw, "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		n, ok := parseSingleURI(l, source)
		if !ok || n.Validate() != nil {
			skipped++
			continue
		}
		n.ComputeID()
		out = append(out, n)
	}
	return out, skipped
}

func parseSingleURI(line, source string) (NodeIR, bool) {
	low := strings.ToLower(line)
	switch {
	case strings.HasPrefix(low, "vless://"):
		return parseVLESSURI(line, source)
	case strings.HasPrefix(low, "vmess://"):
		return parseVMessURI(line, source)
	case strings.HasPrefix(low, "trojan://"):
		return parseTrojanURI(line, source)
	case strings.HasPrefix(low, "ss://"):
		return parseSSURI(line, source)
	case strings.HasPrefix(low, "hysteria2://"), strings.HasPrefix(low, "hy2://"):
		return parseHysteria2URI(line, source)
	case strings.HasPrefix(low, "tuic://"):
		return parseTUICURI(line, source)
	case strings.HasPrefix(low, "anytls://"):
		return parseAnyTLSURI(line, source)
	default:
		return NodeIR{}, false
	}
}

func decodeFragment(u *url.URL, fallback string) string {
	if u.Fragment != "" {
		if dec, err := url.QueryUnescape(u.Fragment); err == nil && strings.TrimSpace(dec) != "" {
			return strings.TrimSpace(dec)
		}
		return strings.TrimSpace(u.Fragment)
	}
	return fallback
}

func parsePort(s string, def int) int {
	p, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || p <= 0 || p > 65535 {
		return def
	}
	return p
}

// parseVLESSURI supports Sub-Store compatible VLESS URI parameters (Reality, TLS, WS, gRPC, HTTPUpgrade, flow).
func parseVLESSURI(raw, source string) (NodeIR, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User == nil {
		return NodeIR{}, false
	}
	q := u.Query()
	port := parsePort(u.Port(), 443)
	params := map[string]string{
		"uuid": u.User.Username(),
	}
	setIf := func(dstKey string, keys ...string) {
		for _, k := range keys {
			if v := strings.TrimSpace(q.Get(k)); v != "" {
				params[dstKey] = v
				return
			}
		}
	}
	setIf("security", "security")
	setIf("flow", "flow")
	setIf("sni", "sni", "peer")
	setIf("fp", "fp", "client-fingerprint")
	setIf("pbk", "pbk")
	setIf("sid", "sid")
	setIf("transport", "type", "net")
	setIf("ws_path", "path")
	setIf("ws_host", "host")
	setIf("grpc_service", "serviceName")
	setIf("alpn", "alpn")
	setIf("packet_encoding", "packetEncoding")
	if q.Get("allowInsecure") == "1" || strings.EqualFold(q.Get("allowInsecure"), "true") || q.Get("insecure") == "1" {
		params["skip_cert_verify"] = "true"
	}
	return NodeIR{
		Name:   decodeFragment(u, fmt.Sprintf("VLESS-%s:%d", u.Hostname(), port)),
		Type:   "vless",
		Server: u.Hostname(),
		Port:   port,
		Params: params,
		Source: source,
	}, true
}

func parseVMessURI(raw, source string) (NodeIR, bool) {
	enc := strings.TrimSpace(raw[len("vmess://"):])
	dec, ok := tryDecodeBase64(enc)
	if !ok {
		return NodeIR{}, false
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(dec), &m); err != nil {
		return NodeIR{}, false
	}
	str := func(k string) string {
		if v, ok := m[k]; ok && v != nil {
			return strings.TrimSpace(fmt.Sprint(v))
		}
		return ""
	}
	server := str("add")
	port := parsePort(str("port"), 0)
	if server == "" || port == 0 {
		return NodeIR{}, false
	}
	params := map[string]string{
		"uuid":      str("id"),
		"alter_id":  str("aid"),
		"security":  str("scy"),
		"transport": str("net"),
		"ws_path":   str("path"),
		"ws_host":   str("host"),
		"sni":       str("sni"),
		"alpn":      str("alpn"),
		"fp":        str("fp"),
	}
	if strings.EqualFold(str("tls"), "tls") {
		params["tls"] = "true"
	}
	name := str("ps")
	if name == "" {
		name = fmt.Sprintf("VMess-%s:%d", server, port)
	}
	return NodeIR{Name: name, Type: "vmess", Server: server, Port: port, Params: params, Source: source}, true
}

func parseTrojanURI(raw, source string) (NodeIR, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User == nil {
		return NodeIR{}, false
	}
	q := u.Query()
	port := parsePort(u.Port(), 443)
	params := map[string]string{
		"password":  u.User.Username(),
		"sni":       strings.TrimSpace(q.Get("sni")),
		"transport": strings.TrimSpace(q.Get("type")),
		"ws_path":   strings.TrimSpace(q.Get("path")),
		"ws_host":   strings.TrimSpace(q.Get("host")),
		"alpn":      strings.TrimSpace(q.Get("alpn")),
		"fp":        strings.TrimSpace(q.Get("fp")),
	}
	if q.Get("allowInsecure") == "1" || strings.EqualFold(q.Get("allowInsecure"), "true") {
		params["skip_cert_verify"] = "true"
	}
	return NodeIR{
		Name:   decodeFragment(u, fmt.Sprintf("Trojan-%s:%d", u.Hostname(), port)),
		Type:   "trojan",
		Server: u.Hostname(),
		Port:   port,
		Params: params,
		Source: source,
	}, true
}

func parseSSURI(raw, source string) (NodeIR, bool) {
	u, err := url.Parse(raw)
	if err != nil {
		return NodeIR{}, false
	}
	name := decodeFragment(u, "")
	var method, password, host string
	var port int

	if u.Hostname() != "" && u.User != nil {
		host = u.Hostname()
		port = parsePort(u.Port(), 0)
		if p, hasPass := u.User.Password(); hasPass {
			method = u.User.Username()
			password = p
		} else if dec, ok := tryDecodeBase64(u.User.Username()); ok {
			method, password, _ = strings.Cut(dec, ":")
		}
	} else {
		// Legacy ss://base64(method:password@host:port)#name
		body := strings.TrimPrefix(raw, "ss://")
		if idx := strings.Index(body, "#"); idx >= 0 {
			if decName, err := url.QueryUnescape(body[idx+1:]); err == nil {
				name = strings.TrimSpace(decName)
			}
			body = body[:idx]
		}
		dec, ok := tryDecodeBase64(body)
		if !ok {
			return NodeIR{}, false
		}
		at := strings.LastIndex(dec, "@")
		if at <= 0 {
			return NodeIR{}, false
		}
		method, password, _ = strings.Cut(dec[:at], ":")
		hp := dec[at+1:]
		colon := strings.LastIndex(hp, ":")
		if colon <= 0 {
			return NodeIR{}, false
		}
		host = strings.Trim(hp[:colon], "[]")
		port = parsePort(hp[colon+1:], 0)
	}
	if host == "" || port == 0 || method == "" {
		return NodeIR{}, false
	}
	if name == "" {
		name = fmt.Sprintf("SS-%s:%d", host, port)
	}
	return NodeIR{
		Name:   name,
		Type:   "shadowsocks",
		Server: host,
		Port:   port,
		Params: map[string]string{"method": method, "password": password},
		Source: source,
	}, true
}

func parseHysteria2URI(raw, source string) (NodeIR, bool) {
	norm := raw
	if strings.HasPrefix(strings.ToLower(norm), "hy2://") {
		norm = "hysteria2://" + norm[6:]
	}
	u, err := url.Parse(norm)
	if err != nil || u.Hostname() == "" || u.User == nil {
		return NodeIR{}, false
	}
	q := u.Query()
	port := parsePort(u.Port(), 443)
	params := map[string]string{
		"password":   u.User.Username(),
		"sni":        strings.TrimSpace(q.Get("sni")),
		"obfs":       strings.TrimSpace(q.Get("obfs")),
		"obfs_pass":  strings.TrimSpace(q.Get("obfs-password")),
		"ports":      strings.TrimSpace(q.Get("mport")),
	}
	if q.Get("insecure") == "1" || strings.EqualFold(q.Get("insecure"), "true") {
		params["skip_cert_verify"] = "true"
	}
	return NodeIR{
		Name:   decodeFragment(u, fmt.Sprintf("HY2-%s:%d", u.Hostname(), port)),
		Type:   "hysteria2",
		Server: u.Hostname(),
		Port:   port,
		Params: params,
		Source: source,
	}, true
}

func parseTUICURI(raw, source string) (NodeIR, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User == nil {
		return NodeIR{}, false
	}
	pass, _ := u.User.Password()
	q := u.Query()
	port := parsePort(u.Port(), 443)
	params := map[string]string{
		"uuid":               u.User.Username(),
		"password":           pass,
		"sni":                strings.TrimSpace(q.Get("sni")),
		"alpn":               strings.TrimSpace(q.Get("alpn")),
		"congestion_control": strings.TrimSpace(q.Get("congestion_control")),
		"udp_relay_mode":     strings.TrimSpace(q.Get("udp_relay_mode")),
	}
	if q.Get("allow_insecure") == "1" || q.Get("insecure") == "1" {
		params["skip_cert_verify"] = "true"
	}
	return NodeIR{
		Name:   decodeFragment(u, fmt.Sprintf("TUIC-%s:%d", u.Hostname(), port)),
		Type:   "tuic",
		Server: u.Hostname(),
		Port:   port,
		Params: params,
		Source: source,
	}, true
}

func parseAnyTLSURI(raw, source string) (NodeIR, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User == nil {
		return NodeIR{}, false
	}
	q := u.Query()
	port := parsePort(u.Port(), 443)
	params := map[string]string{
		"password": u.User.Username(),
		"sni":      strings.TrimSpace(q.Get("sni")),
		"alpn":     strings.TrimSpace(q.Get("alpn")),
		"fp":       strings.TrimSpace(q.Get("fp")),
	}
	if q.Get("insecure") == "1" || q.Get("allowInsecure") == "1" {
		params["skip_cert_verify"] = "true"
	}
	return NodeIR{
		Name:   decodeFragment(u, fmt.Sprintf("AnyTLS-%s:%d", u.Hostname(), port)),
		Type:   "anytls",
		Server: u.Hostname(),
		Port:   port,
		Params: params,
		Source: source,
	}, true
}

func parseClashYAML(raw, source string) ([]NodeIR, int, bool) {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	inProxies := false
	proxiesIndent := -1
	var items []map[string]any
	var cur map[string]any
	var curSubKey string
	var curSubIndent int

	trimQuotes := func(v string) string {
		v = strings.TrimSpace(v)
		if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
			return v[1 : len(v)-1]
		}
		return v
	}
	parseInlineMap := func(s string) map[string]any {
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, "{")
		s = strings.TrimSuffix(s, "}")
		m := map[string]any{}
		for _, part := range strings.Split(s, ",") {
			k, v, ok := strings.Cut(part, ":")
			if ok {
				m[strings.TrimSpace(k)] = trimQuotes(v)
			}
		}
		return m
	}

	for _, line := range lines {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		trimmed := strings.TrimSpace(line)
		if !inProxies {
			if trimmed == "proxies:" {
				inProxies = true
				proxiesIndent = indent
			}
			continue
		}
		if indent <= proxiesIndent && !strings.HasPrefix(trimmed, "-") {
			break
		}
		if strings.HasPrefix(trimmed, "- ") {
			rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "- "))
			curSubKey = ""
			if strings.HasPrefix(rest, "{") {
				cur = parseInlineMap(rest)
				items = append(items, cur)
				continue
			}
			cur = map[string]any{}
			items = append(items, cur)
			if k, v, ok := strings.Cut(rest, ":"); ok {
				cur[strings.TrimSpace(k)] = trimQuotes(v)
			}
			continue
		}
		if cur == nil {
			continue
		}
		k, v, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := trimQuotes(v)
		if curSubKey != "" && indent > curSubIndent {
			sub, _ := cur[curSubKey].(map[string]any)
			if sub == nil {
				sub = map[string]any{}
				cur[curSubKey] = sub
			}
			sub[key] = val
			continue
		}
		curSubKey = ""
		if val == "" {
			curSubKey = key
			curSubIndent = indent
			cur[key] = map[string]any{}
		} else {
			cur[key] = val
		}
	}
	if len(items) == 0 {
		return nil, 0, false
	}

	var out []NodeIR
	skipped := 0
	for _, p := range items {
		str := func(k string) string {
			if v, ok := p[k]; ok && v != nil {
				return strings.TrimSpace(fmt.Sprint(v))
			}
			return ""
		}
		typ := strings.ToLower(str("type"))
		switch typ {
		case "ss":
			typ = "shadowsocks"
		case "hy2":
			typ = "hysteria2"
		}
		if typ != "vless" && typ != "vmess" && typ != "trojan" && typ != "shadowsocks" && typ != "hysteria2" && typ != "tuic" && typ != "anytls" {
			skipped++
			continue
		}
		server := str("server")
		port := parsePort(str("port"), 0)
		name := str("name")
		if server == "" || port == 0 || name == "" {
			skipped++
			continue
		}
		params := map[string]string{}
		for _, pair := range [][2]string{
			{"uuid", "uuid"}, {"password", "password"}, {"method", "cipher"},
			{"flow", "flow"}, {"sni", "servername"}, {"sni", "sni"},
			{"fp", "client-fingerprint"}, {"transport", "network"},
			{"skip_cert_verify", "skip-cert-verify"}, {"udp", "udp"},
			{"obfs", "obfs"}, {"obfs_pass", "obfs-password"},
		} {
			if v := str(pair[1]); v != "" && params[pair[0]] == "" {
				params[pair[0]] = v
			}
		}
		if ro, ok := p["reality-opts"].(map[string]any); ok {
			params["security"] = "reality"
			if v, ok := ro["public-key"]; ok {
				params["pbk"] = strings.TrimSpace(fmt.Sprint(v))
			}
			if v, ok := ro["short-id"]; ok {
				params["sid"] = strings.TrimSpace(fmt.Sprint(v))
			}
		}
		if ws, ok := p["ws-opts"].(map[string]any); ok {
			if v, ok := ws["path"]; ok {
				params["ws_path"] = strings.TrimSpace(fmt.Sprint(v))
			}
			if hdrs, ok := ws["headers"].(map[string]any); ok {
				if h, ok := hdrs["Host"]; ok {
					params["ws_host"] = strings.TrimSpace(fmt.Sprint(h))
				}
			}
		}
		n := NodeIR{Name: name, Type: typ, Server: server, Port: port, Params: params, Source: source}
		n.ComputeID()
		out = append(out, n)
	}
	return out, skipped, true
}

func parseSingBoxJSON(raw, source string) ([]NodeIR, int, bool) {
	var doc struct {
		Outbounds []map[string]any `json:"outbounds"`
	}
	if err := json.Unmarshal([]byte(raw), &doc); err != nil || len(doc.Outbounds) == 0 {
		return nil, 0, false
	}
	var out []NodeIR
	skipped := 0
	for _, ob := range doc.Outbounds {
		str := func(k string) string {
			if v, ok := ob[k]; ok && v != nil {
				return strings.TrimSpace(fmt.Sprint(v))
			}
			return ""
		}
		typ := strings.ToLower(str("type"))
		if typ != "vless" && typ != "vmess" && typ != "trojan" && typ != "shadowsocks" && typ != "hysteria2" && typ != "tuic" && typ != "anytls" {
			continue
		}
		server := str("server")
		port := parsePort(str("server_port"), 0)
		name := str("tag")
		if server == "" || port == 0 || name == "" {
			skipped++
			continue
		}
		params := map[string]string{}
		for _, k := range []string{"uuid", "password", "method", "flow", "packet_encoding"} {
			if v := str(k); v != "" {
				params[k] = v
			}
		}
		if tlsObj, ok := ob["tls"].(map[string]any); ok {
			if sni, ok := tlsObj["server_name"]; ok {
				params["sni"] = strings.TrimSpace(fmt.Sprint(sni))
			}
			if ins, ok := tlsObj["insecure"].(bool); ok && ins {
				params["skip_cert_verify"] = "true"
			}
			if r, ok := tlsObj["reality"].(map[string]any); ok {
				params["security"] = "reality"
				if pbk, ok := r["public_key"]; ok {
					params["pbk"] = strings.TrimSpace(fmt.Sprint(pbk))
				}
				if sid, ok := r["short_id"]; ok {
					params["sid"] = strings.TrimSpace(fmt.Sprint(sid))
				}
			}
		}
		n := NodeIR{Name: name, Type: typ, Server: server, Port: port, Params: params, Source: source}
		n.ComputeID()
		out = append(out, n)
	}
	return out, skipped, true
}
