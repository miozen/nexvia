package convert

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type RenameRule struct {
	Find    string `json:"find"`
	Replace string `json:"replace"`
}

type OperatorConfig struct {
	IncludeRegex  string       `json:"include_regex,omitempty"`
	ExcludeRegex  string       `json:"exclude_regex,omitempty"`
	RenameRules   []RenameRule `json:"rename_rules,omitempty"`
	NamePrefix    string       `json:"name_prefix,omitempty"`
	Deduplicate   bool         `json:"deduplicate"`
	AutoTagRegion bool         `json:"auto_tag_region"`
	SortByName    bool         `json:"sort_by_name"`
}

var regionKeywords = []struct {
	Tag      string
	Keywords []string
}{
	{"HK", []string{"HK", "HONG KONG", "香港"}},
	{"JP", []string{"JP", "JAPAN", "TOKYO", "OSAKA", "日本", "东京"}},
	{"SG", []string{"SG", "SINGAPORE", "新加坡"}},
	{"US", []string{"US", "USA", "AMERICA", "美国"}},
	{"TW", []string{"TW", "TAIWAN", "台湾"}},
	{"DE", []string{"DE", "GERMANY", "德国"}},
	{"UK", []string{"UK", "LONDON", "英国"}},
}

// ApplyOperators runs deterministic filter, rename, dedup, region-tagging, and sort steps.
func ApplyOperators(nodes []NodeIR, cfg OperatorConfig) ([]NodeIR, error) {
	var incRe, excRe *regexp.Regexp
	var err error
	if cfg.IncludeRegex != "" {
		if incRe, err = regexp.Compile(cfg.IncludeRegex); err != nil {
			return nil, fmt.Errorf("invalid include_regex: %w", err)
		}
	}
	if cfg.ExcludeRegex != "" {
		if excRe, err = regexp.Compile(cfg.ExcludeRegex); err != nil {
			return nil, fmt.Errorf("invalid exclude_regex: %w", err)
		}
	}

	seen := make(map[string]bool)
	out := make([]NodeIR, 0, len(nodes))
	for _, n := range nodes {
		if incRe != nil && !incRe.MatchString(n.Name) {
			continue
		}
		if excRe != nil && excRe.MatchString(n.Name) {
			continue
		}
		for _, rr := range cfg.RenameRules {
			if rr.Find != "" {
				n.Name = strings.ReplaceAll(n.Name, rr.Find, rr.Replace)
			}
		}
		if cfg.NamePrefix != "" {
			n.Name = cfg.NamePrefix + n.Name
		}
		n.ComputeID()
		if cfg.Deduplicate {
			if seen[n.ID] {
				continue
			}
			seen[n.ID] = true
		}
		if cfg.AutoTagRegion {
			upper := strings.ToUpper(n.Name)
			for _, rk := range regionKeywords {
				matched := false
				for _, kw := range rk.Keywords {
					if strings.Contains(upper, kw) {
						matched = true
						break
					}
				}
				if matched {
					n.Tags = append(n.Tags, rk.Tag)
					break
				}
			}
		}
		out = append(out, n)
	}

	if cfg.SortByName {
		sort.Slice(out, func(i, j int) bool {
			if out[i].Name == out[j].Name {
				return out[i].ID < out[j].ID
			}
			return out[i].Name < out[j].Name
		})
	}

	// Ensure unique outbound tags for sing-box.
	nameCount := make(map[string]int)
	for i := range out {
		base := out[i].Name
		nameCount[base]++
		if nameCount[base] > 1 {
			out[i].Name = fmt.Sprintf("%s #%d", base, nameCount[base])
		}
	}
	return out, nil
}
