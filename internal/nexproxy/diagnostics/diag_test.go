package diagnostics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedactLogLineAndReadRecentLogs(t *testing.T) {
	if got := RedactLogLine("\x1b[32mINFO\x1b[0m sing-box started"); got != "INFO sing-box started" {
		t.Fatalf("unexpected ansi strip result: %q", got)
	}
	for _, sensitive := range []string{
		"password=supersecret",
		"private_key: abc",
		"Authorization: Bearer xyz",
		"uuid: 1111-2222",
	} {
		if got := RedactLogLine(sensitive); got != "[redacted sensitive line]" {
			t.Fatalf("expected redaction for %q, got %q", sensitive, got)
		}
	}

	dir := t.TempDir()
	logPath := filepath.Join(dir, "sing-box.log")
	content := "line1 normal\npassword=leak\nline3 ok\n"
	if err := os.WriteFile(logPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	lines, src := ReadRecentLogs(context.Background(), logPath, 10)
	if src != logPath || len(lines) != 3 {
		t.Fatalf("unexpected log read: src=%s lines=%v", src, lines)
	}
	if lines[1] != "[redacted sensitive line]" || strings.Contains(lines[1], "leak") {
		t.Fatalf("sensitive line was not redacted: %q", lines[1])
	}
}

func TestProbeConnectivityDirectAndStrictProxyFailClosed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	res := ProbeConnectivity(context.Background(), []ProbeTarget{
		{Name: "DirectOK", URL: srv.URL, Mode: "direct_wan"},
		{Name: "StrictProxyFailClosed", URL: srv.URL, Mode: "strict_proxy"},
	}, "http://127.0.0.1:1")

	if len(res) != 2 {
		t.Fatalf("expected 2 results, got %d", len(res))
	}
	if !res[0].Reachable || res[0].HTTPStatus != 204 {
		t.Fatalf("expected DirectOK reachable 204, got %+v", res[0])
	}
	if res[1].Reachable || res[1].Error == "" {
		t.Fatalf("expected StrictProxyFailClosed to fail closed, got %+v", res[1])
	}
}

func TestProbeTUNReadinessFaultClassification(t *testing.T) {
	r1 := ProbeTUNReadiness(context.Background(), "nexproxy-nonexistent-tun0", false, false)
	if r1.Ready || r1.FaultLayer != "proxy_stopped" {
		t.Fatalf("expected proxy_stopped, got %+v", r1)
	}
	r2 := ProbeTUNReadiness(context.Background(), "nexproxy-nonexistent-tun0", true, false)
	if r2.Ready || r2.FaultLayer != "clash_api_unreachable" {
		t.Fatalf("expected clash_api_unreachable, got %+v", r2)
	}
	r3 := ProbeTUNReadiness(context.Background(), "nexproxy-nonexistent-tun0", true, true)
	if r3.Ready || r3.FaultLayer != "tun_not_ready" {
		t.Fatalf("expected tun_not_ready, got %+v", r3)
	}
}
