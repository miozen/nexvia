package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func buildMaliciousTarGz(t *testing.T, hdr *tar.Header, body []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if len(body) > 0 {
		if _, err := tw.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	_ = tw.Close()
	_ = gzw.Close()
	return buf.Bytes()
}

func TestAgeEncryptionMaliciousTarDefenseNICRebindAndRetention(t *testing.T) {
	pass := "Nexvia-Test-Passphrase-2026!"
	manifest := Manifest{
		Scope:              "base",
		SourceHostname:     "nexvia-j4125",
		NICRoles:           map[string]string{"wan1": "eth0", "lan1": "eth1"},
		OptionalComponents: []string{"omnia", "docker"},
	}

	// 1. D75: base backup must reject embedding independent Omnia data
	if _, _, err := CreateEncryptedArchive(manifest, map[string][]byte{
		"components/omnia/state.json": []byte(`{}`),
	}, pass); err == nil {
		t.Fatal("expected D75 boundary to reject omnia data inside base backup")
	}

	// 2. Round-trip age encrypt/decrypt + safe extract
	enc, sha, err := CreateEncryptedArchive(manifest, map[string][]byte{
		"config/network.json": []byte(`{"lan":"10.10.10.1/24"}`),
	}, pass)
	if err != nil || len(sha) != 64 {
		t.Fatalf("encrypt failed: %v", err)
	}
	if _, err := DecryptArchive(enc, "wrong-passphrase"); err == nil {
		t.Fatal("expected wrong passphrase to fail age decrypt")
	}
	// Tamper ciphertext byte -> authenticated AEAD must reject
	tampered := append([]byte(nil), enc...)
	tampered[len(tampered)-5] ^= 0xff
	if _, err := DecryptArchive(tampered, pass); err == nil {
		t.Fatal("expected tampered age archive to fail")
	}

	tgz, err := DecryptArchive(enc, pass)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	stage := filepath.Join(t.TempDir(), "stage")
	gotM, files, err := SafeExtractTarGz(tgz, stage)
	if err != nil || gotM.SourceHostname != "nexvia-j4125" || len(files) != 2 {
		t.Fatalf("safe extract failed: m=%+v files=%v err=%v", gotM, files, err)
	}

	// 3. Malicious tar.gz attacks must all be rejected
	attacks := []*tar.Header{
		{Name: "../../etc/shadow", Mode: 0o600, Size: 4, Typeflag: tar.TypeReg},
		{Name: "/etc/passwd", Mode: 0o600, Size: 4, Typeflag: tar.TypeReg},
		{Name: "evil-link", Mode: 0o777, Typeflag: tar.TypeSymlink, Linkname: "/etc/shadow"},
		{Name: "evil-hard", Mode: 0o600, Typeflag: tar.TypeLink, Linkname: "/etc/passwd"},
		{Name: "evil-fifo", Mode: 0o600, Typeflag: tar.TypeFifo},
	}
	for _, atk := range attacks {
		var body []byte
		if atk.Size > 0 {
			body = []byte("evil")
		}
		bad := buildMaliciousTarGz(t, atk, body)
		if _, _, err := SafeExtractTarGz(bad, filepath.Join(t.TempDir(), "atk")); err == nil {
			t.Fatalf("expected malicious tar entry %q (type=%q) to be rejected", atk.Name, string(atk.Typeflag))
		}
	}

	// 4. Heterogeneous NIC rebinding (eth0..1 -> enp1s0..2)
	rebound, err := RebindHeterogeneousNICs(
		manifest.NICRoles,
		[]string{"enp1s0", "enp2s0", "enp3s0", "enp4s0"},
		map[string]string{"eth0": "enp1s0", "eth1": "enp2s0"},
	)
	if err != nil || rebound["wan1"] != "enp1s0" || rebound["lan1"] != "enp2s0" {
		t.Fatalf("NIC rebind failed: %v (%v)", rebound, err)
	}
	if _, err := RebindHeterogeneousNICs(
		manifest.NICRoles,
		[]string{"enp1s0"},
		map[string]string{"eth0": "enp1s0", "eth1": "enp1s0"},
	); err == nil {
		t.Fatal("expected duplicate target NIC assignment to fail")
	}

	// 5. 7-copy retention policy
	rs := RetentionStore{Dir: filepath.Join(t.TempDir(), "backups")}
	for i := 1; i <= 9; i++ {
		if _, err := rs.SaveWithRetention(fmt.Sprintf("backup-%02d.age", i), enc); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := os.ReadDir(rs.Dir)
	if len(entries) != MaxRetentionCopies {
		t.Fatalf("expected %d retained backups, got %d", MaxRetentionCopies, len(entries))
	}
}
