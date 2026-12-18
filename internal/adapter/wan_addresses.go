package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/miozen/nexvia/internal/domain"
	"net/netip"
	"strings"
)

func wanAddressSet(w domain.WANConfig) string { return fmt.Sprintf("wan4_%d", w.RouteTable) }

func portForwardWANs(cfg domain.BaseConfig) []domain.WANConfig {
	var result []domain.WANConfig
	for _, w := range cfg.WANs {
		for _, pf := range cfg.Security.PortForwards {
			address, err := netip.ParseAddr(pf.IntIP)
			if w.Name == pf.WANName && err == nil && address.Is4() {
				result = append(result, w)
				break
			}
		}
	}
	return result
}

// Refresh only the actual IPv4 addresses on the named WAN session. The
// kernel/networkd or pppd remain responsible for acquiring and retaining them.
func ApplyPortForwardAddresses(ctx context.Context, runner CommandRunner, cfg domain.BaseConfig) error {
	var batch strings.Builder
	for _, w := range portForwardWANs(cfg) {
		set := wanAddressSet(w)
		fmt.Fprintf(&batch, "flush set inet nexvia_base %s\n", set)
		out, err := runner.Run(ctx, "ip", "-4", "-j", "addr", "show", "dev", wanSessionInterface(w))
		if err != nil {
			continue
		}
		var links []struct {
			Addresses []struct {
				Local string `json:"local"`
				Scope string `json:"scope"`
				Valid uint64 `json:"valid_life_time"`
			} `json:"addr_info"`
		}
		if err := json.Unmarshal(out, &links); err != nil {
			return err
		}
		for _, link := range links {
			for _, a := range link.Addresses {
				ip, err := netip.ParseAddr(a.Local)
				if err != nil || !ip.Is4() || a.Scope != "global" || a.Valid == 0 {
					continue
				}
				fmt.Fprintf(&batch, "add element inet nexvia_base %s { %s timeout %ds }\n", set, ip, min(a.Valid, 30))
			}
		}
	}
	if batch.Len() == 0 {
		return nil
	}
	return applyNftBatch(ctx, runner, batch.String())
}
