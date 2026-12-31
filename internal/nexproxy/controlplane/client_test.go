package controlplane

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClashAPIClientOperations(t *testing.T) {
	var selectedGroup, selectedNode string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer s3cr3t" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/version":
			_ = json.NewEncoder(w).Encode(map[string]string{"version": "1.11.4"})
		case r.Method == http.MethodGet && r.URL.Path == "/proxies":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"proxies": map[string]any{
					"Proxy": map[string]any{"name": "Proxy", "type": "Selector", "now": "HK-01", "all": []string{"HK-01", "JP-01"}},
				},
			})
		case r.Method == http.MethodPut && r.URL.Path == "/proxies/Proxy":
			selectedGroup = "Proxy"
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			selectedNode = body["name"]
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/proxies/HK-01/delay":
			_ = json.NewEncoder(w).Encode(map[string]int{"delay": 68})
		case r.Method == http.MethodGet && r.URL.Path == "/connections":
			_ = json.NewEncoder(w).Encode(map[string]any{"downloadTotal": 1234, "uploadTotal": 567, "connections": []any{}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "s3cr3t")
	ver, err := c.Version(context.Background())
	if err != nil || ver != "1.11.4" {
		t.Fatalf("Version failed: ver=%q err=%v", ver, err)
	}
	proxies, err := c.ListProxies(context.Background())
	if err != nil || proxies["Proxy"].Now != "HK-01" {
		t.Fatalf("ListProxies failed: %+v err=%v", proxies, err)
	}
	if err := c.SelectProxy(context.Background(), "Proxy", "JP-01"); err != nil || selectedGroup != "Proxy" || selectedNode != "JP-01" {
		t.Fatalf("SelectProxy failed: %v (%s -> %s)", err, selectedGroup, selectedNode)
	}
	delay, err := c.TestNodeDelay(context.Background(), "HK-01", "", 3000)
	if err != nil || delay != 68 {
		t.Fatalf("TestNodeDelay failed: delay=%d err=%v", delay, err)
	}
	conns, err := c.ListConnections(context.Background())
	if err != nil || conns.DownloadTotal != 1234 {
		t.Fatalf("ListConnections failed: %+v err=%v", conns, err)
	}
}
