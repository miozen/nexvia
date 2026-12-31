package coremgr

import (
	"context"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

// SingBoxSourceConfig stores the externalized, user-editable sing-box core download/update source.
// Official SagerNet GitHub Releases URLs are pre-filled by default so users can change mirrors or
// upstream URLs without modifying NexProxy source code.
type SingBoxSourceConfig struct {
	Channel        string `json:"channel"`         // stable | beta | offline
	SourceType     string `json:"source_type"`     // github_release | custom_url | offline
	ReleaseAPIURL  string `json:"release_api_url"` // default official SagerNet API
	AssetPattern   string `json:"asset_pattern"`   // e.g. sing-box-*-linux-amd64.tar.gz
	CustomURL      string `json:"custom_url,omitempty"`
	MirrorPrefix   string `json:"mirror_prefix,omitempty"`
	UpdaterOutbound string `json:"updater_outbound"` // direct_wan | strict_proxy
	IsDefault      bool   `json:"is_default"`
	UpdatedAtUTC   string `json:"updated_at_utc,omitempty"`
}

// CoreRuntimeSettings stores sing-box TUN & Clash API control-plane parameters independently of other domains.
type CoreRuntimeSettings struct {
	TUNEnabled      bool   `json:"tun_enabled"`
	TUNInterface    string `json:"tun_interface"`
	TUNStack        string `json:"tun_stack"` // system | gvisor | mixed
	TUNIPv4         bool   `json:"tun_ipv4"`
	TUNIPv6         bool   `json:"tun_ipv6"`
	StrictRoute     bool   `json:"strict_route"`
	ClashAPIEnabled bool   `json:"clash_api_enabled"`
	ClashAPIListen  string `json:"clash_api_listen"` // loopback or LAN only, never 0.0.0.0
	ClashAPISecret  string `json:"clash_api_secret,omitempty"`
	ExternalUI      string `json:"external_ui,omitempty"`
}

// DefaultOfficialSingBoxSource returns the official SagerNet sing-box release source for a channel.
func DefaultOfficialSingBoxSource(channel string) SingBoxSourceConfig {
	ch := strings.TrimSpace(channel)
	if ch != "beta" && ch != "offline" {
		ch = "stable"
	}
	apiURL := "https://api.github.com/repos/SagerNet/sing-box/releases/latest"
	if ch == "beta" {
		apiURL = "https://api.github.com/repos/SagerNet/sing-box/releases"
	}
	srcType := "github_release"
	if ch == "offline" {
		srcType = "offline"
	}
	return SingBoxSourceConfig{
		Channel:         ch,
		SourceType:      srcType,
		ReleaseAPIURL:   apiURL,
		AssetPattern:    "sing-box-*-linux-amd64.tar.gz",
		UpdaterOutbound: "strict_proxy",
		IsDefault:       true,
	}
}

// DefaultCoreRuntimeSettings returns safe NexVia defaults for TUN and Clash API control plane.
func DefaultCoreRuntimeSettings() CoreRuntimeSettings {
	return CoreRuntimeSettings{
		TUNEnabled:      true,
		TUNInterface:    "tun0",
		TUNStack:        "mixed",
		TUNIPv4:         true,
		TUNIPv6:         true,
		StrictRoute:     true,
		ClashAPIEnabled: true,
		ClashAPIListen:  "127.0.0.1:9090",
	}
}

// Manager owns sing-box core source configuration, runtime settings, and binary version probing.
type Manager struct {
	Store *storage.DomainStore
}

func NewManager(ds *storage.DomainStore) *Manager {
	return &Manager{Store: ds}
}

func (m *Manager) GetSource() SingBoxSourceConfig {
	cfg := DefaultOfficialSingBoxSource("stable")
	if m.Store != nil {
		if ok, err := m.Store.Load("singbox_source", &cfg); err == nil && ok {
			if cfg.UpdaterOutbound == "" {
				cfg.UpdaterOutbound = "strict_proxy"
			}
			return cfg
		}
	}
	return cfg
}

func ValidateSource(cfg SingBoxSourceConfig) error {
	switch cfg.Channel {
	case "stable", "beta", "offline":
	default:
		return fmt.Errorf("invalid channel %q (allowed: stable, beta, offline)", cfg.Channel)
	}
	switch cfg.SourceType {
	case "github_release", "custom_url", "offline":
	default:
		return fmt.Errorf("invalid source_type %q", cfg.SourceType)
	}
	switch cfg.UpdaterOutbound {
	case "direct_wan", "strict_proxy", "":
	default:
		return fmt.Errorf("invalid updater_outbound %q", cfg.UpdaterOutbound)
	}
	checkURL := func(label, raw string, required bool) error {
		u := strings.TrimSpace(raw)
		if u == "" {
			if required {
				return fmt.Errorf("%s is required", label)
			}
			return nil
		}
		if strings.ContainsAny(u, " \t\r\n") {
			return fmt.Errorf("%s must not contain whitespace", label)
		}
		p, err := url.Parse(u)
		if err != nil || (p.Scheme != "https" && p.Scheme != "http") || p.Host == "" {
			return fmt.Errorf("%s must be a valid http(s) URL", label)
		}
		return nil
	}
	if cfg.SourceType == "github_release" {
		if err := checkURL("release_api_url", cfg.ReleaseAPIURL, true); err != nil {
			return err
		}
	} else if err := checkURL("release_api_url", cfg.ReleaseAPIURL, false); err != nil {
		return err
	}
	if cfg.SourceType == "custom_url" {
		if err := checkURL("custom_url", cfg.CustomURL, true); err != nil {
			return err
		}
	} else if err := checkURL("custom_url", cfg.CustomURL, false); err != nil {
		return err
	}
	return checkURL("mirror_prefix", cfg.MirrorPrefix, false)
}

func (m *Manager) SaveSource(cfg SingBoxSourceConfig) (SingBoxSourceConfig, error) {
	if cfg.UpdaterOutbound == "" {
		cfg.UpdaterOutbound = "strict_proxy"
	}
	if err := ValidateSource(cfg); err != nil {
		return SingBoxSourceConfig{}, err
	}
	cfg.IsDefault = false
	cfg.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	if err := m.Store.Save("singbox_source", cfg); err != nil {
		return SingBoxSourceConfig{}, err
	}
	return cfg, nil
}

func (m *Manager) ResetSource(channel string) (SingBoxSourceConfig, error) {
	def := DefaultOfficialSingBoxSource(channel)
	def.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	if err := m.Store.Save("singbox_source", def); err != nil {
		return SingBoxSourceConfig{}, err
	}
	return def, nil
}

func (m *Manager) GetRuntimeSettings() CoreRuntimeSettings {
	cfg := DefaultCoreRuntimeSettings()
	if m.Store != nil {
		_, _ = m.Store.Load("core_settings", &cfg)
	}
	return cfg
}

func (m *Manager) SaveRuntimeSettings(cfg CoreRuntimeSettings) (CoreRuntimeSettings, error) {
	switch cfg.TUNStack {
	case "system", "gvisor", "mixed":
	default:
		return CoreRuntimeSettings{}, fmt.Errorf("invalid tun_stack %q (allowed: system, gvisor, mixed)", cfg.TUNStack)
	}
	listen := strings.TrimSpace(cfg.ClashAPIListen)
	if cfg.ClashAPIEnabled {
		if listen == "" {
			listen = "127.0.0.1:9090"
		}
		if strings.HasPrefix(listen, "0.0.0.0:") || strings.HasPrefix(listen, "[::]:") || strings.HasPrefix(listen, ":") {
			return CoreRuntimeSettings{}, fmt.Errorf("clash_api_listen must bind loopback or LAN IP only, never wildcard %q", listen)
		}
	}
	cfg.ClashAPIListen = listen
	if strings.TrimSpace(cfg.TUNInterface) == "" {
		cfg.TUNInterface = "tun0"
	}
	if err := m.Store.Save("core_settings", cfg); err != nil {
		return CoreRuntimeSettings{}, err
	}
	return cfg, nil
}

// ProbeSingBoxBinary checks whether a sing-box binary is available and returns its first version line.
func ProbeSingBoxBinary(ctx context.Context, binPath string) (resolvedPath string, version string, found bool) {
	cand := strings.TrimSpace(binPath)
	if cand == "" {
		cand = "sing-box"
	}
	p, err := exec.LookPath(cand)
	if err != nil {
		return "", "", false
	}
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, p, "version").CombinedOutput()
	if err != nil {
		return p, "", true
	}
	firstLine := strings.TrimSpace(strings.Split(string(out), "\n")[0])
	return p, firstLine, true
}
