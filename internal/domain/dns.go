package domain

import (
	"errors"
	"fmt"
	"strings"
)

// UpstreamDNS models DNS-03.
type UpstreamDNS struct {
	Name      string `json:"name"`
	Address   string `json:"address"`
	Port      int    `json:"port"`
	DoT       bool   `json:"dot"`
	TLSName   string `json:"tls_name,omitempty"`
	IsPrimary bool   `json:"is_primary"`
}

// LocalDNSRecord models DNS-05 (A, AAAA, or CNAME).
type LocalDNSRecord struct {
	Name  string `json:"name"`
	Type  string `json:"type,omitempty"` // A | AAAA | CNAME (optional; defaults to address record)
	Value string `json:"value"`
}

// BaseDNSConfig models DNS-01/03..06 (AppArmor-compliant /etc/unbound/ paths).
type BaseDNSConfig struct {
	LocalDomain        string           `json:"local_domain"` // e.g. "lan"
	ListenAddrs        []string         `json:"listen_addrs"` // Bound strictly to LAN IPs, never 0.0.0.0
	UnboundConfigDir   string           `json:"unbound_config_dir"`
	Upstreams          []UpstreamDNS    `json:"upstreams"`
	LocalRecords       []LocalDNSRecord `json:"local_records,omitempty"`
	NFTSetDirectDomain []string         `json:"nftset_direct_domains,omitempty"`
	NoPlaintextFallback bool            `json:"no_plaintext_fallback"`
}

func (d BaseDNSConfig) Validate() error {
	if len(d.ListenAddrs) == 0 {
		return errors.New("dns listen_addrs must specify explicit LAN addresses")
	}
	for _, a := range d.ListenAddrs {
		if a == "0.0.0.0" || a == "::" {
			return errors.New("dns must not bind wildcard 0.0.0.0 or ::")
		}
	}
	if d.UnboundConfigDir != "" && !strings.HasPrefix(d.UnboundConfigDir, "/etc/unbound") {
		return fmt.Errorf("Debian 13 AppArmor requires unbound_config_dir under /etc/unbound, got %q", d.UnboundConfigDir)
	}
	if len(d.Upstreams) == 0 {
		return errors.New("at least one upstream DNS server is required")
	}
	for _, u := range d.Upstreams {
		if u.Port < 1 || u.Port > 65535 {
			return fmt.Errorf("invalid DNS upstream port %d", u.Port)
		}
	}
	return nil
}
