package generator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/coremgr"
	npprof "github.com/miozen/nexvia/internal/nexproxy/profile"
	"github.com/miozen/nexvia/internal/nexproxy/ruleset"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
	"github.com/miozen/nexvia/internal/nexproxy/subscription"
	"github.com/miozen/nexvia/internal/store"
)

const (
	ManualSelectorTag = "🍭 手动选择"
	DNSOutboundTag    = "📡 dns-out"
)

// RateFilterPolicy implements all 8 upstream rate_filter parameters.
type RateFilterPolicy struct {
	Enabled               bool     `json:"enabled"`
	Threshold             float64  `json:"threshold"`
	Operator              string   `json:"operator"`                 // >= | >
	Scope                 string   `json:"scope"`                    // matched_regions | all | none
	MatchedRegions        []string `json:"matched_regions"`          // region codes
	MatchedHighRateAction string   `json:"matched_high_rate_action"` // drop | raw
	UnmatchedAction       string   `json:"unmatched_action"`         // keep | drop
	Patterns              []string `json:"patterns"`                 // number_x | number_times_cn
	IncludeIntegerOne     bool     `json:"include_integer_one"`
}

// DNSURLTestPolicy configures the optional dedicated DNS urltest outbound group ("📡 dns-out").
type DNSURLTestPolicy struct {
	Enabled   bool     `json:"enabled"`
	Keywords  []string `json:"keywords"`
	URL       string   `json:"url"`
	Interval  string   `json:"interval"`
	Tolerance int      `json:"tolerance"`
}

// ManualSelectorPolicy configures keyword selection for "🍭 手动选择".
type ManualSelectorPolicy struct {
	Keywords []string `json:"keywords"`
}

// RegionMatrixPolicy holds all global subscription & compilation policies.
type RegionMatrixPolicy struct {
	RegionOrder     []string             `json:"region_order,omitempty"`
	RegionKeywords  map[string][]string  `json:"region_keywords"`
	BannedKeywords  string               `json:"banned_keywords"`
	URLTestURL      string               `json:"urltest_url"`
	URLTestInterval string               `json:"urltest_interval"`
	URLTestTol      int                  `json:"urltest_tolerance"`
	RateFilter      RateFilterPolicy     `json:"rate_filter"`
	DNSURLTest      DNSURLTestPolicy     `json:"dns_urltest"`
	ManualSelector  ManualSelectorPolicy `json:"manual_selector"`
}

func DefaultRegionMatrixPolicy() RegionMatrixPolicy {
	return RegionMatrixPolicy{
		RegionOrder: []string{"HK", "TW", "SG", "JP", "US"},
		RegionKeywords: map[string][]string{
			"HK": {"HK", "Hong Kong", "HongKong", "香港"},
			"TW": {"TW", "Taiwan", "台湾", "台灣"},
			"SG": {"SG", "Singapore", "新加坡", "狮城", "獅城"},
			"JP": {"JP", "Japan", "日本"},
			"US": {"US", "USA", "United States", "美国", "美國"},
		},
		BannedKeywords:  "expire|expired|traffic|invalid|remaining|过期|到期|失效|无效|剩余|流量|重置|订阅|套餐|官网|用量",
		URLTestURL:      "https://www.gstatic.com/generate_204",
		URLTestInterval: "3m",
		URLTestTol:      150,
		RateFilter: RateFilterPolicy{
			Enabled:               true,
			Threshold:             1.5,
			Operator:              ">=",
			Scope:                 "matched_regions",
			MatchedRegions:        []string{"HK", "TW", "SG", "JP", "US"},
			MatchedHighRateAction: "drop",
			UnmatchedAction:       "keep",
			Patterns:              []string{"number_x"},
			IncludeIntegerOne:     false,
		},
		DNSURLTest: DNSURLTestPolicy{
			Enabled:   false,
			Keywords:  []string{"HK", "Hong Kong", "HongKong", "香港"},
			URL:       "https://www.gstatic.com/generate_204",
			Interval:  "3m",
			Tolerance: 150,
		},
		ManualSelector: ManualSelectorPolicy{
			Keywords: []string{},
		},
	}
}

// TemplateCompileInput aggregates the authoritative main-profile.json template + dynamic resources.
type TemplateCompileInput struct {
	ProfileJSON      string
	Nodes            []convert.NodeIR
	EnabledSourceIDs map[string]bool
	SourceOrder      []string
	SourceNames      map[string]string
	SourceRegions    map[string][]string
	SourceDNS        map[string]*subscription.SourceDNSConfig
	Matrix           RegionMatrixPolicy
	Panel            coremgr.PanelSettings
	RuleSetMode      string // auto | local | remote
	RuleSetCacheDir  string
}

// CompileOutput holds deterministic sing-box JSON and generation telemetry.
type CompileOutput struct {
	ConfigJSON        string   `json:"config_json"`
	SHA256            string   `json:"sha256"`
	NodeCount         int      `json:"node_count"`
	SkippedInactive   int      `json:"skipped_inactive_source"`
	SkippedBanned     int      `json:"skipped_banned"`
	SkippedHighRate   int      `json:"skipped_high_rate"`
	RegionGroupCount  int      `json:"region_group_count"`
	DNSGroupNodes     int      `json:"dns_group_nodes"`
	DedicatedDNSCnt   int      `json:"dedicated_dns_servers"`
	AssignedDNSNodes  int      `json:"dedicated_dns_assigned_nodes"`
	InjectedSelectors int      `json:"injected_selectors"`
	RuleSetLocalized  int      `json:"ruleset_localized"`
	RuleSetRemote     int      `json:"ruleset_remote"`
	RuleSetMissing    int      `json:"ruleset_missing"`
	CheckedByCore     bool     `json:"checked_by_singbox"`
	CheckOutput       string   `json:"check_output,omitempty"`
	Warnings          []string `json:"warnings,omitempty"`
}

var regionFlags = map[string]string{
	"HK": "🇭🇰", "TW": "🇹🇼", "SG": "🇸🇬", "JP": "🇯🇵", "US": "🇺🇸",
	"KR": "🇰🇷", "UK": "🇬🇧", "GB": "🇬🇧", "DE": "🇩🇪", "FR": "🇫🇷",
	"CA": "🇨🇦", "AU": "🇦🇺", "NL": "🇳🇱", "TR": "🇹🇷", "AR": "🇦🇷",
	"BR": "🇧🇷", "IN": "🇮🇳", "RU": "🇷🇺", "UA": "🇺🇦", "NG": "🇳🇬",
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

func isAllASCIIAlpha(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isASCIIAlpha(s[i]) {
			return false
		}
	}
	return true
}

// tagContainsKeyword mirrors generator_util.uc: pure ASCII alpha keywords require word boundaries
// (prevents "FOCUS" from matching "US"), while non-ASCII/mixed keywords match as substrings.
func tagContainsKeyword(tag, keyword string) bool {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return false
	}
	tagUp := strings.ToUpper(tag)
	kwUp := strings.ToUpper(kw)
	if !isAllASCIIAlpha(kwUp) {
		return strings.Contains(tagUp, kwUp)
	}
	for pos := 0; pos <= len(tagUp)-len(kwUp); {
		idx := strings.Index(tagUp[pos:], kwUp)
		if idx < 0 {
			return false
		}
		found := pos + idx
		prevOK := found == 0 || !isASCIIAlpha(tagUp[found-1])
		nextOK := found+len(kwUp) >= len(tagUp) || !isASCIIAlpha(tagUp[found+len(kwUp)])
		if prevOK && nextOK {
			return true
		}
		pos = found + 1
	}
	return false
}

func matchBanned(tag, expr string) bool {
	for _, kw := range strings.Split(expr, "|") {
		if tagContainsKeyword(tag, kw) {
			return true
		}
	}
	return false
}

func matchesAnyKeyword(tag string, keywords []string) bool {
	for _, kw := range keywords {
		if tagContainsKeyword(tag, kw) {
			return true
		}
	}
	return false
}

func hasPattern(patterns []string, target string) bool {
	if len(patterns) == 0 {
		return target == "number_x"
	}
	for _, p := range patterns {
		if p == target {
			return true
		}
	}
	return false
}

func parseNumberRateAt(s string, start int, suffix string, includeOne bool) (float64, bool) {
	if start > 0 && (s[start-1] >= '0' && s[start-1] <= '9' || s[start-1] == '.') {
		return 0, false
	}
	if start >= len(s) || s[start] < '0' || s[start] > '9' {
		return 0, false
	}
	j := start
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	hasDec := false
	if j < len(s) && s[j] == '.' {
		j++
		if j >= len(s) || s[j] < '0' || s[j] > '9' {
			return 0, false
		}
		hasDec = true
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
	}
	if !strings.HasPrefix(s[j:], suffix) {
		return 0, false
	}
	val, err := strconv.ParseFloat(s[start:j], 64)
	if err != nil {
		return 0, false
	}
	if val == 1 && !hasDec && !includeOne {
		return 0, false
	}
	return val, true
}

func parseMaxRate(tag string, rf RateFilterPolicy) (float64, bool) {
	up := strings.ToUpper(tag)
	best := 0.0
	matched := false
	checkX := hasPattern(rf.Patterns, "number_x")
	checkCN := hasPattern(rf.Patterns, "number_times_cn")
	for i := 0; i < len(up); i++ {
		if checkX {
			if v, ok := parseNumberRateAt(up, i, "X", rf.IncludeIntegerOne); ok && (!matched || v > best) {
				best, matched = v, true
			}
		}
		if checkCN {
			if v, ok := parseNumberRateAt(up, i, "倍", rf.IncludeIntegerOne); ok && (!matched || v > best) {
				best, matched = v, true
			}
		}
	}
	return best, matched
}

func rateFilterAction(tag string, matrix RegionMatrixPolicy) string {
	rf := matrix.RateFilter
	if !rf.Enabled || rf.Scope == "none" {
		return "keep"
	}
	val, matched := parseMaxRate(tag, rf)
	if !matched {
		return "keep"
	}
	hit := val >= rf.Threshold
	if rf.Operator == ">" {
		hit = val > rf.Threshold
	}
	if !hit {
		return "keep"
	}
	highAction := rf.MatchedHighRateAction
	if highAction != "raw" {
		highAction = "drop"
	}
	if rf.Scope == "all" {
		return highAction
	}
	for _, reg := range rf.MatchedRegions {
		if matchesAnyKeyword(tag, matrix.RegionKeywords[reg]) {
			return highAction
		}
	}
	if rf.UnmatchedAction == "drop" {
		return "drop"
	}
	return "keep"
}

func appendUnique(dst []string, val string) []string {
	if val == "" {
		return dst
	}
	for _, x := range dst {
		if x == val {
			return dst
		}
	}
	return append(dst, val)
}

func orderedRegions(matrix RegionMatrixPolicy) []string {
	var out []string
	for _, r := range matrix.RegionOrder {
		if _, ok := matrix.RegionKeywords[r]; ok {
			out = appendUnique(out, r)
		}
	}
	var extra []string
	for r := range matrix.RegionKeywords {
		extra = append(extra, r)
	}
	sort.Strings(extra)
	for _, r := range extra {
		out = appendUnique(out, r)
	}
	return out
}

// CompileTemplate implements NexProxy's complete template-driven compilation pipeline.
func CompileTemplate(in TemplateCompileInput) (CompileOutput, error) {
	profileRaw := strings.TrimSpace(in.ProfileJSON)
	if profileRaw == "" {
		profileRaw = npprof.DefaultMainProfileJSON
	}
	doc, err := npprof.ValidateContent(profileRaw)
	if err != nil {
		return CompileOutput{}, fmt.Errorf("模板校验失败: %w", err)
	}

	matrix := in.Matrix
	if len(matrix.RegionKeywords) == 0 {
		matrix = DefaultRegionMatrixPolicy()
	}
	if matrix.URLTestURL == "" {
		matrix.URLTestURL = "https://www.gstatic.com/generate_204"
	}
	if matrix.URLTestInterval == "" {
		matrix.URLTestInterval = "3m"
	}
	if matrix.URLTestTol <= 0 {
		matrix.URLTestTol = 150
	}

	var warnings []string
	var activeNodes []convert.NodeIR
	var compiledNodeOutbounds []map[string]any
	skippedInactive := 0
	skippedBanned := 0
	skippedHighRate := 0
	usedTags := map[string]bool{}

	// Reserve template outbound tags & discover direct / main selector / manual consumers
	templateOutbounds, _ := doc["outbounds"].([]any)
	directTag := ""
	mainSelectorTag := ""
	manualConsumers := map[string]bool{}
	for _, it := range templateOutbounds {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		tag, _ := m["tag"].(string)
		typ, _ := m["type"].(string)
		if tag != "" {
			usedTags[tag] = true
			if typ == "direct" && directTag == "" {
				directTag = tag
			}
			if typ == "selector" {
				if xr, _ := m["x_rule"].(string); xr == "main" {
					mainSelectorTag = tag
				} else if mainSelectorTag == "" {
					mainSelectorTag = tag
				}
				if obs, ok := m["outbounds"].([]any); ok {
					for _, sub := range obs {
						if s, ok := sub.(string); ok && s == ManualSelectorTag {
							manualConsumers[tag] = true
						}
					}
				}
			}
		}
	}

	// 1. Filter & compile nodes (inactive source -> banned -> rate_filter drop)
	for _, n := range in.Nodes {
		if in.EnabledSourceIDs != nil && n.Source != "" && n.Source != "manual" && !in.EnabledSourceIDs[n.Source] {
			skippedInactive++
			continue
		}
		if matchBanned(n.Name, matrix.BannedKeywords) {
			skippedBanned++
			continue
		}
		if rateFilterAction(n.Name, matrix) == "drop" {
			skippedHighRate++
			continue
		}
		if err := n.Validate(); err != nil {
			warnings = append(warnings, fmt.Sprintf("跳过无效节点 %s: %v", n.Name, err))
			continue
		}
		ob := convert.ToSingBoxOutbound(n)
		tag, _ := ob["tag"].(string)
		if tag == "" || usedTags[tag] {
			continue
		}
		usedTags[tag] = true
		activeNodes = append(activeNodes, n)
		compiledNodeOutbounds = append(compiledNodeOutbounds, ob)
	}

	// 2. Build region urltest groups (per enabled source x allowed region, excluding rate_filter raw/drop)
	regionGroups := make([]map[string]any, 0)
	regionGroupTags := make([]string, 0)
	regionToGroupTags := map[string][]string{}
	matchedNodeTags := map[string]bool{}
	regions := orderedRegions(matrix)

	bySource := map[string][]convert.NodeIR{}
	var sourceIDs []string
	for _, sid := range in.SourceOrder {
		sourceIDs = appendUnique(sourceIDs, sid)
	}
	for _, n := range activeNodes {
		sid := n.Source
		if sid == "" {
			sid = "manual"
		}
		sourceIDs = appendUnique(sourceIDs, sid)
		bySource[sid] = append(bySource[sid], n)
	}

	for _, sid := range sourceIDs {
		srcNodes := bySource[sid]
		if len(srcNodes) == 0 {
			continue
		}
		srcName := in.SourceNames[sid]
		if strings.TrimSpace(srcName) == "" {
			srcName = sid
		}
		allowed, hasAllowed := in.SourceRegions[sid]
		for _, reg := range regions {
			kws := matrix.RegionKeywords[reg]
			if len(kws) == 0 {
				continue
			}
			if hasAllowed {
				okReg := false
				for _, ar := range allowed {
					if ar == reg {
						okReg = true
						break
					}
				}
				if !okReg {
					continue
				}
			}
			var members []string
			for _, n := range srcNodes {
				// Exclude high-rate "raw" nodes from urltest auto-selection
				if act := rateFilterAction(n.Name, matrix); act == "drop" || act == "raw" {
					continue
				}
				if matchesAnyKeyword(n.Name, kws) {
					members = appendUnique(members, n.Name)
				}
			}
			if len(members) == 0 {
				continue
			}
			for _, m := range members {
				matchedNodeTags[m] = true
			}
			flag := regionFlags[reg]
			tag := fmt.Sprintf("%s-%s", reg, srcName)
			if flag != "" {
				tag = flag + " " + tag
			}
			if usedTags[tag] {
				base := tag + " [" + sid + "]"
				tag = base
				for i := 2; usedTags[tag]; i++ {
					tag = fmt.Sprintf("%s %d", base, i)
				}
			}
			usedTags[tag] = true
			regionGroupTags = append(regionGroupTags, tag)
			regionToGroupTags[reg] = append(regionToGroupTags[reg], tag)
			regionGroups = append(regionGroups, map[string]any{
				"type":                        "urltest",
				"tag":                         tag,
				"outbounds":                   members,
				"url":                         matrix.URLTestURL,
				"interval":                    matrix.URLTestInterval,
				"tolerance":                   matrix.URLTestTol,
				"interrupt_exist_connections": true,
			})
		}
	}

	var unmatchedNodes []string
	for _, n := range activeNodes {
		if !matchedNodeTags[n.Name] {
			unmatchedNodes = appendUnique(unmatchedNodes, n.Name)
		}
	}

	// 3. Dedicated DNS urltest group ("📡 dns-out") & detour routing
	var dnsGroup map[string]any
	dnsGroupNodes := 0
	if matrix.DNSURLTest.Enabled && !usedTags[DNSOutboundTag] {
		var dnsMembers []string
		for _, n := range activeNodes {
			if act := rateFilterAction(n.Name, matrix); act == "drop" || act == "raw" {
				continue
			}
			if matchesAnyKeyword(n.Name, matrix.DNSURLTest.Keywords) {
				dnsMembers = appendUnique(dnsMembers, n.Name)
			}
		}
		if len(dnsMembers) > 0 {
			u := matrix.DNSURLTest.URL
			if u == "" {
				u = matrix.URLTestURL
			}
			iv := matrix.DNSURLTest.Interval
			if iv == "" {
				iv = matrix.URLTestInterval
			}
			tol := matrix.DNSURLTest.Tolerance
			if tol <= 0 {
				tol = matrix.URLTestTol
			}
			dnsGroup = map[string]any{
				"type":                        "urltest",
				"tag":                         DNSOutboundTag,
				"outbounds":                   dnsMembers,
				"url":                         u,
				"interval":                    iv,
				"tolerance":                   tol,
				"interrupt_exist_connections": true,
			}
			dnsGroupNodes = len(dnsMembers)
			usedTags[DNSOutboundTag] = true
		}
	}
	// Route all non-empty dns.servers[*].detour to 📡 dns-out (or fallback to mainSelectorTag)
	if dnsObj, ok := doc["dns"].(map[string]any); ok {
		if servers, ok := dnsObj["servers"].([]any); ok {
			detourTarget := mainSelectorTag
			if dnsGroup != nil {
				detourTarget = DNSOutboundTag
			}
			for _, s := range servers {
				if sm, ok := s.(map[string]any); ok {
					if cur, _ := sm["detour"].(string); strings.TrimSpace(cur) != "" && detourTarget != "" {
						sm["detour"] = detourTarget
					}
				}
			}
		}
	}

	// 4. Manual selector ("🍭 手动选择") filtered by manual_selector.keywords (fallback directTag)
	var manualSelector map[string]any
	if !usedTags[ManualSelectorTag] {
		var manualMembers []string
		if len(matrix.ManualSelector.Keywords) > 0 {
			for _, n := range activeNodes {
				if matchesAnyKeyword(n.Name, matrix.ManualSelector.Keywords) {
					manualMembers = appendUnique(manualMembers, n.Name)
				}
			}
		}
		if len(manualMembers) == 0 && directTag != "" {
			manualMembers = []string{directTag}
		}
		if len(manualMembers) > 0 {
			manualSelector = map[string]any{
				"type":                        "selector",
				"tag":                         ManualSelectorTag,
				"outbounds":                   manualMembers,
				"interrupt_exist_connections": true,
			}
			usedTags[ManualSelectorTag] = true
		}
	}

	// 5. Source dedicated / profile DNS injection & node domain_resolver binding
	dedicatedDNSCnt := 0
	assignedDNSNodes := 0
	if len(in.SourceDNS) > 0 {
		dnsObj, _ := doc["dns"].(map[string]any)
		if dnsObj != nil {
			servers, _ := dnsObj["servers"].([]any)
			existingDNSTags := map[string]bool{}
			for _, s := range servers {
				if sm, ok := s.(map[string]any); ok {
					if t, _ := sm["tag"].(string); t != "" {
						existingDNSTags[t] = true
					}
				}
			}
			srcDNSTagMap := map[string]string{}
			for sid, cfg := range in.SourceDNS {
				if cfg == nil || cfg.Mode == "" || cfg.Mode == "none" {
					continue
				}
				if in.EnabledSourceIDs != nil && !in.EnabledSourceIDs[sid] {
					continue
				}
				if cfg.Mode == "profile" {
					if cfg.Tag != "" && existingDNSTags[cfg.Tag] {
						srcDNSTagMap[sid] = cfg.Tag
					}
					continue
				}
				if cfg.Mode == "dedicated" && strings.TrimSpace(cfg.Server) != "" {
					tag := strings.TrimSpace(cfg.Tag)
					if tag == "" {
						tag = "dns-src-" + sid
					}
					if existingDNSTags[tag] {
						return CompileOutput{}, fmt.Errorf("订阅源专用 DNS 标签 %q 与模板已有 DNS 冲突", tag)
					}
					typ := cfg.Type
					if typ == "" {
						typ = "https"
					}
					entry := map[string]any{
						"tag":    tag,
						"type":   typ,
						"server": strings.TrimSpace(cfg.Server),
					}
					if cfg.ServerPort > 0 {
						entry["server_port"] = cfg.ServerPort
					}
					if strings.TrimSpace(cfg.Path) != "" {
						entry["path"] = strings.TrimSpace(cfg.Path)
					}
					if strings.TrimSpace(cfg.Detour) != "" {
						entry["detour"] = strings.TrimSpace(cfg.Detour)
					}
					if strings.TrimSpace(cfg.DomainResolver) != "" {
						entry["domain_resolver"] = strings.TrimSpace(cfg.DomainResolver)
					}
					if strings.TrimSpace(cfg.Strategy) != "" {
						entry["strategy"] = strings.TrimSpace(cfg.Strategy)
					}
					servers = append(servers, entry)
					existingDNSTags[tag] = true
					srcDNSTagMap[sid] = tag
					dedicatedDNSCnt++
				}
			}
			dnsObj["servers"] = servers
			for i, n := range activeNodes {
				if tag, ok := srcDNSTagMap[n.Source]; ok && tag != "" {
					compiledNodeOutbounds[i]["domain_resolver"] = tag
					assignedDNSNodes++
				}
			}
		}
	}

	// 6. Inject template selectors by x_rule
	injectedSelectors := 0
	for _, it := range templateOutbounds {
		ob, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if typ, _ := ob["type"].(string); typ != "selector" {
			continue
		}
		tag, _ := ob["tag"].(string)
		xRule, _ := ob["x_rule"].(string)

		if tag == mainSelectorTag || xRule == "main" {
			var next []string
			for _, gt := range regionGroupTags {
				next = appendUnique(next, gt)
			}
			for _, ut := range unmatchedNodes {
				next = appendUnique(next, ut)
			}
			if len(next) == 0 && directTag != "" {
				next = []string{directTag}
				warnings = append(warnings, fmt.Sprintf("主选择器 %s 当前无可用节点，已自动兜底 %s", tag, directTag))
			}
			if len(next) > 0 {
				ob["outbounds"] = next
				injectedSelectors++
			}
			continue
		}

		switch {
		case xRule == "keep":
			if cur, ok := ob["outbounds"].([]any); !ok || len(cur) == 0 {
				next := appendUnique(nil, mainSelectorTag)
				if manualConsumers[tag] && manualSelector != nil {
					next = appendUnique(next, ManualSelectorTag)
				}
				ob["outbounds"] = next
				injectedSelectors++
			}
			continue
		case xRule == "":
			if cur, ok := ob["outbounds"].([]any); !ok || len(cur) == 0 {
				next := appendUnique(nil, mainSelectorTag)
				for _, gt := range regionGroupTags {
					next = appendUnique(next, gt)
				}
				if manualConsumers[tag] && manualSelector != nil {
					next = appendUnique(next, ManualSelectorTag)
				}
				if len(next) > 0 {
					ob["outbounds"] = next
					injectedSelectors++
				}
			}
			continue
		case xRule == "all_regions":
			next := appendUnique(nil, mainSelectorTag)
			for _, gt := range regionGroupTags {
				next = appendUnique(next, gt)
			}
			if manualConsumers[tag] && manualSelector != nil {
				next = appendUnique(next, ManualSelectorTag)
			}
			if len(next) > 0 {
				ob["outbounds"] = next
				injectedSelectors++
			}
		case xRule == "direct_only":
			if directTag != "" {
				ob["outbounds"] = []string{directTag}
				injectedSelectors++
			}
		case strings.HasPrefix(xRule, "region:"):
			next := appendUnique(nil, mainSelectorTag)
			for _, r := range strings.Split(strings.TrimPrefix(xRule, "region:"), ",") {
				for _, gt := range regionToGroupTags[strings.TrimSpace(r)] {
					next = appendUnique(next, gt)
				}
			}
			if manualConsumers[tag] && manualSelector != nil {
				next = appendUnique(next, ManualSelectorTag)
			}
			if len(next) > 0 {
				ob["outbounds"] = next
				injectedSelectors++
			}
		case strings.HasPrefix(xRule, "region+direct:"):
			next := appendUnique(nil, mainSelectorTag)
			next = appendUnique(next, directTag)
			for _, r := range strings.Split(strings.TrimPrefix(xRule, "region+direct:"), ",") {
				for _, gt := range regionToGroupTags[strings.TrimSpace(r)] {
					next = appendUnique(next, gt)
				}
			}
			if manualConsumers[tag] && manualSelector != nil {
				next = appendUnique(next, ManualSelectorTag)
			}
			if len(next) > 0 {
				ob["outbounds"] = next
				injectedSelectors++
			}
		}
	}

	// 7. Merge outbounds in exact upstream order: template -> region groups -> dns-out -> manual -> nodes
	mergedOutbounds := make([]any, 0, len(templateOutbounds)+len(regionGroups)+len(compiledNodeOutbounds)+2)
	for _, it := range templateOutbounds {
		if ob, ok := it.(map[string]any); ok {
			delete(ob, "x_rule")
			for k := range ob {
				if strings.HasPrefix(k, "x_") {
					delete(ob, k)
				}
			}
			mergedOutbounds = append(mergedOutbounds, ob)
		}
	}
	for _, rg := range regionGroups {
		mergedOutbounds = append(mergedOutbounds, rg)
	}
	if dnsGroup != nil {
		mergedOutbounds = append(mergedOutbounds, dnsGroup)
	}
	if manualSelector != nil {
		mergedOutbounds = append(mergedOutbounds, manualSelector)
	}
	for _, nodeOb := range compiledNodeOutbounds {
		mergedOutbounds = append(mergedOutbounds, nodeOb)
	}
	doc["outbounds"] = mergedOutbounds

	// 8. Localize route.rule_set per ruleset mode (auto | local | remote)
	rsMode := in.RuleSetMode
	if rsMode != "remote" && rsMode != "local" {
		rsMode = "auto"
	}
	rsLocalized, rsRemote, rsMissing := 0, 0, 0
	if route, ok := doc["route"].(map[string]any); ok {
		if rawSets, ok := route["rule_set"].([]any); ok {
			nextSets := make([]any, 0, len(rawSets))
			for _, it := range rawSets {
				entry, ok := it.(map[string]any)
				if !ok {
					nextSets = append(nextSets, it)
					continue
				}
				if typ, _ := entry["type"].(string); typ != "remote" {
					nextSets = append(nextSets, entry)
					continue
				}
				if rsMode == "local" && strings.TrimSpace(in.RuleSetCacheDir) == "" {
					return CompileOutput{}, fmt.Errorf("本地规则集缓存目录未配置")
				}
				if rsMode == "remote" || strings.TrimSpace(in.RuleSetCacheDir) == "" {
					switch tv := entry["tag"].(type) {
					case string:
						rsRemote++
					case []any:
						rsRemote += len(tv)
					}
					nextSets = append(nextSets, entry)
					continue
				}
				format, _ := entry["format"].(string)
				if format == "" {
					format = "binary"
				}
				ext := ".srs"
				if format == "source" {
					ext = ".json"
				}
				var tags []string
				switch tv := entry["tag"].(type) {
				case string:
					if tv != "" {
						tags = []string{tv}
					}
				case []any:
					for _, sub := range tv {
						if s, ok := sub.(string); ok && s != "" {
							tags = append(tags, s)
						}
					}
				}
				if len(tags) == 0 {
					nextSets = append(nextSets, entry)
					continue
				}
				var localTags, missingTags []string
				for _, t := range tags {
					lp := filepath.Join(in.RuleSetCacheDir, t+ext)
					if ruleset.VerifiedArtifact(lp) {
						localTags = append(localTags, t)
					} else {
						missingTags = append(missingTags, t)
					}
				}
				rsMissing += len(missingTags)
				if len(missingTags) > 0 && rsMode == "local" {
					return CompileOutput{}, fmt.Errorf("本地规则集 %s 缺失，请先在「配置管理 → 规则集」执行同步", strings.Join(missingTags, ", "))
				}
				if len(localTags) == len(tags) {
					rsLocalized += len(localTags)
					if len(tags) == 1 {
						nextSets = append(nextSets, map[string]any{
							"type":   "local",
							"tag":    tags[0],
							"format": format,
							"path":   filepath.Join(in.RuleSetCacheDir, tags[0]+ext),
						})
					} else {
						nextSets = append(nextSets, map[string]any{
							"type":   "local",
							"tag":    tags,
							"format": format,
							"path":   filepath.Join(in.RuleSetCacheDir, "{tag}"+ext),
						})
					}
				} else {
					// Preserve array declarations as one remote group if any member is missing.
					rsRemote += len(tags)
					nextSets = append(nextSets, entry)
				}
			}
			route["rule_set"] = nextSets
		}
	}

	// The control-plane mixed endpoint is reserved for strict proxy outbound.
	// Force its route ahead of user traffic rules so direct/global mode cannot downgrade it.
	if inbounds, ok := doc["inbounds"].([]any); ok {
		mixedTag := "nexvia-control-proxy"
		found := false
		for _, entry := range inbounds {
			m, ok := entry.(map[string]any)
			if !ok {
				continue
			}
			if m["type"] == "mixed" && m["listen_port"] == float64(7890) {
				if m["listen"] != "127.0.0.1" {
					return CompileOutput{}, fmt.Errorf("control proxy port 7890 must bind 127.0.0.1")
				}
				tag, ok := m["tag"].(string)
				if !ok || tag == "" {
					return CompileOutput{}, fmt.Errorf("control proxy inbound missing tag")
				}
				mixedTag = tag
				found = true
				break
			}
		}
		if !found {
			inbounds = append(inbounds, map[string]any{"type": "mixed", "tag": mixedTag, "listen": "127.0.0.1", "listen_port": 7890})
			doc["inbounds"] = inbounds
		}
		route := doc["route"].(map[string]any)
		rules, _ := route["rules"].([]any)
		strictRule := map[string]any{"inbound": mixedTag, "action": "reject"}
		if len(compiledNodeOutbounds) > 0 && mainSelectorTag != "" {
			strictRule["action"] = "route"
			strictRule["outbound"] = mainSelectorTag
		}
		route["rules"] = append([]any{strictRule}, rules...)
	}

	// 10. Inject official sing-box API service & experimental.clash_api
	if in.Panel.SingBoxAPIEnabled && strings.TrimSpace(in.Panel.SingBoxAPIListen) != "" {
		host, portStr, splitErr := strings.Cut(strings.TrimSpace(in.Panel.SingBoxAPIListen), ":")
		if splitErr && host != "" {
			if port, pErr := strconv.Atoi(portStr); pErr == nil && port > 0 && port <= 65535 {
				services, _ := doc["services"].([]any)
				hasAPI := false
				for _, s := range services {
					if m, ok := s.(map[string]any); ok {
						if t, _ := m["type"].(string); t == "api" {
							hasAPI = true
							break
						}
					}
				}
				if !hasAPI {
					services = append(services, map[string]any{
						"type":        "api",
						"tag":         "singbox-api",
						"listen":      host,
						"listen_port": port,
					})
					doc["services"] = services
				}
			}
		}
	}
	if in.Panel.ClashAPIEnabled && strings.TrimSpace(in.Panel.ClashAPIListen) != "" {
		exp, _ := doc["experimental"].(map[string]any)
		if exp == nil {
			exp = map[string]any{}
		}
		capi := map[string]any{
			"external_controller": in.Panel.ClashAPIListen,
			"default_mode":        in.Panel.DefaultMode,
		}
		if strings.TrimSpace(in.Panel.ClashAPISecret) != "" {
			capi["secret"] = in.Panel.ClashAPISecret
		}
		exp["clash_api"] = capi
		doc["experimental"] = exp
	}

	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return CompileOutput{}, fmt.Errorf("序列化 sing-box 配置失败: %w", err)
	}
	raw = append(raw, '\n')
	sum := sha256.Sum256(raw)

	return CompileOutput{
		ConfigJSON:        string(raw),
		SHA256:            hex.EncodeToString(sum[:]),
		NodeCount:         len(compiledNodeOutbounds),
		SkippedInactive:   skippedInactive,
		SkippedBanned:     skippedBanned,
		SkippedHighRate:   skippedHighRate,
		RegionGroupCount:  len(regionGroups),
		DNSGroupNodes:     dnsGroupNodes,
		DedicatedDNSCnt:   dedicatedDNSCnt,
		AssignedDNSNodes:  assignedDNSNodes,
		InjectedSelectors: injectedSelectors,
		RuleSetLocalized:  rsLocalized,
		RuleSetRemote:     rsRemote,
		RuleSetMissing:    rsMissing,
		Warnings:          warnings,
	}, nil
}

// ProfileStatus summarizes persisted candidate, active, and last_good config artifacts.
type ProfileStatus struct {
	CandidateExists bool   `json:"candidate_exists"`
	CandidateSHA256 string `json:"candidate_sha256,omitempty"`
	ActiveExists    bool   `json:"active_exists"`
	ActiveSHA256    string `json:"active_sha256,omitempty"`
	ActiveUpdated   string `json:"active_updated_at,omitempty"`
	RollbackExists  bool   `json:"rollback_exists"`
	RollbackSHA256  string `json:"rollback_sha256,omitempty"`
	ActivePath      string `json:"active_path"`
	LastApplyResult string `json:"last_apply_result,omitempty"`
	LastError       string `json:"last_error,omitempty"`
}

// Manager owns candidate generation, sing-box check, atomic apply with auto-rollback, and manual rollback.
type Manager struct {
	ConfigDir string
	Store     *storage.DomainStore
	mu        sync.Mutex
}

func NewManager(configDir string, ds *storage.DomainStore) *Manager {
	return &Manager{ConfigDir: configDir, Store: ds}
}

func (m *Manager) activePath() string    { return filepath.Join(m.ConfigDir, "active.json") }
func (m *Manager) candidatePath() string { return filepath.Join(m.ConfigDir, "candidate.json") }
func (m *Manager) lastGoodPath() string  { return filepath.Join(m.ConfigDir, "last_good.json") }

func fileSHA256(p string) (string, string, bool) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", "", false
	}
	sum := sha256.Sum256(b)
	var mtime string
	if info, serr := os.Stat(p); serr == nil {
		mtime = info.ModTime().UTC().Format(time.RFC3339)
	}
	return hex.EncodeToString(sum[:]), mtime, true
}

func (m *Manager) Status() ProfileStatus {
	candSHA, _, candOK := fileSHA256(m.candidatePath())
	actSHA, actTime, actOK := fileSHA256(m.activePath())
	rbSHA, _, rbOK := fileSHA256(m.lastGoodPath())
	var meta struct {
		LastApplyResult string `json:"last_apply_result"`
		LastError       string `json:"last_error"`
	}
	if m.Store != nil {
		_, _ = m.Store.Load("apply_meta", &meta)
	}
	return ProfileStatus{
		CandidateExists: candOK,
		CandidateSHA256: candSHA,
		ActiveExists:    actOK,
		ActiveSHA256:    actSHA,
		ActiveUpdated:   actTime,
		RollbackExists:  rbOK,
		RollbackSHA256:  rbSHA,
		ActivePath:      m.activePath(),
		LastApplyResult: meta.LastApplyResult,
		LastError:       meta.LastError,
	}
}

func (m *Manager) saveApplyMeta(result, lastErr string) {
	if m.Store == nil {
		return
	}
	_ = m.Store.Save("apply_meta", map[string]string{
		"last_apply_result": result,
		"last_error":        lastErr,
	})
}

func (m *Manager) GetActiveConfig() (string, bool) {
	b, err := os.ReadFile(m.activePath())
	if err != nil {
		return "", false
	}
	return string(b), true
}

func (m *Manager) GetMatrixPolicy() RegionMatrixPolicy {
	p := DefaultRegionMatrixPolicy()
	if m.Store != nil {
		_, _ = m.Store.Load("region_matrix", &p)
	}
	return p
}

func (m *Manager) SaveMatrixPolicy(p RegionMatrixPolicy) (RegionMatrixPolicy, error) {
	if len(p.RegionKeywords) == 0 {
		p.RegionKeywords = DefaultRegionMatrixPolicy().RegionKeywords
	}
	if p.URLTestURL == "" {
		p.URLTestURL = "https://www.gstatic.com/generate_204"
	}
	if p.URLTestInterval == "" {
		p.URLTestInterval = "3m"
	}
	if p.URLTestTol <= 0 {
		p.URLTestTol = 150
	}
	if err := m.Store.Save("region_matrix", p); err != nil {
		return RegionMatrixPolicy{}, err
	}
	return p, nil
}

func (m *Manager) GenerateCandidate(in TemplateCompileInput) (CompileOutput, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.generateCandidateLocked(in)
}

func (m *Manager) generateCandidateLocked(in TemplateCompileInput) (CompileOutput, error) {
	out, err := CompileTemplate(in)
	if err != nil {
		return CompileOutput{}, err
	}
	if err := store.AtomicWriteFile(m.candidatePath(), []byte(out.ConfigJSON), 0600); err != nil {
		return CompileOutput{}, err
	}
	return out, nil
}

func (m *Manager) CheckCandidate(ctx context.Context, singBoxBin string) (bool, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.checkCandidateLocked(ctx, singBoxBin)
}

func (m *Manager) checkCandidateLocked(ctx context.Context, singBoxBin string) (checkedByCore bool, checkOut string, err error) {
	raw, rErr := os.ReadFile(m.candidatePath())
	if rErr != nil {
		return false, "", fmt.Errorf("候选配置尚未生成，请先执行「生成配置」")
	}
	var parsed map[string]any
	if jErr := json.Unmarshal(raw, &parsed); jErr != nil {
		return false, "", fmt.Errorf("候选配置 JSON 语法无效: %w", jErr)
	}
	bin := strings.TrimSpace(singBoxBin)
	if bin == "" {
		if lp, lerr := exec.LookPath("sing-box"); lerr == nil {
			bin = lp
		}
	}
	if bin != "" {
		if _, statErr := os.Stat(bin); statErr == nil {
			cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			cmdOut, cErr := exec.CommandContext(cctx, bin, "check", "-c", m.candidatePath()).CombinedOutput()
			if cErr != nil {
				return true, strings.TrimSpace(string(cmdOut)), fmt.Errorf("sing-box 语法检查失败: %s", strings.TrimSpace(string(cmdOut)))
			}
			return true, strings.TrimSpace(string(cmdOut)), nil
		}
	}
	return false, "JSON 语法校验通过（本机暂未检测到 sing-box 内核）", nil
}

func (m *Manager) ApplyCandidate(ctx context.Context, singBoxBin string, onRestart func(ctx context.Context, activePath string) error) (ProfileStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	checked, _, err := m.checkCandidateLocked(ctx, singBoxBin)
	if err == nil && !checked {
		err = fmt.Errorf("缺少 sing-box 内核，拒绝应用未经内核校验的候选配置")
	}
	if err != nil {
		m.saveApplyMeta("check_failed", err.Error())
		return m.Status(), err
	}
	return m.applyCheckedLocked(ctx, onRestart)
}

func (m *Manager) applyCheckedLocked(ctx context.Context, onRestart func(context.Context, string) error) (ProfileStatus, error) {
	candidate, err := os.ReadFile(m.candidatePath())
	if err != nil {
		return m.Status(), err
	}
	previous, err := os.ReadFile(m.activePath())
	hadPrevious := err == nil
	if err != nil && !os.IsNotExist(err) {
		return m.Status(), err
	}
	if hadPrevious {
		if err := store.AtomicWriteFile(m.lastGoodPath(), previous, 0600); err != nil {
			return m.Status(), err
		}
	}
	if err := store.AtomicWriteFile(m.activePath(), candidate, 0600); err != nil {
		return m.Status(), err
	}
	if onRestart != nil {
		if err := onRestart(ctx, m.activePath()); err != nil {
			restoreErr := m.restoreActiveLocked(previous, hadPrevious, onRestart)
			if restoreErr != nil {
				combined := errors.Join(err, restoreErr)
				m.saveApplyMeta("rollback_failed", combined.Error())
				return m.Status(), combined
			}
			m.saveApplyMeta("rolled_back", err.Error())
			return m.Status(), fmt.Errorf("应用失败，原活动文件已恢复: %w", err)
		}
	}
	m.saveApplyMeta("apply_ok", "")
	return m.Status(), nil
}

func (m *Manager) restoreActiveLocked(previous []byte, hadPrevious bool, onRestart func(context.Context, string) error) error {
	if !hadPrevious {
		if err := os.Remove(m.activePath()); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := store.AtomicWriteFile(m.activePath(), previous, 0600); err != nil {
		return err
	}
	if onRestart != nil {
		recoveryCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return onRestart(recoveryCtx, m.activePath())
	}
	return nil
}

func (m *Manager) OneClickApply(ctx context.Context, in TemplateCompileInput, singBoxBin string, onRestart func(context.Context, string) error) (CompileOutput, ProfileStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out, err := m.generateCandidateLocked(in)
	if err != nil {
		return CompileOutput{}, m.Status(), fmt.Errorf("生成配置失败: %w", err)
	}
	checked, checkOut, err := m.checkCandidateLocked(ctx, singBoxBin)
	out.CheckedByCore = checked
	out.CheckOutput = checkOut
	if err == nil && !checked {
		err = fmt.Errorf("缺少 sing-box 内核，拒绝应用未经内核校验的候选配置")
	}
	if err != nil {
		m.saveApplyMeta("check_failed", err.Error())
		return out, m.Status(), err
	}
	st, err := m.applyCheckedLocked(ctx, onRestart)
	return out, st, err
}

func (m *Manager) Rollback(ctx context.Context, onRestart func(context.Context, string) error) (ProfileStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	previous, err := os.ReadFile(m.lastGoodPath())
	if err != nil {
		return m.Status(), fmt.Errorf("暂无可回滚的上一生效版本: %w", err)
	}
	current, err := os.ReadFile(m.activePath())
	hadCurrent := err == nil
	if err != nil && !os.IsNotExist(err) {
		return m.Status(), err
	}
	if err := store.AtomicWriteFile(m.activePath(), previous, 0600); err != nil {
		return m.Status(), err
	}
	if onRestart != nil {
		if err := onRestart(ctx, m.activePath()); err != nil {
			restoreErr := m.restoreActiveLocked(current, hadCurrent, onRestart)
			combined := errors.Join(err, restoreErr)
			if restoreErr != nil {
				m.saveApplyMeta("rollback_failed", combined.Error())
			} else {
				m.saveApplyMeta("rollback_restart_failed", err.Error())
			}
			return m.Status(), combined
		}
	}
	m.saveApplyMeta("rollback_ok", "")
	return m.Status(), nil
}
