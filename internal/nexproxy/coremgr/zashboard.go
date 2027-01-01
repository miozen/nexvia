package coremgr

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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
func (m *Manager) ResolveZashboardDir(dataDir string) (dir string, source string) {
	if strings.TrimSpace(dataDir) != "" {
		cand := filepath.Join(dataDir, "zashboard")
		if fi, err := os.Stat(filepath.Join(cand, "index.html")); err == nil && !fi.IsDir() {
			return cand, "data"
		}
	}
	if fi, err := os.Stat(filepath.Join(DefaultSystemZashboardDir, "index.html")); err == nil && !fi.IsDir() {
		return DefaultSystemZashboardDir, "system"
	}
	return "", "none"
}

// GetZashboardStatus checks both dataDir/zashboard and the packaged system directory.
func (m *Manager) GetZashboardStatus(dataDir string) ZashboardStatus {
	ps := m.GetRuntimeSettings()
	dlURL := strings.TrimSpace(ps.DashboardURL)
	if dlURL == "" {
		dlURL = DefaultDashboardURL
	}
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
	if vb, err := os.ReadFile(filepath.Join(dir, ".version")); err == nil && strings.TrimSpace(string(vb)) != "" {
		ver = strings.TrimSpace(string(vb))
	}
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

// InstallZashboardFromZip safely extracts a Zashboard dist zip into dataDir/zashboard.
// It strips a single leading directory (e.g. dist/) when index.html lives inside it,
// rejects zip-slip paths, and swaps the directory atomically.
func (m *Manager) InstallZashboardFromZip(zipBytes []byte, dataDir string) (ZashboardStatus, error) {
	if len(zipBytes) < 32 {
		return ZashboardStatus{}, fmt.Errorf("ZA 面板压缩包内容无效或为空")
	}
	if strings.TrimSpace(dataDir) == "" {
		return ZashboardStatus{}, fmt.Errorf("未指定数据目录")
	}

	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return ZashboardStatus{}, fmt.Errorf("解压 ZA 面板 ZIP 失败: %w", err)
	}

	// Detect optional single top-level folder containing index.html (e.g. "dist/index.html").
	stripPrefix := ""
	hasIndex := false
	for _, f := range zr.File {
		name := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(f.Name)), "./")
		if name == "index.html" {
			hasIndex = true
			stripPrefix = ""
			break
		}
		if strings.HasSuffix(name, "/index.html") && strings.Count(name, "/") == 1 {
			hasIndex = true
			stripPrefix = strings.TrimSuffix(name, "index.html")
		}
	}
	if !hasIndex {
		return ZashboardStatus{}, fmt.Errorf("压缩包中未找到 index.html，请确认上传或下载的是 Zashboard 编译产物包（如 dist-sarasa-only.zip）")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	targetDir := filepath.Join(dataDir, "zashboard")
	stageDir := targetDir + ".staging"
	backupDir := targetDir + ".prev"
	_ = os.RemoveAll(stageDir)
	if err := os.MkdirAll(stageDir, 0o755); err != nil {
		return ZashboardStatus{}, fmt.Errorf("创建暂存目录失败: %w", err)
	}

	const maxTotalBytes int64 = 64 << 20
	var totalWritten int64
	stageClean := filepath.Clean(stageDir) + string(os.PathSeparator)

	for _, f := range zr.File {
		rel := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(f.Name)), "./")
		if stripPrefix != "" {
			if !strings.HasPrefix(rel, stripPrefix) {
				continue
			}
			rel = strings.TrimPrefix(rel, stripPrefix)
		}
		if rel == "" || rel == "." || strings.HasPrefix(rel, "/") || strings.Contains(rel, "..") {
			continue
		}
		destPath := filepath.Join(stageDir, filepath.FromSlash(rel))
		if !strings.HasPrefix(filepath.Clean(destPath), stageClean) {
			_ = os.RemoveAll(stageDir)
			return ZashboardStatus{}, fmt.Errorf("检测到非法压缩包路径: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(destPath, 0o755); err != nil {
				_ = os.RemoveAll(stageDir)
				return ZashboardStatus{}, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
			_ = os.RemoveAll(stageDir)
			return ZashboardStatus{}, err
		}
		rc, err := f.Open()
		if err != nil {
			_ = os.RemoveAll(stageDir)
			return ZashboardStatus{}, err
		}
		limited := io.LimitReader(rc, maxTotalBytes-totalWritten+1)
		data, rErr := io.ReadAll(limited)
		_ = rc.Close()
		if rErr != nil {
			_ = os.RemoveAll(stageDir)
			return ZashboardStatus{}, rErr
		}
		totalWritten += int64(len(data))
		if totalWritten > maxTotalBytes {
			_ = os.RemoveAll(stageDir)
			return ZashboardStatus{}, fmt.Errorf("ZA 面板资源包解压后超过大小限制（64 MB）")
		}
		if err := os.WriteFile(destPath, data, 0o644); err != nil {
			_ = os.RemoveAll(stageDir)
			return ZashboardStatus{}, err
		}
	}

	if fi, err := os.Stat(filepath.Join(stageDir, "index.html")); err != nil || fi.IsDir() {
		_ = os.RemoveAll(stageDir)
		return ZashboardStatus{}, fmt.Errorf("解压校验失败：缺少 index.html")
	}

	_ = os.RemoveAll(backupDir)
	hadPrev := false
	if _, err := os.Stat(targetDir); err == nil {
		if err := os.Rename(targetDir, backupDir); err != nil {
			_ = os.RemoveAll(stageDir)
			return ZashboardStatus{}, fmt.Errorf("备份旧版 ZA 面板失败: %w", err)
		}
		hadPrev = true
	}
	if err := os.Rename(stageDir, targetDir); err != nil {
		if hadPrev {
			_ = os.Rename(backupDir, targetDir)
		}
		_ = os.RemoveAll(stageDir)
		return ZashboardStatus{}, fmt.Errorf("切换新版 ZA 面板失败: %w", err)
	}
	_ = os.RemoveAll(backupDir)

	return m.GetZashboardStatus(dataDir), nil
}

// InstallZashboardOnline downloads the configured Zashboard zip via strict outbound policy and extracts it.
func (m *Manager) InstallZashboardOnline(ctx context.Context, dataDir, explicitProxyURL string) (ZashboardStatus, error) {
	ps := m.GetRuntimeSettings()
	dlURL := strings.TrimSpace(ps.DashboardURL)
	if dlURL == "" {
		dlURL = DefaultDashboardURL
	}
	src := m.GetSource()
	dlURL = applyMirrorPrefix(dlURL, src.MirrorPrefix)

	client, err := m.buildSourceClient(src, explicitProxyURL, 90*time.Second)
	if err != nil {
		return ZashboardStatus{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, dlURL, nil)
	if err != nil {
		return ZashboardStatus{}, err
	}
	req.Header.Set("User-Agent", "NexProxy/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return ZashboardStatus{}, fmt.Errorf("下载 ZA 面板资源包失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ZashboardStatus{}, fmt.Errorf("下载 ZA 面板返回 HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 48<<20))
	if err != nil || len(raw) == 0 {
		return ZashboardStatus{}, fmt.Errorf("ZA 面板资源包内容为空")
	}
	return m.InstallZashboardFromZip(raw, dataDir)
}
