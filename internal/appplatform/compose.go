package appplatform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

// ComposeConfigMode enforces Single Source of Truth (R04):
// template_params -> template YAML read-only, params.json renders .env;
// custom_yaml     -> full docker-compose.yml is sole source, form read-only.
type ComposeConfigMode string

const (
	ComposeModeTemplateParams ComposeConfigMode = "template_params"
	ComposeModeCustomYAML     ComposeConfigMode = "custom_yaml"
)

// CoreReservedPorts are NexVia base router ports that NO Compose app may bind.
var CoreReservedPorts = map[int]string{
	22:   "SSH management",
	53:   "NexVia base DNS",
	67:   "DHCPv4 server",
	68:   "DHCPv4 client",
	80:   "HTTP redirect/management",
	443:  "NexVia HTTPS management",
	547:  "DHCPv6 server",
	5335: "NexVia unbound base resolver",
	5354: "NexVia dnsdist dispatcher",
}

// DangerousLinuxCaps are high-privilege capabilities blocked by default in Compose.
var DangerousLinuxCaps = map[string]bool{
	"ALL":          true,
	"SYS_ADMIN":    true,
	"NET_ADMIN":    true,
	"NET_RAW":      true,
	"SYS_MODULE":   true,
	"SYS_PTRACE":   true,
	"DAC_OVERRIDE": true,
	"SYS_RAWIO":    true,
}

// ComposePolicyOptions governs final resolved Compose security inspection (R04).
type ComposePolicyOptions struct {
	AppID               string
	RequirePinnedDigest bool // Enforce pinned @sha256: digest
	AllowMutableTag     bool // Allow official rolling tags like :latest (records warning; runtime still enforces --pull=never + digest lock)
	AllowBuild          bool // Default false: prevents build bypass during up
	AllowPrivileged     bool // Default false: explicit superadmin approval required
	AllowHostNetwork    bool // Default false: explicit superadmin approval required
	AllowedLANBindIPs   []string
}

// ComposeInspectionReport summarizes the resolved final configuration audit.
type ComposeInspectionReport struct {
	AppID                 string   `json:"app_id"`
	Admitted              bool     `json:"admitted"`
	IsFullSecuritySandbox bool     `json:"is_full_security_sandbox"` // Always false (honest boundary)
	ResolvedSHA256        string   `json:"resolved_sha256"`
	Services              []string `json:"services"`
	Images                []string `json:"images"`
	Violations            []string `json:"violations,omitempty"`
	Warnings              []string `json:"warnings,omitempty"`
}

// ResolvedComposeLock persists the verified snapshot hash & external resource hashes
// to detect drift before executing `docker compose up --pull=never --no-build`.
type ResolvedComposeLock struct {
	AppID              string            `json:"app_id"`
	Mode               ComposeConfigMode `json:"mode"`
	ResolvedYAMLSHA256 string            `json:"resolved_yaml_sha256"`
	ResolvedJSONSHA256 string            `json:"resolved_json_sha256"`
	ExternalFileHashes map[string]string `json:"external_file_hashes,omitempty"`
	PinnedImages       []string          `json:"pinned_images"`
	LockedAtUTC        string            `json:"locked_at_utc"`
}

// InspectResolvedComposeJSON audits the FINAL resolved Compose configuration JSON
// (produced after variable substitution, include, extends, and overrides — e.g. via
// `docker compose config --format json`), NEVER relying on raw unexpanded YAML alone.
func InspectResolvedComposeJSON(resolvedJSON []byte, opts ComposePolicyOptions) (*ComposeInspectionReport, error) {
	if !reAppID.MatchString(opts.AppID) {
		return nil, verr("ERR_MANIFEST_INVALID", "app_id", "invalid app_id for compose inspection")
	}
	var doc struct {
		Services map[string]map[string]any `json:"services"`
		Volumes  map[string]map[string]any `json:"volumes"`
		Networks map[string]map[string]any `json:"networks"`
		Configs  map[string]map[string]any `json:"configs"`
		Secrets  map[string]map[string]any `json:"secrets"`
	}
	if err := json.Unmarshal(resolvedJSON, &doc); err != nil {
		return nil, verr("ERR_COMPOSE_INVALID_JSON", "compose", fmt.Sprintf("parse resolved compose JSON: %v", err))
	}
	if len(doc.Services) == 0 {
		return nil, verr("ERR_COMPOSE_NO_SERVICES", "services", "resolved compose defines zero services")
	}

	sum := sha256.Sum256(resolvedJSON)
	rep := &ComposeInspectionReport{
		AppID:                 opts.AppID,
		Admitted:              true,
		IsFullSecuritySandbox: false, // Honest contract: hash locking is NOT a full security sandbox
		ResolvedSHA256:        hex.EncodeToString(sum[:]),
	}

	allowedAppData := filepath.Clean("/var/lib/nexvia/apps/" + opts.AppID)
	allowedAppCfg := filepath.Clean("/etc/nexvia/apps/" + opts.AppID)
	allowedLAN := map[string]bool{"127.0.0.1": true, "::1": true}
	for _, ip := range opts.AllowedLANBindIPs {
		if s := strings.TrimSpace(ip); s != "" {
			allowedLAN[s] = true
		}
	}

	svcNames := make([]string, 0, len(doc.Services))
	for name := range doc.Services {
		svcNames = append(svcNames, name)
	}
	sort.Strings(svcNames)
	rep.Services = svcNames

	addViolation := func(code, detail string) {
		rep.Admitted = false
		rep.Violations = append(rep.Violations, fmt.Sprintf("%s: %s", code, detail))
	}

	// Resolved top-level resources can otherwise bypass per-service bind
	// restrictions through external names, custom drivers, or driver_opts.
	projectPrefix := "nexvia-app-" + opts.AppID + "_"
	for name, volume := range doc.Volumes {
		external, _ := volume["external"].(bool)
		physical, _ := volume["name"].(string)
		driver, _ := volume["driver"].(string)
		if external || (physical != "" && physical != projectPrefix+name) || (driver != "" && driver != "local") || volume["driver_opts"] != nil {
			addViolation("ERR_COMPOSE_VOLUME_OWNERSHIP", fmt.Sprintf("volume %q must be app-owned with the default local driver", name))
		}
	}
	for name, network := range doc.Networks {
		external, _ := network["external"].(bool)
		physical, _ := network["name"].(string)
		driver, _ := network["driver"].(string)
		if external || (physical != "" && physical != projectPrefix+name) || (driver != "" && driver != "bridge") || network["driver_opts"] != nil {
			addViolation("ERR_COMPOSE_NETWORK_OWNERSHIP", fmt.Sprintf("network %q must be an app-owned bridge", name))
		}
	}
	if len(doc.Configs) != 0 || len(doc.Secrets) != 0 {
		addViolation("ERR_COMPOSE_EXTERNAL_RESOURCE", "Compose configs/secrets must be represented by app-owned validated configuration; unsupported runtime file references")
	}

	for _, name := range svcNames {
		svc := doc.Services[name]
		if svc["volumes_from"] != nil {
			addViolation("ERR_COMPOSE_VOLUME_OWNERSHIP", fmt.Sprintf("service %q inherits external container volumes", name))
		}
		for _, key := range []string{"network_mode", "pid", "ipc"} {
			mode, _ := svc[key].(string)
			if strings.HasPrefix(strings.ToLower(mode), "container:") {
				addViolation("ERR_COMPOSE_HOST_NAMESPACE", fmt.Sprintf("service %q joins an external container via %s", name, key))
			}
		}

		// 1. Disallow build: directives by default (prevents outbound bypass at `up` time)
		if _, hasBuild := svc["build"]; hasBuild && !opts.AllowBuild {
			addViolation("ERR_COMPOSE_BUILD_FORBIDDEN", fmt.Sprintf("service %q uses build: directive (forbidden by default)", name))
		}

		// 2. Image & mutable tag (:latest) guard
		imgStr, _ := svc["image"].(string)
		imgStr = strings.TrimSpace(imgStr)
		if imgStr == "" {
			addViolation("ERR_COMPOSE_IMAGE_MISSING", fmt.Sprintf("service %q missing image reference", name))
		} else {
			rep.Images = append(rep.Images, imgStr)
			hasDigest := strings.Contains(imgStr, "@sha256:")
			if opts.RequirePinnedDigest && !hasDigest {
				addViolation("ERR_COMPOSE_UNPINNED_IMAGE", fmt.Sprintf("service %q image %q must be pinned by @sha256: digest", name, imgStr))
			} else if !hasDigest && (strings.HasSuffix(imgStr, ":latest") || !strings.Contains(imgStr[strings.LastIndex(imgStr, "/")+1:], ":")) {
				if opts.AllowMutableTag {
					rep.Warnings = append(rep.Warnings, fmt.Sprintf("WARN_COMPOSE_MUTABLE_TAG: service %q uses rolling tag %q; NexVia will lock actual pulled digest and enforce --pull=never on restart", name, imgStr))
				} else {
					addViolation("ERR_COMPOSE_MUTABLE_TAG", fmt.Sprintf("service %q uses mutable :latest or untagged image %q", name, imgStr))
				}
			}
		}

		// 3. Privileged / host PID / host IPC / host network
		if priv, _ := svc["privileged"].(bool); priv && !opts.AllowPrivileged {
			addViolation("ERR_COMPOSE_PRIVILEGED_FORBIDDEN", fmt.Sprintf("service %q requests privileged=true", name))
		}
		if pid, _ := svc["pid"].(string); strings.EqualFold(strings.TrimSpace(pid), "host") {
			addViolation("ERR_COMPOSE_HOST_NAMESPACE", fmt.Sprintf("service %q requests pid=host", name))
		}
		if ipc, _ := svc["ipc"].(string); strings.EqualFold(strings.TrimSpace(ipc), "host") {
			addViolation("ERR_COMPOSE_HOST_NAMESPACE", fmt.Sprintf("service %q requests ipc=host", name))
		}
		if nm, _ := svc["network_mode"].(string); strings.EqualFold(strings.TrimSpace(nm), "host") && !opts.AllowHostNetwork {
			addViolation("ERR_COMPOSE_HOST_NETWORK", fmt.Sprintf("service %q requests network_mode=host", name))
		}

		// 4. Dangerous Linux capabilities
		if rawCaps, ok := svc["cap_add"].([]any); ok {
			for _, rc := range rawCaps {
				c := strings.ToUpper(strings.TrimPrefix(strings.TrimSpace(fmt.Sprint(rc)), "CAP_"))
				if DangerousLinuxCaps[c] {
					addViolation("ERR_COMPOSE_DANGEROUS_CAP", fmt.Sprintf("service %q requests high-risk capability %q", name, c))
				}
			}
		}

		// 5. Devices (block devices always hard-rejected; any device blocked by default)
		if rawDevs, ok := svc["devices"].([]any); ok && len(rawDevs) > 0 {
			for _, rd := range rawDevs {
				addViolation("ERR_COMPOSE_DEVICE_FORBIDDEN", fmt.Sprintf("service %q requests host device mount %v", name, rd))
			}
		}

		// 6. Volumes (host bind mounts & docker.sock & cross-app protection)
		if rawVols, ok := svc["volumes"].([]any); ok {
			for _, rv := range rawVols {
				var srcPath string
				isBind := false
				switch v := rv.(type) {
				case string:
					parts := strings.Split(v, ":")
					if len(parts) >= 2 && (strings.HasPrefix(parts[0], "/") || strings.HasPrefix(parts[0], ".")) {
						srcPath = parts[0]
						isBind = true
					}
				case map[string]any:
					typ, _ := v["type"].(string)
					src, _ := v["source"].(string)
					if typ == "bind" || strings.HasPrefix(src, "/") || strings.HasPrefix(src, ".") {
						srcPath = src
						isBind = true
					}
				}
				if !isBind || srcPath == "" {
					continue
				}
				cleanSrc := filepath.Clean(srcPath)
				if strings.Contains(cleanSrc, "docker.sock") {
					addViolation("ERR_COMPOSE_DOCKER_SOCK_FORBIDDEN", fmt.Sprintf("service %q mounts docker.sock (%s)", name, cleanSrc))
					continue
				}
				if !isWithinDir(cleanSrc, allowedAppData) && !isWithinDir(cleanSrc, allowedAppCfg) {
					addViolation("ERR_COMPOSE_FORBIDDEN_MOUNT", fmt.Sprintf("service %q bind-mounts outside app dirs (%s not under %s or %s)", name, cleanSrc, allowedAppData, allowedAppCfg))
				}
			}
		}

		// 7. Ports (no WAN 0.0.0.0 bind by default, no NexVia core port conflict)
		if rawPorts, ok := svc["ports"].([]any); ok {
			for _, rp := range rawPorts {
				var hostIP string
				var pubPort int
				switch p := rp.(type) {
				case map[string]any:
					hostIP, _ = p["host_ip"].(string)
					switch pv := p["published"].(type) {
					case string:
						pubPort, _ = strconv.Atoi(pv)
					case float64:
						pubPort = int(pv)
					}
				case string:
					// Format: [ip:]hostPort:containerPort[/proto]
					base := strings.Split(p, "/")[0]
					parts := strings.Split(base, ":")
					if len(parts) == 3 {
						hostIP = parts[0]
						pubPort, _ = strconv.Atoi(parts[1])
					} else if len(parts) == 2 {
						hostIP = ""
						pubPort, _ = strconv.Atoi(parts[0])
					}
				}
				if hostIP == "" || hostIP == "0.0.0.0" || hostIP == "::" {
					addViolation("ERR_COMPOSE_WAN_BIND_FORBIDDEN", fmt.Sprintf("service %q publishes port %d on wildcard %q (must bind 127.0.0.1 or explicit LAN IP)", name, pubPort, hostIP))
				} else if !allowedLAN[hostIP] {
					addViolation("ERR_COMPOSE_WAN_BIND_FORBIDDEN", fmt.Sprintf("service %q binds non-loopback/non-LAN address %q", name, hostIP))
				}
				if reason, reserved := CoreReservedPorts[pubPort]; reserved {
					addViolation("ERR_COMPOSE_CORE_PORT_CONFLICT", fmt.Sprintf("service %q conflicts with NexVia core port %d (%s)", name, pubPort, reason))
				}
			}
		}
	}

	if !rep.Admitted {
		return rep, verr("ERR_COMPOSE_POLICY_VIOLATION", "compose", strings.Join(rep.Violations, "; "))
	}
	return rep, nil
}

func isWithinDir(target, base string) bool {
	target = filepath.Clean(target)
	base = filepath.Clean(base)
	return target == base || strings.HasPrefix(target, base+string(os.PathSeparator))
}

// ResolveComposeWithCLI invokes real `docker compose config --format json` (and YAML),
// falling back to standalone `docker-compose` if needed, to expand all variables,
// includes, extends, and overrides before inspection.
func ResolveComposeWithCLI(ctx context.Context, composeFile, envFile, appID string) (resolvedJSON, resolvedYAML []byte, err error) {
	if !reAppID.MatchString(appID) {
		return nil, nil, fmt.Errorf("invalid app_id")
	}
	return resolveComposeSandbox(ctx, composeFile, envFile, "", "", "nexvia-app-"+appID, true, true)
}

// resolveComposeSandbox isolates raw parsing for both dry-run and lifecycle operations.
// projectDir controls relative bind path expansion without granting access to its contents.
func resolveComposeSandbox(ctx context.Context, composeFile, envFile, overrideFile, projectDir, projectName string, wantJSON, wantYAML bool) (resolvedJSON, resolvedYAML []byte, err error) {
	dockerBin, dockerErr := exec.LookPath("docker")
	standaloneBin, standaloneErr := exec.LookPath("docker-compose")
	if dockerErr != nil && standaloneErr != nil {
		return nil, nil, fmt.Errorf("未检测到 Docker / Docker Compose，请先在「Docker 管理」或组件中心通过 Debian 软件源安装 Docker")
	}
	// The caller's YAML and env are copied into an independent workspace.
	// Never allow the root control daemon to parse file references itself.
	workspace, err := os.MkdirTemp("/tmp", "nexvia-compose-sandbox-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(workspace)
	for _, item := range []struct{ source, name string }{{composeFile, "compose.yaml"}, {envFile, ".env"}, {overrideFile, "override.json"}} {
		if item.name == "override.json" && item.source == "" {
			continue
		}
		var raw []byte
		if item.source != "" {
			raw, err = os.ReadFile(item.source)
			if err != nil && !(item.name == ".env" && os.IsNotExist(err)) {
				return nil, nil, err
			}
		}
		path := filepath.Join(workspace, item.name)
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			return nil, nil, err
		}
		if os.Geteuid() == 0 {
			if err := os.Chown(path, 65534, 65534); err != nil {
				return nil, nil, err
			}
		}
	}
	if os.Geteuid() == 0 {
		if err := os.Chown(workspace, 65534, 65534); err != nil {
			return nil, nil, err
		}
	}
	worker, err := os.Executable()
	if err != nil {
		return nil, nil, err
	}
	runCfg := func(format string) ([]byte, error) {
		cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		bin := dockerBin
		var args []string
		if dockerErr == nil {
			args = []string{"compose"}
		} else {
			bin = standaloneBin
		}
		args = append(args, "-p", projectName, "-f", filepath.Join(workspace, "compose.yaml"))
		if overrideFile != "" {
			args = append(args, "-f", filepath.Join(workspace, "override.json"))
		}
		if projectDir != "" {
			args = append(args, "--project-directory", projectDir)
		}
		args = append(args, "--env-file", filepath.Join(workspace, ".env"), "config", "--format", format)
		cmd := exec.CommandContext(cctx, worker, append([]string{ComposeValidationWorkerFlag, workspace, bin}, args...)...)
		cmd.Dir = workspace
		cmd.Env = []string{"PATH=/usr/local/bin:/usr/bin:/bin", "HOME=" + workspace, "DOCKER_CONFIG=" + workspace, "DOCKER_HOST=unix:///nonexistent", "COMPOSE_PROJECT_NAME=" + projectName, "LANG=C"}
		cmd.SysProcAttr = &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWNET, Setpgid: true}
		if os.Geteuid() == 0 {
			cmd.SysProcAttr.Credential = &syscall.Credential{Uid: 65534, Gid: 65534}
		} else {
			cmd.SysProcAttr.Cloneflags |= syscall.CLONE_NEWUSER
			cmd.SysProcAttr.UidMappings = []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getuid(), Size: 1}}
			cmd.SysProcAttr.GidMappings = []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getgid(), Size: 1}}
			cmd.SysProcAttr.GidMappingsEnableSetgroups = false
		}
		cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
		cmd.WaitDelay = 2 * time.Second
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("isolated Compose validation failed: %w: %s", err, truncateLog(stderr.String()))
		}
		return stdout.Bytes(), nil
	}

	if wantJSON {
		resolvedJSON, err = runCfg("json")
		if err != nil {
			return nil, nil, err
		}
	}
	if wantYAML {
		resolvedYAML, err = runCfg("yaml")
		if err != nil {
			return nil, nil, err
		}
	}
	return resolvedJSON, resolvedYAML, nil
}

// LockResolvedCompose writes the verified `.resolved.yml` snapshot (read-only 0444) and
// `.resolved.lock.json` including external file hashes to prevent TOCTOU drift.
func LockResolvedCompose(composeDir string, mode ComposeConfigMode, resolvedYAML, resolvedJSON []byte, report *ComposeInspectionReport, externalFiles []string) (*ResolvedComposeLock, error) {
	if report == nil || !report.Admitted {
		return nil, verr("ERR_COMPOSE_NOT_ADMITTED", "compose", "cannot lock unadmitted compose configuration")
	}
	if err := os.MkdirAll(composeDir, 0o750); err != nil {
		return nil, err
	}
	yamlPath := filepath.Join(composeDir, ".resolved.yml")
	lockPath := filepath.Join(composeDir, ".resolved.lock.json")

	// Make writable temporarily if previously locked 0444
	_ = os.Chmod(yamlPath, 0o600)
	if err := store.AtomicWriteFile(yamlPath, resolvedYAML, 0o444); err != nil {
		return nil, err
	}

	ySum := sha256.Sum256(resolvedYAML)
	extHashes := map[string]string{}
	for _, p := range externalFiles {
		if raw, err := os.ReadFile(p); err == nil {
			s := sha256.Sum256(raw)
			extHashes[p] = hex.EncodeToString(s[:])
		}
	}

	lock := &ResolvedComposeLock{
		AppID:              report.AppID,
		Mode:               mode,
		ResolvedYAMLSHA256: hex.EncodeToString(ySum[:]),
		ResolvedJSONSHA256: report.ResolvedSHA256,
		ExternalFileHashes: extHashes,
		PinnedImages:       report.Images,
		LockedAtUTC:        time.Now().UTC().Format(time.RFC3339),
	}
	rawLock, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := store.AtomicWriteFile(lockPath, rawLock, 0o600); err != nil {
		return nil, err
	}
	return lock, nil
}

// VerifyComposeLockConsistent ensures `.resolved.yml` and all tracked external files
// have NOT drifted since validation before running `docker compose up --pull=never --no-build`.
func VerifyComposeLockConsistent(composeDir string) (*ResolvedComposeLock, error) {
	yamlPath := filepath.Join(composeDir, ".resolved.yml")
	lockPath := filepath.Join(composeDir, ".resolved.lock.json")
	rawLock, err := os.ReadFile(lockPath)
	if err != nil {
		return nil, verr("ERR_COMPOSE_LOCK_MISSING", "compose", "missing .resolved.lock.json (must validate before start)")
	}
	var lock ResolvedComposeLock
	if err := json.Unmarshal(rawLock, &lock); err != nil {
		return nil, verr("ERR_COMPOSE_LOCK_CORRUPT", "compose", err.Error())
	}
	rawYAML, err := os.ReadFile(yamlPath)
	if err != nil {
		return nil, verr("ERR_COMPOSE_LOCK_MISSING", "compose", "missing .resolved.yml")
	}
	ySum := sha256.Sum256(rawYAML)
	if hex.EncodeToString(ySum[:]) != lock.ResolvedYAMLSHA256 {
		return nil, verr("ERR_COMPOSE_LOCK_DRIFT", "compose", ".resolved.yml modified after validation; re-validation required")
	}
	for p, want := range lock.ExternalFileHashes {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, verr("ERR_COMPOSE_LOCK_DRIFT", "compose", fmt.Sprintf("tracked external file %s missing; re-validation required", p))
		}
		s := sha256.Sum256(raw)
		if hex.EncodeToString(s[:]) != want {
			return nil, verr("ERR_COMPOSE_LOCK_DRIFT", "compose", fmt.Sprintf("tracked external file %s changed after validation; re-validation required", p))
		}
	}
	return &lock, nil
}

// ComposeUpArgs returns the safe `docker compose up` argument list enforcing
// `--pull=never --no-build` so runtime start NEVER bypasses controlled outbound pulling.
func ComposeUpArgs(projectName, resolvedYAMLPath string) []string {
	return []string{"compose", "-p", projectName, "-f", resolvedYAMLPath, "up", "-d", "--pull=never", "--no-build"}
}

// ComposeTemplate defines an official NexVia pre-configured Compose template (Single Source of Truth).
type ComposeTemplate struct {
	AppID           string            `json:"app_id"`
	DisplayName     string            `json:"display_name"`
	Summary         string            `json:"summary,omitempty"`
	ImageSource     string            `json:"image_source,omitempty"`
	VersionNote     string            `json:"version_note,omitempty"`
	WebPort         int               `json:"web_port,omitempty"`
	RuntimeOutbound string            `json:"runtime_outbound,omitempty"`
	UpdaterOutbound string            `json:"updater_outbound,omitempty"`
	ComposeYAML     string            `json:"compose_yaml"`
	TemplateYAML    string            `json:"template_yaml"`
	DefaultEnv      map[string]string `json:"default_env"`
}

// BuiltinComposeTemplates provides official templates for PaoPaoDNS and Sub-Store (APP-03 / SYS-03).
func BuiltinComposeTemplates() map[string]ComposeTemplate {
	paopaoYAML := `services:
  paopaodns:
    image: sliamb/paopaodns:latest
    container_name: paopaodns
    restart: unless-stopped
    ports:
      - "127.0.0.1:5353:53/udp"
      - "127.0.0.1:5353:53/tcp"
      # 如需供独立网络空间的 NexProxy (sing-box) 引用，可取消下方注释并替换为路由器 LAN 管理 IP（严禁 0.0.0.0）：
      # - "10.10.10.1:5353:53/udp"
      # - "10.10.10.1:5353:53/tcp"
    environment:
      - TZ=Asia/Shanghai
      - UPDATE=weekly
      - DNS_SERVERNAME=PaoPaoDNS
      - CNAUTO=yes
      - CNFALL=yes
      - CN_TRACKER=yes
      - IPV6=yes
      - SHUFFLE=lite
      - USE_HOSTS=no
      - HTTP_FILE=no
      - ADDINFO=no
      # --- 进阶可选参数（按需取消注释，勿将 CUSTOM_FORWARD 指回路由器自身 :53 防回环）---
      # - SOCKS5=127.0.0.1:1080
      # - CUSTOM_FORWARD=127.0.0.1:5335
      # - AUTO_FORWARD=no
      # - AUTO_FORWARD_CHECK=no
      # - USE_MARK_DATA=no
      # - SAFEMODE=no
    volumes:
      - /var/lib/nexvia/apps/paopaodns/data:/data
`
	substoreYAML := RenderSubStoreTemplate("10.10.10.1", "/api")
	return map[string]ComposeTemplate{
		"paopaodns": {
			AppID:           "paopaodns",
			DisplayName:     "PaoPaoDNS",
			Summary:         "官方递归与智能分流 DNS 服务（sliamb/paopaodns:latest）；默认监听 127.0.0.1:5353，供系统上游 DNS 与代理服务引用。",
			ImageSource:     "docker.io/sliamb/paopaodns:latest（拉取后自动记录实际镜像摘要，平时重启强制 --pull=never 不漂移）",
			VersionNote:     "官方滚动标签 latest；不抢占系统 53 端口，不向 WAN 暴露，基础软路由不依赖此组件。",
			WebPort:         0,
			RuntimeOutbound: "direct_wan",
			UpdaterOutbound: "strict_proxy",
			ComposeYAML:     paopaoYAML,
			TemplateYAML:    paopaoYAML,
			DefaultEnv: map[string]string{
				"PAOPAO_IMAGE": "sliamb/paopaodns:latest",
				"PAOPAO_PORT":  "5353",
				"TZ":           "Asia/Shanghai",
			},
		},
		"substore": {
			AppID:           "substore",
			DisplayName:     "Sub-Store",
			Summary:         "官方订阅转换与聚合服务（xream/sub-store:http-meta），内置前端与 http-meta，仅绑定本机与内网管理地址。",
			ImageSource:     "docker.io/xream/sub-store:http-meta（拉取后自动记录实际镜像摘要，平时重启强制 --pull=never 不漂移）",
			VersionNote:     "官方 http-meta 镜像；自动生成随机后端密钥路径，http-meta 留在容器内运行不占宿主机端口。",
			WebPort:         3001,
			RuntimeOutbound: "direct_wan",
			UpdaterOutbound: "strict_proxy",
			ComposeYAML:     substoreYAML,
			TemplateYAML:    substoreYAML,
			DefaultEnv: map[string]string{
				"SUBSTORE_IMAGE": "xream/sub-store:http-meta",
				"SUBSTORE_PORT":  "3001",
				"TZ":             "Asia/Shanghai",
			},
		},
		"ddns": {
			AppID:           "ddns",
			DisplayName:     "DDNS",
			Summary:         "官方动态域名解析服务（jeessy/ddns-go:latest），保留原生 Web 管理界面，仅绑定本机与内网管理地址。",
			ImageSource:     "docker.io/jeessy/ddns-go:latest（拉取后自动记录实际镜像摘要，平时重启强制 --pull=never 不漂移）",
			VersionNote:     "官方 latest 镜像；容器隔离模式下建议使用「通过接口获取」公网 IP，仅绑定内网管理端口 9876。",
			WebPort:         9876,
			RuntimeOutbound: "direct_wan",
			UpdaterOutbound: "strict_proxy",
			ComposeYAML:     RenderDDNSTemplate("10.10.10.1"),
			TemplateYAML:    RenderDDNSTemplate("10.10.10.1"),
			DefaultEnv: map[string]string{
				"DDNS_IMAGE": "jeessy/ddns-go:latest",
				"DDNS_PORT":  "9876",
				"TZ":         "Asia/Shanghai",
			},
		},
	}
}

// BuiltinComposeTemplateList returns BuiltinComposeTemplates as a deterministic sorted slice for API consumers.
func BuiltinComposeTemplateList() []ComposeTemplate {
	m := BuiltinComposeTemplates()
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]ComposeTemplate, 0, len(keys))
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out
}

// RenderDotEnv atomically serializes template params into a sorted .env file.
func validateComposeEnv(env map[string]string) error {
	for key, value := range env {
		if key == "" || strings.ContainsAny(value, "\x00\r\n") {
			return fmt.Errorf("invalid configuration environment field")
		}
		for i, ch := range key {
			if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' || (i > 0 && ch >= '0' && ch <= '9') {
				continue
			}
			return fmt.Errorf("invalid configuration environment key")
		}
	}
	return nil
}

func RenderDotEnv(env map[string]string) []byte {
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("# Managed by NexVia APP-03 (Single Source of Truth)\n")
	for _, k := range keys {
		value := env[k]
		if strings.ContainsAny(value, "$#'\"\\ \t") {
			value = "'" + strings.ReplaceAll(value, "'", "\\'") + "'"
		}
		fmt.Fprintf(&b, "%s=%s\n", k, value)
	}
	return []byte(b.String())
}
