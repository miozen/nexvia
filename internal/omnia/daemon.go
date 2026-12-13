package omnia

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/miozen/nexvia/internal/contract"
	"github.com/miozen/nexvia/internal/ipc"
	"github.com/miozen/nexvia/internal/omnia/convert"
)

// Daemon implements Nexvia's frozen v1.0.0 contract over /run/nexvia/omnia.sock (0660 UDS).
type Daemon struct {
	SocketPath string
	SingBoxBin string
	Store      *DataStore

	mu         sync.Mutex
	faultState contract.FaultState
	tunV4Ready bool
	tunV6Ready bool
}

func NewDaemon(sockPath, dataDir, singBoxBin string) *Daemon {
	return &Daemon{
		SocketPath: sockPath,
		SingBoxBin: singBoxBin,
		Store:      &DataStore{DataDir: dataDir},
		faultState: contract.FaultNone,
	}
}

func (d *Daemon) Server() *ipc.Server {
	uid := uint32(os.Getuid())
	return &ipc.Server{
		SocketPath:  d.SocketPath,
		AllowedUIDs: map[uint32]bool{uid: true},
		Handlers: map[string]ipc.Handler{
			"health":               d.handleHealth,
			"apply_handoff":        d.handleApplyHandoff,
			"select_singbox":       d.handleSelectSingBox,
			"validate_profile":     d.handleValidateProfile,
			"convert_subscription": d.handleConvertSubscription,
			"list_nodes":           d.handleListNodes,
			"backup_data":          d.handleBackupData,
		},
	}
}

func (d *Daemon) handleHealth(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	st, err := d.Store.Load()
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return contract.HealthReport{
		Installed:           true,
		Running:             !st.ManualStopped,
		TUNIPv4Ready:        d.tunV4Ready,
		TUNIPv6Ready:        d.tunV6Ready,
		FaultState:          d.faultState,
		PreserveManualPause: true,
		Meta:                st.Lifecycle,
	}, nil
}

func (d *Daemon) handleApplyHandoff(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Handoff   contract.TrafficHandoffSpec  `json:"handoff"`
		DualStack contract.DualStackSpec       `json:"dualstack"`
		DNS       contract.DNSServiceDirectory `json:"dns"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, fmt.Errorf("decode handoff: %w", err)
	}
	if err := p.Handoff.Validate(); err != nil {
		return nil, err
	}
	if err := p.DualStack.Validate(); err != nil {
		return nil, err
	}
	st, err := d.Store.Load()
	if err != nil {
		return nil, err
	}
	st.LastHandoff = &p.Handoff
	st.LastDualStack = &p.DualStack
	st.LastDNSDir = &p.DNS
	if err := d.Store.Save(st); err != nil {
		return nil, err
	}
	d.mu.Lock()
	d.tunV4Ready = p.DualStack.EnableIPv4
	d.tunV6Ready = p.DualStack.EnableIPv6
	d.faultState = contract.FaultNone
	d.mu.Unlock()
	return map[string]any{"applied": true, "contract_version": contract.ContractVersion}, nil
}

func (d *Daemon) handleSelectSingBox(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var cand SingBoxCandidate
	if err := json.Unmarshal(req.Payload, &cand); err != nil {
		return nil, err
	}
	st, err := d.Store.Load()
	if err != nil {
		return nil, err
	}
	if err := SelectSingBox(&st, cand); err != nil {
		return nil, err
	}
	if err := d.Store.Save(st); err != nil {
		return nil, err
	}
	return st.Lifecycle, nil
}

func (d *Daemon) handleValidateProfile(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	rendered, preserved, err := RenderRuntimeProfile(req.Payload, "base_dns")
	if err != nil {
		return nil, err
	}
	checked := false
	if d.SingBoxBin != "" {
		if err := CheckWithSingBox(ctx, d.SingBoxBin, rendered); err != nil {
			return nil, err
		}
		checked = true
	}
	return map[string]any{
		"valid":                true,
		"x_rule_preserved_cnt": len(preserved),
		"singbox_checked":      checked,
	}, nil
}

func (d *Daemon) handleConvertSubscription(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	var p struct {
		Source    string                 `json:"source"`
		Raw       string                 `json:"raw"`
		Operators convert.OperatorConfig `json:"operators"`
	}
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, fmt.Errorf("decode convert_subscription: %w", err)
	}
	if p.Source == "" {
		p.Source = "subscription"
	}
	res, err := convert.Convert(p.Raw, p.Source, p.Operators)
	if err != nil {
		return nil, err
	}
	checked := false
	if d.SingBoxBin != "" {
		cfgBytes, err := convert.RenderSingBoxCheckConfig(res.Nodes)
		if err != nil {
			return nil, err
		}
		if err := CheckWithSingBox(ctx, d.SingBoxBin, cfgBytes); err != nil {
			return nil, fmt.Errorf("sing-box check converted outbounds failed: %w", err)
		}
		checked = true
	}
	if err := d.Store.SaveNodes(p.Source, res.Nodes); err != nil {
		return nil, err
	}
	return map[string]any{
		"source":          p.Source,
		"node_count":      len(res.Nodes),
		"outbound_count":  len(res.Outbounds),
		"singbox_checked": checked,
		"nodes":           res.Nodes,
	}, nil
}

func (d *Daemon) handleListNodes(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	return d.Store.LoadNodes()
}

func (d *Daemon) handleBackupData(ctx context.Context, peer ipc.PeerCred, req ipc.Request) (any, error) {
	name := req.Target
	if name == "" {
		name = "omnia-backup.json"
	}
	dest := filepath.Join(d.Store.DataDir, "backups", name)
	sha, err := d.Store.ExportIndependentBackup(dest)
	if err != nil {
		return nil, err
	}
	return map[string]any{"backup_file": dest, "sha256": sha}, nil
}
