package appplatform

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

const DefaultAppSourcesPath = "/etc/nexvia/app_sources.json"

// AppUpdateSource defines an externalized, user-editable install/update source for an optional app.
// Official upstream URLs are seeded into /etc/nexvia/app_sources.json by default so users can change
// mirrors or upstream URLs in UI/config without modifying NexVia source code.
type AppUpdateSource struct {
	AppID         string `json:"app_id"`
	SourceType    string `json:"source_type"` // github_release | custom_url | apt | offline_deb | compose_yaml
	ReleaseAPIURL string `json:"release_api_url,omitempty"`
	AssetPattern  string `json:"asset_pattern,omitempty"`
	CustomURL     string `json:"custom_url,omitempty"`
	MirrorPrefix  string `json:"mirror_prefix,omitempty"`
	APTPackage    string `json:"apt_package,omitempty"`
	Notes         string `json:"notes,omitempty"`
	IsDefault     bool   `json:"is_default"`
	UpdatedAtUTC  string `json:"updated_at_utc,omitempty"`
}

// DefaultOfficialAppSources returns the initial official upstream source definitions used to seed
// the external /etc/nexvia/app_sources.json file when no user override exists yet.
func DefaultOfficialAppSources() map[string]AppUpdateSource {
	return map[string]AppUpdateSource{
		"cloudflared": {
			AppID:         "cloudflared",
			SourceType:    "github_release",
			ReleaseAPIURL: "https://api.github.com/repos/cloudflare/cloudflared/releases/latest",
			AssetPattern:  "cloudflared-linux-amd64.deb",
			APTPackage:    "cloudflared",
			Notes:         "默认指向 Cloudflare 官方 GitHub Releases；若上游变更或需自建镜像，可直接修改地址而无需改动代码。",
			IsDefault:     true,
		},
		"ddns": {
			AppID:      "ddns",
			SourceType: "compose_yaml",
			Notes:      "镜像与标签由 Compose YAML 唯一管理，默认使用官方 jeessy/ddns-go:latest。",
			IsDefault:  true,
		},
		"paopaodns": {
			AppID:      "paopaodns",
			SourceType: "compose_yaml",
			Notes:      "镜像与标签由 Compose YAML 唯一管理，默认使用 sliamb/paopaodns:latest。",
			IsDefault:  true,
		},
		"substore": {
			AppID:      "substore",
			SourceType: "compose_yaml",
			Notes:      "镜像与标签由 Compose YAML 唯一管理，默认使用 xream/sub-store:http-meta。",
			IsDefault:  true,
		},
	}
}

// UpdateSourceStore manages persistent, user-editable app update sources on disk.
type UpdateSourceStore struct {
	Path string
}

func NewUpdateSourceStore(path string) *UpdateSourceStore {
	if strings.TrimSpace(path) == "" {
		path = DefaultAppSourcesPath
	}
	return &UpdateSourceStore{Path: path}
}

var updateSourcesMu sync.Mutex

func (s *UpdateSourceStore) LoadAll() (map[string]AppUpdateSource, error) {
	updateSourcesMu.Lock()
	defer updateSourcesMu.Unlock()
	return s.loadAllUnlocked()
}

func (s *UpdateSourceStore) loadAllUnlocked() (map[string]AppUpdateSource, error) {
	out := DefaultOfficialAppSources()
	raw, err := os.ReadFile(s.Path)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	var persisted map[string]AppUpdateSource
	if err := json.Unmarshal(raw, &persisted); err != nil {
		return nil, fmt.Errorf("invalid app source document: %w", err)
	}
	if persisted == nil {
		return nil, fmt.Errorf("invalid null app source document")
	}
	for id, src := range persisted {
		if strings.TrimSpace(id) == "" {
			continue
		}
		if src.AppID == "" {
			src.AppID = id
		}
		out[id] = src
	}
	return out, nil
}

func (s *UpdateSourceStore) Get(appID string) (AppUpdateSource, error) {
	id := strings.TrimSpace(appID)
	all, err := s.LoadAll()
	if err != nil {
		return AppUpdateSource{}, err
	}
	if src, ok := all[id]; ok {
		return src, nil
	}
	return AppUpdateSource{
		AppID:      id,
		SourceType: "custom_url",
		Notes:      "自定义更新来源，可填写直链、Release API 或选择离线上传升级。",
		IsDefault:  true,
	}, nil
}

func ValidateUpdateSource(src AppUpdateSource) error {
	id := strings.TrimSpace(src.AppID)
	if id == "" || strings.ContainsAny(id, " /\\;\"'") {
		return fmt.Errorf("invalid app_id")
	}
	switch src.SourceType {
	case "github_release", "custom_url", "apt", "offline_deb", "compose_yaml":
	default:
		return fmt.Errorf("unsupported source_type %q", src.SourceType)
	}
	checkURL := func(label, u string, required bool) error {
		u = strings.TrimSpace(u)
		if u == "" {
			if required {
				return fmt.Errorf("%s is required", label)
			}
			return nil
		}
		if strings.ContainsAny(u, " \t\r\n") {
			return fmt.Errorf("%s must not contain whitespace", label)
		}
		parsed, err := url.Parse(u)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			return fmt.Errorf("%s must be a valid http(s) URL", label)
		}
		return nil
	}
	if src.SourceType == "github_release" {
		if err := checkURL("release_api_url", src.ReleaseAPIURL, true); err != nil {
			return err
		}
	} else if err := checkURL("release_api_url", src.ReleaseAPIURL, false); err != nil {
		return err
	}
	if src.SourceType == "custom_url" {
		if err := checkURL("custom_url", src.CustomURL, true); err != nil {
			return err
		}
	} else if err := checkURL("custom_url", src.CustomURL, false); err != nil {
		return err
	}
	if err := checkURL("mirror_prefix", src.MirrorPrefix, false); err != nil {
		return err
	}
	if src.SourceType == "apt" {
		pkg := strings.TrimSpace(src.APTPackage)
		if !validDebPackageName(pkg) {
			return fmt.Errorf("apt_package must be a valid Debian package name")
		}
	}
	return nil
}

func (s *UpdateSourceStore) Save(src AppUpdateSource) (AppUpdateSource, error) {
	src.AppID = strings.TrimSpace(src.AppID)
	src.ReleaseAPIURL = strings.TrimSpace(src.ReleaseAPIURL)
	src.AssetPattern = strings.TrimSpace(src.AssetPattern)
	src.CustomURL = strings.TrimSpace(src.CustomURL)
	src.MirrorPrefix = strings.TrimSpace(src.MirrorPrefix)
	src.APTPackage = strings.TrimSpace(src.APTPackage)
	if err := ValidateUpdateSource(src); err != nil {
		return AppUpdateSource{}, err
	}
	src.IsDefault = false
	src.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)

	updateSourcesMu.Lock()
	defer updateSourcesMu.Unlock()
	all, err := s.loadAllUnlocked()
	if err != nil {
		return AppUpdateSource{}, err
	}
	all[src.AppID] = src
	if err := s.writeAll(all); err != nil {
		return AppUpdateSource{}, err
	}
	return src, nil
}

func (s *UpdateSourceStore) ResetToDefault(appID string) (AppUpdateSource, error) {
	id := strings.TrimSpace(appID)
	defaults := DefaultOfficialAppSources()
	def, ok := defaults[id]
	if !ok {
		def = AppUpdateSource{
			AppID:      id,
			SourceType: "custom_url",
			IsDefault:  true,
		}
	}
	def.IsDefault = true
	def.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	updateSourcesMu.Lock()
	defer updateSourcesMu.Unlock()
	all, err := s.loadAllUnlocked()
	if err != nil {
		return AppUpdateSource{}, err
	}
	all[id] = def
	if err := s.writeAll(all); err != nil {
		return AppUpdateSource{}, err
	}
	return def, nil
}

func (s *UpdateSourceStore) writeAll(all map[string]AppUpdateSource) error {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(s.Path, append(b, '\n'), 0o600)
}
