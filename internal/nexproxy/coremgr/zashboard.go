package coremgr

import (
	"os"
	"path/filepath"
	"time"
)

// DefaultSystemZashboardDir is the packaged read-only fallback shipped with nexproxy.deb.
const DefaultSystemZashboardDir = "/usr/share/nexproxy/zashboard"

// ZashboardStatus reports installation state of the bundled/downloaded Zashboard UI assets.
type ZashboardStatus struct {
	Installed   bool   `json:"installed"`
	Dir         string `json:"dir,omitempty"`
	Source      string `json:"source,omitempty"` // data | system | none
	Version     string `json:"version,omitempty"`
	DownloadURL string `json:"download_url"`
	AssetCount  int    `json:"asset_count"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

func countDirFiles(dir string) (int, time.Time) {
	count := 0
	var newest time.Time
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		count++
		if fi, sErr := d.Info(); sErr == nil && fi.ModTime().After(newest) {
			newest = fi.ModTime()
		}
		return nil
	})
	return count, newest
}

// ResolveZashboardDir returns the active directory containing Zashboard's index.html, if any.
func (m *Manager) ResolveZashboardDir(_ string) (dir string, source string) {
	if fi, err := os.Stat(filepath.Join(DefaultSystemZashboardDir, "index.html")); err == nil && fi.Mode().IsRegular() {
		return DefaultSystemZashboardDir, "system"
	}
	return "", "none"
}

// GetZashboardStatus checks the fixed packaged system directory.
func (m *Manager) GetZashboardStatus(dataDir string) ZashboardStatus {
	dlURL := DefaultDashboardURL
	dir, src := m.ResolveZashboardDir(dataDir)
	if dir == "" {
		return ZashboardStatus{
			Installed:   false,
			Source:      "none",
			DownloadURL: dlURL,
		}
	}
	cnt, newest := countDirFiles(dir)
	ver := "v3.22.0"
	st := ZashboardStatus{
		Installed:   true,
		Dir:         dir,
		Source:      src,
		Version:     ver,
		DownloadURL: dlURL,
		AssetCount:  cnt,
	}
	if !newest.IsZero() {
		st.UpdatedAt = newest.UTC().Format(time.RFC3339)
	}
	return st
}
