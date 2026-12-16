package omnia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

// SingBoxProcessStatus reflects the real managed sing-box process state (PRO-02).
type SingBoxProcessStatus struct {
	BinaryPath    string `json:"binary_path"`
	BinaryPresent bool   `json:"binary_present"`
	Running       bool   `json:"running"`
	PID           int    `json:"pid,omitempty"`
	State         string `json:"state"` // RUNNING | STOPPED | BINARY_NOT_INSTALLED | FAILED
	ConfigPath    string `json:"config_path,omitempty"`
	TUNPresent    bool   `json:"tun_present"`
	ClashAPIReady bool   `json:"clash_api_ready"`
	LastError     string `json:"last_error,omitempty"`
	StartedAtUTC  string `json:"started_at_utc,omitempty"`
}

// SingBoxSupervisor manages the real sing-box child process lifecycle.
type SingBoxSupervisor struct {
	mu           sync.Mutex
	binPath      string
	cmd          *exec.Cmd
	running      bool
	pid          int
	cfgPath      string
	lastErr      string
	startedAtUTC string
}

func NewSingBoxSupervisor(binPath string) *SingBoxSupervisor {
	return &SingBoxSupervisor{binPath: binPath}
}

func (s *SingBoxSupervisor) resolveBin() string {
	s.mu.Lock()
	b := s.binPath
	s.mu.Unlock()
	if b != "" {
		if _, err := os.Stat(b); err == nil {
			return b
		}
	}
	if p, err := exec.LookPath("sing-box"); err == nil {
		return p
	}
	return b
}

func (s *SingBoxSupervisor) Start(ctx context.Context, cfgPath string) error {
	bin := s.resolveBin()
	if bin == "" {
		return errors.New("sing-box binary not installed (install sing-box stable/beta package first)")
	}
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("sing-box binary %q not found: %w", bin, err)
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return fmt.Errorf("read active profile config: %w", err)
	}
	if err := CheckWithSingBox(ctx, bin, raw); err != nil {
		return fmt.Errorf("sing-box preflight check failed: %w", err)
	}

	s.Stop()

	s.mu.Lock()
	defer s.mu.Unlock()
	cmd := exec.Command(bin, "run", "-c", cfgPath)
	if err := cmd.Start(); err != nil {
		s.lastErr = err.Error()
		return fmt.Errorf("start sing-box: %w", err)
	}
	s.cmd = cmd
	s.running = true
	s.pid = cmd.Process.Pid
	s.cfgPath = cfgPath
	s.lastErr = ""
	s.startedAtUTC = time.Now().UTC().Format(time.RFC3339)

	go func(c *exec.Cmd) {
		err := c.Wait()
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.cmd == c {
			s.running = false
			s.pid = 0
			if err != nil {
				s.lastErr = err.Error()
			}
		}
	}(cmd)
	return nil
}

func (s *SingBoxSupervisor) Stop() {
	s.mu.Lock()
	cmd := s.cmd
	s.running = false
	s.pid = 0
	s.cmd = nil
	s.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM)
	}
}

func (s *SingBoxSupervisor) Status() SingBoxProcessStatus {
	bin := s.resolveBin()
	binPresent := false
	if bin != "" {
		if _, err := os.Stat(bin); err == nil {
			binPresent = true
		}
	}
	tunPresent := false
	if ifaces, err := net.Interfaces(); err == nil {
		for _, iface := range ifaces {
			if iface.Name == "tun0" || strings.HasPrefix(iface.Name, "sing") {
				tunPresent = true
				break
			}
		}
	}
	clashReady := false
	if conn, err := net.DialTimeout("tcp", "127.0.0.1:9090", 300*time.Millisecond); err == nil {
		clashReady = true
		_ = conn.Close()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	state := "STOPPED"
	if !binPresent {
		state = "BINARY_NOT_INSTALLED"
	} else if s.running {
		state = "RUNNING"
	} else if s.lastErr != "" {
		state = "FAILED"
	}
	return SingBoxProcessStatus{
		BinaryPath:    bin,
		BinaryPresent: binPresent,
		Running:       s.running,
		PID:           s.pid,
		State:         state,
		ConfigPath:    s.cfgPath,
		TUNPresent:    tunPresent,
		ClashAPIReady: clashReady,
		LastError:     s.lastErr,
		StartedAtUTC:  s.startedAtUTC,
	}
}

// SubscriptionRecord persists PRO-03 remote subscription sources.
type SubscriptionRecord struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	URL              string `json:"url"`
	OutboundMode     string `json:"outbound_mode"` // direct_wan | strict_proxy
	Enabled          bool   `json:"enabled"`
	DedicatedDNSMode string `json:"dedicated_dns_mode,omitempty"` // none | profile_dns | dedicated
	DedicatedDNSAddr string `json:"dedicated_dns_addr,omitempty"`
	NodeCount        int    `json:"node_count"`
	LastSyncUTC      string `json:"last_sync_utc,omitempty"`
	LastError        string `json:"last_error,omitempty"`
}

// SubscriptionPolicy holds PRO-03 global conversion & filtering options (from Omnia 78ad086).
type SubscriptionPolicy struct {
	BannedKeywords []string          `json:"banned_keywords"`
	RegionKeywords map[string]string `json:"region_keywords"`
	RateFilterMax  float64           `json:"rate_filter_max"`
	Deduplicate    bool              `json:"deduplicate"`
	MainPoolTag    string            `json:"main_pool_tag"`
}

// DashboardConfig models PRO-02 / PRO-10 Clash API & Dashboard settings (dashboard.json).
type DashboardConfig struct {
	Enabled    bool   `json:"enabled"`
	Listen     string `json:"listen"`
	ListenPort int    `json:"listen_port"`
	Secret     string `json:"secret,omitempty"`
	UI         string `json:"ui"` // metacubexd | yacd
}

// RuleSetPolicy models PRO-07 ruleset sync policy (ruleset-policy.json).
type RuleSetPolicy struct {
	Mode                 string `json:"mode"`           // remote | local
	FetchStrategy        string `json:"fetch_strategy"` // direct_wan | strict_proxy
	AutoUpdate           bool   `json:"auto_update"`
	AutoApplyAfterUpdate bool   `json:"auto_apply_after_update"`
	UpdateHour           int    `json:"update_hour"`
}

// PolicyGroupSpec models PRO-05 strategy groups (selector/urltest/direct/block).
type PolicyGroupSpec struct {
	Tag       string   `json:"tag"`
	Type      string   `json:"type"` // selector | urltest | direct | block
	Outbounds []string `json:"outbounds"`
	TestURL   string   `json:"test_url,omitempty"`
	Interval  string   `json:"interval,omitempty"`
}

// ProxyDNSConfig models PRO-08 Omnia internal proxy DNS settings (strictly decoupled from base DNS).
type ProxyDNSConfig struct {
	DomesticDNS           string   `json:"domestic_dns"`
	ProxyDNS              string   `json:"proxy_dns"`
	DefaultDomainResolver string   `json:"default_domain_resolver"`
	FakeIPEnabled         bool     `json:"fakeip_enabled"`
	SniffEnabled          bool     `json:"sniff_enabled"`
	ProfileDNSServers     []string `json:"profile_dns_servers,omitempty"`
}

// OmniaNotifyConfig models PRO-10 Omnia native notifications & scheduler.
type OmniaNotifyConfig struct {
	Enabled             bool   `json:"enabled"`
	OutboundMode        string `json:"outbound_mode"` // direct_wan | strict_proxy
	SubAutoRefreshHours int    `json:"sub_auto_refresh_hours"`
	RuleSetAutoHours    int    `json:"ruleset_auto_hours"`
	TelegramEnabled     bool   `json:"telegram_enabled"`
	TelegramBotToken    string `json:"telegram_bot_token,omitempty"`
	TelegramChatID      string `json:"telegram_chat_id,omitempty"`
}

// ExtraState holds persisted PRO-02..10 configuration inside /var/lib/nexvia/apps/nexproxy (D75/D95).
type ExtraState struct {
	Subscriptions []SubscriptionRecord `json:"subscriptions"`
	SubPolicy     SubscriptionPolicy   `json:"sub_policy"`
	PolicyGroups  []PolicyGroupSpec    `json:"policy_groups"`
	ProxyDNS      ProxyDNSConfig       `json:"proxy_dns"`
	Dashboard     DashboardConfig      `json:"dashboard"`
	RuleSetPolicy RuleSetPolicy        `json:"ruleset_policy"`
	Notify        OmniaNotifyConfig    `json:"notify"`
}

func (s *DataStore) extraPath() string {
	return filepath.Join(s.DataDir, "omnia_extra.json")
}

func (s *DataStore) LoadExtra() ExtraState {
	b, err := os.ReadFile(s.extraPath())
	if err != nil {
		return ExtraState{
			Subscriptions: []SubscriptionRecord{},
			PolicyGroups: []PolicyGroupSpec{
				{Tag: "proxy-select", Type: "selector", Outbounds: []string{"direct"}},
				{Tag: "auto-urltest", Type: "urltest", Outbounds: []string{"direct"}, TestURL: "https://www.gstatic.com/generate_204", Interval: "5m"},
			},
			ProxyDNS: ProxyDNSConfig{
				DomesticDNS:           "127.0.0.1:5353",
				ProxyDNS:              "https://1.1.1.1/dns-query",
				DefaultDomainResolver: "base_dns",
				FakeIPEnabled:         false,
				SniffEnabled:          true,
			},
			Notify: OmniaNotifyConfig{
				Enabled:             true,
				OutboundMode:        "direct_wan",
				SubAutoRefreshHours: 24,
				RuleSetAutoHours:    168,
			},
		}
	}
	var st ExtraState
	if err := json.Unmarshal(b, &st); err != nil {
		return ExtraState{Subscriptions: []SubscriptionRecord{}, PolicyGroups: []PolicyGroupSpec{}}
	}
	if st.Subscriptions == nil {
		st.Subscriptions = []SubscriptionRecord{}
	}
	if st.PolicyGroups == nil {
		st.PolicyGroups = []PolicyGroupSpec{}
	}
	return st
}

func (s *DataStore) SaveExtra(st ExtraState) error {
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(s.extraPath(), b, 0o600)
}

// FetchRemoteURL fetches a remote subscription or ruleset with bounded size & timeout (PRO-03/07).
func FetchRemoteURL(ctx context.Context, rawURL string, outboundMode string, proxyURL string) ([]byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid remote URL %q (must be http/https)", rawURL)
	}
	tr := &http.Transport{
		DialContext: (&net.Dialer{Timeout: 8 * time.Second}).DialContext,
	}
	if outboundMode == "strict_proxy" {
		if proxyURL == "" {
			return nil, errors.New("strict_proxy outbound configured but no local proxy endpoint available (zero direct leak)")
		}
		pu, err := url.Parse(proxyURL)
		if err != nil {
			return nil, fmt.Errorf("invalid proxy url: %w", err)
		}
		tr.Proxy = http.ProxyURL(pu)
	}
	client := &http.Client{Transport: tr, Timeout: 15 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Nexvia-Omnia/"+OmniaVersion)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("remote HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
}
