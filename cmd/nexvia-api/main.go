// Command nexvia-api is Nexvia's unprivileged Web/REST API gateway.
// It runs as a dedicated unprivileged user (no root/Docker/nft access), enforces
// Argon2id/HttpOnly/SameSite/CSRF/3-role RBAC, serves the offline Vue 3 SPA, and
// delegates privileged actions exclusively over nexvia-ctl's 0660 UDS socket.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/auth"
	"github.com/miozen/nexvia/internal/components"
	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/ipc"
	"github.com/miozen/nexvia/internal/ops"
)

const version = "0.3.0-m3"

type Server struct {
	Auth          *auth.Manager
	Components    *components.Manager
	CtlSocketPath string
	OmniaSocket   string
	WebDir        string
	CookieSecure  bool
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/health", s.handleHealth)
	mux.HandleFunc("/api/v1/auth/login", s.handleLogin)
	mux.HandleFunc("/api/v1/auth/logout", s.requireAuth(true, nil, s.handleLogout))
	mux.HandleFunc("/api/v1/auth/me", s.requireAuth(false, nil, s.handleMe))
	mux.HandleFunc("/api/v1/overview", s.requireAuth(false, nil, s.handleOverview))
	mux.HandleFunc("/api/v1/users", s.handleUsers)
	mux.HandleFunc("/api/v1/users/", s.handleUserByName)
	mux.HandleFunc("/api/v1/config/base", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("commit_base_config")))
	mux.HandleFunc("/api/v1/config/trial-apply", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("begin_trial")))
	mux.HandleFunc("/api/v1/config/confirm", s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin, auth.RoleOperator}, s.proxyCtl("confirm_trial")))
	mux.HandleFunc("/api/v1/audit", s.requireAuth(false, nil, s.handleAudit))
	mux.HandleFunc("/api/v1/components", s.requireAuth(false, nil, s.handleComponents))
	mux.HandleFunc("/api/v1/components/omnia/status", s.requireAuth(false, nil, s.handleOmniaStatus))
	mux.HandleFunc("/api/v1/ops/diagnostics/subnet", s.requireAuth(false, nil, s.handleSubnetCalc))

	if s.WebDir != "" {
		fs := http.FileServer(http.Dir(s.WebDir))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}
			clean := filepath.Clean(r.URL.Path)
			target := filepath.Join(s.WebDir, clean)
			if st, err := os.Stat(target); err == nil && !st.IsDir() {
				fs.ServeHTTP(w, r)
				return
			}
			http.ServeFile(w, r, filepath.Join(s.WebDir, "index.html"))
		})
	}
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) requireAuth(needCSRF bool, allowed []auth.Role, next func(http.ResponseWriter, *http.Request, *auth.Session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Explicitly ignore X-Forwarded-User / X-Auth-User headers (T04-06)
		c, err := r.Cookie("nexvia_sid")
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		sess, err := s.Auth.ValidateSession(c.Value)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		if needCSRF && r.Header.Get("X-CSRF-Token") != sess.CSRFToken {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "csrf_failed"})
			return
		}
		if len(allowed) > 0 {
			ok := false
			for _, role := range allowed {
				if sess.Role == role {
					ok = true
					break
				}
			}
			if !ok {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden_role"})
				return
			}
		}
		next(w, r, sess)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctlOK := false
	if s.CtlSocketPath != "" {
		if resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: "health"}, 2*time.Second); err == nil && resp.OK {
			ctlOK = true
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"service":          "nexvia-api",
		"version":          version,
		"contract_version": contract.ContractVersion,
		"ctl_connected":    ctlOK,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	sess, err := s.Auth.Login(host, body.Username, body.Password)
	if err != nil {
		if errors.Is(err, auth.ErrRateLimited) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
			return
		}
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_credentials"})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "nexvia_sid",
		Value:    sess.ID,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.CookieSecure,
		SameSite: http.SameSiteStrictMode,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"username":   sess.Username,
		"role":       sess.Role,
		"csrf_token": sess.CSRFToken,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	s.Auth.RevokeSession(sess.ID)
	s.Auth.RecordAudit(sess.Username, sess.Role, "logout", "OK", "session_revoked")
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	writeJSON(w, http.StatusOK, map[string]any{
		"username":   sess.Username,
		"role":       sess.Role,
		"csrf_token": sess.CSRFToken,
	})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	hostname, _ := os.Hostname()
	writeJSON(w, http.StatusOK, map[string]any{
		"hostname":         hostname,
		"go_version":       runtime.Version(),
		"api_version":      version,
		"contract_version": contract.ContractVersion,
		"role":             sess.Role,
		"backup_key_hint":  auth.MaskForRole(sess.Role, "age1nexvia-configured"),
		"omnia_installed":  s.omniaInstalled(),
	})
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.requireAuth(false, nil, func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
			writeJSON(w, http.StatusOK, map[string]any{"users": s.Auth.ListUsers()})
		})(w, r)
	case http.MethodPost:
		s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
			var body struct {
				Username string    `json:"username"`
				Password string    `json:"password"`
				Role     auth.Role `json:"role"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
				return
			}
			if err := s.Auth.CreateUser(body.Username, body.Password, body.Role); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			s.Auth.RecordAudit(sess.Username, sess.Role, "create_user", "OK", "target="+body.Username)
			writeJSON(w, http.StatusCreated, map[string]any{"username": body.Username, "role": body.Role})
		})(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
	}
}

func (s *Server) handleUserByName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	target := strings.TrimPrefix(r.URL.Path, "/api/v1/users/")
	s.requireAuth(true, []auth.Role{auth.RoleSuperAdmin}, func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
		if err := s.Auth.DeleteUser(target); err != nil {
			if errors.Is(err, auth.ErrLastSuperAdmin) {
				writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		s.Auth.RecordAudit(sess.Username, sess.Role, "delete_user", "OK", "target="+target)
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})(w, r)
}

func (s *Server) proxyCtl(action string) func(http.ResponseWriter, *http.Request, *auth.Session) {
	return func(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
			return
		}
		var raw json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		opID := r.Header.Get("Idempotency-Key")
		resp, err := ipc.Call(s.CtlSocketPath, ipc.Request{Action: action, OpID: opID, Payload: raw}, 10*time.Second)
		if err != nil {
			s.Auth.RecordAudit(sess.Username, sess.Role, action, "CTL_UNAVAILABLE", err.Error())
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "control_plane_unavailable"})
			return
		}
		if !resp.OK {
			code := http.StatusBadRequest
			if strings.Contains(resp.Error, "conflict") {
				code = http.StatusConflict
			}
			s.Auth.RecordAudit(sess.Username, sess.Role, action, "REJECTED", resp.Error)
			writeJSON(w, code, map[string]string{"error": resp.Error})
			return
		}
		s.Auth.RecordAudit(sess.Username, sess.Role, action, "OK", "op_id="+opID)
		writeJSON(w, http.StatusOK, json.RawMessage(resp.Data))
	}
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	writeJSON(w, http.StatusOK, map[string]any{"entries": s.Auth.AuditLog()})
}

func (s *Server) omniaInstalled() bool {
	sock := s.OmniaSocket
	if sock == "" {
		sock = contract.OmniaSocketPath
	}
	_, err := os.Stat(sock)
	return err == nil
}

func (s *Server) handleComponents(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	mgr := s.Components
	if mgr == nil {
		mgr = components.NewManager()
	}
	writeJSON(w, http.StatusOK, map[string]any{"components": mgr.List()})
}

func (s *Server) handleSubnetCalc(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	cidr := r.URL.Query().Get("cidr")
	info, err := ops.CalculateSubnet(cidr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleOmniaStatus(w http.ResponseWriter, r *http.Request, sess *auth.Session) {
	installed := s.omniaInstalled()
	writeJSON(w, http.StatusOK, map[string]any{
		"installed":        installed,
		"contract_version": contract.ContractVersion,
		"socket":           contract.OmniaSocketPath,
		"status":           map[bool]string{true: "READY", false: "NOT_INSTALLED"}[installed],
	})
}

func main() {
	listen := flag.String("listen", "127.0.0.1:8443", "Listen address (bind LAN/loopback only, never WAN)")
	ctlSock := flag.String("ctl-socket", "/run/nexvia/ctl.sock", "nexvia-ctl UDS socket path")
	webDir := flag.String("web-dir", "", "Static Vue 3 dist directory")
	bootstrapUser := flag.String("bootstrap-user", "", "Optional initial superadmin username for isolated test")
	bootstrapPass := flag.String("bootstrap-pass", "", "Optional initial superadmin password (>=10 chars)")
	cookieSecure := flag.Bool("cookie-secure", true, "Set Secure flag on session cookies")
	showVersion := flag.Bool("version", false, "Print version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("nexvia-api %s (contract %s)\n", version, contract.ContractVersion)
		return
	}

	mgr := auth.NewManager()
	if *bootstrapUser != "" && *bootstrapPass != "" {
		if err := mgr.CreateUser(*bootstrapUser, *bootstrapPass, auth.RoleSuperAdmin); err != nil {
			log.Fatalf("bootstrap user: %v", err)
		}
	}

	srv := &Server{
		Auth:          mgr,
		Components:    components.NewManager(),
		CtlSocketPath: *ctlSock,
		WebDir:        *webDir,
		CookieSecure:  *cookieSecure,
	}
	log.Printf("nexvia-api %s listening on %s (ctl=%s, contract=%s)", version, *listen, *ctlSock, contract.ContractVersion)
	if err := http.ListenAndServe(*listen, srv.Handler()); err != nil {
		log.Fatalf("listen: %v", err)
	}
}
