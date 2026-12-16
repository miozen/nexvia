package appplatform

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// MinisignPublicKey represents a parsed Ed25519 minisign public key (RW + 8-byte KeyID + 32-byte pubkey).
type MinisignPublicKey struct {
	KeyIDHex string
	KeyID    [8]byte
	Pub      ed25519.PublicKey
}

// GenerateMinisignKeypair creates an Ed25519 minisign keypair for signing & verification tests.
func GenerateMinisignKeypair() (pubEncoded string, keyIDHex string, priv ed25519.PrivateKey, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", nil, err
	}
	var keyID [8]byte
	if _, err := rand.Read(keyID[:]); err != nil {
		return "", "", nil, err
	}
	raw := make([]byte, 0, 42)
	raw = append(raw, 'R', 'W')
	raw = append(raw, keyID[:]...)
	raw = append(raw, pub...)
	return base64.StdEncoding.EncodeToString(raw), hex.EncodeToString(keyID[:]), priv, nil
}

// ParseMinisignPublicKey parses a standard minisign public key (single base64 line or 2-line pub file).
func ParseMinisignPublicKey(encoded string) (*MinisignPublicKey, error) {
	lines := strings.Split(strings.TrimSpace(encoded), "\n")
	b64 := strings.TrimSpace(lines[len(lines)-1])
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, fmt.Errorf("invalid minisign public key base64: %w", err)
	}
	if len(raw) != 42 || raw[0] != 'R' || raw[1] != 'W' {
		return nil, errors.New("invalid minisign public key format (expected 42 bytes starting with RW)")
	}
	var k MinisignPublicKey
	copy(k.KeyID[:], raw[2:10])
	k.KeyIDHex = hex.EncodeToString(k.KeyID[:])
	k.Pub = ed25519.PublicKey(append([]byte(nil), raw[10:42]...))
	return &k, nil
}

// SignMinisign produces a standard 4-line minisign signature (pure Ed25519 "Ed" + global trusted-comment signature).
func SignMinisign(payload []byte, keyIDHex string, priv ed25519.PrivateKey, trustedComment string) (string, error) {
	keyIDBytes, err := hex.DecodeString(keyIDHex)
	if err != nil || len(keyIDBytes) != 8 {
		return "", errors.New("keyIDHex must be 16 hex chars (8 bytes)")
	}
	sig := ed25519.Sign(priv, payload)
	sigBlob := make([]byte, 0, 74)
	sigBlob = append(sigBlob, 'E', 'd')
	sigBlob = append(sigBlob, keyIDBytes...)
	sigBlob = append(sigBlob, sig...)

	if strings.TrimSpace(trustedComment) == "" {
		trustedComment = "trusted comment: nexvia-app-artifact"
	} else if !strings.HasPrefix(trustedComment, "trusted comment: ") {
		trustedComment = "trusted comment: " + trustedComment
	}
	commentBody := strings.TrimPrefix(trustedComment, "trusted comment: ")
	globalInput := append(append([]byte(nil), sig...), []byte(commentBody)...)
	globalSig := ed25519.Sign(priv, globalInput)

	return strings.Join([]string{
		"untrusted comment: signature from nexvia minisign",
		base64.StdEncoding.EncodeToString(sigBlob),
		trustedComment,
		base64.StdEncoding.EncodeToString(globalSig),
	}, "\n") + "\n", nil
}

// VerifyMinisign cryptographically verifies a 4-line minisign signature against payload and public key,
// validating keyID match, Ed25519 payload signature, and global trusted-comment signature.
func VerifyMinisign(payload []byte, sigText string, pubEncoded string) error {
	pub, err := ParseMinisignPublicKey(pubEncoded)
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimSpace(sigText), "\n")
	if len(lines) < 4 {
		return errors.New("invalid minisign signature: expected 4 lines")
	}
	sigBlob, err := base64.StdEncoding.DecodeString(strings.TrimSpace(lines[1]))
	if err != nil || len(sigBlob) != 74 {
		return errors.New("invalid minisign signature payload blob")
	}
	if sigBlob[0] != 'E' || sigBlob[1] != 'd' {
		return fmt.Errorf("unsupported minisign algorithm %q (expected Ed)", string(sigBlob[0:2]))
	}
	if hex.EncodeToString(sigBlob[2:10]) != pub.KeyIDHex {
		return errors.New("minisign key ID mismatch")
	}
	payloadSig := sigBlob[10:74]
	if !ed25519.Verify(pub.Pub, payload, payloadSig) {
		return errors.New("minisign Ed25519 payload signature invalid")
	}
	tcLine := strings.TrimSpace(lines[2])
	if !strings.HasPrefix(tcLine, "trusted comment: ") {
		return errors.New("invalid minisign trusted comment line")
	}
	commentBody := strings.TrimPrefix(tcLine, "trusted comment: ")
	globalSig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(lines[3]))
	if err != nil || len(globalSig) != ed25519.SignatureSize {
		return errors.New("invalid minisign global signature")
	}
	globalInput := append(append([]byte(nil), payloadSig...), []byte(commentBody)...)
	if !ed25519.Verify(pub.Pub, globalInput, globalSig) {
		return errors.New("minisign global trusted-comment signature invalid")
	}
	return nil
}
