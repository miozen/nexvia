package selector

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

// PolicyGroup defines a user-managed selector or urltest policy group.
type PolicyGroup struct {
	ID             string   `json:"id"`
	Tag            string   `json:"tag"`
	Type           string   `json:"type"` // selector | urltest
	Mode           string   `json:"mode"` // dynamic | manual
	IncludeRegions []string `json:"include_regions,omitempty"`
	IncludeRegex   string   `json:"include_regex,omitempty"`
	ExcludeRegex   string   `json:"exclude_regex,omitempty"`
	StaticMembers  []string `json:"static_members,omitempty"`
	IncludeDirect  bool     `json:"include_direct,omitempty"`
	Default        string   `json:"default,omitempty"`
	URL            string   `json:"url,omitempty"`
	Interval       string   `json:"interval,omitempty"`  // e.g. "5m"
	Tolerance      int      `json:"tolerance,omitempty"` // ms, e.g. 50
	Enabled        bool     `json:"enabled"`
}

// ResolvedGroup represents a compiled policy or auto-region group with its concrete member tags.
type ResolvedGroup struct {
	Tag       string   `json:"tag"`
	Type      string   `json:"type"`
	Auto      bool     `json:"auto"`
	Members   []string `json:"members"`
	Default   string   `json:"default,omitempty"`
	URL       string   `json:"url,omitempty"`
	Interval  string   `json:"interval,omitempty"`
	Tolerance int      `json:"tolerance,omitempty"`
	Now       string   `json:"now,omitempty"` // live active member from Clash API when available
}

type selectorsDoc struct {
	MainSelector string        `json:"main_selector"`
	Groups       []PolicyGroup `json:"groups"`
}

var builtinRegions = []struct {
	Key      string
	Tag      string
	Keywords []string
}{
	{"HK", "🇭🇰 香港节点", []string{"香港", "hong kong", "hongkong", "hk", "🇭🇰"}},
	{"TW", "🇹🇼 台湾节点", []string{"台湾", "台灣", "taiwan", "tw", "🇹🇼"}},
	{"JP", "🇯🇵 日本节点", []string{"日本", "东京", "大阪", "japan", "tokyo", "osaka", "jp", "🇯🇵"}},
	{"SG", "🇸🇬 新加坡节点", []string{"新加坡", "狮城", "singapore", "sg", "🇸🇬"}},
	{"US", "🇺🇸 美国节点", []string{"美国", "洛杉矶", "硅谷", "西雅图", "united states", "usa", "us", "🇺🇸"}},
	{"KR", "🇰🇷 韩国节点", []string{"韩国", "首尔", "korea", "seoul", "kr", "🇰🇷"}},
	{"EU", "🇪🇺 欧洲节点", []string{"英国", "伦敦", "德国", "法兰克福", "法国", "荷兰", "uk", "de", "fr", "nl", "🇬🇧", "🇩🇪", "🇫🇷", "🇳🇱"}},
}

func appendUnique(dst []string, item string) []string {
	for _, x := range dst {
		if x == item {
			return dst
		}
	}
	return append(dst, item)
}

// GenerateRegionGroups partitions nodes into canonical regional urltest groups (matching upstream generator_groups.uc)
// and returns both the non-empty regional groups and any unmatched node tags.
func GenerateRegionGroups(nodes []convert.NodeIR) (groups []ResolvedGroup, unmatched []string) {
	matched := map[string]bool{}
	for _, reg := range builtinRegions {
		var members []string
		for _, n := range nodes {
			low := strings.ToLower(n.Name)
			hit := false
			for _, kw := range reg.Keywords {
				if strings.Contains(low, kw) {
					hit = true
					break
				}
			}
			if hit {
				members = appendUnique(members, n.Name)
				matched[n.Name] = true
			}
		}
		if len(members) > 0 {
			groups = append(groups, ResolvedGroup{
				Tag:       reg.Tag,
				Type:      "urltest",
				Auto:      true,
				Members:   members,
				URL:       "https://www.gstatic.com/generate_204",
				Interval:  "5m",
				Tolerance: 50,
			})
		}
	}
	for _, n := range nodes {
		if !matched[n.Name] {
			unmatched = appendUnique(unmatched, n.Name)
		}
	}
	return groups, unmatched
}

// ResolveGroupMembers deterministically computes a PolicyGroup's concrete outbound member list.
func ResolveGroupMembers(g PolicyGroup, nodes []convert.NodeIR, regionGroups []ResolvedGroup) []string {
	var members []string
	if g.Mode == "manual" {
		for _, m := range g.StaticMembers {
			if t := strings.TrimSpace(m); t != "" {
				members = appendUnique(members, t)
			}
		}
	} else {
		// Dynamic mode: include matching regional groups first, then regex-filtered nodes
		if len(g.IncludeRegions) > 0 {
			regSet := map[string]bool{}
			for _, rk := range g.IncludeRegions {
				regSet[strings.ToUpper(strings.TrimSpace(rk))] = true
			}
			for _, br := range builtinRegions {
				if regSet[br.Key] {
					for _, rg := range regionGroups {
						if rg.Tag == br.Tag {
							members = appendUnique(members, rg.Tag)
						}
					}
				}
			}
		}
		var incRe, excRe *regexp.Regexp
		if strings.TrimSpace(g.IncludeRegex) != "" {
			incRe, _ = regexp.Compile("(?i)" + strings.TrimSpace(g.IncludeRegex))
		}
		if strings.TrimSpace(g.ExcludeRegex) != "" {
			excRe, _ = regexp.Compile("(?i)" + strings.TrimSpace(g.ExcludeRegex))
		}
		for _, n := range nodes {
			if incRe != nil && !incRe.MatchString(n.Name) {
				continue
			}
			if excRe != nil && excRe.MatchString(n.Name) {
				continue
			}
			if len(g.IncludeRegions) == 0 || incRe != nil {
				members = appendUnique(members, n.Name)
			}
		}
		for _, m := range g.StaticMembers {
			if t := strings.TrimSpace(m); t != "" {
				members = appendUnique(members, t)
			}
		}
	}
	if g.IncludeDirect {
		members = appendUnique(members, "direct")
	}
	return members
}

// DefaultPolicyGroups returns canonical starter policy groups aligned with upstream NexProxy profiles.
func DefaultPolicyGroups() []PolicyGroup {
	return []PolicyGroup{
		{
			ID:             "grp-proxy",
			Tag:            "Proxy",
			Type:           "selector",
			Mode:           "dynamic",
			IncludeRegions: []string{"HK", "TW", "JP", "SG", "US", "KR", "EU"},
			IncludeDirect:  true,
			Enabled:        true,
		},
		{
			ID:        "grp-auto",
			Tag:       "Auto",
			Type:      "urltest",
			Mode:      "dynamic",
			URL:       "https://www.gstatic.com/generate_204",
			Interval:  "5m",
			Tolerance: 50,
			Enabled:   true,
		},
	}
}

// Manager persists policy groups in selectors.json via DomainStore and resolves dynamic memberships.
type Manager struct {
	Store *storage.DomainStore
	mu    sync.Mutex
}

func NewManager(ds *storage.DomainStore) *Manager {
	return &Manager{Store: ds}
}

func (m *Manager) loadDoc() selectorsDoc {
	var doc selectorsDoc
	if ok, err := m.Store.Load("selectors", &doc); err == nil && ok && len(doc.Groups) > 0 {
		if doc.MainSelector == "" {
			doc.MainSelector = "Proxy"
		}
		return doc
	}
	return selectorsDoc{
		MainSelector: "Proxy",
		Groups:       DefaultPolicyGroups(),
	}
}

func (m *Manager) List() (mainSelector string, groups []PolicyGroup) {
	doc := m.loadDoc()
	return doc.MainSelector, doc.Groups
}

func (m *Manager) Save(g PolicyGroup) (PolicyGroup, error) {
	g.Tag = strings.TrimSpace(g.Tag)
	if g.Tag == "" {
		return PolicyGroup{}, fmt.Errorf("policy group tag is required")
	}
	if g.Type != "urltest" {
		g.Type = "selector"
	}
	if g.Mode != "manual" {
		g.Mode = "dynamic"
	}
	if g.Type == "urltest" {
		if strings.TrimSpace(g.URL) == "" {
			g.URL = "https://www.gstatic.com/generate_204"
		}
		if strings.TrimSpace(g.Interval) == "" {
			g.Interval = "5m"
		}
		if g.Tolerance <= 0 {
			g.Tolerance = 50
		}
	}
	if g.ID == "" {
		g.ID = fmt.Sprintf("grp-%d", time.Now().UnixNano())
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	doc := m.loadDoc()
	updated := false
	for i := range doc.Groups {
		if doc.Groups[i].ID == g.ID {
			doc.Groups[i] = g
			updated = true
			break
		}
	}
	if !updated {
		doc.Groups = append(doc.Groups, g)
	}
	if err := m.Store.Save("selectors", doc); err != nil {
		return PolicyGroup{}, err
	}
	return g, nil
}

func (m *Manager) Delete(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("policy group id is required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	doc := m.loadDoc()
	var next []PolicyGroup
	for _, g := range doc.Groups {
		if g.ID != id {
			next = append(next, g)
		}
	}
	doc.Groups = next
	return m.Store.Save("selectors", doc)
}

// ResolveAll computes all auto-region groups and all enabled user policy groups for a node inventory.
func (m *Manager) ResolveAll(nodes []convert.NodeIR) (regionGroups []ResolvedGroup, resolvedGroups []ResolvedGroup, unmatched []string) {
	regionGroups, unmatched = GenerateRegionGroups(nodes)
	_, groups := m.List()
	for _, g := range groups {
		if !g.Enabled {
			continue
		}
		members := ResolveGroupMembers(g, nodes, regionGroups)
		if g.Tag == "Proxy" {
			for _, u := range unmatched {
				members = appendUnique(members, u)
			}
		}
		resolvedGroups = append(resolvedGroups, ResolvedGroup{
			Tag:       g.Tag,
			Type:      g.Type,
			Auto:      false,
			Members:   members,
			Default:   g.Default,
			URL:       g.URL,
			Interval:  g.Interval,
			Tolerance: g.Tolerance,
		})
	}
	return regionGroups, resolvedGroups, unmatched
}
