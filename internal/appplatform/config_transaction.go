package appplatform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/miozen/nexvia/internal/store"
)

type configFileSnapshot struct {
	Exists bool        `json:"exists"`
	Data   []byte      `json:"data,omitempty"`
	Mode   os.FileMode `json:"mode,omitempty"`
}

type appConfigTransaction struct {
	Files            map[string]configFileSnapshot `json:"files"`
	Record           *AppRecord                    `json:"record,omitempty"`
	RuntimeTouched   bool                          `json:"runtime_touched"`
	InstallCandidate *AppManifest                  `json:"install_candidate,omitempty"`
	WasRunning       bool                          `json:"was_running"`
}

func (pm *PlatformManager) configTransactionPath(appID string) string {
	return filepath.Join(pm.stateDir, "app-config-transactions", appID+".json")
}

func (d *HostDriver) configTransactionFiles(appID string) map[string]string {
	cfg := d.appConfigDir(appID)
	return map[string]string{
		"params":   filepath.Join(d.PM.stateDir, "app-configs", appID+".json"),
		"env":      filepath.Join(cfg, ".env"),
		"resolved": filepath.Join(cfg, ".resolved.yml"),
		"lock":     filepath.Join(cfg, ".resolved.lock.json"),
	}
}

func (d *HostDriver) writeConfigTransaction(appID string, txn *appConfigTransaction) error {
	raw, err := json.Marshal(txn)
	if err != nil {
		return err
	}
	return store.AtomicWriteFile(d.PM.configTransactionPath(appID), raw, 0o600)
}

func (d *HostDriver) beginConfigTransaction(appID string, rec AppRecord, exists bool) (*appConfigTransaction, error) {
	if !reAppID.MatchString(appID) {
		return nil, fmt.Errorf("invalid app_id")
	}
	txn := &appConfigTransaction{Files: map[string]configFileSnapshot{}}
	if exists {
		txn.Record = &rec
	}
	paths := d.configTransactionFiles(appID)
	paths["source"] = filepath.Join(d.appConfigDir(appID), "docker-compose.yml")
	paths["composeRollback"] = filepath.Join(d.appRollbackDir(appID), "prev.compose.json")
	for key, path := range paths {
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			txn.Files[key] = configFileSnapshot{}
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("configuration path is not a regular file: %s", path)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		txn.Files[key] = configFileSnapshot{Exists: true, Data: raw, Mode: info.Mode().Perm()}
	}
	return txn, d.writeConfigTransaction(appID, txn)
}

func removeConfigTransactionFile(path string) error {
	if err := os.Remove(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func (d *HostDriver) finishConfigTransaction(appID string) error {
	return removeConfigTransactionFile(d.PM.configTransactionPath(appID))
}

func (d *HostDriver) applyConfigRuntime(ctx context.Context, appID string, txn *appConfigTransaction, rec AppRecord, action string) error {
	// Record the real pre-apply runtime state and arm recovery before running any mutation.
	txn.WasRunning = d.probeState(ctx, rec).RunState == RunRunning
	txn.RuntimeTouched = true
	if err := d.writeConfigTransaction(appID, txn); err != nil {
		txn.RuntimeTouched = false
		return err
	}
	return d.runConfigRuntime(ctx, rec, action)
}

func (d *HostDriver) runConfigRuntime(ctx context.Context, rec AppRecord, action string) error {
	if rec.Manifest.DeployType == "docker_compose" && action == "start" {
		cfg := d.appConfigDir(rec.Manifest.AppID)
		path := filepath.Join(cfg, ".resolved.yml")
		if err := verifyComposeLock(cfg, path); err != nil {
			return err
		}
		if err := d.startVerifiedCompose(ctx, rec, path); err != nil {
			return err
		}
		probe := d.probeState(ctx, rec)
		rec.RunState, rec.HealthState, rec.LastError = probe.RunState, probe.HealthState, probe.LastError
		rec.LastHealthAtUTC = time.Now().UTC().Format(time.RFC3339)
		if rec.RunState != RunRunning {
			return fmt.Errorf("Compose configuration did not reach running state")
		}
		return d.PM.UpdateAppRecord(rec)
	}
	updated, err := d.controlAppLocked(ctx, rec, action)
	if err != nil {
		return err
	}
	if action != "stop" && updated.RunState != RunRunning {
		return fmt.Errorf("component configuration did not reach running state")
	}
	return d.PM.UpdateAppRecord(updated)
}

func (d *HostDriver) restoreConfigTransaction(ctx context.Context, appID string, txn *appConfigTransaction) error {
	paths := d.configTransactionFiles(appID)
	if _, exists := txn.Files["source"]; exists {
		paths["source"] = filepath.Join(d.appConfigDir(appID), "docker-compose.yml")
	}
	if _, exists := txn.Files["composeRollback"]; exists {
		paths["composeRollback"] = filepath.Join(d.appRollbackDir(appID), "prev.compose.json")
	}
	if txn.InstallCandidate != nil && txn.RuntimeTouched {
		// Stop/remove only this app's candidate containers before restoring its files.
		// No -v: retain application data for recovery.
		// Select by the exact project label, independently of whether the
		// resolved file survived an earlier recovery attempt.
		project := composeProject(*txn.InstallCandidate)
		ids, err := d.Runner.Run(ctx, "docker", "ps", "-aq", "--filter", "label=com.docker.compose.project="+project)
		if err != nil {
			return err
		}
		if containers := strings.Fields(ids); len(containers) != 0 {
			if _, err := d.Runner.Run(ctx, "docker", append([]string{"rm", "-f"}, containers...)...); err != nil {
				return err
			}
		}
	}
	for key := range paths {
		if _, ok := txn.Files[key]; !ok {
			return fmt.Errorf("incomplete configuration recovery journal")
		}
	}
	var restoreErr error
	for key, path := range paths {
		file := txn.Files[key]
		if file.Exists {
			restoreErr = errors.Join(restoreErr, store.AtomicWriteFile(path, file.Data, file.Mode))
		} else {
			restoreErr = errors.Join(restoreErr, removeConfigTransactionFile(path))
		}
	}
	if restoreErr != nil {
		return restoreErr
	}
	if txn.Record != nil {
		if txn.RuntimeTouched && txn.Record.InstallState == InstallInstalled {
			action := "stop"
			if txn.WasRunning {
				action = "restart"
				if txn.Record.Manifest.DeployType == "docker_compose" {
					action = "start"
				}
			}
			if err := d.runConfigRuntime(ctx, *txn.Record, action); err != nil {
				return err
			}
		}
		if err := d.PM.UpdateAppRecord(*txn.Record); err != nil {
			return err
		}
	} else if txn.InstallCandidate != nil {
		if err := d.PM.removeAppRecord(appID); err != nil {
			return err
		}
	}
	return d.finishConfigTransaction(appID)
}

func (d *HostDriver) compensateConfigTransaction(appID string, txn *appConfigTransaction, cause error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	// A failed journal removal after commit may have already unlinked it.
	// Re-arm it before touching the previous configuration.
	if _, err := os.Stat(d.PM.configTransactionPath(appID)); os.IsNotExist(err) {
		if err := d.writeConfigTransaction(appID, txn); err != nil {
			cause = errors.Join(cause, fmt.Errorf("configuration recovery journal: %w", err))
		}
	}
	if err := d.restoreConfigTransaction(ctx, appID, txn); err != nil {
		if txn.Record != nil {
			rec := *txn.Record
			rec.RunState, rec.HealthState = RunFailed, HealthUnknown
			rec.LastError = "configuration recovery required"
			err = errors.Join(err, d.PM.UpdateAppRecord(rec))
		}
		return errors.Join(cause, fmt.Errorf("configuration recovery required: %w", err))
	}
	return cause
}

// ReconcileConfigTransactions restores interrupted configuration operations before
// accepting lifecycle requests. Failed recovery retains the journal and blocks
// further mutations for the affected app until a subsequent successful recovery.
func (d *HostDriver) ReconcileConfigTransactions(ctx context.Context) error {
	dir := filepath.Dir(d.PM.configTransactionPath("placeholder"))
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var failures error
	for _, entry := range entries {
		appID := entry.Name()
		if filepath.Ext(appID) != ".json" {
			continue
		}
		appID = appID[:len(appID)-5]
		if !reAppID.MatchString(appID) {
			failures = errors.Join(failures, fmt.Errorf("invalid recovery journal name"))
			continue
		}
		raw, err := os.ReadFile(d.PM.configTransactionPath(appID))
		var txn appConfigTransaction
		if err == nil {
			err = json.Unmarshal(raw, &txn)
		}
		if err == nil && ((txn.Record != nil && txn.Record.Manifest.AppID != appID) || (txn.InstallCandidate != nil && txn.InstallCandidate.AppID != appID)) {
			err = fmt.Errorf("configuration recovery app identity mismatch")
		}
		if err == nil {
			err = d.restoreConfigTransaction(ctx, appID, &txn)
		}
		if err != nil {
			failures = errors.Join(failures, fmt.Errorf("%s: %w", appID, err))
		}
	}
	return failures
}
