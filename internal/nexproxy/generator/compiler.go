package generator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/coremgr"
	npprof "github.com/miozen/nexvia/internal/nexproxy/profile"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

const ManualSelectorTag = "🍭 手动选择"

// RateFilterPolicy mirrors upstream subscriptions.json rate_filter semantics.
type RateFilterPolicy struct {
	Enabled   bool    `json:"enabled"`
	Threshold float64 `json:"threshold"` // e.g. 1.5
}

// RegionMatrixPolicy holds region keywords, banned keywords, and urltest parameters.
type RegionMatrixPolicy struct {
	RegionKeywords  map[string][]string `json:"region_keywords"`
	BannedKeywords  string              `json:"banned_keywords"`
	URLTestURL      string              `json:"urltest_url"`
	URLTestInterval string              `json:"urltest_interval"`
	URLTestTol      int                 `json:"urltest_tolerance"`
	RateFilter      RateFilterPolicy    `json:"rate_filter"`
}

func DefaultRegionMatrixPolicy() RegionMatrixPolicy {
	return RegionMatrixPolicy{
		RegionKeywords: map[string][]string{
			"HK": {"HK", "Hong Kong", "HongKong", "香港"},
			"TW": {"TW", "Taiwan", "台湾", "台灣"},
			"SG": {"SG", "Singapore", "新加坡", "狮城"},
			"JP": {"JP", "Japan", "日本", "东京", "大阪"},
			"US": {"US", "USA", "United States", "美国", "美國"},
		},
		BannedKeywords:  "expire|expired|traffic|invalid|remaining|到期|剩余流量|官网",
		URLTestURL:      "https://www.gstatic.com/generate_204",
		URLTestInterval: "3m",
		URLTestTol:      150,
		RateFilter:      RateFilterPolicy{Enabled: true, Threshold: 1.5},
	}
}

// TemplateCompileInput aggregates the authoritative main-profile.json template + dynamic resources.
type TemplateCompileInput struct {
	ProfileJSON     string
	Nodes           []convert.NodeIR
	SourceNames     map[string]string   // source_id -> display name
	SourceRegions   map[string][]string // optional per-source allowed region codes
	Matrix          RegionMatrixPolicy
	Panel           coremgr.PanelSettings
	RuleSetMode     string // auto | local | remote
	RuleSetCacheDir string
}

// CompileOutput holds deterministic sing-box JSON and generation telemetry.
type CompileOutput struct {
	ConfigJSON        string   `json:"config_json"`
	SHA256            string   `json:"sha256"`
	NodeCount         int      `json:"node_count"`
	SkippedBanned     int      `json:"skipped_banned"`
	SkippedHighRate   int      `json:"skipped_high_rate"`
	RegionGroupCount  int      `json:"region_group_count"`
	InjectedSelectors int      `json:"injected_selectors"`
	RuleSetLocalized  int      `json:"ruleset_localized"`
	RuleSetRemote     int      `json:"ruleset_remote"`
	RuleSetMissing    int      `json:"ruleset_missing"`
	CheckedByCore     bool     `json:"checked_by_singbox"`
	CheckOutput       string   `json:"check_output,omitempty"`
	Warnings          []string `json:"warnings,omitempty"`
}

var (
	rateRegexp   = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*(?:x|倍)`)
	regionOrder  = []string{"HK", "TW", "SG", "JP", "US", "KR", "UK", "DE", "FR"}
	regionFlags  = map[string]string{"HK": "🇭🇰", "TW": "🇹🇼", "SG": "🇸🇬", "JP": "🇯🇵", "US": "🇺🇸", "KR": "🇰🇷", "UK": "🇬🇧", "DE": "🇩🇪", "FR": "🇫🇷"}
)

func matchBanned(name, expr string) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return false
	}
	re, err := regexp.Compile("(?i)" + expr)
	if err != nil {
		return false
	}
	return re.MatchString(name)
}

func isHighRate(name string, rf RateFilterPolicy) bool {
	if !rf.Enabled || rf.Threshold <= 0 {
		return false
	}
	m := rateRegexp.FindStringSubmatch(name)
	if len(m) < 2 {
		return false
	}
	val, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return false
	}
	return val >= rf.Threshold
}

func matchesRegion(tag string, keywords []string) bool {
	up := strings.ToUpper(tag)
	for _, kw := range keywords {
		if kw != "" && strings.Contains(up, strings.ToUpper(kw)) {
			return true
		}
	}
	return false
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

// CompileTemplate implements NexProxy's template-driven compilation pipeline:
// main-profile.json (TUN/DNS/route untouched) + node injection + x_rule selector expansion + ruleset localization + x_* strip.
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
	skippedBanned := 0
	skippedHighRate := 0
	usedTags := map[string]bool{}

	// Reserve template outbound tags
	templateOutbounds, _ := doc["outbounds"].([]any)
	directTag := ""
	mainSelectorTag := ""
	for _, it := range templateOutbounds {
		if m, ok := it.(map[string]any); ok {
			if tag, _ := m["tag"].(string); tag != "" {
				usedTags[tag] = true
				if t, _ := m["type"].(string); t == "direct" && directTag == "" {
					directTag = tag
				}
				if t, _ := m["type"].(string); t == "selector" {
					if xr, _ := m["x_rule"].(string); xr == "main" {
						mainSelectorTag = tag
					} else if mainSelectorTag == "" {
						mainSelectorTag = tag
					}
				}
			}
		}
	}

	// 1. Filter & compile nodes
	for _, n := range in.Nodes {
		if matchBanned(n.Name, matrix.BannedKeywords) {
			skippedBanned++
			continue
		}
		if isHighRate(n.Name, matrix.RateFilter) {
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

	// 2. Build region urltest groups (grouped by source x region when multiple sources exist, or by region)
	regionGroups := make([]map[string]any, 0)
	regionGroupTags := make([]string, 0)
	regionToGroupTags := map[string][]string{}
	matchedNodeTags := map[string]bool{}

	// Deterministic region iteration
	regions := append([]string(nil), regionOrder...)
	for r := range matrix.RegionKeywords {
		regions = appendUnique(regions, r)
	}

	// Group nodes by source_id
	sourceIDs := []string{}
	bySource := map[string][]convert.NodeIR{}
	for _, n := range activeNodes {
		sid := n.Source
		if sid == "" {
			sid = "manual"
		}
		if _, ok := bySource[sid]; !ok {
			sourceIDs = append(sourceIDs, sid)
		}
		bySource[sid] = append(bySource[sid], n)
	}
	sort.Strings(sourceIDs)

	for _, sid := range sourceIDs {
		srcName := in.SourceNames[sid]
		if strings.TrimSpace(srcName) == "" {
			srcName = sid
		}
		allowed := in.SourceRegions[sid]
		for _, reg := range regions {
			kws := matrix.RegionKeywords[reg]
			if len(kws) == 0 {
				continue
			}
			if len(allowed) > 0 {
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
			for _, n := range bySource[sid] {
				if matchesRegion(n.Name, kws) {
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
				continue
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
	var allNodeTags []string
	for _, n := range activeNodes {
		allNodeTags = appendUnique(allNodeTags, n.Name)
		if !matchedNodeTags[n.Name] {
			unmatchedNodes = appendUnique(unmatchedNodes, n.Name)
		}
	}

	// Optional manual selector containing all nodes (or direct fallback)
	var manualSelector map[string]any
	if !usedTags[ManualSelectorTag] {
		manualMembers := append([]string(nil), allNodeTags...)
		if len(manualMembers) == 0 && directTag != "" {
			manualMembers = []string{directTag}
		}
		if len(manualMembers) > 0 {
			manualSelector = map[string]any{
				"type":      "selector",
				"tag":       ManualSelectorTag,
				"outbounds": manualMembers,
			}
			usedTags[ManualSelectorTag] = true
		}
	}

	// 3. Inject template selectors by x_rule (aligned with upstream generator_selectors.uc)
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
			if manualSelector != nil {
				next = appendUnique(next, ManualSelectorTag)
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
		case xRule == "" || xRule == "keep":
			// Ensure selectors without outbounds (e.g. Netflix/Hamivideo) still have a valid fallback member
			if cur, ok := ob["outbounds"].([]any); !ok || len(cur) == 0 {
				next := appendUnique(nil, mainSelectorTag)
				for _, gt := range regionGroupTags {
					next = appendUnique(next, gt)
				}
				if manualSelector != nil {
					next = appendUnique(next, ManualSelectorTag)
				}
				ob["outbounds"] = next
				injectedSelectors++
			}
			continue
		case xRule == "all_regions":
			next := appendUnique(nil, mainSelectorTag)
			for _, gt := range regionGroupTags {
				next = appendUnique(next, gt)
			}
			if manualSelector != nil {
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
			// Preserve explicit template reference to manual selector if declared
			if cur, ok := ob["outbounds"].([]any); ok {
				for _, item := range cur {
					if s, ok := item.(string); ok && s == ManualSelectorTag && manualSelector != nil {
						next = appendUnique(next, ManualSelectorTag)
					}
				}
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
			if len(next) > 0 {
				ob["outbounds"] = next
				injectedSelectors++
			}
		}
	}

	// 4. Merge outbounds: template outbounds + region urltest groups + manual selector + compiled nodes
	mergedOutbounds := make([]any, 0, len(templateOutbounds)+len(regionGroups)+len(compiledNodeOutbounds)+1)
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
	if manualSelector != nil {
		mergedOutbounds = append(mergedOutbounds, manualSelector)
	}
	for _, nodeOb := range compiledNodeOutbounds {
		mergedOutbounds = append(mergedOutbounds, nodeOb)
	}
	doc["outbounds"] = mergedOutbounds

	// 5. Localize route.rule_set per ruleset mode (auto | local | remote)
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
					if fi, err := os.Stat(lp); err == nil && fi.Size() > 0 {
						localTags = append(localTags, t)
					} else {
						missingTags = append(missingTags, t)
					}
				}
				rsLocalized += len(localTags)
				rsMissing += len(missingTags)
				if len(missingTags) > 0 && rsMode == "local" {
					return CompileOutput{}, fmt.Errorf("本地规则集 %s 缺失，请先在「配置管理 → 规则集」执行同步", strings.Join(missingTags, ", "))
				}
				if len(localTags) == len(tags) {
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
					for _, lt := range localTags {
						nextSets = append(nextSets, map[string]any{
							"type":   "local",
							"tag":    lt,
							"format": format,
							"path":   filepath.Join(in.RuleSetCacheDir, lt+ext),
						})
					}
					if len(missingTags) > 0 {
						rem := map[string]any{}
						for k, v := range entry {
							rem[k] = v
						}
						if len(missingTags) == 1 {
							rem["tag"] = missingTags[0]
							if u, ok := rem["url"].(string); ok {
								rem["url"] = strings.ReplaceAll(u, "{tag}", missingTags[0])
							}
						} else {
							rem["tag"] = missingTags
						}
						rsRemote += len(missingTags)
						nextSets = append(nextSets, rem)
					}
				}
			}
			route["rule_set"] = nextSets
		}
	}

	// 6. Ensure control-plane local mixed inbound (127.0.0.1:7890) if not already declared in template
	if inbounds, ok := doc["inbounds"].([]any); ok {
		hasMixed := false
		for _, it := range inbounds {
			if m, ok := it.(map[string]any); ok {
				if t, _ := m["type"].(string); t == "mixed" {
					hasMixed = true
					break
				}
			}
		}
		if !hasMixed {
			inbounds = append(inbounds, map[string]any{
				"type":        "mixed",
				"tag":         "mixed-in",
				"listen":      "127.0.0.1",
				"listen_port": 7890,
			})
			doc["inbounds"] = inbounds
		}
	}

	// 7. Inject official sing-box API service (default) & experimental.clash_api from PanelSettings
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
		SkippedBanned:     skippedBanned,
		SkippedHighRate:   skippedHighRate,
		RegionGroupCount:  len(regionGroups),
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

// GenerateCandidate compiles main-profile.json + nodes + rulesets and atomically writes candidate.json.
func (m *Manager) GenerateCandidate(in TemplateCompileInput) (CompileOutput, error) {
	out, err := CompileTemplate(in)
	if err != nil {
		return CompileOutput{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := os.MkdirAll(m.ConfigDir, 0o750); err != nil {
		return CompileOutput{}, err
	}
	tmp := m.candidatePath() + ".tmp"
	if err := os.WriteFile(tmp, []byte(out.ConfigJSON), 0o600); err != nil {
		return CompileOutput{}, err
	}
	if err := os.Rename(tmp, m.candidatePath()); err != nil {
		return CompileOutput{}, err
	}
	return out, nil
}

// CheckCandidate validates candidate.json with JSON parse + `sing-box check -c candidate.json` when installed.
func (m *Manager) CheckCandidate(ctx context.Context, singBoxBin string) (checkedByCore bool, checkOut string, err error) {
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

// ApplyCandidate verifies candidate.json, backs up active.json -> last_good.json, atomically swaps active.json,
// runs optional onRestart hook, and automatically rolls back to last_good.json if restart fails.
func (m *Manager) ApplyCandidate(ctx context.Context, singBoxBin string, onRestart func(ctx context.Context, activePath string) error) (ProfileStatus, error) {
	if _, _, err := m.CheckCandidate(ctx, singBoxBin); err != nil {
		m.saveApplyMeta("check_failed", err.Error())
		return m.Status(), err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	candBytes, err := os.ReadFile(m.candidatePath())
	if err != nil {
		return m.Status(), err
	}
	hadPrev := false
	var prevBytes []byte
	if b, rErr := os.ReadFile(m.activePath()); rErr == nil && len(b) > 0 {
		hadPrev = true
		prevBytes = b
		_ = os.WriteFile(m.lastGoodPath()+".tmp", prevBytes, 0o600)
		_ = os.Rename(m.lastGoodPath()+".tmp", m.lastGoodPath())
	}

	tmp := m.activePath() + ".tmp"
	if err := os.WriteFile(tmp, candBytes, 0o600); err != nil {
		return m.Status(), err
	}
	if err := os.Rename(tmp, m.activePath()); err != nil {
		return m.Status(), err
	}

	if onRestart != nil {
		if rErr := onRestart(ctx, m.activePath()); rErr != nil {
			if hadPrev {
				_ = os.WriteFile(tmp, prevBytes, 0o600)
				_ = os.Rename(tmp, m.activePath())
				_ = onRestart(ctx, m.activePath())
			}
			m.saveApplyMeta("rolled_back", rErr.Error())
			return m.Status(), fmt.Errorf("应用配置后服务拉起失败（已自动回滚至上一版本）: %w", rErr)
		}
	}

	m.saveApplyMeta("apply_ok", "")
	return m.Status(), nil
}

// OneClickApply runs the full 3-stage pipeline: Generate -> Check -> Apply (with auto-rollback).
func (m *Manager) OneClickApply(ctx context.Context, in TemplateCompileInput, singBoxBin string, onRestart func(ctx context.Context, activePath string) error) (CompileOutput, ProfileStatus, error) {
	out, err := m.GenerateCandidate(in)
	if err != nil {
		return CompileOutput{}, m.Status(), fmt.Errorf("第 1 阶段（生成配置）失败: %w", err)
	}
	checked, checkOut, err := m.CheckCandidate(ctx, singBoxBin)
	out.CheckedByCore = checked
	out.CheckOutput = checkOut
	if err != nil {
		return out, m.Status(), fmt.Errorf("第 2 阶段（语法检查）失败: %w", err)
	}
	st, err := m.ApplyCandidate(ctx, singBoxBin, onRestart)
	if err != nil {
		return out, st, fmt.Errorf("第 3 阶段（应用配置）失败: %w", err)
	}
	return out, st, nil
}

// Rollback atomically restores last_good.json to active.json and optionally restarts runtime.
func (m *Manager) Rollback(ctx context.Context, onRestart func(ctx context.Context, activePath string) error) (ProfileStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	prev, err := os.ReadFile(m.lastGoodPath())
	if err != nil {
		return m.Status(), fmt.Errorf("暂无可回滚的上一生效版本（last_good.json）")
	}
	tmp := m.activePath() + ".rb"
	if err := os.WriteFile(tmp, prev, 0o600); err != nil {
		return m.Status(), err
	}
	if err := os.Rename(tmp, m.activePath()); err != nil {
		return m.Status(), err
	}
	if onRestart != nil {
		if rErr := onRestart(ctx, m.activePath()); rErr != nil {
			m.saveApplyMeta("rollback_restart_failed", rErr.Error())
			return m.Status(), rErr
		}
	}
	m.saveApplyMeta("rollback_ok", "")
	return m.Status(), nil
}
