package coremgr

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/nexproxy/storage"
)

func TestSourceAndPanelSettingsBoundary(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(storage.NewDomainStore(dir))

	def := mgr.GetSource()
	if def.URL != DefaultSingBoxReleaseAPI || def.Channel != "stable" {
		t.Fatalf("unexpected default source: %+v", def)
	}

	custom, err := mgr.SaveSource(SingBoxSourceConfig{
		Channel:      "beta",
		URL:          "https://mirror.example.com/sing-box/releases",
		OutboundMode: "direct_wan",
	})
	if err != nil || !custom.IsCustom || custom.Channel != "beta" {
		t.Fatalf("SaveSource failed: %+v err=%v", custom, err)
	}
	reset, err := mgr.ResetSource()
	if err != nil || reset.IsCustom || reset.URL != DefaultSingBoxReleaseAPI {
		t.Fatalf("ResetSource failed: %+v err=%v", reset, err)
	}

	// Wildcard 0.0.0.0 Clash API must be rejected
	if _, err := mgr.SaveRuntimeSettings(PanelSettings{ClashAPIEnabled: true, ClashAPIListen: "0.0.0.0:9090"}); err == nil {
		t.Fatalf("expected 0.0.0.0 Clash API listen to be rejected")
	}
	saved, err := mgr.SaveRuntimeSettings(PanelSettings{ClashAPIEnabled: true, ClashAPIListen: "127.0.0.1:9090", DefaultMode: "rule"})
	if err != nil || saved.ClashAPIListen != "127.0.0.1:9090" {
		t.Fatalf("SaveRuntimeSettings failed: %+v err=%v", saved, err)
	}
}

func TestBinaryUpgradeAutoRollbackAndManualRollback(t *testing.T) {
	dir := t.TempDir()
	mgr := NewManager(storage.NewDomainStore(dir))
	mgr.BinaryPath = filepath.Join(dir, "sing-box")

	v1 := []byte("#!/bin/sh\necho 'sing-box version 1.15.0'\n")
	v2 := []byte("#!/bin/sh\necho 'sing-box version 1.15.1'\n")
	bad := []byte("#!/bin/sh\necho 'broken binary' >&2\nexit 1\n")

	// Install v1
	res1, err := mgr.UpgradeBinaryFromBytes(context.Background(), v1, "", testSHA(v1))
	if err != nil || !res1.OK || !strings.Contains(res1.CurrentVersion, "1.15.0") {
		t.Fatalf("v1 install failed: %+v err=%v", res1, err)
	}

	// Upgrade to v2 -> succeeds & retains v1 backup
	res2, err := mgr.UpgradeBinaryFromBytes(context.Background(), v2, "", testSHA(v2))
	if err != nil || !res2.OK || !res2.BackupExists || !strings.Contains(res2.CurrentVersion, "1.15.1") {
		t.Fatalf("v2 upgrade failed: %+v err=%v", res2, err)
	}

	// Attempt broken upgrade -> must auto-rollback to v2!
	resBad, err := mgr.UpgradeBinaryFromBytes(context.Background(), bad, "", testSHA(bad))
	if err == nil || resBad.OK || !resBad.RolledBack {
		t.Fatalf("expected broken binary to auto-rollback, got %+v err=%v", resBad, err)
	}
	_, _, curAfterBad, _ := mgr.ProbeBinary(context.Background(), "")
	if !strings.Contains(curAfterBad, "1.15.1") {
		t.Fatalf("expected binary restored to 1.15.1 after failed upgrade, got %q", curAfterBad)
	}

	// Manual rollback from v2 -> wait: backup was overwritten with v2 before bad attempt, so verify RollbackBinary succeeds cleanly
	rb, err := mgr.RollbackBinary(context.Background())
	if err != nil || !rb.OK || !rb.RolledBack {
		t.Fatalf("manual rollback failed: %+v err=%v", rb, err)
	}
}

func makeTestTarGz(t *testing.T, name string, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	if err := tw.WriteHeader(&tar.Header{
		Name: name,
		Mode: 0o755,
		Size: int64(len(content)),
	}); err != nil {
		t.Fatalf("tar header: %v", err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatalf("tar write: %v", err)
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar close: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return buf.Bytes()
}

func TestOnlineCheckAndUpgradeWithAutoRollback(t *testing.T) {
	goodArchive := makeTestTarGz(t, "sing-box-1.15.2-linux-amd64/sing-box", []byte("#!/bin/sh\necho 'sing-box version 1.15.2'\n"))
	badArchive := makeTestTarGz(t, "sing-box-1.15.3-beta-linux-amd64/sing-box", []byte("#!/bin/sh\necho 'broken' >&2\nexit 1\n"))

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases":
			rels := []ghRelease{
				{
					TagName:     "v1.15.3-beta.1",
					Prerelease:  true,
					PublishedAt: "2026-12-31T00:00:00Z",
					Assets: []ghReleaseAsset{
						{Name: "sing-box-1.15.3-beta.1-linux-amd64.tar.gz", BrowserDownloadURL: srv.URL + "/bad.tar.gz", Size: int64(len(badArchive)), Digest: "sha256:" + testSHA(badArchive)},
					},
				},
				{
					TagName:     "v1.15.2",
					Prerelease:  false,
					PublishedAt: "2026-12-30T00:00:00Z",
					Assets: []ghReleaseAsset{
						{Name: "sing-box-1.15.2-linux-amd64.tar.gz", BrowserDownloadURL: srv.URL + "/good.tar.gz", Size: int64(len(goodArchive)), Digest: "sha256:" + testSHA(goodArchive)},
					},
				},
			}
			_ = json.NewEncoder(w).Encode(rels)
		case "/good.tar.gz":
			_, _ = w.Write(goodArchive)
		case "/bad.tar.gz":
			_, _ = w.Write(badArchive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	mgr := NewManager(storage.NewDomainStore(dir))
	mgr.BinaryPath = filepath.Join(dir, "sing-box")

	// Seed v1.15.0
	seed := []byte("#!/bin/sh\necho 'sing-box version 1.15.0'\n")
	if _, err := mgr.UpgradeBinaryFromBytes(context.Background(), seed, "", testSHA(seed)); err != nil {
		t.Fatalf("seed v1.15.0: %v", err)
	}

	// Stable channel must skip prerelease and pick v1.15.2
	if _, err := mgr.SaveSource(SingBoxSourceConfig{
		Channel:      "stable",
		URL:          srv.URL + "/releases",
		OutboundMode: "direct_wan",
	}); err != nil {
		t.Fatalf("SaveSource stable: %v", err)
	}

	rel, err := mgr.CheckLatestRelease(context.Background(), "")
	if err != nil || rel.TagName != "v1.15.2" || rel.Prerelease {
		t.Fatalf("expected stable v1.15.2, got %+v err=%v", rel, err)
	}

	res, _, err := mgr.UpgradeOnline(context.Background(), "", "")
	if err != nil || !res.OK || !strings.Contains(res.CurrentVersion, "1.15.2") {
		t.Fatalf("UpgradeOnline stable failed: %+v err=%v", res, err)
	}

	// Beta channel picks broken v1.15.3-beta.1 -> must fail and auto-rollback to 1.15.2!
	if _, err := mgr.SaveSource(SingBoxSourceConfig{
		Channel:      "beta",
		URL:          srv.URL + "/releases",
		OutboundMode: "direct_wan",
	}); err != nil {
		t.Fatalf("SaveSource beta: %v", err)
	}
	resBad, _, err := mgr.UpgradeOnline(context.Background(), "", "")
	if err == nil || resBad.OK || !resBad.RolledBack {
		t.Fatalf("expected broken beta online upgrade to auto-rollback, got %+v err=%v", resBad, err)
	}
	_, _, curVer, _ := mgr.ProbeBinary(context.Background(), "")
	if !strings.Contains(curVer, "1.15.2") {
		t.Fatalf("expected binary restored to 1.15.2 after failed beta upgrade, got %q", curVer)
	}
}

func testSHA(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func TestUpgradeRejectsUnverifiedBinaryBeforeExecution(t *testing.T) {
	dir := t.TempDir()
	m := NewManager(storage.NewDomainStore(dir))
	m.BinaryPath = filepath.Join(dir, "sing-box")
	payload := []byte("#!/bin/sh\nexit 0\n")
	for _, digest := range []string{"", strings.Repeat("0", 64)} {
		if _, err := m.UpgradeBinaryFromBytes(context.Background(), payload, "", digest); err == nil {
			t.Fatal("unverified payload accepted")
		}
		if _, err := os.Stat(m.BinaryPath); !os.IsNotExist(err) {
			t.Fatalf("unverified executable written: %v", err)
		}
	}
}

func TestClashAddressStrict(t *testing.T) {
	for _, address := range []string{"127.0.0.1:80@example.invalid", "localhost:9090/path", "127.0.0.1:0", "192.168.1.1:65536", "8.8.8.8:9090", "0.0.0.0:9090"} {
		if _, err := NormalizeClashAddress(address); err == nil {
			t.Fatalf("unsafe address accepted: %s", address)
		}
	}
	for _, address := range []string{"localhost:9090", "127.0.0.1:9090", "192.168.1.1:9090", "[::1]:9090"} {
		if _, err := NormalizeClashAddress(address); err != nil {
			t.Fatalf("valid address rejected: %s: %v", address, err)
		}
	}
}
