package dnsassociation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"os/user"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// Policy is the small, non-secret part of the authoritative base config used
// by the isolated DNS association writer. Only the applier generates it.
type Policy struct {
	Interfaces []string `json:"interfaces"`
	Domains    []string `json:"direct_domains"`
}

func (p Policy) Direct(name string) bool {
	for _, domain := range p.Domains {
		domain = strings.TrimSuffix(strings.ToLower(domain), ".")
		wildcard := strings.HasPrefix(domain, "*.")
		domain = strings.TrimPrefix(strings.TrimPrefix(domain, "*."), ".")
		if domain != "" && ((!wildcard && name == domain) || strings.HasSuffix(name, "."+domain)) {
			return true
		}
	}
	return false
}

func (p Policy) identify(source, listener netip.Addr) (Client, bool) {
	source = source.Unmap()
	listener = listener.Unmap()
	if source.IsLoopback() && listener.IsLoopback() {
		return Client{LAN: "lo", Address: source}, true
	}
	var result Client
	for _, iface := range p.Interfaces {
		if listener.Zone() != "" && listener.Zone() != iface || source.Zone() != "" && source.Zone() != iface {
			continue
		}
		link, err := net.InterfaceByName(iface)
		if err != nil {
			continue
		}
		addrs, err := link.Addrs()
		if err != nil {
			continue
		}
		foundListener, foundSource := false, false
		for _, addr := range addrs {
			prefix, err := netip.ParsePrefix(addr.String())
			if err != nil {
				continue
			}
			foundListener = foundListener || prefix.Addr() == listener.WithZone("")
			foundSource = foundSource || prefix.Contains(source.WithZone(""))
		}
		if foundListener && foundSource {
			if result.LAN != "" { // ambiguous link-local source/listener
				return Client{}, false
			}
			result = Client{LAN: iface, Address: source.WithZone("")}
		}
	}
	return result, result.LAN != ""
}

const SocketPath = "/run/nexvia-dns-association/response.sock"
const PolicyPath = "/etc/dnsdist/nexvia-association.json"

// Serve runs as a separately confined, policy-only mode of nexvia-ctl. It
// cannot receive general control-plane requests. Gate refresh is exclusively
// driven by the ingress heartbeat; there is no autonomous rearm goroutine.
func Serve(ctx context.Context, policyPath, socketPath, ingressUser string) error {
	raw, err := os.ReadFile(policyPath)
	if err != nil {
		return err
	}
	var policy Policy
	if err := json.Unmarshal(raw, &policy); err != nil {
		return err
	}
	account, err := user.Lookup(ingressUser)
	if err != nil {
		return err
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return err
	}
	gid, err := strconv.Atoi(account.Gid)
	if err != nil {
		return err
	}
	publish := func(batch string) error {
		commandCtx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
		defer cancel()
		cmd := exec.CommandContext(commandCtx, "/usr/sbin/nft", "-f", "-")
		cmd.Stdin = strings.NewReader(batch)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("DNS association nft update: %w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	gateClosed := false
	closeGate := func() error {
		if gateClosed {
			return nil
		}
		batch, _ := KernelTransaction(time.Now(), nil, false)
		if err := publish(batch); err != nil {
			return err
		}
		gateClosed = true
		return nil
	}
	if err := closeGate(); err != nil {
		return err
	}
	if err := os.Remove(socketPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	ln, err := net.ListenUnix("unixpacket", &net.UnixAddr{Name: socketPath, Net: "unixpacket"})
	if err != nil {
		return err
	}
	defer ln.Close()
	if err := os.Chown(socketPath, -1, gid); err != nil {
		return err
	}
	if err := os.Chmod(socketPath, 0660); err != nil {
		return err
	}
	go func() { <-ctx.Done(); _ = ln.Close() }()
	state := New(8192)
	var previous map[Key]time.Time
	var lastPublish time.Time
	degraded, initialized := false, false
	for {
		conn, err := ln.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		_ = conn.SetDeadline(time.Now().Add(200 * time.Millisecond))
		handle := func() bool {
			fd, err := conn.SyscallConn()
			if err != nil {
				return false
			}
			var cred *unix.Ucred
			var peerErr error
			if err := fd.Control(func(fd uintptr) { cred, peerErr = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED) }); err != nil || peerErr != nil || cred == nil || int(cred.Uid) != uid {
				return false
			}
			buf := make([]byte, 16464)
			n, _, flags, _, err := conn.ReadMsgUnix(buf, nil)
			if err != nil || flags&unix.MSG_TRUNC != 0 {
				return false
			}
			deadlineRaw, message, ok := strings.Cut(string(buf[:n]), "\t")
			deadline, err := strconv.ParseInt(deadlineRaw, 10, 64)
			var mono unix.Timespec
			if !ok || err != nil || unix.ClockGettime(unix.CLOCK_MONOTONIC, &mono) != nil || deadline <= mono.Nano() || deadline-mono.Nano() > int64(250*time.Millisecond) {
				return false
			}
			if message == "reset" {
				// An unexpected ingress restart cannot erase known conflicts.
				// Only a new coordinated configuration generation can arm the
				// writer again. Basic DNS continues with the gate closed.
				if initialized {
					degraded = true
				}
				initialized = true
				return closeGate() == nil
			}
			if !initialized {
				// The writer restarted independently of the ingress. Existing
				// client caches and conflict observations are no longer known.
				degraded = true
				return closeGate() == nil
			}
			if degraded || len(policy.Domains) == 0 {
				return closeGate() == nil
			}
			if message != "heartbeat" {
				response, err := Decode([]byte(message), policy.identify, policy.Direct)
				if err != nil || (response.Client.LAN != "lo" && state.Observe(time.Now(), response) != nil) {
					degraded = true
					log.Print("DNS association degraded: response identity, payload or capacity invalid")
					return closeGate() == nil
				}
			}
			now := time.Now()
			grants := state.Grants(now)
			if len(grants) == 0 && len(previous) == 0 {
				return true
			}
			if equalGrants(previous, grants) && now.Sub(lastPublish) < 750*time.Millisecond {
				return true
			}
			// Subtract the bounded publication time, so kernel expiry cannot
			// extend a DNS deadline due to the nft command's execution time.
			var batch string
			err = nil
			if equalGrants(previous, grants) {
				batch = KernelGateRefresh
			} else {
				batch, err = KernelTransaction(now.Add(400*time.Millisecond), grants, len(grants) > 0)
			}
			if err == nil {
				// On an unknown result, assume the gate might have opened.
				gateClosed = false
				err = publish(batch)
			}
			if err != nil {
				degraded = true
				log.Printf("DNS association degraded: %v", err)
				return closeGate() == nil
			}
			gateClosed = len(grants) == 0
			previous, lastPublish = grants, now
			return true
		}
		if handle() {
			_, _ = conn.Write([]byte("1"))
		} else {
			_, _ = conn.Write([]byte("0"))
		}
		_ = conn.Close()
	}
}

func equalGrants(a, b map[Key]time.Time) bool {
	if len(a) != len(b) {
		return false
	}
	for key, until := range a {
		if !until.Equal(b[key]) {
			return false
		}
	}
	return true
}
