package appplatform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

// installCompose prepares and verifies all inputs before changing app files or
// loading images into Docker. The preview digest binds the configuration and
// every image identity, and the apply request independently rebuilds the plan.
func (d *HostDriver) installCompose(ctx context.Context, m AppManifest, req HostInstallRequest, source string, env map[string]string, trust TrustDecision) (res HostInstallResult, retErr error) {
	cfg := d.appConfigDir(m.AppID)
	staging, err := os.MkdirTemp("", "nexvia-compose-install-*")
	if err != nil {
		return res, err
	}
	defer os.RemoveAll(staging)
	path := filepath.Join(staging, "docker-compose.yml")
	if err := store.AtomicWriteFile(path, []byte(source), 0o600); err != nil {
		return res, err
	}

	// Preserve saved parameters on redeploy. A nonempty explicit map replaces
	// only the supplied keys and masked secrets retain their old values.
	params, err := d.PM.LoadAppConfigRaw(m.AppID)
	if err != nil {
		return res, err
	}
	originalParams := make(map[string]string, len(params))
	for key, value := range params {
		originalParams[key] = value
	}
	originalRecord, originalExists := d.PM.GetApp(m.AppID)
	var originalEnv []byte
	if data, err := os.ReadFile(filepath.Join(cfg, ".env")); err == nil {
		originalEnv = data
	} else if !os.IsNotExist(err) {
		return res, err
	}
	for key, value := range env {
		if value != "***CONFIGURED***" {
			params[key] = value
		}
	}
	if err := validateComposeEnv(params); err != nil {
		return res, err
	}
	envBytes := RenderDotEnv(params)
	if len(params) == 0 {
		if originalEnv != nil {
			envBytes = originalEnv
		}
	}
	if err := store.AtomicWriteFile(filepath.Join(staging, ".env"), envBytes, 0o600); err != nil {
		return res, err
	}
	resolved, err := d.resolveComposeAt(ctx, path, "", cfg, true)
	if err != nil {
		return res, err
	}
	opts := ComposePolicyOptions{AppID: m.AppID, AllowMutableTag: true, AllowPrivileged: req.AllowHighRisk, AllowHostNetwork: req.AllowHighRisk, AllowedLANBindIPs: d.composeLANIPs()}
	if _, err := InspectResolvedComposeJSON([]byte(resolved), opts); err != nil {
		return res, err
	}
	if _, real := d.Runner.(OSCommandRunner); real {
		if err := validateComposeBindPaths([]byte(resolved)); err != nil {
			return res, err
		}
	}
	refs, err := composeServiceImages(resolved)
	if err != nil {
		return res, err
	}
	mode := req.OutboundMode
	if mode == "" {
		mode = m.Runtime.OutboundDefaults.Updater
	}
	if mode == "" {
		mode = "strict_proxy"
	}
	if mode != "direct_wan" && mode != "strict_proxy" {
		return res, fmt.Errorf("invalid updater outbound mode")
	}
	names := make([]string, 0, len(refs))
	for name := range refs {
		names = append(names, name)
	}
	sort.Strings(names)
	identities := map[string]ComposeImageIdentity{}
	pulls := map[string]*PulledImageResult{}
	overrides := map[string]map[string]string{}
	archiveSHA := ""
	archivePath := ""
	if req.ImageTarPath != "" {
		archivePath, archiveSHA, identities, err = stageComposeImageArchive(req.ImageTarPath, staging, refs)
		if err != nil {
			return res, err
		}
	}
	for _, name := range names {
		ref := refs[name]
		if archivePath != "" {
			overrides[name] = map[string]string{"image": identities[name].LocalRef}
			continue
		}
		// An explicitly pinned, already present image can be used offline.
		if strings.Contains(ref, "@sha256:") {
			if id, err := d.inspectImageID(ctx, ref); err == nil {
				identities[name] = ComposeImageIdentity{SourceRef: ref, ManifestDigest: ref[strings.LastIndex(ref, "@")+1:], LocalRef: ref, ImageID: id}
				continue
			}
		}
		pulled := pulls[ref]
		if pulled == nil {
			pull := d.pullComposeImage
			if pull == nil {
				pull = pullImageWithOutbound
			}
			pulled, err = pull(ctx, ref, OutboundPullPolicy{Mode: mode, ProxyURL: req.ProxyURL}, filepath.Join(staging, fmt.Sprintf("image-%d.tar", len(pulls))), true)
			if err != nil {
				return res, fmt.Errorf("pull %s via %s: %w", ref, mode, err)
			}
			pulls[ref] = pulled
		}
		identities[name] = ComposeImageIdentity{SourceRef: ref, ManifestDigest: pulled.ManifestSHA, LocalRef: pulled.LocalRef, ImageID: pulled.ConfigDigest}
		overrides[name] = map[string]string{"image": pulled.LocalRef}
	}
	override := ""
	if len(overrides) != 0 {
		override, err = writeComposeImageOverride(overrides)
		if err != nil {
			return res, err
		}
		defer os.Remove(override)
	}
	finalJSON, err := d.resolveComposeAt(ctx, path, override, cfg, true)
	if err != nil {
		return res, err
	}
	if _, err := InspectResolvedComposeJSON([]byte(finalJSON), opts); err != nil {
		return res, err
	}
	finalRefs, err := composeServiceImages(finalJSON)
	if err != nil || len(finalRefs) != len(identities) {
		return res, fmt.Errorf("incomplete resolved image identities")
	}
	for name, image := range identities {
		if finalRefs[name] != image.LocalRef {
			return res, fmt.Errorf("image identity mismatch for %s", name)
		}
	}
	finalYAML, err := d.resolveComposeAt(ctx, path, override, cfg, false)
	if err != nil {
		return res, err
	}
	binding, err := json.Marshal(struct {
		Config, Resolved, Env, Archive, Mode string
		Manifest                             AppManifest
		Images                               map[string]ComposeImageIdentity
		StartAfter                           *bool
		HighRisk                             bool
	}{sha256Hex([]byte(source)), sha256Hex([]byte(finalJSON)), sha256Hex(envBytes), archiveSHA, mode, m, identities, req.StartAfter, req.AllowHighRisk})
	if err != nil {
		return res, err
	}
	res = HostInstallResult{Trust: trust, Action: "install", ArtifactSHA256: sha256Hex(binding), Images: identities}
	if req.Preview {
		return res, nil
	}
	if !strings.EqualFold(req.ConfirmedSHA256, res.ArtifactSHA256) {
		return res, fmt.Errorf("Compose deployment digest has not been confirmed or changed; preview again")
	}
	task, err := d.PM.BeginTask(m.AppID, "compose_deploy")
	if err != nil {
		return res, err
	}
	res.TaskID = task.TaskID
	defer func() { d.PM.FinishTask(task.TaskID, m.AppID, retErr) }()
	previous, exists := d.PM.GetApp(m.AppID)
	if originalExists != exists || !reflect.DeepEqual(originalRecord, previous) {
		return res, fmt.Errorf("application record changed; preview again")
	}
	currentParams, err := d.PM.LoadAppConfigRaw(m.AppID)
	if err != nil {
		return res, err
	}
	if !reflect.DeepEqual(originalParams, currentParams) {
		return res, fmt.Errorf("application parameters changed; preview again")
	}
	currentEnv, err := os.ReadFile(filepath.Join(cfg, ".env"))
	if err != nil && !os.IsNotExist(err) {
		return res, err
	}
	if !bytes.Equal(originalEnv, currentEnv) {
		return res, fmt.Errorf("application environment changed; preview again")
	}
	if exists && previous.InstallState == InstallInstalled {
		if previous.Manifest.DeployType != "docker_compose" {
			return res, fmt.Errorf("cannot replace installed non-Compose app")
		}
		res.Action = "upgrade"
	}
	txn, err := d.beginConfigTransaction(m.AppID, previous, exists)
	if err != nil {
		return res, err
	}
	txn.InstallCandidate = &m
	if exists && previous.InstallState == InstallInstalled {
		txn.WasRunning = d.probeState(ctx, previous).RunState == RunRunning
	}
	if err := d.writeConfigTransaction(m.AppID, txn); err != nil {
		return res, err
	}
	defer func() {
		if retErr == nil {
			retErr = d.finishConfigTransaction(m.AppID)
		}
		if retErr != nil {
			retErr = d.compensateConfigTransaction(m.AppID, txn, retErr)
		}
	}()
	if exists && previous.InstallState == InstallInstalled {
		if strings.TrimSpace(req.BackupPassphrase) != "" {
			enc, _, err := CreateAppBackup(m.AppID, previous.InstalledVersion, cfg, d.appDataDir(m.AppID), req.BackupPassphrase)
			if err != nil {
				return res, err
			}
			res.PreBackupFile = fmt.Sprintf("%s-pre-upgrade-%d.tar.gz.age", m.AppID, time.Now().UnixNano())
			if err := store.AtomicWriteFile(filepath.Join(d.BackupRoot, m.AppID, res.PreBackupFile), enc, 0o600); err != nil {
				return res, err
			}
		}
		if err := d.snapshotComposeRedeploy(ctx, txn, previous); err != nil {
			return res, err
		}
	}
	if archivePath != "" {
		if _, err := d.Runner.Run(ctx, "docker", "load", "-i", archivePath); err != nil {
			return res, err
		}
	}
	for _, pull := range pulls {
		if _, err := d.Runner.Run(ctx, "docker", "load", "-i", pull.TarPath); err != nil {
			return res, err
		}
	}
	if err := d.verifyComposeImages(ctx, identities); err != nil {
		return res, err
	}
	if err := os.MkdirAll(d.appDataDir(m.AppID), 0o750); err != nil {
		return res, err
	}
	if _, err := d.PM.SaveAppConfig(m.AppID, params); err != nil {
		return res, err
	}
	for name, data := range map[string][]byte{"docker-compose.yml": []byte(source), ".env": envBytes, ".resolved.yml": []byte(finalYAML)} {
		if err := store.AtomicWriteFile(filepath.Join(cfg, name), data, 0o600); err != nil {
			return res, err
		}
	}
	res.ComposeSHA256 = sha256Hex([]byte(finalYAML))
	if err := writeComposeLock(cfg, res.ComposeSHA256); err != nil {
		return res, err
	}
	start := !exists || !previous.ManualStopped
	if req.StartAfter != nil {
		start = *req.StartAfter
	}
	rec := AppRecord{Manifest: m, InstallState: InstallInstalled, InstalledVersion: m.Version, TrustCategory: trust.Category, ComposeImages: identities, RunState: RunStopped, HealthState: HealthUnknown, EnableState: EnableDisabled, ManualStopped: true}
	txn.RuntimeTouched = start || txn.WasRunning
	if err := d.writeConfigTransaction(m.AppID, txn); err != nil {
		txn.RuntimeTouched = false
		return res, err
	}
	if start {
		if err := d.startVerifiedCompose(ctx, rec, filepath.Join(cfg, ".resolved.yml")); err != nil {
			return res, err
		}
		probe := d.probeState(ctx, rec)
		if probe.RunState != RunRunning || probe.HealthState == HealthUnhealthy {
			return res, fmt.Errorf("Compose runtime verification failed: %s", probe.RunState)
		}
		rec.RunState, rec.HealthState, rec.EnableState, rec.ManualStopped = probe.RunState, probe.HealthState, EnableEnabled, false
	} else if txn.WasRunning {
		if _, err := d.Runner.Run(ctx, "docker", "compose", "-p", composeProject(m), "-f", filepath.Join(cfg, ".resolved.yml"), "down", "--remove-orphans"); err != nil {
			return res, err
		}
	}
	if err := d.PM.UpdateAppRecord(rec); err != nil {
		return res, err
	}
	res.App = rec
	return res, nil
}

// Snapshot the exact previously running images and configuration before replacing
// a deployment. The transaction also retains the prior manual rollback point.
func (d *HostDriver) snapshotComposeRedeploy(ctx context.Context, txn *appConfigTransaction, previous AppRecord) error {
	cfg := d.appConfigDir(previous.Manifest.AppID)
	if err := verifyComposeLock(cfg, filepath.Join(cfg, ".resolved.yml")); err != nil {
		return err
	}
	oldJSON, err := d.resolveCompose(ctx, filepath.Join(cfg, ".resolved.yml"), "", true)
	if err != nil {
		return err
	}
	refs, err := composeServiceImages(oldJSON)
	if err != nil {
		return err
	}
	if len(previous.ComposeImages) == 0 {
		originalJSON, err := d.resolveCompose(ctx, filepath.Join(cfg, "docker-compose.yml"), "", true)
		if err != nil {
			return err
		}
		originalRefs, err := composeServiceImages(originalJSON)
		if err != nil {
			return err
		}
		previous.ComposeImages = map[string]ComposeImageIdentity{}
		for name, ref := range refs {
			id, err := d.inspectImageID(ctx, ref)
			if err != nil {
				return err
			}
			previous.ComposeImages[name] = ComposeImageIdentity{SourceRef: originalRefs[name], LocalRef: ref, ImageID: id}
		}
	}
	if err := d.verifyResolvedComposeImages(ctx, previous, filepath.Join(cfg, ".resolved.yml")); err != nil {
		return err
	}
	if txn.WasRunning {
		if err := d.verifyComposeContainers(ctx, previous, filepath.Join(cfg, ".resolved.yml")); err != nil {
			return err
		}
		previous.RunState = RunRunning
	} else {
		previous.RunState = RunStopped
	}
	txn.Record = &previous
	if err := d.writeConfigTransaction(previous.Manifest.AppID, txn); err != nil {
		return err
	}
	params := txn.Files["params"]
	snap := composeRollbackSnapshot{Record: previous, Raw: txn.Files["source"].Data, Resolved: txn.Files["resolved"].Data, Lock: txn.Files["lock"].Data, Env: txn.Files["env"].Data, HasEnv: txn.Files["env"].Exists, Params: &params}
	raw, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(filepath.Join(d.appRollbackDir(previous.Manifest.AppID), "prev.compose.json"), raw, 0o600)
}

// Resolve each existing component of a bind source without following symlinks.
// This also catches a missing descendant under an already redirected parent.
func validateComposeBindPaths(raw []byte) error {
	var doc struct {
		Services map[string]struct {
			Volumes []struct{ Type, Source string } `json:"volumes"`
		} `json:"services"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return err
	}
	for name, service := range doc.Services {
		for _, volume := range service.Volumes {
			if volume.Type != "bind" {
				continue
			}
			if !filepath.IsAbs(volume.Source) {
				return fmt.Errorf("service %s bind source is not absolute", name)
			}
			current := string(os.PathSeparator)
			for _, part := range strings.Split(strings.TrimPrefix(filepath.Clean(volume.Source), current), string(os.PathSeparator)) {
				current = filepath.Join(current, part)
				info, err := os.Lstat(current)
				if os.IsNotExist(err) {
					break
				}
				if err != nil {
					return err
				}
				if info.Mode()&os.ModeSymlink != 0 {
					return fmt.Errorf("service %s bind source traverses a symbolic link: %s", name, current)
				}
			}
		}
	}
	return nil
}
