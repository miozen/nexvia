package dnsassociation

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// KernelSetDefinitions contains the client-scoped authorization sets.
const KernelGateRefresh = "flush set inet nexvia_base dns_assoc_ready\nadd element inet nexvia_base dns_assoc_ready { ipv4 timeout 2s, ipv6 timeout 2s }\n"

const KernelSetDefinitions = `set dns_assoc_v4 { type ifname . ipv4_addr . ipv4_addr; flags timeout; }
set dns_assoc_v6 { type ifname . ipv6_addr . ipv6_addr; flags timeout; }
set dns_assoc_ready { type nf_proto; flags timeout; }`

// KernelTransaction atomically replaces grants and arms the short, independent
// kernel gate. An empty or failed association snapshot must use ready=false.
// The response may be released only after nft has acknowledged the transaction.
func KernelTransaction(now time.Time, grants map[Key]time.Time, ready bool) (string, error) {
	var b strings.Builder
	b.WriteString("flush set inet nexvia_base dns_assoc_ready\nflush set inet nexvia_base dns_assoc_v4\nflush set inet nexvia_base dns_assoc_v6\n")
	if !ready {
		return b.String(), nil
	}
	var elements []string
	for key, until := range grants {
		// Interface names originate from validated configuration; reject any
		// unexpected value here as well before generating nft source.
		if key.Client.LAN == "" || len(key.Client.LAN) > 15 || strings.ContainsAny(key.Client.LAN, "\"\\\n\r\t ") || !key.Client.Address.IsValid() || !key.Destination.IsValid() || key.Client.Address.Is4() != key.Destination.Is4() {
			return "", fmt.Errorf("invalid DNS association key")
		}
		ms := until.Sub(now).Milliseconds()
		if ms <= 0 {
			continue
		}
		family := 6
		if key.Destination.Is4() {
			family = 4
		}
		elements = append(elements, fmt.Sprintf("add element inet nexvia_base dns_assoc_v%d { %q . %s . %s timeout %dms }\n", family, key.Client.LAN, key.Client.Address, key.Destination, ms))
	}
	sort.Strings(elements)
	for _, element := range elements {
		b.WriteString(element)
	}
	b.WriteString("add element inet nexvia_base dns_assoc_ready { ipv4 timeout 2s, ipv6 timeout 2s }\n")
	return b.String(), nil
}
