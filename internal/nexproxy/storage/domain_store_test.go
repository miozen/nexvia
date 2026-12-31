package storage

import (
	"sync"
	"testing"
)

func TestDomainStoreIsolationAndConcurrency(t *testing.T) {
	ds := NewDomainStore(t.TempDir())

	type coreDoc struct {
		Channel string `json:"channel"`
	}
	type dnsDoc struct {
		Mode string `json:"mode"`
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			if err := ds.Save("core", coreDoc{Channel: "stable"}); err != nil {
				t.Errorf("save core: %v", err)
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			if err := ds.Save("dns", dnsDoc{Mode: "dedicated"}); err != nil {
				t.Errorf("save dns: %v", err)
			}
		}
	}()
	wg.Wait()

	var c coreDoc
	ok, err := ds.Load("core", &c)
	if err != nil || !ok || c.Channel != "stable" {
		t.Fatalf("unexpected core load: ok=%v err=%v val=%+v", ok, err, c)
	}
	var d dnsDoc
	ok, err = ds.Load("dns", &d)
	if err != nil || !ok || d.Mode != "dedicated" {
		t.Fatalf("unexpected dns load: ok=%v err=%v val=%+v", ok, err, d)
	}

	if err := ds.Save("../escape", c); err == nil {
		t.Fatalf("expected path traversal domain name to be rejected")
	}
}
