// Package dnsassociation tracks only addresses observed in actual DNS responses.
package dnsassociation

import (
	"errors"
	"net/netip"
	"strings"
	"time"
)

// Observation contains the effective TTL of a reachable answer, including
// every CNAME in its chain. Source identity includes the receiving LAN.
type Observation struct {
	Address netip.Addr
	TTL     uint32
}

type Client struct {
	LAN     string
	Address netip.Addr
}

type Response struct {
	Client  Client
	Name    string
	Type    uint16
	Direct  bool
	Answers []Observation
}

type Key struct {
	Client      Client
	Destination netip.Addr
}

type nameKey struct {
	Key
	name string
}

type evidence struct {
	until  time.Time
	direct bool
}

// Associations is intended to be owned by one serialized policy writer.
// A failed publication must revoke the entire authorization gate before a
// response is released. The caller must not publish grants from stale state.
type Associations struct {
	entries map[nameKey]evidence
	unknown map[netip.Addr]time.Time
	limit   int
	invalid bool
}

func New(limit int) *Associations {
	return &Associations{entries: make(map[nameKey]evidence), unknown: make(map[netip.Addr]time.Time), limit: limit}
}

// Observe replaces existing positive authorization for the queried RR type.
// Conflicting evidence remains until its original expiry, since the client
// may still have a previously delivered address in its cache.
func (a *Associations) Observe(now time.Time, response Response) (err error) {
	if a.invalid {
		return errors.New("DNS association state requires safe reconciliation")
	}
	defer func() {
		if err != nil {
			a.invalid = true
			clear(a.entries)
			clear(a.unknown)
		}
	}()
	if response.Client.LAN == "" || !response.Client.Address.IsValid() || response.Name == "" || (response.Type != 1 && response.Type != 28) {
		return errors.New("unusable DNS response identity")
	}
	for addr, until := range a.unknown {
		if !until.IsZero() && !now.Before(until) {
			delete(a.unknown, addr)
		}
	}
	name := strings.TrimSuffix(strings.ToLower(response.Name), ".")
	for key, entry := range a.entries {
		if (!entry.until.IsZero() && !now.Before(entry.until)) || (key.Client == response.Client && key.name == name && entry.direct && key.Destination.Is4() == (response.Type == 1)) {
			delete(a.entries, key)
		}
	}
	answers := make(map[netip.Addr]uint32, len(response.Answers))
	for _, answer := range response.Answers {
		if old, ok := answers[answer.Address]; !ok || answer.TTL < old {
			answers[answer.Address] = answer.TTL
		}
	}
	for address, ttl := range answers {
		answer := Observation{Address: address, TTL: ttl}
		if !answer.Address.IsValid() || answer.Address.Is4() != (response.Type == 1) {
			return errors.New("address family inconsistent with DNS response")
		}
		if answer.Address.Is4() != response.Client.Address.Is4() {
			// A different-family observation cannot be associated with the
			// address that the client will actually use for data traffic.
			// Non-direct observations still need to close potentially shared
			// grants for that destination until the observation expires.
			if !response.Direct {
				old, exists := a.unknown[answer.Address]
				if !exists && len(a.entries)+len(a.unknown) >= a.limit {
					return errors.New("DNS association capacity exhausted")
				}
				until := now.Add(time.Duration(answer.TTL) * time.Second)
				if answer.TTL == 0 || (exists && old.IsZero()) {
					until = time.Time{}
				} else if exists && old.After(until) {
					until = old
				}
				a.unknown[answer.Address] = until
			}
			continue
		}
		key := nameKey{Key{response.Client, answer.Address}, name}
		until := now.Add(time.Duration(answer.TTL) * time.Second)
		if answer.TTL == 0 {
			// A zero-TTL answer is never eligible for authorization. Invalidate
			// existing grants for this address. An observed non-direct answer
			// may be used immediately even though it is not cacheable; keep the
			// ambiguity closed for this generation until safe reconciliation.
			for candidate, entry := range a.entries {
				if candidate.Key == key.Key && entry.direct {
					delete(a.entries, candidate)
				}
			}
			if !response.Direct {
				if _, exists := a.entries[key]; !exists && len(a.entries)+len(a.unknown) >= a.limit {
					return errors.New("DNS association capacity exhausted")
				}
				a.entries[key] = evidence{until: time.Time{}, direct: false}
			}
			continue
		}
		old, exists := a.entries[key]
		if exists && !old.direct && (old.until.IsZero() || now.Before(old.until)) {
			// Do not turn an already delivered conflicting observation into
			// permission before its TTL elapses.
			if old.until.IsZero() || old.until.After(until) || response.Direct {
				continue
			}
		}
		if !exists && len(a.entries)+len(a.unknown) >= a.limit {
			return errors.New("DNS association capacity exhausted")
		}
		a.entries[key] = evidence{until: until, direct: response.Direct}
	}
	return nil
}

// Grants returns the lifetime of each unambiguous client/address association.
// Kernel publication must use these deadlines and must never round TTL up.
func (a *Associations) Grants(now time.Time) map[Key]time.Time {
	grants := make(map[Key]time.Time)
	if a.invalid {
		return grants
	}
	conflicts := make(map[Key]bool)
	for key, entry := range a.entries {
		if !entry.until.IsZero() && !now.Before(entry.until) {
			delete(a.entries, key)
			continue
		}
		if !entry.direct {
			conflicts[key.Key] = true
			continue
		}
		if old, ok := grants[key.Key]; !ok || entry.until.Before(old) {
			grants[key.Key] = entry.until
		}
	}
	for key := range grants {
		until, unknown := a.unknown[key.Destination]
		if conflicts[key] || (unknown && (until.IsZero() || now.Before(until))) {
			delete(grants, key)
		}
	}
	return grants
}
