package appplatform

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// nativeDEBDependencies uses APT's simulated resolver before any package
// mutation. Only explicitly requested target upgrades and new dependencies are
// allowed. Signed dependency archives are fetched via a per-task outbound
// configuration and consumed with --no-download.
type nativeDEBDependencies struct {
	dir      string
	config   string
	packages []string
}

func inspectNativeAPTPlan(output, target string) ([]string, error) {
	var deps []string
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "Remv", "Purg":
			return nil, fmt.Errorf("dependency resolution would remove %s", fields[1])
		case "Inst":
			pkg := strings.SplitN(fields[1], ":", 2)[0]
			if pkg == target {
				continue
			}
			if !validDebPackageName(pkg) || ProtectedCorePackages[pkg] || (len(fields) > 2 && strings.HasPrefix(fields[2], "[")) {
				return nil, fmt.Errorf("dependency resolution would modify existing or protected package %s", pkg)
			}
			deps = append(deps, pkg)
		}
	}
	return deps, nil
}

func (d *HostDriver) prepareNativeDEBDependencies(ctx context.Context, m AppManifest, path, mode, proxy string) (*nativeDEBDependencies, error) {
	// Simulation against currently installed packages and existing indexes is
	// local-only. No dependency repair is allowed after dpkg has mutated state.
	args := []string{"-s", "--no-download", "--no-remove", "--no-install-recommends", "install", path}
	out, err := d.Runner.Run(ctx, "apt-get", args...)
	if err == nil {
		deps, planErr := inspectNativeAPTPlan(out, m.Deb.PackageName)
		if planErr != nil {
			return nil, planErr
		}
		if len(deps) == 0 {
			return &nativeDEBDependencies{}, nil
		}
	}
	if mode == "" {
		mode = m.Runtime.OutboundDefaults.Updater
	}
	if mode == "" {
		mode = "strict_proxy"
	}
	dir, err := os.MkdirTemp("", "nexvia-native-deps-*")
	if err != nil {
		return nil, err
	}
	success := false
	defer func() {
		if !success {
			os.RemoveAll(dir)
		}
	}()
	if err := os.Chmod(dir, 0755); err != nil {
		return nil, err
	}
	source, parts := "/etc/apt/sources.list", "/etc/apt/sources.list.d"
	if d.aptSourceList != "" {
		source = d.aptSourceList
	}
	if d.aptSourceParts != "" {
		parts = d.aptSourceParts
	}
	config, err := writeAppAPTConfig(dir, source, parts, mode, proxy)
	if err != nil {
		return nil, err
	}
	if out, err := d.Runner.Run(ctx, "apt-get", "-c", config, "update"); err != nil {
		return nil, fmt.Errorf("dependency index update failed: %w (%s)", err, safeAPTError(out))
	}
	// APT's _apt account must be able to read the exact staged local DEB.
	// Keep the original 0600 file unchanged for its digest verification.
	local := filepath.Join(dir, "target.deb")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(local, data, 0644); err != nil {
		return nil, err
	}
	out, err = d.Runner.Run(ctx, "apt-get", "-c", config, "-s", "--no-remove", "--no-install-recommends", "install", local)
	if err != nil {
		return nil, fmt.Errorf("dependency simulation failed: %w (%s)", err, safeAPTError(out))
	}
	deps, err := inspectNativeAPTPlan(out, m.Deb.PackageName)
	if err != nil {
		return nil, err
	}
	if len(deps) == 0 {
		return &nativeDEBDependencies{}, nil
	}
	out, err = d.Runner.Run(ctx, "apt-get", "-c", config, "install", "-y", "--download-only", "--no-remove", "--no-install-recommends", local)
	if err != nil {
		return nil, fmt.Errorf("dependency acquisition failed: %w (%s)", err, safeAPTError(out))
	}
	arch := "amd64"
	meta, err := d.Runner.Run(ctx, "dpkg-deb", "-f", local, "Architecture")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(meta) == "all" {
		arch = "all"
	}
	name := fmt.Sprintf("%s_%s_%s.deb", m.Deb.PackageName, strings.ReplaceAll(m.Version, ":", "%3a"), arch)
	if err := os.WriteFile(filepath.Join(dir, "archives", name), data, 0644); err != nil {
		return nil, err
	}
	success = true
	return &nativeDEBDependencies{dir: dir, config: config, packages: deps}, nil
}

func (d *HostDriver) installNativeDEBDependencies(ctx context.Context, plan *nativeDEBDependencies, debPath string) (string, error) {
	if plan.config == "" {
		return d.Runner.Run(ctx, "dpkg", "-i", "--force-confold", debPath)
	}
	// Re-evaluate the local plan before applying; the isolated archive cache
	// contains only the previously verified packages. APT cannot fetch more.
	local := filepath.Join(plan.dir, "target.deb")
	if staged, err := os.ReadFile(local); err != nil {
		return "", err
	} else if original, err := os.ReadFile(debPath); err != nil || sha256Hex(staged) != sha256Hex(original) {
		return "", fmt.Errorf("staged dependency target changed")
	}
	out, err := d.Runner.Run(ctx, "apt-get", "-c", plan.config, "-s", "--no-remove", "--no-install-recommends", "install", local)
	if err != nil {
		return out, err
	}
	control, err := d.Runner.Run(ctx, "dpkg-deb", "-f", local, "Package")
	if err != nil {
		return "", err
	}
	deps, err := inspectNativeAPTPlan(out, strings.TrimSpace(control))
	if err != nil {
		return "", err
	}
	sort.Strings(deps)
	sort.Strings(plan.packages)
	if !slices.Equal(deps, plan.packages) {
		return "", fmt.Errorf("dependency plan changed before offline application")
	}
	return d.Runner.Run(ctx, "apt-get", "-c", plan.config, "install", "-y", "--no-download", "--no-remove", "--no-install-recommends", "-o", "Dpkg::Options::=--force-confold", local)
}

func lastCommandOutput(out string) string {
	if len(out) > 900 {
		return out[len(out)-900:]
	}
	return out
}
