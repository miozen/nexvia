package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/domain"
)

func hasTimedACL(rules []domain.ACLRule) bool {
	for _, rule := range rules {
		if rule.ExpiresAt != "" {
			return true
		}
	}
	return false
}

// ReconcileACLExpiry arms native monotonic nftables timeouts once per base
// policy load, after chrony reports usable time. The kernel expires elements
// independently of later wall-clock changes or control-plane restarts. A fresh
// policy starts conservatively until time is trusted again.
func ReconcileACLExpiry(ctx context.Context, runner CommandRunner, rules []domain.ACLRule) error {
	if !hasTimedACL(rules) {
		return nil
	}
	out, err := runner.Run(ctx, "nft", "-j", "list", "set", "inet", "nexvia_base", "acl_time_ready")
	if err != nil {
		return fmt.Errorf("read ACL expiry state: %w", err)
	}
	var result struct {
		NFTables []struct {
			Set *struct {
				Name string            `json:"name"`
				Elem []json.RawMessage `json:"elem"`
			} `json:"set"`
		} `json:"nftables"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return fmt.Errorf("parse ACL expiry state: %w", err)
	}
	found := false
	for _, entry := range result.NFTables {
		if entry.Set != nil && entry.Set.Name == "acl_time_ready" {
			found = true
			if len(entry.Set.Elem) > 0 {
				return nil
			}
		}
	}
	if !found {
		return fmt.Errorf("ACL expiry readiness set missing")
	}
	tracking, err := runner.Run(ctx, "env", "LC_ALL=C", "chronyc", "-n", "tracking")
	if err != nil {
		return nil
	}
	trusted := false
	for _, line := range strings.Split(string(tracking), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(key) == "Leap status" && strings.TrimSpace(value) == "Normal" {
			trusted = true
		}
	}
	if !trusted {
		return nil
	}
	now := time.Now()
	var batch strings.Builder
	for index, rule := range rules {
		if rule.ExpiresAt == "" {
			continue
		}
		expiry, err := time.Parse(time.RFC3339, rule.ExpiresAt)
		if err != nil {
			return err
		}
		fmt.Fprintf(&batch, "flush set inet nexvia_base acl_time_%d\n", index)
		left := expiry.Sub(now)
		if left <= 0 {
			continue
		}
		// Round allowances down and restrictions up to avoid extending an
		// authorization or withdrawing a restriction before its deadline.
		seconds := left / time.Second
		if rule.Action != "accept" && left%time.Second != 0 {
			seconds++
		}
		if seconds == 0 {
			continue
		}
		fmt.Fprintf(&batch, "add element inet nexvia_base acl_time_%d { ipv4 timeout %ds, ipv6 timeout %ds }\n", index, seconds, seconds)
	}
	batch.WriteString("add element inet nexvia_base acl_time_ready { ipv4 }\n")
	return applyNftBatch(ctx, runner, batch.String())
}
