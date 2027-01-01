package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/auth"
	"github.com/miozen/nexvia/internal/ipc"
	"github.com/miozen/nexvia/internal/nexproxy/coremgr"
)

type zashboardRuntimeInfo struct {
	Installed       bool   `json:"installed"`
	Dir             string `json:"dir"`
	ClashAPIEnabled bool   `json:"clash_api_enabled"`
	ClashAPIListen  string `json:"clash_api_listen"`
	ClashAPISecret  string `json:"clash_api_secret"`
	RuntimeRunning  bool   `json:"runtime_running"`
}

func (s *Server) queryZashboardRuntime() zashboardRuntimeInfo {
	var info zashboardRuntimeInfo
	sock := s.omniaSocketPath()
	resp, err := ipc.Call(sock, ipc.Request{Action: "np_zashboard_runtime_meta"}, 2*time.Second)
	if err != nil || !resp.OK {
		return info
	}
	b, _ := json.Marshal(resp.Data)
	_ = json.Unmarshal(b, &info)
	return info
}

func isAllowedLocalClashAddr(listen string) bool {
	_, err := coremgr.NormalizeClashAddress(listen)
	return err == nil
}

// handleZashboardStatic serves the bundled/installed Zashboard static files under
// /api/v1/nexproxy/zashboard/ behind NexVia authentication (same-origin, safe for Cloudflared).
func (s *Server) handleZashboardStatic(w http.ResponseWriter, r *http.Request, _ *auth.Session) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	root, err := os.OpenRoot(coremgr.DefaultSystemZashboardDir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()

	rel := strings.TrimPrefix(r.URL.Path, "/api/v1/nexproxy/zashboard/")
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" {
		rel = "index.html"
	}
	cleanRel := filepath.Clean(filepath.FromSlash(rel))
	if strings.HasPrefix(cleanRel, "..") || filepath.IsAbs(cleanRel) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	file, err := root.Open(cleanRel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil || !stat.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, stat.Name(), stat.ModTime(), file)
}

// handleClashAPIProxy provides a same-origin authenticated HTTP & WebSocket reverse proxy
// from /api/v1/nexproxy/clash-api/* to the local sing-box Clash API (e.g. 127.0.0.1:9090).
// Works identically on direct LAN and over Cloudflared HTTPS/WSS tunnels without exposing port 9090.
func (s *Server) handleClashAPIProxy(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	if sess == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	websocket := strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
	write := r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions
	if write && sess.Role != auth.RoleSuperAdmin && sess.Role != auth.RoleOperator {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "当前账号权限不足"})
		return
	}
	if write || websocket {
		origin, err := url.Parse(strings.TrimSpace(r.Header.Get("Origin")))
		if err != nil || origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" || !strings.EqualFold(origin.Host, r.Host) || (origin.Scheme != "http" && origin.Scheme != "https") || (r.TLS != nil && origin.Scheme != "https") {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "拒绝跨源或无 Origin 的请求"})
			return
		}
	}
	if websocket {
		endpoint := strings.TrimPrefix(r.URL.Path, "/api/v1/nexproxy/clash-api")
		switch endpoint {
		case "/traffic", "/memory", "/logs", "/connections":
		default:
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "不支持的 WebSocket 端点"})
			return
		}
	}

	info := s.queryZashboardRuntime()
	if !info.ClashAPIEnabled || !info.RuntimeRunning {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Clash API 未启用或内核未运行"})
		return
	}
	listen, err := coremgr.NormalizeClashAddress(info.ClashAPIListen)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Clash API 监听地址不符合本机/内网安全边界"})
		return
	}
	targetURL := &url.URL{Scheme: "http", Host: listen}

	strippedPath := strings.TrimPrefix(r.URL.Path, "/api/v1/nexproxy/clash-api")
	if strippedPath == "" {
		strippedPath = "/"
	}

	transport := &http.Transport{DialContext: (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext}
	defer transport.CloseIdleConnections()
	proxy := &httputil.ReverseProxy{
		Transport:     transport,
		FlushInterval: 100 * time.Millisecond,
		Rewrite: func(proxyReq *httputil.ProxyRequest) {
			req := proxyReq.Out
			req.URL.Scheme = targetURL.Scheme
			req.URL.Host = targetURL.Host
			req.URL.Path = strippedPath
			req.URL.RawPath = ""
			req.Host = targetURL.Host
			req.Header.Del("Cookie")
			req.Header.Del("Authorization")
			q := req.URL.Query()
			q.Del("token")
			if info.ClashAPISecret != "" {
				req.Header.Set("Authorization", "Bearer "+info.ClashAPISecret)
				if websocket {
					q.Set("token", info.ClashAPISecret)
				}
			}
			req.URL.RawQuery = q.Encode()
		},
		ModifyResponse: func(resp *http.Response) error {
			resp.Header.Del("Set-Cookie")
			return nil
		},

		ErrorHandler: func(rw http.ResponseWriter, _ *http.Request, _ error) {
			writeJSON(rw, http.StatusBadGateway, map[string]string{"error": "无法连接本机 Clash API，请确认 sing-box 已运行且已开启 Clash API"})
		},
	}
	proxy.ServeHTTP(w, r)
}
