package adapter

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type stubLookupRunner struct {
	out      []byte
	err      error
	lastArgs []string
}

func (s *stubLookupRunner) LookPath(file string) (string, error) { return "/usr/sbin/" + file, nil }
func (s *stubLookupRunner) Run(_ context.Context, _ string, args ...string) ([]byte, error) {
	s.lastArgs = append([]string(nil), args...)
	return s.out, s.err
}

func TestLookupRouteValidationAndClassification(t *testing.T) {
	runner := &stubLookupRunner{
		out: []byte(`[{"dst":"192.168.50.10","gateway":"10.10.10.250","dev":"br_lan1","prefsrc":"10.10.10.1","uid":0}]`),
	}
	res, err := LookupRoute(context.Background(), runner, RouteLookupRequest{Dst: "192.168.50.10"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Matched || res.Action != "gateway" || res.Family != "ipv4" || len(res.Assumptions) != 3 {
		t.Fatalf("unexpected lookup result: %+v", res)
	}
	if got := strings.Join(runner.lastArgs, " "); got != "-4 -j route get 192.168.50.10" {
		t.Fatalf("unexpected ip args: %s", got)
	}

	// TUN handoff classification with explicit mark and iif+from
	runner.out = []byte(`[{"dst":"8.8.8.8","dev":"px_in","table":"100","prefsrc":"10.10.10.1"}]`)
	res, err = LookupRoute(context.Background(), runner, RouteLookupRequest{
		Dst:  "8.8.8.8",
		From: "10.10.10.50",
		Iif:  "br_lan1",
		Mark: "0x10",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Matched || res.Action != "tun_handoff" || len(res.Assumptions) != 0 {
		t.Fatalf("expected tun_handoff with 0 assumptions, got: %+v", res)
	}

	// Unreachable kernel response returns Matched=false without HTTP 500 error
	runner.out = []byte("RTNETLINK answers: Network is unreachable\n")
	runner.err = errors.New("exit status 2")
	res, err = LookupRoute(context.Background(), runner, RouteLookupRequest{Dst: "2001:db8::1"})
	if err != nil {
		t.Fatalf("unexpected hard error on unreachable: %v", err)
	}
	if res.Matched || res.Action != "unreachable" || !strings.Contains(res.Error, "unreachable") {
		t.Fatalf("expected unreachable result, got: %+v", res)
	}

	// Reject iif without from and family mismatch
	if _, err := LookupRoute(context.Background(), runner, RouteLookupRequest{Dst: "1.1.1.1", Iif: "br_lan1"}); err == nil {
		t.Fatal("expected error when iif is given without from")
	}
	if _, err := LookupRoute(context.Background(), runner, RouteLookupRequest{Dst: "1.1.1.1", From: "fd00::1"}); err == nil {
		t.Fatal("expected error on IPv4/IPv6 family mismatch")
	}
}
