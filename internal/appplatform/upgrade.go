package appplatform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// AppUpgradeRequest triggers a real upgrade for an installed optional app using its externalized
// update source (/etc/nexvia/app_sources.json) and strict updater outbound policy.
type AppUpgradeRequest struct {
	AppID           string `json:"app_id"`
	OutboundMode    string `json:"outbound_mode,omitempty"` // direct_wan | strict_proxy
	ProxyURL        string `json:"proxy_url,omitempty"`
	Preview         bool   `json:"preview,omitempty"`
	ConfirmedSHA256 string `json:"confirmed_sha256,omitempty"`
	StartAfter      *bool  `json:"start_after,omitempty"` // default true
}

// AppUpgradeResult reports the concrete upgrade outcome, artifact hash, and rollback status.
type AppUpgradeResult struct {
	AppID           string                          `json:"app_id"`
	DeployType      string                          `json:"deploy_type"`
	SourceType      string                          `json:"source_type"`
	PreviousVersion string                          `json:"previous_version,omitempty"`
	TargetVersion   string                          `json:"target_version,omitempty"`
	ResolvedURL     string                          `json:"resolved_url,omitempty"`
	ArtifactSHA256  string                          `json:"artifact_sha256,omitempty"`
	TaskID          string                          `json:"task_id,omitempty"`
	Message         string                          `json:"message"`
	CommandLog      []string                        `json:"command_log,omitempty"`
	Images          map[string]ComposeImageIdentity `json:"images,omitempty"`
}

type githubReleasePayload struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// ResolveGitHubReleaseAsset queries a GitHub-compatible Releases API endpoint using the provided
// outbound-isolated HTTP client and resolves the matching asset download URL.
func ResolveGitHubReleaseAsset(ctx context.Context, client *http.Client, apiURL, assetPattern, mirrorPrefix string) (tagName, downloadURL, assetName string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSpace(apiURL), nil)
	if err != nil {
		return "", "", "", fmt.Errorf("build release request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "NexVia-AppUpdater/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return "", "", "", fmt.Errorf("fetch release metadata failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", "", fmt.Errorf("release API returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", "", "", fmt.Errorf("read release metadata: %w", err)
	}
	var payload githubReleasePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", "", "", fmt.Errorf("decode release metadata: %w", err)
	}
	pat := strings.TrimSpace(assetPattern)
	for _, a := range payload.Assets {
		if a.BrowserDownloadURL == "" {
			continue
		}
		matched := pat == ""
		if !matched {
			if ok, _ := filepath.Match(pat, a.Name); ok {
				matched = true
			} else if strings.Contains(a.Name, pat) {
				matched = true
			}
		}
		if matched {
			dl := a.BrowserDownloadURL
			if mp := strings.TrimSpace(mirrorPrefix); mp != "" {
				if !strings.HasSuffix(mp, "/") {
					mp += "/"
				}
				dl = mp + dl
			}
			return strings.TrimSpace(payload.TagName), dl, a.Name, nil
		}
	}
	return "", "", "", fmt.Errorf("no release asset matching %q in %s (tag=%s)", pat, apiURL, payload.TagName)
}

var debPackageNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9+.-]+$`)

func validDebPackageName(name string) bool { return debPackageNamePattern.MatchString(name) }

func resolveOutboundProxy(mode, explicitProxy string) (string, string) {
	m := strings.TrimSpace(mode)
	if m == "" {
		m = "strict_proxy"
	}
	p := strings.TrimSpace(explicitProxy)
	if m == "strict_proxy" && p == "" {
		p = "http://127.0.0.1:7890"
	}
	return m, p
}

// UpgradeFromSource executes a real, fail-closed upgrade for a managed optional app (both Compose
// and native DEB apps) using its externalized UpdateSourceStore config and strict outbound policy.
func (d *HostDriver) UpgradeFromSource(ctx context.Context, store *UpdateSourceStore, req AppUpgradeRequest) (AppUpgradeResult, error) {
	appID := strings.TrimSpace(req.AppID)
	if appID == "" {
		return AppUpgradeResult{}, fmt.Errorf("app_id is required")
	}
	if store == nil {
		store = NewUpdateSourceStore("")
	}
	rec, ok := d.PM.GetApp(appID)
	if !ok {
		return AppUpgradeResult{}, fmt.Errorf("unknown app_id %q", appID)
	}
	src, err := store.Get(appID)
	if err != nil {
		return AppUpgradeResult{}, err
	}
	outboundMode := strings.TrimSpace(req.OutboundMode)
	if outboundMode == "" {
		outboundMode = rec.Manifest.Runtime.OutboundDefaults.Updater
	}
	outboundMode, proxyURL := resolveOutboundProxy(outboundMode, req.ProxyURL)

	res := AppUpgradeResult{
		AppID:           appID,
		DeployType:      rec.Manifest.DeployType,
		SourceType:      src.SourceType,
		PreviousVersion: rec.InstalledVersion,
	}
	if res.PreviousVersion == "" {
		res.PreviousVersion = rec.Manifest.Version
	}

	if rec.Manifest.DeployType == "docker_compose" {
		return d.upgradeComposeApp(ctx, rec, outboundMode, proxyURL, req, res)
	}
	startAfter := true
	if req.StartAfter != nil {
		startAfter = *req.StartAfter
	}
	return d.upgradeNativeDebApp(ctx, rec, src, outboundMode, proxyURL, startAfter, req, res)
}

func (d *HostDriver) upgradeComposeApp(ctx context.Context, rec AppRecord, outboundMode, proxyURL string, req AppUpgradeRequest, res AppUpgradeResult) (AppUpgradeResult, error) {
	if rec.InstallState != InstallInstalled {
		return res, fmt.Errorf("Compose 应用尚未安装")
	}
	cfgDir := d.appConfigDir(rec.Manifest.AppID)
	ymlPath := filepath.Join(cfgDir, "docker-compose.yml")
	rawYAML, err := os.ReadFile(ymlPath)
	if err != nil {
		return res, fmt.Errorf("read installed Compose configuration: %w", err)
	}
	jsonOut, err := d.resolveCompose(ctx, ymlPath, "", true)
	if err != nil {
		return res, err
	}
	rep, err := InspectResolvedComposeJSON([]byte(jsonOut), ComposePolicyOptions{
		AppID: rec.Manifest.AppID, RequirePinnedDigest: false, AllowMutableTag: true,
	})
	if err != nil {
		return res, err
	}
	if !rep.Admitted {
		return res, fmt.Errorf("compose security guard rejected upgrade: %s", strings.Join(rep.Violations, "; "))
	}
	services, err := composeServiceImages(jsonOut)
	if err != nil {
		return res, err
	}
	tmpDir, err := os.MkdirTemp("", "nexvia-upgrade-*")
	if err != nil {
		return res, err
	}
	defer os.RemoveAll(tmpDir)

	plan := &composeUpgradePlan{previous: rec, source: rawYAML, resolved: jsonOut, images: make(map[string]*PulledImageResult), identities: make(map[string]ComposeImageIdentity)}
	pol := OutboundPullPolicy{Mode: outboundMode, ProxyURL: proxyURL}
	names := make([]string, 0, len(services))
	for name := range services {
		names = append(names, name)
	}
	sort.Strings(names)
	bySource := make(map[string]*PulledImageResult)
	for _, name := range names {
		img := services[name]
		pulled := bySource[img]
		if pulled == nil {
			tarPath := filepath.Join(tmpDir, fmt.Sprintf("image-%d.tar", len(bySource)))
			pull := d.pullComposeImage
			if pull == nil {
				pull = pullImageWithOutbound
			}
			pulled, err = pull(ctx, img, pol, tarPath, true)
			if err != nil {
				return res, fmt.Errorf("pull image %s via %s failed (no fallback): %w", img, outboundMode, err)
			}
			bySource[img] = pulled
			res.CommandLog = append(res.CommandLog, fmt.Sprintf("oci pull %s => %s", img, pulled.PinnedRef))
		}
		plan.images[name] = pulled
		plan.identities[name] = ComposeImageIdentity{SourceRef: pulled.ImageRef, ManifestDigest: pulled.ManifestSHA, LocalRef: pulled.LocalRef, ImageID: pulled.ConfigDigest}
	}
	res.Images = plan.identities
	res.SourceType = "compose_yaml"
	rawIdentities, err := json.Marshal(struct {
		ConfigSHA256 string                          `json:"config_sha256"`
		Images       map[string]ComposeImageIdentity `json:"images"`
	}{sha256Hex([]byte(jsonOut)), res.Images})
	if err != nil {
		return res, err
	}
	res.ArtifactSHA256 = sha256Hex(rawIdentities)
	res.TargetVersion = "sha256:" + res.ArtifactSHA256
	if req.Preview {
		res.Message = "已校验全部服务的镜像摘要，请确认后继续"
		return res, nil
	}
	if !strings.EqualFold(strings.TrimSpace(req.ConfirmedSHA256), res.ArtifactSHA256) {
		return res, fmt.Errorf("Compose 镜像摘要尚未确认或已变化，请重新预览")
	}
	instRes, err := d.InstallOrUpgrade(ctx, HostInstallRequest{
		Manifest: &rec.Manifest, ComposeYAML: string(rawYAML),
		OutboundMode: outboundMode, ProxyURL: proxyURL, StartAfter: req.StartAfter,
		AdminRiskConfirmed: true, composeUpgrade: plan,
	})
	res.TaskID = instRes.TaskID
	res.CommandLog = append(res.CommandLog, instRes.CommandLog...)
	if err != nil {
		return res, err
	}
	res.Images = instRes.App.ComposeImages
	res.Message = fmt.Sprintf("Compose 应用 %s 已验证并加载 %d 个服务的镜像", rec.Manifest.DisplayName, len(res.Images))
	return res, nil
}

func (d *HostDriver) upgradeNativeDebApp(ctx context.Context, rec AppRecord, src AppUpdateSource, outboundMode, proxyURL string, startAfter bool, req AppUpgradeRequest, res AppUpgradeResult) (AppUpgradeResult, error) {
	switch src.SourceType {
	case "offline_deb":
		return res, fmt.Errorf("当前更新来源为离线安装包，请在「部署配置 → 安装与更新来源」中上传新版 .deb 执行升级")

	case "apt":
		if req.Preview {
			return res, fmt.Errorf("APT 更新由签名仓库验证，不支持 DEB 预览")
		}
		pkg := strings.TrimSpace(src.APTPackage)
		if pkg == "" && rec.Manifest.Deb != nil {
			pkg = rec.Manifest.Deb.PackageName
		}
		if rec.Manifest.Deb == nil || pkg == "" || pkg != rec.Manifest.Deb.PackageName || ProtectedCorePackages[pkg] || !validDebPackageName(pkg) {
			return res, fmt.Errorf("APT 包必须与已登记组件包身份相同")
		}
		aptArgs := []string{"-o", "Dpkg::Options::=--force-confold"}
		if outboundMode == "strict_proxy" {
			if _, _, err := BuildIsolatedHTTPClient(OutboundPullPolicy{Mode: outboundMode, ProxyURL: proxyURL}, 5*time.Second); err != nil {
				return res, fmt.Errorf("strict_proxy unavailable for apt upgrade: %w", err)
			}
			aptArgs = append(aptArgs,
				fmt.Sprintf("-oAcquire::http::Proxy=%s", proxyURL),
				fmt.Sprintf("-oAcquire::https::Proxy=%s", proxyURL),
			)
		}
		updOut, err := d.Runner.Run(ctx, "apt-get", append(append([]string{}, aptArgs...), "update")...)
		res.CommandLog = append(res.CommandLog, "apt-get update => "+truncateLog(updOut))
		if err != nil {
			return res, fmt.Errorf("apt-get update failed: %v", err)
		}
		instOut, err := d.Runner.Run(ctx, "apt-get", append(append([]string{}, aptArgs...), "install", "-y", "--only-upgrade", pkg)...)
		res.CommandLog = append(res.CommandLog, fmt.Sprintf("apt-get install --only-upgrade %s => %s", pkg, truncateLog(instOut)))
		if err != nil {
			return res, fmt.Errorf("apt-get upgrade %s failed: %v", pkg, err)
		}
		verOut, _ := d.Runner.Run(ctx, "dpkg-query", "-W", "-f=${Version}", pkg)
		res.TargetVersion = strings.TrimSpace(verOut)
		res.Message = fmt.Sprintf("已通过系统 APT 源更新 %s（当前版本 %s）", pkg, res.TargetVersion)
		return res, nil

	case "github_release", "custom_url":
		var dlURL, targetVer string
		if src.SourceType == "github_release" {
			client, _, err := BuildIsolatedHTTPClient(OutboundPullPolicy{Mode: outboundMode, ProxyURL: proxyURL}, 30*time.Second)
			if err != nil {
				return res, fmt.Errorf("build isolated outbound client failed: %w", err)
			}
			tag, urlResolved, assetName, err := ResolveGitHubReleaseAsset(ctx, client, src.ReleaseAPIURL, src.AssetPattern, src.MirrorPrefix)
			if err != nil {
				return res, err
			}
			dlURL = urlResolved
			targetVer = strings.TrimPrefix(tag, "v")
			res.CommandLog = append(res.CommandLog, fmt.Sprintf("release resolved: tag=%s asset=%s", tag, assetName))
		} else {
			dlURL = strings.TrimSpace(src.CustomURL)
			if dlURL == "" {
				return res, fmt.Errorf("custom_url is required")
			}
		}
		res.ResolvedURL = dlURL

		rawBytes, err := d.downloadWithOutboundPolicy(ctx, dlURL, outboundMode, proxyURL)
		if err != nil {
			return res, fmt.Errorf("download upgrade package via %s failed: %w", outboundMode, err)
		}
		sum := sha256.Sum256(rawBytes)
		shaHex := hex.EncodeToString(sum[:])
		res.ArtifactSHA256 = shaHex

		if !strings.HasSuffix(strings.ToLower(strings.Split(dlURL, "?")[0]), ".deb") {
			return res, fmt.Errorf("downloaded artifact (%s, sha256=%s) is not a .deb package; please configure a .deb asset pattern or custom .deb URL", filepath.Base(dlURL), shaHex[:12])
		}

		tmpDir, err := os.MkdirTemp("", "nexvia-deb-upgrade-*")
		if err != nil {
			return res, err
		}
		defer os.RemoveAll(tmpDir)
		debPath := filepath.Join(tmpDir, "upgrade.deb")
		if err := os.WriteFile(debPath, rawBytes, 0o600); err != nil {
			return res, err
		}

		updatedManifest := rec.Manifest
		if targetVer != "" {
			updatedManifest.Version = targetVer
		} else {
			ctrl, err := d.Runner.Run(ctx, "dpkg-deb", "-f", debPath, "Package", "Version", "Architecture")
			if err != nil {
				return res, fmt.Errorf("read DEB version: %w", err)
			}
			for _, line := range strings.Split(ctrl, "\n") {
				if strings.HasPrefix(line, "Version:") {
					updatedManifest.Version = strings.TrimSpace(strings.TrimPrefix(line, "Version:"))
				}
			}
		}
		if _, err := d.inspectStagedDebFailClosed(ctx, &updatedManifest, debPath); err != nil {
			return res, err
		}
		res.TargetVersion = updatedManifest.Version
		if req.Preview {
			res.Message = "已检查 DEB 包身份及内容，请独立核实摘要并确认 root 安装风险"
			return res, nil
		}
		if !strings.EqualFold(strings.TrimSpace(req.ConfirmedSHA256), shaHex) {
			return res, fmt.Errorf("下载包 SHA256 尚未确认或已变化，请重新预览并确认")
		}
		updatedManifest.Artifacts = ArtifactsSpec{
			SourceType: "manual_offline",
			Files:      []ArtifactFile{{Path: filepath.Base(dlURL), SHA256: shaHex}},
			Signature:  SignatureSpec{Scheme: "none"},
		}
		instRes, err := d.InstallOrUpgrade(ctx, HostInstallRequest{
			Manifest:           &updatedManifest,
			DebFilePath:        debPath,
			ExpectedSHA:        req.ConfirmedSHA256,
			ConfirmedSHA256:    req.ConfirmedSHA256,
			AdminRiskConfirmed: true,
			OutboundMode:       outboundMode,
			ProxyURL:           proxyURL,
			StartAfter:         &startAfter,
		})
		res.TaskID = instRes.TaskID
		res.CommandLog = append(res.CommandLog, instRes.CommandLog...)
		if err != nil {
			return res, err
		}
		res.TargetVersion = updatedManifest.Version
		res.Message = fmt.Sprintf("已按 %s 出站完成 %s 升级（SHA256 %s...）", outboundMode, rec.Manifest.DisplayName, shaHex[:12])
		return res, nil

	default:
		return res, fmt.Errorf("unsupported source_type %q for native upgrade", src.SourceType)
	}
}
