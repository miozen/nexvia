package dnsassociation

import (
	"net"
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestLiveRelay runs only inside the dedicated --network none, NET_ADMIN
// Debian fixture. It consumes real dnsdist response datagrams and commits
// the actual generated nft transaction before acknowledging the response.
func TestLiveRelay(t *testing.T) {
	if os.Getenv("NEXVIA_R05_ISOLATED_PROBE") != "1" {
		t.Skip("isolated Debian relay fixture required")
	}
	host, _ := os.Hostname()
	interfaces, err := net.Interfaces()
	if host != "nexvia-r05-association-probe" || err != nil || len(interfaces) != 1 || interfaces[0].Name != "lo" {
		t.Fatal("live relay probe requires its own loopback-only container")
	}
	if err := exec.Command("nft", "list", "table", "inet", "nexvia_base").Run(); err == nil {
		t.Fatal("live relay probe would replace an existing table")
	}
	apply := func(batch string) {
		t.Helper()
		cmd := exec.Command("nft", "-f", "-")
		cmd.Stdin = strings.NewReader(batch)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("nft: %v: %s", err, out)
		}
	}
	apply("table inet nexvia_base {\n" + KernelSetDefinitions + "\n}\n")
	ln, err := net.ListenUnix("unixpacket", &net.UnixAddr{Name: "/tmp/r05.sock", Net: "unixpacket"})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	defer os.Remove("/tmp/r05.sock")
	if err := ln.SetDeadline(time.Now().Add(20 * time.Second)); err != nil {
		t.Fatal(err)
	}
	a := New(100)
	identify := func(source, listener netip.Addr) (Client, bool) {
		return Client{"lo", source}, source.IsLoopback() && listener.IsLoopback()
	}
	direct := func(name string) bool { return name == "positive.example" || name == "alias.example" }
	for i := 0; i < 5; i++ {
		conn, err := ln.AcceptUnix()
		if err != nil {
			t.Fatal(err)
		}
		_ = conn.SetDeadline(time.Now().Add(time.Second))
		buf := make([]byte, 16385)
		n, err := conn.Read(buf)
		if err != nil {
			conn.Close()
			t.Fatal(err)
		}
		_, payload, ok := strings.Cut(string(buf[:n]), "\t")
		if !ok {
			t.Fatal("missing monotonic deadline")
		}
		response, err := Decode([]byte(payload), identify, direct)
		if err != nil {
			conn.Close()
			t.Fatal(err)
		}
		now := time.Now()
		if err := a.Observe(now, response); err != nil {
			conn.Close()
			t.Fatal(err)
		}
		grants := a.Grants(now)
		if i == 0 && len(grants) != 0 {
			t.Fatal("zero TTL published grant")
		}
		batch, err := KernelTransaction(now, grants, true)
		if err != nil {
			t.Fatal(err)
		}
		apply(batch)
		if _, err := conn.Write([]byte("1")); err != nil {
			t.Fatal(err)
		}
		conn.Close()
		t.Logf("ack %s %s grants=%d", response.Client.Address, response.Name, len(grants))
	}
	batch, err := KernelTransaction(time.Now(), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	apply(batch)
}
