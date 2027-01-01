package convert

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// OperatorSpec defines one ordered transformation step in NexProxy's native conversion pipeline.
type OperatorSpec struct {
	Type       string              `json:"type"`              // regex_filter | type_filter | regex_rename | flag | quick_setting | handle_duplicate | sort
	Enabled    *bool               `json:"enabled,omitempty"` // nil => enabled
	Pattern    string              `json:"pattern,omitempty"`
	Replace    string              `json:"replace,omitempty"`
	Inverse    bool                `json:"inverse,omitempty"`
	Mode       string              `json:"mode,omitempty"`   // add|remove (flag), delete|rename (dedup), asc|desc|region (sort)
	Values     []string            `json:"values,omitempty"` // protocol types or region priority keywords
	Logic      string              `json:"logic,omitempty"`
	Conditions []OperatorCondition `json:"conditions,omitempty"`
	Params     map[string]string   `json:"params,omitempty"` // quick_setting key/values
}

type OperatorCondition struct {
	Field string `json:"field"`
	Op    string `json:"op,omitempty"`
	Value any    `json:"value,omitempty"`
}

func ValidateOperators(ops []OperatorSpec) error {
	for _, op := range ops {
		if !op.isEnabled() {
			continue
		}
		switch op.Type {
		case "regex_filter", "regex_rename":
			if _, err := compilePattern(op.Pattern); err != nil {
				return err
			}
		case "conditional_filter":
			if op.Logic != "" && op.Logic != "AND" && op.Logic != "OR" {
				return fmt.Errorf("invalid conditional filter logic")
			}
			for _, c := range op.Conditions {
				if c.Field == "" {
					return fmt.Errorf("missing conditional filter field")
				}
				switch c.Op {
				case "", "EQUALS", "NOT_EQUALS", "EXISTS", "NOT_EXISTS", "CONTAINS", "NOT_CONTAINS", "IN":
				default:
					return fmt.Errorf("unsupported condition operator %q", c.Op)
				}
			}
		case "type_filter", "flag", "quick_setting", "handle_duplicate", "sort":
		default:
			return fmt.Errorf("unsupported subscription operator %q", op.Type)
		}
	}
	return nil
}

func matchCondition(n NodeIR, c OperatorCondition) bool {
	actual := any(nil)
	switch c.Field {
	case "name", "tag":
		actual = n.Name
	case "type":
		actual = n.Type
	case "server":
		actual = n.Server
	case "port", "server_port":
		actual = n.Port
	case "id":
		actual = n.ID
	case "source":
		actual = n.Source
	default:
		if value, ok := n.Params[c.Field]; ok {
			actual = value
		}
	}
	text, isString := actual.(string)
	equals := fmt.Sprint(actual) == fmt.Sprint(c.Value)
	switch c.Op {
	case "EXISTS":
		return actual != nil && actual != ""
	case "NOT_EXISTS":
		return actual == nil || actual == ""
	case "", "EQUALS":
		return equals
	case "NOT_EQUALS":
		return !equals
	case "CONTAINS":
		return isString && strings.Contains(text, fmt.Sprint(c.Value))
	case "NOT_CONTAINS":
		return !isString || !strings.Contains(text, fmt.Sprint(c.Value))
	case "IN":
		if values, ok := c.Value.([]any); ok {
			for _, v := range values {
				if fmt.Sprint(v) == fmt.Sprint(actual) {
					return true
				}
			}
		}
		if values, ok := c.Value.([]string); ok {
			for _, v := range values {
				if v == fmt.Sprint(actual) {
					return true
				}
			}
		}
	}
	return false
}

func (o OperatorSpec) isEnabled() bool {
	return o.Enabled == nil || *o.Enabled
}

func compilePattern(pat string) (*regexp.Regexp, error) {
	p := strings.TrimSpace(pat)
	if p == "" {
		return nil, fmt.Errorf("empty pattern")
	}
	if strings.HasPrefix(p, "/") {
		if last := strings.LastIndex(p, "/"); last > 0 {
			body := p[1:last]
			flags := p[last+1:]
			if strings.Contains(flags, "i") {
				body = "(?i)" + body
			}
			return regexp.Compile(body)
		}
	}
	return regexp.Compile(p)
}

var regionFlags = []struct {
	flag     string
	keywords []string
}{
	{"🇭🇰", []string{"香港", "hong kong", "hongkong", "hk"}},
	{"🇹🇼", []string{"台湾", "台灣", "taiwan", "tw"}},
	{"🇯🇵", []string{"日本", "东京", "大阪", "japan", "tokyo", "osaka", "jp"}},
	{"🇸🇬", []string{"新加坡", "狮城", "singapore", "sg"}},
	{"🇺🇸", []string{"美国", "洛杉矶", "硅谷", "西雅图", "united states", "usa", "us"}},
	{"🇰🇷", []string{"韩国", "首尔", "korea", "seoul", "kr"}},
	{"🇬🇧", []string{"英国", "伦敦", "united kingdom", "london", "uk"}},
	{"🇩🇪", []string{"德国", "法兰克福", "germany", "frankfurt", "de"}},
	{"🇫🇷", []string{"法国", "巴黎", "france", "paris", "fr"}},
	{"🇳🇱", []string{"荷兰", "阿姆斯特丹", "netherlands", "nl"}},
	{"🇨🇦", []string{"加拿大", "canada", "ca"}},
	{"🇦🇺", []string{"澳大利亚", "澳洲", "悉尼", "australia", "au"}},
}

func addRegionalFlag(name string) string {
	for _, rf := range regionFlags {
		if strings.HasPrefix(name, rf.flag) {
			return name
		}
	}
	low := strings.ToLower(name)
	for _, rf := range regionFlags {
		for _, kw := range rf.keywords {
			if strings.Contains(low, kw) {
				return rf.flag + " " + name
			}
		}
	}
	return name
}

func removeRegionalFlags(name string) string {
	out := name
	for _, rf := range regionFlags {
		out = strings.ReplaceAll(out, rf.flag, "")
	}
	return strings.TrimSpace(out)
}

// ApplyOperators executes an ordered list of operators on a copy of nodes (pure function).
func ApplyOperators(input []NodeIR, ops []OperatorSpec) []NodeIR {
	nodes := make([]NodeIR, len(input))
	for i, n := range input {
		cp := n
		cp.Params = make(map[string]string, len(n.Params))
		for k, v := range n.Params {
			cp.Params[k] = v
		}
		nodes[i] = cp
	}

	for _, op := range ops {
		if !op.isEnabled() {
			continue
		}
		switch op.Type {
		case "regex_filter":
			re, err := compilePattern(op.Pattern)
			if err != nil {
				continue
			}
			var next []NodeIR
			for _, n := range nodes {
				matched := re.MatchString(n.Name)
				if (matched && !op.Inverse) || (!matched && op.Inverse) {
					next = append(next, n)
				}
			}
			nodes = next

		case "type_filter":
			allow := map[string]bool{}
			for _, v := range op.Values {
				allow[strings.ToLower(strings.TrimSpace(v))] = true
			}
			if len(allow) == 0 {
				continue
			}
			var next []NodeIR
			for _, n := range nodes {
				inSet := allow[strings.ToLower(n.Type)]
				if (inSet && !op.Inverse) || (!inSet && op.Inverse) {
					next = append(next, n)
				}
			}
			nodes = next

		case "conditional_filter":
			if len(op.Conditions) == 0 {
				continue
			}
			var next []NodeIR
			for _, n := range nodes {
				passed := op.Logic != "OR"
				for _, c := range op.Conditions {
					matched := matchCondition(n, c)
					if op.Logic == "OR" && matched {
						passed = true
						break
					}
					if op.Logic != "OR" && !matched {
						passed = false
						break
					}
				}
				if passed != op.Inverse {
					next = append(next, n)
				}
			}
			nodes = next

		case "regex_rename":
			re, err := compilePattern(op.Pattern)
			if err != nil {
				continue
			}
			for i := range nodes {
				nodes[i].Name = strings.TrimSpace(re.ReplaceAllString(nodes[i].Name, op.Replace))
			}

		case "flag":
			for i := range nodes {
				if op.Mode == "remove" {
					nodes[i].Name = removeRegionalFlags(nodes[i].Name)
				} else {
					nodes[i].Name = addRegionalFlag(nodes[i].Name)
				}
			}

		case "quick_setting":
			for i := range nodes {
				for k, v := range op.Params {
					nodes[i].Params[k] = v
				}
			}

		case "handle_duplicate":
			seen := map[string]int{}
			var next []NodeIR
			for _, n := range nodes {
				seen[n.Name]++
				if seen[n.Name] == 1 {
					next = append(next, n)
					continue
				}
				if op.Mode == "delete" {
					continue
				}
				n.Name = fmt.Sprintf("%s %02d", n.Name, seen[n.Name])
				next = append(next, n)
			}
			nodes = next

		case "sort":
			switch op.Mode {
			case "desc":
				sort.SliceStable(nodes, func(i, j int) bool { return nodes[i].Name > nodes[j].Name })
			case "region":
				rank := func(name string) int {
					low := strings.ToLower(name)
					for idx, kw := range op.Values {
						if kw != "" && strings.Contains(low, strings.ToLower(kw)) {
							return idx
						}
					}
					return len(op.Values) + 1
				}
				sort.SliceStable(nodes, func(i, j int) bool {
					ri, rj := rank(nodes[i].Name), rank(nodes[j].Name)
					if ri != rj {
						return ri < rj
					}
					return nodes[i].Name < nodes[j].Name
				})
			default:
				sort.SliceStable(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })
			}
		}
	}
	return nodes
}
