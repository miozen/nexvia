package main

import (
	"fmt"
	"net/netip"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/domain"
)

type dhcpLeaseStatus struct {
	ExpiresAt string `json:"expires_at"`
	MAC       string `json:"mac"`
	IP        string `json:"ip"`
	Hostname  string `json:"hostname"`
	ClientID  string `json:"client_id"`
	LAN       string `json:"lan"`
	Pool      string `json:"pool"`
	Interface string `json:"interface"`
	Status    string `json:"status"`
	Remaining *int64 `json:"remaining_seconds"`
}

func readDHCPStatus(cfg domain.BaseConfig, service string) map[string]any {
	now := time.Now()
	leases := []dhcpLeaseStatus{}
	result := map[string]any{"leases": leases, "read_ok": true, "service": strings.TrimSpace(service), "sampled_at": now.UTC(), "config_version": cfg.Version}
	raw, err := os.ReadFile("/var/lib/misc/dnsmasq.leases")
	if err != nil {
		result["read_ok"] = false
		result["read_error"] = err.Error()
		return result
	}
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) < 5 {
			continue
		}
		ip, e := netip.ParseAddr(f[2])
		expiry, e2 := strconv.ParseInt(f[0], 10, 64)
		if e != nil || !ip.Is4() || e2 != nil {
			continue
		}
		l := dhcpLeaseStatus{ExpiresAt: f[0], MAC: f[1], IP: f[2], Hostname: f[3], ClientID: f[4], Status: "dynamic"}
		if expiry > 0 {
			remain := expiry - now.Unix()
			if remain <= 0 {
				l.Status = "expired"
				remain = 0
			}
			l.Remaining = &remain
		}
		for _, lan := range cfg.LANs {
			if _, ok := lan.DHCPSubnet(ip); !ok {
				continue
			}
			l.LAN = lan.Name
			l.Interface = lan.BridgeName
			for _, p := range lan.Pools() {
				a, e := netip.ParseAddr(p.Start)
				b, e2 := netip.ParseAddr(p.End)
				if e == nil && e2 == nil && ip.Compare(a) >= 0 && ip.Compare(b) <= 0 {
					l.Pool = p.Start + "–" + p.End
					if p.Name != "" {
						l.Pool = p.Name
					}
					break
				}
			}
			for _, s := range lan.StaticLeases {
				if !s.Disabled && s.IP == l.IP && (strings.EqualFold(s.MAC, l.MAC) || (s.ClientID != "" && strings.EqualFold(s.ClientID, l.ClientID))) && l.Status != "expired" {
					l.Status = "static"
				}
			}
		}
		leases = append(leases, l)
	}
	result["leases"] = leases
	result["pools"] = dhcpPoolStatus(cfg, leases, service)
	return result
}

// Prevent assigning an address currently leased to a different client.
func validateDHCPReservations(prev, next domain.BaseConfig) error {
	old := map[string]bool{}
	for _, lan := range prev.LANs {
		for _, s := range lan.StaticLeases {
			if !s.Disabled {
				old[lan.Name+"|"+s.IP+"|"+strings.ToLower(s.MAC)] = true
			}
		}
	}
	var additions []domain.DHCPStaticLease
	for _, lan := range next.LANs {
		for _, s := range lan.StaticLeases {
			if !s.Disabled && !old[lan.Name+"|"+s.IP+"|"+strings.ToLower(s.MAC)] {
				additions = append(additions, s)
			}
		}
	}
	if len(additions) == 0 {
		return nil
	}
	raw, err := os.ReadFile("/var/lib/misc/dnsmasq.leases")
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	active := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}
		expiry, e := strconv.ParseInt(f[0], 10, 64)
		if e == nil && (expiry == 0 || expiry > time.Now().Unix()) {
			active[f[2]] = strings.ToLower(f[1])
		}
	}
	for _, s := range additions {
		if mac, ok := active[s.IP]; ok && mac != strings.ToLower(s.MAC) {
			return fmt.Errorf("DHCP reservation %s belongs to another active lease (%s)", s.IP, mac)
		}
	}
	return nil
}

func dhcpPoolStatus(cfg domain.BaseConfig, leases []dhcpLeaseStatus, service string) []map[string]any {
	result := []map[string]any{}
	for _, lan := range cfg.LANs {
		for _, pool := range lan.Pools() {
			a, e := netip.ParseAddr(pool.Start)
			b, e2 := netip.ParseAddr(pool.End)
			if e != nil || e2 != nil || !a.Is4() || !b.Is4() {
				continue
			}
			first, last := domain.IPv4Number(a), domain.IPv4Number(b)
			if first > last {
				continue
			}
			type interval struct{ a, b uint64 }
			reserved := []interval{}
			add := func(x, y netip.Addr) {
				if !x.Is4() || !y.Is4() {
					return
				}
				n, m := domain.IPv4Number(x), domain.IPv4Number(y)
				if n > last || m < first {
					return
				}
				if n < first {
					n = first
				}
				if m > last {
					m = last
				}
				reserved = append(reserved, interval{n, m})
			}
			for _, raw := range lan.DHCPExclusions {
				x, y, e := domain.DHCPExclusion(raw)
				if e == nil {
					add(x, y)
				}
			}
			for _, s := range lan.StaticLeases {
				if !s.Disabled {
					ip, _ := netip.ParseAddr(s.IP)
					add(ip, ip)
				}
			}
			sort.Slice(reserved, func(i, j int) bool { return reserved[i].a < reserved[j].a })
			var count uint64
			cursor := first
			for _, r := range reserved {
				if r.b < cursor {
					continue
				}
				if r.a > cursor {
					cursor = r.a
				}
				count += r.b - cursor + 1
				cursor = r.b + 1
			}
			used := map[string]bool{}
			for _, l := range leases {
				if l.Status != "dynamic" || l.LAN != lan.Name {
					continue
				}
				ip, e := netip.ParseAddr(l.IP)
				if e != nil || !ip.Is4() {
					continue
				}
				n := domain.IPv4Number(ip)
				if n < first || n > last {
					continue
				}
				excluded := false
				for _, r := range reserved {
					if n >= r.a && n <= r.b {
						excluded = true
						break
					}
				}
				if !excluded {
					used[l.IP] = true
				}
			}
			total := last - first + 1
			available := total - count - uint64(len(used))
			state := "running"
			if !lan.DHCPEnabled || pool.Disabled {
				state = "disabled"
			} else if !strings.Contains(service, "ActiveState=active") {
				state = "unknown_or_failed"
			} else if available == 0 {
				state = "exhausted"
			}
			result = append(result, map[string]any{"lan": lan.Name, "start": pool.Start, "end": pool.End, "total": total, "reserved": count, "used": len(used), "available": available, "state": state})
		}
	}
	return result
}
