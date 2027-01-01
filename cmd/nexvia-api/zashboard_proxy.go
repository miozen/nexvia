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
	Installed        bool   `json:"installed"`
	Dir              string `json:"dir"`
	ClashAPIEnabled  bool   `json:"clash_api_enabled"`
	ClashAPIListen   string `json:"clash_api_listen"`
	ClashAPISecret   string `json:"clash_api_secret"`
	RuntimeRunning   bool   `json:"runtime_running"`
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
	host, port, err := net.SplitHostPort(strings.TrimSpace(listen))
	if err != nil || port == "" {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate()
}

// handleZashboardStatic serves the bundled/installed Zashboard static files under
// /api/v1/nexproxy/zashboard/ behind NexVia authentication (same-origin, safe for Cloudflared).
func (s *Server) handleZashboardStatic(w http.ResponseWriter, r *http.Request, _ *auth.Session) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	info := s.queryZashboardRuntime()
	dir := strings.TrimSpace(info.Dir)
	if dir == "" {
		// Fallback check on default paths
		for _, cand := range []string{"/var/lib/nexvia/apps/nexproxy/zashboard", coremgr.DefaultSystemZashboardDir} {
			if fi, err := os.Stat(filepath.Join(cand, "index.html")); err == nil && !fi.IsDir() {
				dir = cand
				break
			}
		}
	}
	if dir == "" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "ZA 面板资源尚未安装，请在「代理面板 → ZA 面板」点击一键下载或上传资源包"})
		return
	}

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
	fullPath := filepath.Join(dir, cleanRel)
	if fi, err := os.Stat(fullPath); err != nil || fi.IsDir() {
		// SPA fallback to index.html for hash/client routes
		fullPath = filepath.Join(dir, "index.html")
	}
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	http.ServeFile(w, r, fullPath)
}

// handleClashAPIProxy provides a same-origin authenticated HTTP & WebSocket reverse proxy
// from /api/v1/nexproxy/clash-api/* to the local sing-box Clash API (e.g. 127.0.0.1:9090).
// Works identically on direct LAN and over Cloudflared HTTPS/WSS tunnels without exposing port 9090.
func (s *Server) handleClashAPIProxy(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	// Write methods require operator or superadmin role and same-origin request
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
		if sess == nil || (sess.Role != auth.RoleSuperAdmin && sess.Role != auth.RoleOperator) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "当前账号权限不足"})
			return
		}
		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
			if ou, err := url.Parse(origin); err != nil || !strings.EqualFold(ou.Host, r.Host) {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "拒绝跨源写入请求"})
				return
			}
		}
	}

	info := s.queryZashboardRuntime()
	listen := strings.TrimSpace(info.ClashAPIListen)
	if listen == "" {
		listen = "127.0.0.1:9090"
	}
	if !isAllowedLocalClashAddr(listen) {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Clash API 监听地址不符合本机/内网安全边界"})
		return
	}

	targetURL, err := url.Parse("http://" + listen)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "无效的 Clash API 地址"})
		return
	}

	strippedPath := strings.TrimPrefix(r.URL.Path, "/api/v1/nexproxy/clash-api")
	if strippedPath == "" {
		strippedPath = "/"
	}

	proxy := &httputil.ReverseProxy{
		FlushInterval: 100 * time.Millisecond,
		Director: func(req *http.Request) {
			req.URL.Scheme = targetURL.Scheme
			req.URL.Host = targetURL.Host
			req.URL.Path = strippedPath
			req.URL.RawPath = ""
			req.Host = targetURL.Host
			// Strip NexVia management session cookie before forwarding to sing-box
			req.Header.Del("Cookie")
			// Auto-inject Clash API secret so Zashboard never asks user to type it
			if info.ClashAPISecret != "" {
				req.Header.Set("Authorization", "Bearer "+info.ClashAPISecret)
				q := req.URL.Query()
				if q.Get("token") == "" && strings.EqualFold(req.Header.Get("Upgrade"), "websocket") {
					q.Set("token", info.ClashAPISecret)
					req.URL.RawQuery = q.Encode()
				}
			}
		},
		ErrorHandler: func(rw http.ResponseWriter, _ *http.Request, _ error) {
			writeJSON(rw, http.StatusBadGateway, map[string]string{"error": "无法连接本机 Clash API，请确认 sing-box 已运行且已开启 Clash API"})
		},
	}
	proxy.ServeHTTP(w, r)
}
