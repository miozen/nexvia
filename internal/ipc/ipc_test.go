package ipc

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUDSPeerCredWhitelistAndRedaction(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "ctl.sock")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	uid := uint32(os.Getuid())
	srv := &Server{
		SocketPath:  sock,
		AllowedUIDs: map[uint32]bool{uid: true},
		Handlers: map[string]Handler{
			"status": func(ctx context.Context, peer PeerCred, req Request) (any, error) {
				return map[string]any{"uid": peer.UID, "target": req.Target}, nil
			},
		},
	}
	go srv.ListenAndServe(ctx)
	time.Sleep(50 * time.Millisecond)

	// 1. Valid whitelisted call
	r, err := Call(sock, Request{Action: "status", Target: "lan1"}, 2*time.Second)
	if err != nil || !r.OK {
		t.Fatalf("expected valid call ok, got %+v err=%v", r, err)
	}

	// 2. Path traversal rejected
	rTrav, _ := Call(sock, Request{Action: "status", Target: "../../etc/shadow"}, 2*time.Second)
	if rTrav.OK || rTrav.Error != "invalid_target_rejected" {
		t.Fatalf("expected path traversal rejection, got %+v", rTrav)
	}

	// 3. Command injection rejected
	rInj, _ := Call(sock, Request{Action: "status", Target: "lan1;rm -rf /"}, 2*time.Second)
	if rInj.OK || rInj.Error != "invalid_target_rejected" {
		t.Fatalf("expected command injection rejection, got %+v", rInj)
	}

	// 4. Unknown action rejected
	rUnk, _ := Call(sock, Request{Action: "exec_shell"}, 2*time.Second)
	if rUnk.OK || rUnk.Error != "action_not_whitelisted" {
		t.Fatalf("expected unknown action rejection, got %+v", rUnk)
	}

	// 5. Secret redaction
	red := RedactSecrets("user=admin password=MySecret123 token=tok_abc")
	if strings.Contains(red, "MySecret123") || strings.Contains(red, "tok_abc") {
		t.Fatalf("secret leaked in redacted log: %s", red)
	}
}

func TestActionResponseTimeout(t *testing.T) {
	if got := ActionResponseTimeout("maint_ssh_save"); got != 90*time.Second {
		t.Fatalf("expected 90s timeout for maint_ssh_save, got %v", got)
	}
	if got := ActionResponseTimeout("sys_apt_sources_save"); got != 90*time.Second {
		t.Fatalf("expected 90s timeout for sys_apt_sources_save, got %v", got)
	}
	if got := ActionResponseTimeout("sys_docker_install_apt"); got != 10*time.Minute {
		t.Fatalf("expected 10m timeout for sys_docker_install_apt, got %v", got)
	}
	if got := ActionResponseTimeout("get_base_config"); got != 15*time.Second {
		t.Fatalf("expected 15s default timeout, got %v", got)
	}
}
