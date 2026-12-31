package subscription

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/miozen/nexvia/internal/appplatform"
	"github.com/miozen/nexvia/internal/nexproxy/convert"
	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

// Subscription defines one managed proxy subscription source with strict outbound and conversion operators.
type Subscription struct {
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	URL           string                 `json:"url"`
	Enabled       bool                   `json:"enabled"`
	OutboundMode  string                 `json:"outbound_mode"` // direct_wan | strict_proxy
	UserAgent     string                 `json:"user_agent,omitempty"`
	Operators     []convert.OperatorSpec `json:"operators,omitempty"`
	NodeCount     int                    `json:"node_count"`
	LastFormat    string                 `json:"last_format,omitempty"`
	LastStatus    string                 `json:"last_status,omitempty"` // ok | error | idle
	LastError     string                 `json:"last_error,omitempty"`
	LastUpdatedAt string                 `json:"last_updated_at,omitempty"`
	Traffic       *convert.TrafficInfo   `json:"traffic,omitempty"`
}

type subsDoc struct {
	Subscriptions []Subscription `json:"subscriptions"`
}

type nodesSnapshotDoc struct {
	BySource map[string][]convert.NodeIR `json:"by_source"`
}

// FetchResult summarizes a subscription refresh execution.
type FetchResult struct {
	Subscription  Subscription         `json:"subscription"`
	Format        string               `json:"format"`
	RawCount      int                  `json:"raw_count"`
	FinalCount    int                  `json:"final_count"`
	Skipped       int                  `json:"skipped"`
	KeptOldBackup bool                 `json:"kept_old_backup"`
	Traffic       *convert.TrafficInfo `json:"traffic,omitempty"`
}

// Manager owns subscription CRUD, strict-outbound fetching, conversion, and fail-safe node snapshots.
type Manager struct {
	Store *storage.DomainStore
	mu    sync.Mutex
}

func NewManager(ds *storage.DomainStore) *Manager {
	return &Manager{Store: ds}
}

func (m *Manager) List() ([]Subscription, error) {
	var doc subsDoc
	_, err := m.Store.Load("subscriptions", &doc)
	if err != nil {
		return nil, err
	}
	if doc.Subscriptions == nil {
		return []Subscription{}, nil
	}
	return doc.Subscriptions, nil
}

func (m *Manager) Save(sub Subscription) (Subscription, error) {
	sub.Name = strings.TrimSpace(sub.Name)
	sub.URL = strings.TrimSpace(sub.URL)
	if sub.Name == "" {
		return Subscription{}, fmt.Errorf("subscription name is required")
	}
	u, err := url.Parse(sub.URL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return Subscription{}, fmt.Errorf("subscription url must be a valid http(s) URL")
	}
	if sub.OutboundMode != "strict_proxy" {
		sub.OutboundMode = "direct_wan"
	}
	if sub.ID == "" {
		sub.ID = fmt.Sprintf("sub-%d", time.Now().UnixNano())
		sub.LastStatus = "idle"
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	var doc subsDoc
	_, _ = m.Store.Load("subscriptions", &doc)
	updated := false
	for i := range doc.Subscriptions {
		if doc.Subscriptions[i].ID == sub.ID {
			// Preserve runtime telemetry fields on metadata edit
			sub.NodeCount = doc.Subscriptions[i].NodeCount
			sub.LastFormat = doc.Subscriptions[i].LastFormat
			sub.LastStatus = doc.Subscriptions[i].LastStatus
			sub.LastError = doc.Subscriptions[i].LastError
			sub.LastUpdatedAt = doc.Subscriptions[i].LastUpdatedAt
			sub.Traffic = doc.Subscriptions[i].Traffic
			doc.Subscriptions[i] = sub
			updated = true
			break
		}
	}
	if !updated {
		doc.Subscriptions = append(doc.Subscriptions, sub)
	}
	if err := m.Store.Save("subscriptions", doc); err != nil {
		return Subscription{}, err
	}
	return sub, nil
}

func (m *Manager) Delete(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("subscription id is required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var doc subsDoc
	_, _ = m.Store.Load("subscriptions", &doc)
	var next []Subscription
	for _, s := range doc.Subscriptions {
		if s.ID != id {
			next = append(next, s)
		}
	}
	doc.Subscriptions = next
	if err := m.Store.Save("subscriptions", doc); err != nil {
		return err
	}
	var snap nodesSnapshotDoc
	if ok, _ := m.Store.Load("nodes_snapshot", &snap); ok && snap.BySource != nil {
		delete(snap.BySource, id)
		_ = m.Store.Save("nodes_snapshot", snap)
	}
	return nil
}

// ListAllNodes returns all merged nodes across all saved subscription snapshots.
func (m *Manager) ListAllNodes() []convert.NodeIR {
	var snap nodesSnapshotDoc
	if ok, err := m.Store.Load("nodes_snapshot", &snap); err != nil || !ok || snap.BySource == nil {
		return []convert.NodeIR{}
	}
	var out []convert.NodeIR
	for _, list := range snap.BySource {
		out = append(out, list...)
	}
	return out
}

// Fetch pulls a subscription using strict outbound isolation, parses Subscription-Userinfo,
// runs the native conversion pipeline, and retains the previous good snapshot on any failure.
func (m *Manager) Fetch(ctx context.Context, id, explicitProxyURL string) (FetchResult, error) {
	subs, err := m.List()
	if err != nil {
		return FetchResult{}, err
	}
	var target *Subscription
	for i := range subs {
		if subs[i].ID == id {
			cp := subs[i]
			target = &cp
			break
		}
	}
	if target == nil {
		return FetchResult{}, fmt.Errorf("subscription %q not found", id)
	}

	proxyURL := strings.TrimSpace(explicitProxyURL)
	if target.OutboundMode == "strict_proxy" && proxyURL == "" {
		proxyURL = "http://127.0.0.1:7890"
	}

	recordFailure := func(fetchErr error) (FetchResult, error) {
		target.LastStatus = "error"
		target.LastError = fetchErr.Error()
		target.LastUpdatedAt = time.Now().UTC().Format(time.RFC3339)
		_ = m.updateTelemetry(*target)
		return FetchResult{Subscription: *target, KeptOldBackup: true}, fetchErr
	}

	client, _, err := appplatform.BuildIsolatedHTTPClient(appplatform.OutboundPullPolicy{
		Mode:     target.OutboundMode,
		ProxyURL: proxyURL,
	}, 25*time.Second)
	if err != nil {
		return recordFailure(fmt.Errorf("outbound %s unavailable (no fallback): %w", target.OutboundMode, err))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.URL, nil)
	if err != nil {
		return recordFailure(err)
	}
	ua := strings.TrimSpace(target.UserAgent)
	if ua == "" {
		ua = "NexProxy/1.0 sing-box"
	}
	req.Header.Set("User-Agent", ua)

	resp, err := client.Do(req)
	if err != nil {
		return recordFailure(fmt.Errorf("fetch via %s failed: %w", target.OutboundMode, err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return recordFailure(fmt.Errorf("subscription returned HTTP %d", resp.StatusCode))
	}
	rawBytes, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return recordFailure(fmt.Errorf("read response: %w", err))
	}

	traffic := convert.ParseSubscriptionUserinfo(resp.Header.Get("Subscription-Userinfo"))
	rep, err := convert.RunPipeline(string(rawBytes), target.ID, target.Operators, false)
	if err != nil {
		return recordFailure(fmt.Errorf("convert failed (old snapshot preserved): %w", err))
	}
	if rep.FinalCount == 0 {
		return recordFailure(fmt.Errorf("subscription yielded 0 valid nodes after filtering (old snapshot preserved)"))
	}

	// Atomically persist new node snapshot for this subscription only.
	m.mu.Lock()
	var snap nodesSnapshotDoc
	_, _ = m.Store.Load("nodes_snapshot", &snap)
	if snap.BySource == nil {
		snap.BySource = map[string][]convert.NodeIR{}
	}
	snap.BySource[target.ID] = rep.Nodes
	saveSnapErr := m.Store.Save("nodes_snapshot", snap)
	m.mu.Unlock()
	if saveSnapErr != nil {
		return recordFailure(saveSnapErr)
	}

	target.NodeCount = rep.FinalCount
	target.LastFormat = rep.Format
	target.LastStatus = "ok"
	target.LastError = ""
	target.LastUpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if traffic != nil {
		target.Traffic = traffic
	}
	_ = m.updateTelemetry(*target)

	return FetchResult{
		Subscription: *target,
		Format:       rep.Format,
		RawCount:     rep.RawCount,
		FinalCount:   rep.FinalCount,
		Skipped:      rep.Skipped,
		Traffic:      traffic,
	}, nil
}

func (m *Manager) updateTelemetry(sub Subscription) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var doc subsDoc
	_, _ = m.Store.Load("subscriptions", &doc)
	for i := range doc.Subscriptions {
		if doc.Subscriptions[i].ID == sub.ID {
			doc.Subscriptions[i] = sub
			return m.Store.Save("subscriptions", doc)
		}
	}
	return nil
}
