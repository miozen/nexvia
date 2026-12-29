package ops

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

const (
	dockerIsolationConfig = "/etc/sysctl.d/90-nexvia-docker-isolation.conf"
	dockerModuleConfig    = "/etc/modules-load.d/nexvia-docker-isolation.conf"
)

var bridgeSysctls = []string{
	"net/bridge/bridge-nf-call-iptables",
	"net/bridge/bridge-nf-call-ip6tables",
}

// DockerHostStatus represents live host Docker runtime state for SYS-03/SYS-04.
type DockerHostStatus struct {
	Installed        bool   `json:"installed"`
	DockerVersion    string `json:"docker_version,omitempty"`
	ComposeVersion   string `json:"compose_version,omitempty"`
	ServiceState     string `json:"service_state"`
	BridgeNfIsolated bool   `json:"bridge_nf_isolated"`
	BridgeNfValue    string `json:"bridge_nf_value"`
	DataRoot         string `json:"data_root"`
	InstallSource    string `json:"install_source"`
}

func readSysctl(name string) (string, error) {
	value, err := os.ReadFile("/proc/sys/" + name)
	return strings.TrimSpace(string(value)), err
}

func setSysctl(name, value string) error {
	if err := os.WriteFile("/proc/sys/"+name, []byte(value+"\n"), 0); err != nil {
		return fmt.Errorf("set %s: %w", name, err)
	}
	actual, err := readSysctl(name)
	if err != nil || actual != value {
		return fmt.Errorf("verify %s=%s: actual=%q, error=%v", name, value, actual, err)
	}
	return nil
}

func bridgeState() (values []string, loaded bool, err error) {
	for _, name := range bridgeSysctls {
		value, readErr := readSysctl(name)
		if readErr != nil {
			if !errors.Is(readErr, os.ErrNotExist) {
				return nil, false, readErr
			}
			values = append(values, "")
			continue
		}
		values = append(values, value)
	}
	if values[0] == "" && values[1] == "" {
		if _, statErr := os.Stat("/sys/module/br_netfilter"); errors.Is(statErr, os.ErrNotExist) {
			return values, false, nil
		}
		return nil, false, errors.New("br_netfilter 已加载但无法核实双栈 sysctl")
	}
	if values[0] == "" || values[1] == "" {
		return nil, false, errors.New("无法核实完整双栈网桥隔离状态")
	}
	return values, true, nil
}

// ReadDockerHostStatus inspects real Docker and Compose runtime and both bridge families.
func ReadDockerHostStatus(ctx context.Context) DockerHostStatus {
	st := DockerHostStatus{
		ServiceState: "not-installed", BridgeNfValue: "unknown",
		DataRoot: "/var/lib/docker", InstallSource: "Debian 官方/镜像软件源 (APT)",
	}
	if values, loaded, err := bridgeState(); err == nil {
		if loaded {
			st.BridgeNfValue = fmt.Sprintf("IPv4=%s / IPv6=%s", values[0], values[1])
			st.BridgeNfIsolated = values[0] == "0" && values[1] == "0"
		} else {
			st.BridgeNfValue = "br_netfilter 未加载（默认隔离）"
			st.BridgeNfIsolated = true
		}
	}
	if bin, err := exec.LookPath("docker"); err == nil {
		st.Installed = true
		if out, err := exec.CommandContext(ctx, bin, "--version").CombinedOutput(); err == nil {
			st.DockerVersion = strings.TrimSpace(string(out))
		}
		if out, err := exec.CommandContext(ctx, bin, "compose", "version").CombinedOutput(); err == nil {
			st.ComposeVersion = strings.TrimSpace(string(out))
		} else if cbin, err := exec.LookPath("docker-compose"); err == nil {
			if out, err := exec.CommandContext(ctx, cbin, "--version").CombinedOutput(); err == nil {
				st.ComposeVersion = strings.TrimSpace(string(out))
			}
		}
		st.ServiceState = "unknown"
		if sbin, err := exec.LookPath("systemctl"); err == nil {
			out, _ := exec.CommandContext(ctx, sbin, "is-active", "docker.service").Output()
			switch state := strings.TrimSpace(string(out)); state {
			case "active", "inactive", "failed", "activating", "deactivating":
				st.ServiceState = state
			}
		}
	}
	return st
}

type dockerUnitState struct {
	name            string
	load            string
	active          string
	enabled         string
	maskedByInstall bool
}

func readDockerUnit(ctx context.Context, name string) (dockerUnitState, error) {
	state := dockerUnitState{name: name}
	out, err := exec.CommandContext(ctx, "systemctl", "show", "--property=LoadState,ActiveState,UnitFileState", name).CombinedOutput()
	for _, line := range strings.Split(string(out), "\n") {
		key, value, _ := strings.Cut(line, "=")
		switch key {
		case "LoadState":
			state.load = value
		case "ActiveState":
			state.active = value
		case "UnitFileState":
			state.enabled = value
		}
	}
	if state.load == "not-found" && state.active == "inactive" {
		return state, nil
	}
	if err != nil || state.load == "" || state.active == "" {
		return state, fmt.Errorf("查询 %s 失败: %v: %s", name, err, strings.TrimSpace(string(out)))
	}
	return state, nil
}

func dockerCommand(ctx context.Context, bin string, args ...string) error {
	out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w: %s", bin, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func dockerForwardPolicies(ctx context.Context) (map[string]string, error) {
	policies := map[string]string{}
	for _, bin := range []string{"iptables", "ip6tables"} {
		out, err := exec.CommandContext(ctx, bin, "-w", "-S", "FORWARD").CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("读取 %s FORWARD 策略: %w: %s", bin, err, strings.TrimSpace(string(out)))
		}
		for _, line := range strings.Split(string(out), "\n") {
			if line == "-P FORWARD ACCEPT" || line == "-P FORWARD DROP" {
				policies[bin] = strings.TrimPrefix(line, "-P FORWARD ")
			}
		}
		if policies[bin] == "" {
			return nil, fmt.Errorf("无法核实 %s FORWARD 策略", bin)
		}
	}
	return policies, nil
}

func restoreForwardPolicies(ctx context.Context, previous map[string]string) error {
	current, err := dockerForwardPolicies(ctx)
	if err != nil {
		return err
	}
	var result error
	for _, bin := range []string{"iptables", "ip6tables"} {
		if current[bin] != previous[bin] {
			result = errors.Join(result, dockerCommand(ctx, bin, "-w", "-P", "FORWARD", previous[bin]))
		}
	}
	if result != nil {
		return result
	}
	current, err = dockerForwardPolicies(ctx)
	if err != nil {
		return err
	}
	for bin, policy := range previous {
		if current[bin] != policy {
			return fmt.Errorf("%s FORWARD 策略未恢复", bin)
		}
	}
	return nil
}

func verifyDockerReady(ctx context.Context) (DockerHostStatus, error) {
	st := ReadDockerHostStatus(ctx)
	values, loaded, err := bridgeState()
	if err != nil || !loaded || values[0] != "0" || values[1] != "0" {
		return st, errors.New("Docker 双栈网桥隔离未验证通过")
	}
	if !st.Installed || st.DockerVersion == "" || st.ComposeVersion == "" || st.ServiceState != "active" {
		return st, fmt.Errorf("Docker/Compose 安装或服务状态未验证通过: installed=%t, docker_version=%q, compose_version=%q, service_state=%q", st.Installed, st.DockerVersion, st.ComposeVersion, st.ServiceState)
	}
	return st, dockerCommand(ctx, "docker", "info", "--format", "{{.ServerVersion}}")
}

// InstallDockerFromAPT uses native APT, systemd and sysctl. Failed operations retain
// any downloaded/installed package files for retry, but restore the prior service,
// firewall policy and managed configuration state instead of purging dependencies.
func InstallDockerFromAPT(ctx context.Context) (result map[string]any, resultErr error) {
	if !aptOperationMu.TryLock() {
		return nil, errors.New("另一个 APT 操作正在执行，请稍后重试")
	}
	defer aptOperationMu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, 8*time.Minute)
	defer cancel()
	bin, err := exec.LookPath("apt-get")
	if err != nil {
		return nil, errors.New("apt-get not available")
	}
	for _, name := range []string{"systemctl", "modprobe"} {
		if _, err := exec.LookPath(name); err != nil {
			return nil, fmt.Errorf("%s not available: %w", name, err)
		}
	}
	for _, name := range []string{"net/ipv4/ip_forward", "net/ipv6/conf/all/forwarding"} {
		value, err := readSysctl(name)
		if err != nil || value != "1" {
			return nil, fmt.Errorf("基础路由转发状态异常: %s=%q: %v", name, value, err)
		}
	}

	var units []dockerUnitState
	for _, name := range []string{"docker.service", "docker.socket", "containerd.service"} {
		state, err := readDockerUnit(ctx, name)
		if err != nil {
			return nil, err
		}
		if strings.HasPrefix(state.enabled, "masked") || state.load == "masked" {
			return nil, fmt.Errorf("%s 已由管理员屏蔽", name)
		}
		units = append(units, state)
	}
	if units[0].active == "active" {
		st, err := verifyDockerReady(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "status": st, "output": "Docker/Compose 已安装并运行"}, nil
	}
	if (units[0].active != "inactive" && units[0].active != "failed") || (units[1].active != "inactive" && units[1].active != "failed") {
		return nil, errors.New("Docker 或 socket 正在过渡或监听，无法安全安装")
	}

	// A failed update must not change configuration, modules or service state.
	updateCtx, stopUpdate := context.WithTimeout(ctx, 60*time.Second)
	updateOut, err := strictAPTUpdate(updateCtx, bin)
	stopUpdate()
	if err != nil {
		return nil, fmt.Errorf("apt-get update 失败: %w: %s", err, strings.TrimSpace(string(updateOut)))
	}

	config, err := snapshotManagedFile(dockerIsolationConfig)
	if err != nil {
		return nil, err
	}
	module, err := snapshotManagedFile(dockerModuleConfig)
	if err != nil {
		return nil, err
	}
	bridgeBefore, bridgeLoaded, err := bridgeState()
	if err != nil {
		return nil, err
	}
	var policies map[string]string
	if _, err := exec.LookPath("iptables"); err == nil {
		policies, err = dockerForwardPolicies(ctx)
		if err != nil {
			return nil, err
		}
	}
	configTouched := false
	defer func() {
		if resultErr == nil {
			return
		}
		// Use an independent bounded context even if the install timed out.
		recovery, stop := context.WithTimeout(context.WithoutCancel(ctx), 90*time.Second)
		defer stop()
		var rollbackErr error
		for _, i := range []int{1, 0, 2} {
			unit := &units[i]
			if !unit.maskedByInstall {
				continue
			}
			// Stop newly installed/running services before restoring isolation.
			if state, err := readDockerUnit(recovery, unit.name); err != nil {
				rollbackErr = errors.Join(rollbackErr, err)
			} else if state.active != "inactive" && state.load != "not-found" {
				rollbackErr = errors.Join(rollbackErr, dockerCommand(recovery, "systemctl", "stop", unit.name))
			}
			rollbackErr = errors.Join(rollbackErr, dockerCommand(recovery, "systemctl", "unmask", "--runtime", unit.name))
			state, err := readDockerUnit(recovery, unit.name)
			if err != nil {
				rollbackErr = errors.Join(rollbackErr, err)
			} else {
				if strings.HasPrefix(state.enabled, "enabled") && !strings.HasPrefix(unit.enabled, "enabled") {
					rollbackErr = errors.Join(rollbackErr, dockerCommand(recovery, "systemctl", "disable", unit.name))
				}
				if state.active == "failed" && unit.active == "inactive" {
					rollbackErr = errors.Join(rollbackErr, dockerCommand(recovery, "systemctl", "reset-failed", unit.name))
				}
				final, err := readDockerUnit(recovery, unit.name)
				if err != nil || (final.active != "inactive" && final.active != unit.active) || strings.HasPrefix(final.enabled, "enabled") != strings.HasPrefix(unit.enabled, "enabled") || final.load == "masked" {
					rollbackErr = errors.Join(rollbackErr, fmt.Errorf("恢复 %s 状态未确认: %v (%+v)", unit.name, err, final))
				}
			}
		}
		if policies != nil {
			rollbackErr = errors.Join(rollbackErr, restoreForwardPolicies(recovery, policies))
		}
		for _, name := range []string{"net/ipv4/ip_forward", "net/ipv6/conf/all/forwarding"} {
			if value, err := readSysctl(name); err != nil || value != "1" {
				rollbackErr = errors.Join(rollbackErr, setSysctl(name, "1"))
			}
		}
		if configTouched {
			rollbackErr = errors.Join(rollbackErr, config.restore(dockerIsolationConfig), module.restore(dockerModuleConfig))
			if bridgeLoaded {
				for i, name := range bridgeSysctls {
					rollbackErr = errors.Join(rollbackErr, setSysctl(name, bridgeBefore[i]))
				}
			} else if _, loaded, err := bridgeState(); err != nil {
				rollbackErr = errors.Join(rollbackErr, err)
			} else if loaded {
				rollbackErr = errors.Join(rollbackErr, dockerCommand(recovery, "modprobe", "-r", "br_netfilter"))
			}
		}
		if rollbackErr != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("Docker 安装失败后恢复不完整: %w", rollbackErr))
		} else {
			resultErr = fmt.Errorf("%w；原服务及网桥配置已恢复，APT 包文件保留供重试", resultErr)
		}
	}()

	// Prevent Debian package scripts from activating the new Docker daemon/socket
	// before isolation and the pre-start forwarding policies have been checked.
	for i := range units {
		unit := &units[i]
		if unit.active == "active" {
			continue // Preserve an already running containerd.
		}
		unit.maskedByInstall = true
		if err := dockerCommand(ctx, "systemctl", "mask", "--runtime", unit.name); err != nil {
			return nil, err
		}
		state, err := readDockerUnit(ctx, unit.name)
		if err != nil || state.load != "masked" {
			return nil, fmt.Errorf("未能屏蔽 %s: %v", unit.name, err)
		}
	}
	configTouched = true
	if err := store.AtomicWriteFile(dockerIsolationConfig, []byte("net.bridge.bridge-nf-call-iptables = 0\nnet.bridge.bridge-nf-call-ip6tables = 0\n"), 0o644); err != nil {
		return nil, err
	}
	if err := store.AtomicWriteFile(dockerModuleConfig, []byte("br_netfilter\n"), 0o644); err != nil {
		return nil, err
	}
	if err := dockerCommand(ctx, "modprobe", "br_netfilter"); err != nil {
		return nil, err
	}
	for _, name := range bridgeSysctls {
		if err := setSysctl(name, "0"); err != nil {
			return nil, err
		}
	}
	cmd := exec.CommandContext(ctx, bin, "-o", "Acquire::Retries=1", "-o", "Acquire::http::Timeout=15", "-o", "Acquire::https::Timeout=15", "install", "-y", "--no-install-recommends", "docker.io", "docker-cli", "docker-compose")
	cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	installOut, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("通过 Debian 软件源安装 Docker 失败: %w: %s", err, strings.TrimSpace(string(installOut)))
	}
	if policies == nil {
		policies, err = dockerForwardPolicies(ctx)
		if err != nil {
			return nil, err
		}
	}
	for _, unit := range units {
		if unit.maskedByInstall {
			if err := dockerCommand(ctx, "systemctl", "unmask", "--runtime", unit.name); err != nil {
				return nil, err
			}
		}
	}
	if err := dockerCommand(ctx, "systemctl", "enable", "--now", "docker.service"); err != nil {
		return nil, err
	}
	if err := restoreForwardPolicies(ctx, policies); err != nil {
		return nil, err
	}
	for _, name := range []string{"net/ipv4/ip_forward", "net/ipv6/conf/all/forwarding"} {
		value, err := readSysctl(name)
		if err != nil || value != "1" {
			return nil, fmt.Errorf("Docker 启动后基础路由转发状态异常: %s=%q: %v", name, value, err)
		}
	}
	st, err := verifyDockerReady(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"ok": true, "status": st,
		"output": strings.TrimSpace(string(updateOut) + "\n" + string(installOut)),
	}, nil
}
