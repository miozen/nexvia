// Package ipc implements Nexvia's Unix Domain Socket (0660) control channel
// with kernel SO_PEERCRED identity enforcement, strict action whitelisting,
// and automatic secret redaction for logs.
package ipc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

var (
	safeTargetRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,64}$`)
	secretRe     = regexp.MustCompile(`(?i)(password|token|secret|passphrase|sub_url|authorization)=[^\s,&"]+`)
)

// RedactSecrets strips sensitive values before logging.
func RedactSecrets(s string) string {
	return secretRe.ReplaceAllString(s, "$1=***REDACTED***")
}

// Request is a structured control-plane call sent over UDS.
type Request struct {
	Action  string          `json:"action"`
	Target  string          `json:"target,omitempty"`
	OpID    string          `json:"op_id,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Response is returned by nexvia-ctl.
type Response struct {
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	Data  json.RawMessage `json:"data,omitempty"`
}

// PeerCred captures OS-verified caller credentials via SO_PEERCRED.
type PeerCred struct {
	PID int32
	UID uint32
	GID uint32
}

// Handler executes a whitelisted control action.
type Handler func(ctx context.Context, peer PeerCred, req Request) (any, error)

// Server listens on a 0660 Unix Domain Socket and verifies SO_PEERCRED + whitelist.
type Server struct {
	SocketPath  string
	SocketGroup string // Optional OS group name for chown (e.g. "nexvia") so unprivileged API can connect
	AllowedUIDs map[uint32]bool
	AllowedGIDs map[uint32]bool
	Handlers    map[string]Handler
	ln          net.Listener
}

// ResolveGroupID resolves an OS group name to its numeric GID.
func ResolveGroupID(name string) (uint32, error) {
	g, err := user.LookupGroup(name)
	if err != nil {
		return 0, err
	}
	v, err := strconv.ParseUint(g.Gid, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint32(v), nil
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	if err := os.MkdirAll(filepath.Dir(s.SocketPath), 0o750); err != nil {
		return err
	}
	_ = os.Remove(s.SocketPath)
	ln, err := net.Listen("unix", s.SocketPath)
	if err != nil {
		return err
	}
	if s.SocketGroup != "" {
		gid, err := ResolveGroupID(s.SocketGroup)
		if err != nil {
			ln.Close()
			return fmt.Errorf("resolve socket group %q: %w", s.SocketGroup, err)
		}
		if err := os.Chown(s.SocketPath, -1, int(gid)); err != nil {
			ln.Close()
			return fmt.Errorf("chown socket group %q: %w", s.SocketGroup, err)
		}
	}
	if err := os.Chmod(s.SocketPath, 0o660); err != nil {
		ln.Close()
		return err
	}
	s.ln = ln

	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) || ctx.Err() != nil {
				return nil
			}
			return err
		}
		go s.handleConn(ctx, conn)
	}
}

func (s *Server) handleConn(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))

	peer, err := readPeerCred(conn)
	if err != nil {
		writeResp(conn, Response{OK: false, Error: "peer_cred_unavailable"})
		return
	}
	if len(s.AllowedUIDs) > 0 || len(s.AllowedGIDs) > 0 {
		allowed := s.AllowedUIDs[peer.UID] || s.AllowedGIDs[peer.GID]
		if !allowed {
			writeResp(conn, Response{OK: false, Error: "peer_uid_denied"})
			return
		}
	}

	var req Request
	if err := json.NewDecoder(conn).Decode(&req); err != nil {
		writeResp(conn, Response{OK: false, Error: "invalid_json"})
		return
	}
	if req.Target != "" && (!safeTargetRe.MatchString(req.Target) || strings.Contains(req.Target, "..")) {
		writeResp(conn, Response{OK: false, Error: "invalid_target_rejected"})
		return
	}
	h, ok := s.Handlers[req.Action]
	if !ok {
		writeResp(conn, Response{OK: false, Error: "action_not_whitelisted"})
		return
	}

	if timeout := ActionResponseTimeout(req.Action); timeout > 15*time.Second {
		_ = conn.SetWriteDeadline(time.Now().Add(timeout))
	}
	data, err := h(ctx, peer, req)
	if err != nil {
		writeResp(conn, Response{OK: false, Error: RedactSecrets(err.Error())})
		return
	}
	raw, _ := json.Marshal(data)
	writeResp(conn, Response{OK: true, Data: raw})
}

func readPeerCred(conn net.Conn) (PeerCred, error) {
	uc, ok := conn.(*net.UnixConn)
	if !ok {
		return PeerCred{}, errors.New("not a unix socket")
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return PeerCred{}, err
	}
	var ucred *unix.Ucred
	var sockErr error
	if err := raw.Control(func(fd uintptr) {
		ucred, sockErr = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	}); err != nil {
		return PeerCred{}, err
	}
	if sockErr != nil || ucred == nil {
		return PeerCred{}, fmt.Errorf("SO_PEERCRED failed: %w", sockErr)
	}
	return PeerCred{PID: ucred.Pid, UID: ucred.Uid, GID: ucred.Gid}, nil
}

func writeResp(conn net.Conn, r Response) {
	_ = json.NewEncoder(conn).Encode(r)
}

// ActionResponseTimeout allows the bounded native package, maintenance SSH, and URL
// operations to complete before their IPC response deadline. Other actions retain the original timeout.
func ActionResponseTimeout(action string) time.Duration {
	switch action {
	case "sys_apt_sources_save", "app_url_inspect", "maint_ssh_save":
		return 90 * time.Second
	case "sys_docker_install_apt":
		return 10 * time.Minute
	default:
		return 15 * time.Second
	}
}

// Call sends a single typed UDS request to socketPath.
func Call(socketPath string, req Request, timeout time.Duration) (Response, error) {
	conn, err := net.DialTimeout("unix", socketPath, timeout)
	if err != nil {
		return Response{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return Response{}, err
	}
	var resp Response
	if err := json.NewDecoder(conn).Decode(&resp); err != nil {
		return Response{}, err
	}
	return resp, nil
}
