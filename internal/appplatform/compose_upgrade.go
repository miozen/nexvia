package appplatform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

// ComposeImageIdentity binds a service's source, registry manifest and actual local image ID.
type ComposeImageIdentity struct {
	SourceRef      string `json:"source_ref"`
	ManifestDigest string `json:"manifest_digest,omitempty"`
	LocalRef       string `json:"local_ref"`
	ImageID        string `json:"image_id"`
}

type composeUpgradePlan struct {
	previous            AppRecord
	source              []byte
	resolved            string
	images              map[string]*PulledImageResult
	identities          map[string]ComposeImageIdentity
	snapshot            *composeRollbackSnapshot
	mutated             bool
	previousRollback    []byte
	hadPreviousRollback bool
}

type composeRollbackSnapshot struct {
	Record   AppRecord           `json:"record"`
	Raw      []byte              `json:"raw"`
	Resolved []byte              `json:"resolved"`
	Lock     []byte              `json:"lock"`
	Env      []byte              `json:"env"`
	HasEnv   bool                `json:"has_env"`
	Params   *configFileSnapshot `json:"params,omitempty"`
}

func composeProject(m AppManifest) string {
	if m.Compose != nil && m.Compose.ProjectName != "" {
		return m.Compose.ProjectName
	}
	return "nexvia-app-" + m.AppID
}

func (d *HostDriver) resolveCompose(ctx context.Context, path, override string, asJSON bool) (string, error) {
	return d.resolveComposeAt(ctx, path, override, filepath.Dir(path), asJSON)
}

func (d *HostDriver) resolveComposeAt(ctx context.Context, path, override, projectDir string, asJSON bool) (string, error) {
	// Real host execution parses all untrusted Compose sources in the same
	// unprivileged, network-isolated worker used by dry-run. Test runners keep
	// their existing command injection seam.
	if _, real := d.Runner.(OSCommandRunner); real {
		env := filepath.Join(filepath.Dir(path), ".env")
		if strings.HasSuffix(path, ".resolved.yml") {
			// Already-expanded configuration must not interpolate from .env again.
			env = ""
		}
		jsonOut, yamlOut, err := resolveComposeSandbox(ctx, path, env, override, projectDir, "nexvia-app-"+filepath.Base(projectDir), asJSON, !asJSON)
		if asJSON {
			return string(jsonOut), err
		}
		return string(yamlOut), err
	}
	args := []string{"compose", "-f", path}
	if override != "" {
		args = append(args, "-f", override)
	}
	env := filepath.Join(filepath.Dir(path), ".env")
	if _, err := os.Stat(env); os.IsNotExist(err) {
		env = "/dev/null"
	} else if err != nil {
		return "", err
	}
	args = append(args, "--env-file", env, "config")
	if asJSON {
		args = append(args, "--format", "json")
	}
	out, err := d.Runner.Run(ctx, "docker", args...)
	if err != nil {
		return "", fmt.Errorf("docker compose config: %w (%s)", err, truncateLog(out))
	}
	return out, nil
}

func composeServiceImages(raw string) (map[string]string, error) {
	var doc struct {
		Services map[string]struct {
			Image string `json:"image"`
		} `json:"services"`
	}
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, err
	}
	if len(doc.Services) == 0 {
		return nil, fmt.Errorf("Compose 配置没有服务")
	}
	images := make(map[string]string, len(doc.Services))
	for name, svc := range doc.Services {
		if strings.TrimSpace(svc.Image) == "" {
			return nil, fmt.Errorf("Compose 服务 %s 没有预构建镜像", name)
		}
		images[name] = svc.Image
	}
	return images, nil
}

func (d *HostDriver) inspectImageID(ctx context.Context, ref string) (string, error) {
	out, err := d.Runner.Run(ctx, "docker", "image", "inspect", "--format", "{{.Id}}", ref)
	id := strings.TrimSpace(out)
	if err != nil || !strings.HasPrefix(id, "sha256:") || len(id) != 71 {
		return "", fmt.Errorf("cannot verify local image %s: %v (%s)", ref, err, truncateLog(out))
	}
	return id, nil
}

func (d *HostDriver) verifyComposeImages(ctx context.Context, images map[string]ComposeImageIdentity) error {
	for service, image := range images {
		id, err := d.inspectImageID(ctx, image.LocalRef)
		if err != nil {
			return err
		}
		if id != image.ImageID {
			return fmt.Errorf("Compose 服务 %s 的镜像身份已变化 (%s != %s)", service, id, image.ImageID)
		}
	}
	return nil
}

// prepareComposeUpgrade runs under the existing per-app task lock, before any
// runtime or configuration mutation. The source must still match the pull plan.
func (d *HostDriver) prepareComposeUpgrade(ctx context.Context, rec AppRecord, plan *composeUpgradePlan) error {
	cfg := d.appConfigDir(rec.Manifest.AppID)
	raw, err := os.ReadFile(filepath.Join(cfg, "docker-compose.yml"))
	if err != nil {
		return err
	}
	current, err := d.resolveCompose(ctx, filepath.Join(cfg, "docker-compose.yml"), "", true)
	if err != nil {
		return err
	}
	previous, _ := json.Marshal(plan.previous.Manifest)
	latest, _ := json.Marshal(rec.Manifest)
	priorImages, _ := json.Marshal(plan.previous.ComposeImages)
	latestImages, _ := json.Marshal(rec.ComposeImages)
	if !bytes.Equal(raw, plan.source) || current != plan.resolved || !bytes.Equal(previous, latest) || !bytes.Equal(priorImages, latestImages) {
		return fmt.Errorf("Compose 配置在镜像拉取期间变化，请重新升级")
	}
	resolvedPath := filepath.Join(cfg, ".resolved.yml")
	if err := verifyComposeLock(cfg, resolvedPath); err != nil {
		return err
	}
	snapshot := &composeRollbackSnapshot{Record: rec, Raw: raw}
	paramPath := d.configTransactionFiles(rec.Manifest.AppID)["params"]
	if data, err := os.ReadFile(paramPath); err == nil {
		snapshot.Params = &configFileSnapshot{Exists: true, Data: data, Mode: 0o600}
	} else if os.IsNotExist(err) {
		snapshot.Params = &configFileSnapshot{}
	} else {
		return err
	}
	if snapshot.Resolved, err = os.ReadFile(resolvedPath); err != nil {
		return err
	}
	if snapshot.Lock, err = os.ReadFile(filepath.Join(cfg, ".resolved.lock.json")); err != nil {
		return err
	}
	snapshot.Env, err = os.ReadFile(filepath.Join(cfg, ".env"))
	if err == nil {
		snapshot.HasEnv = true
	} else if !os.IsNotExist(err) {
		return err
	}
	// For pre-migration records, bind the exact currently installed local images
	// before creating any new tags. The new archives never overwrite source tags.
	previousResolved, err := d.resolveCompose(ctx, resolvedPath, "", true)
	if err != nil {
		return err
	}
	oldRefs, err := composeServiceImages(previousResolved)
	if err != nil {
		return err
	}
	if len(rec.ComposeImages) != 0 && len(rec.ComposeImages) != len(oldRefs) {
		return fmt.Errorf("stored Compose image identities do not cover every service")
	}
	sourceRefs, err := composeServiceImages(current)
	if err != nil {
		return err
	}
	oldImages := make(map[string]ComposeImageIdentity, len(oldRefs))
	for service, ref := range oldRefs {
		id, err := d.inspectImageID(ctx, ref)
		if err != nil {
			return err
		}
		if old, exists := rec.ComposeImages[service]; exists {
			if old.LocalRef != ref || old.ImageID != id {
				return fmt.Errorf("previous Compose service %s has image drift", service)
			}
			oldImages[service] = old
		} else {
			if len(rec.ComposeImages) != 0 {
				return fmt.Errorf("missing stored image identity for %s", service)
			}
			oldImages[service] = ComposeImageIdentity{SourceRef: sourceRefs[service], LocalRef: ref, ImageID: id}
		}
	}
	snapshot.Record.ComposeImages = oldImages
	running, err := d.Runner.Run(ctx, "docker", "compose", "-p", composeProject(rec.Manifest), "-f", resolvedPath, "ps", "--status", "running", "-q")
	if err != nil {
		return fmt.Errorf("read previous Compose runtime: %w", err)
	}
	if strings.TrimSpace(running) != "" {
		snapshot.Record.RunState = RunRunning
		if err := d.verifyComposeContainers(ctx, snapshot.Record, resolvedPath); err != nil {
			return err
		}
	} else {
		snapshot.Record.RunState = RunStopped
	}
	plan.snapshot = snapshot
	return nil
}

func (d *HostDriver) executeVerifiedComposeUpgrade(ctx context.Context, rec AppRecord, plan *composeUpgradePlan, startAfter bool, res *HostInstallResult) error {
	cfg := d.appConfigDir(rec.Manifest.AppID)

	loaded := make(map[string]bool)
	names := make([]string, 0, len(plan.images))
	for name := range plan.images {
		names = append(names, name)
	}
	sort.Strings(names)
	overrides := make(map[string]map[string]string, len(plan.images))
	for _, service := range names {
		image := plan.images[service]
		if image == nil || !strings.HasPrefix(image.LocalRef, "nexvia-local/image:sha256-") {
			return fmt.Errorf("invalid immutable local image for %s", service)
		}
		if !loaded[image.LocalRef] {
			out, err := d.Runner.Run(ctx, "docker", "load", "-i", image.TarPath)
			if err != nil {
				return fmt.Errorf("docker load %s: %w (%s)", service, err, truncateLog(out))
			}
			loaded[image.LocalRef] = true
			res.CommandLog = append(res.CommandLog, fmt.Sprintf("docker load verified %s", image.LocalRef))
		}
		overrides[service] = map[string]string{"image": image.LocalRef}
	}
	if err := d.verifyComposeImages(ctx, plan.identities); err != nil {
		return err
	}
	overridePath, err := writeComposeImageOverride(overrides)
	if err != nil {
		return err
	}
	defer os.Remove(overridePath)
	source := filepath.Join(cfg, "docker-compose.yml")
	finalJSON, err := d.resolveCompose(ctx, source, overridePath, true)
	if err != nil {
		return err
	}
	finalRefs, err := composeServiceImages(finalJSON)
	if err != nil || len(finalRefs) != len(plan.identities) {
		return fmt.Errorf("resolved image override does not cover all Compose services")
	}
	for name, identity := range plan.identities {
		if finalRefs[name] != identity.LocalRef {
			return fmt.Errorf("resolved Compose image for %s does not match verified image", name)
		}
	}
	report, err := InspectResolvedComposeJSON([]byte(finalJSON), ComposePolicyOptions{
		AppID: rec.Manifest.AppID, AllowedLANBindIPs: d.composeLANIPs(), RequirePinnedDigest: false, AllowMutableTag: true,
	})
	if err != nil {
		return err
	}
	if !report.Admitted {
		return fmt.Errorf("final Compose guard rejected upgrade: %s", strings.Join(report.Violations, "; "))
	}
	finalYAML, err := d.resolveCompose(ctx, source, overridePath, false)
	if err != nil {
		return err
	}
	snapshotRaw, err := json.Marshal(plan.snapshot)
	if err != nil {
		return err
	}
	rollbackPath := filepath.Join(d.appRollbackDir(rec.Manifest.AppID), "prev.compose.json")
	plan.previousRollback, err = os.ReadFile(rollbackPath)
	if err == nil {
		plan.hadPreviousRollback = true
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := store.AtomicWriteFile(rollbackPath, snapshotRaw, 0o600); err != nil {
		return err
	}
	plan.mutated = true
	resolvedPath := filepath.Join(cfg, ".resolved.yml")
	if !startAfter && plan.snapshot.Record.RunState == RunRunning {
		if _, err := d.Runner.Run(ctx, "docker", "compose", "-p", composeProject(rec.Manifest), "-f", resolvedPath, "stop"); err != nil {
			return err
		}
	}
	if err := store.AtomicWriteFile(resolvedPath, []byte(finalYAML), 0o600); err != nil {
		return err
	}
	res.ComposeSHA256 = sha256Hex([]byte(finalYAML))
	if err := writeComposeLock(cfg, res.ComposeSHA256); err != nil {
		return err
	}
	if startAfter {
		rec.ComposeImages = plan.identities
		return d.startVerifiedCompose(ctx, rec, resolvedPath)
	}
	return nil
}

func (d *HostDriver) startVerifiedCompose(ctx context.Context, rec AppRecord, path string) error {
	if err := d.verifyResolvedComposeImages(ctx, rec, path); err != nil {
		return err
	}
	out, err := d.Runner.Run(ctx, "docker", "compose", "-p", composeProject(rec.Manifest), "-f", path, "up", "-d", "--pull=never", "--no-build", "--remove-orphans", "--wait", "--wait-timeout", "60")
	if err != nil {
		details := strings.TrimSpace(out)
		if len(details) > 800 {
			details = details[len(details)-800:]
		}
		return fmt.Errorf("Compose startup failed: %w (%s)", err, details)
	}
	return d.verifyComposeContainers(ctx, rec, path)
}

func (d *HostDriver) verifyComposeContainers(ctx context.Context, rec AppRecord, path string) error {
	for service, image := range rec.ComposeImages {
		ids, err := d.Runner.Run(ctx, "docker", "compose", "-p", composeProject(rec.Manifest), "-f", path, "ps", "--all", "-q", service)
		if err != nil || len(strings.Fields(ids)) == 0 {
			return fmt.Errorf("Compose service %s has no readable containers: %v", service, err)
		}
		for _, id := range strings.Fields(ids) {
			actual, err := d.Runner.Run(ctx, "docker", "container", "inspect", "--format", "{{.Image}}", id)
			if err != nil || strings.TrimSpace(actual) != image.ImageID {
				return fmt.Errorf("Compose service %s container %s image mismatch: %v", service, id, err)
			}
		}
	}
	return nil
}

func (d *HostDriver) readComposeRollback(appID string) (*composeRollbackSnapshot, error) {
	raw, err := os.ReadFile(filepath.Join(d.appRollbackDir(appID), "prev.compose.json"))
	if err != nil {
		return nil, err
	}
	var snap composeRollbackSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return nil, err
	}
	if snap.Record.Manifest.AppID != appID || len(snap.Resolved) == 0 || len(snap.Record.ComposeImages) == 0 {
		return nil, fmt.Errorf("invalid previous Compose snapshot")
	}
	return &snap, nil
}

func (d *HostDriver) restoreComposeSnapshot(ctx context.Context, snap *composeRollbackSnapshot) error {
	rec := snap.Record
	cfg := d.appConfigDir(rec.Manifest.AppID)
	var lock composeLockRecord
	if err := json.Unmarshal(snap.Lock, &lock); err != nil || lock.ResolvedSHA256 != sha256Hex(snap.Resolved) {
		return fmt.Errorf("previous Compose snapshot has invalid digest")
	}
	if err := d.verifyComposeImages(ctx, rec.ComposeImages); err != nil {
		return err
	}
	path := filepath.Join(cfg, ".resolved.yml")
	if rec.RunState != RunRunning {
		if _, err := d.Runner.Run(ctx, "docker", "compose", "-p", composeProject(rec.Manifest), "-f", path, "stop"); err != nil {
			return err
		}
	}
	for name, raw := range map[string][]byte{"docker-compose.yml": snap.Raw, ".resolved.yml": snap.Resolved, ".resolved.lock.json": snap.Lock} {
		if err := store.AtomicWriteFile(filepath.Join(cfg, name), raw, 0o600); err != nil {
			return err
		}
	}
	if snap.HasEnv {
		if err := store.AtomicWriteFile(filepath.Join(cfg, ".env"), snap.Env, 0o600); err != nil {
			return err
		}
	} else if err := os.Remove(filepath.Join(cfg, ".env")); err != nil && !os.IsNotExist(err) {
		return err
	}
	if snap.Params != nil {
		paramPath := d.configTransactionFiles(rec.Manifest.AppID)["params"]
		if snap.Params.Exists {
			if err := store.AtomicWriteFile(paramPath, snap.Params.Data, 0o600); err != nil {
				return err
			}
		} else if err := removeConfigTransactionFile(paramPath); err != nil {
			return err
		}
	}
	if rec.RunState == RunRunning {
		if err := d.startVerifiedCompose(ctx, rec, path); err != nil {
			return err
		}
	}
	return d.PM.UpdateAppRecord(rec)
}

// Compensate within the original task lock, even if the initiating request was cancelled.
func (d *HostDriver) compensateComposeUpgrade(plan *composeUpgradePlan, cause error) error {
	if plan == nil || !plan.mutated {
		return cause
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if err := d.restoreComposeSnapshot(ctx, plan.snapshot); err != nil {
		rec := plan.snapshot.Record
		rec.RunState = RunFailed
		rec.HealthState = HealthUnknown
		rec.LastError = fmt.Sprintf("upgrade and rollback failed: %v", err)
		return errors.Join(cause, err, d.PM.UpdateAppRecord(rec))
	}
	rollbackPath := filepath.Join(d.appRollbackDir(plan.snapshot.Record.Manifest.AppID), "prev.compose.json")
	if plan.hadPreviousRollback {
		return errors.Join(cause, store.AtomicWriteFile(rollbackPath, plan.previousRollback, 0o600))
	}
	if err := os.Remove(rollbackPath); err != nil && !os.IsNotExist(err) {
		return errors.Join(cause, err)
	}
	return cause
}

func writeComposeImageOverride(overrides map[string]map[string]string) (string, error) {
	raw, err := json.Marshal(map[string]any{"services": overrides})
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp("", "nexvia-compose-images-*.json")
	if err != nil {
		return "", err
	}
	_, writeErr := f.Write(raw)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(f.Name())
		return "", errors.Join(writeErr, closeErr)
	}
	return f.Name(), nil
}

// Check the actual resolved file as well as the local image tags before startup.
func (d *HostDriver) verifyResolvedComposeImages(ctx context.Context, rec AppRecord, path string) error {
	if len(rec.ComposeImages) == 0 {
		return nil
	}
	raw, err := d.resolveCompose(ctx, path, "", true)
	if err != nil {
		return err
	}
	if _, real := d.Runner.(OSCommandRunner); real {
		if err := validateComposeBindPaths([]byte(raw)); err != nil {
			return err
		}
	}
	refs, err := composeServiceImages(raw)
	if err != nil || len(refs) != len(rec.ComposeImages) {
		return fmt.Errorf("resolved Compose image identities are incomplete")
	}
	for service, identity := range rec.ComposeImages {
		if refs[service] != identity.LocalRef {
			return fmt.Errorf("resolved Compose service %s image does not match its verified identity", service)
		}
	}
	return d.verifyComposeImages(ctx, rec.ComposeImages)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
