package omnia

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSingBoxSupervisorAndExtraStateAndRemoteFetch(t *testing.T) {
	dir := t.TempDir()
	sup := NewSingBoxSupervisor("/nonexistent/sing-box-bin")
	st := sup.Status()
	if st.Running {
		t.Fatalf("expected running=false when binary missing")
	}

	ds := &DataStore{DataDir: dir}
	ex := ds.LoadExtra()
	if ex.ProxyDNS.DefaultDomainResolver != "base_dns" {
		t.Fatalf("expected default_domain_resolver=base_dns, got %+v", ex.ProxyDNS)
	}
	ex.PolicyGroups = append(ex.PolicyGroups, PolicyGroupSpec{Tag: "hk-group", Type: "selector", Outbounds: []string{"direct"}})
	if err := ds.SaveExtra(ex); err != nil {
		t.Fatalf("save extra: %v", err)
	}
	reloaded := ds.LoadExtra()
	if len(reloaded.PolicyGroups) < 3 {
		t.Fatalf("expected persisted policy groups, got %d", len(reloaded.PolicyGroups))
	}

	// Test real HTTP subscription fetch
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ss://YWVzLTI1Ni1nY206cGFzcw@1.2.3.4:8388#HK-Test\n"))
	}))
	defer ts.Close()
	body, err := FetchRemoteURL(context.Background(), ts.URL, "direct_wan", "")
	if err != nil || len(body) == 0 {
		t.Fatalf("FetchRemoteURL failed: err=%v body=%q", err, string(body))
	}
	// strict_proxy without proxy endpoint must refuse (zero silent direct leak)
	if _, err := FetchRemoteURL(context.Background(), ts.URL, "strict_proxy", ""); err == nil {
		t.Fatal("expected strict_proxy without proxyURL to fail")
	}
}
