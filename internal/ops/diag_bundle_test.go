package ops

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"io"
	"strings"
	"testing"
)

func TestRedactSensitiveTextStripsAllSecrets(t *testing.T) {
	sample := strings.Join([]string{
		"pppoe_password=SuperSecretPPPoE123",
		`telegram_bot_token: "123456:ABC-DEF-secret"`,
		"Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.secret",
		"https://user:pass123@airport.example.com/sub",
		"-----BEGIN PRIVATE KEY-----\nMIIEvQIBADANBgkqhkiG9w0BAQEF\n-----END PRIVATE KEY-----",
		"normal_field=keep-this-value",
	}, "\n")

	out, count := RedactSensitiveText(sample)
	if count < 5 {
		t.Fatalf("expected >=5 redactions, got %d: %s", count, out)
	}
	for _, forbidden := range []string{"SuperSecretPPPoE123", "123456:ABC-DEF-secret", "eyJhbGciOiJIUzI1NiJ9", "pass123", "MIIEvQIBADANBgkqhkiG9w0BAQEF"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("secret %q leaked after redaction: %s", forbidden, out)
		}
	}
	if !strings.Contains(out, "normal_field=keep-this-value") {
		t.Fatalf("non-sensitive field unexpectedly removed: %s", out)
	}
}

func TestLayeredLineDiagnosticsAndRedactedBundle(t *testing.T) {
	ctx := context.Background()
	rep := RunLayeredLineDiagnostics(ctx, "")
	if len(rep.Layers) != 6 {
		t.Fatalf("expected 6 diagnostic layers, got %d", len(rep.Layers))
	}

	res, err := GenerateRedactedDiagBundle(ctx, "0.21.0-1", map[string]string{
		"extra.txt": "api_key=leak-me-not\nstatus=ok",
	}, "")
	if err != nil {
		t.Fatalf("GenerateRedactedDiagBundle failed: %v", err)
	}
	if res.RedactedCount < 1 || res.SHA256 == "" || res.SizeBytes == 0 {
		t.Fatalf("unexpected bundle result: %+v", res)
	}
	raw, err := base64.StdEncoding.DecodeString(res.ArchiveBase64)
	if err != nil {
		t.Fatal(err)
	}
	gr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	foundExtra := false
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(tr)
		if strings.Contains(string(body), "leak-me-not") {
			t.Fatalf("secret leaked inside tar entry %s", hdr.Name)
		}
		if strings.HasSuffix(hdr.Name, "extra.txt") {
			foundExtra = true
		}
	}
	if !foundExtra {
		t.Fatalf("expected extra.txt in diagnostic bundle")
	}
}
