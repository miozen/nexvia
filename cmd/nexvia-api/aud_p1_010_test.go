package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/miozen/nexvia/internal/auth"
	"github.com/miozen/nexvia/internal/domain"
)

func TestAUDP1010ThreeRoleCredentialProjectionAndMasking(t *testing.T) {
	cfg := domain.BaseConfig{
		WANs: []domain.WANConfig{
			{Name: "wan1", Interface: "enp1s0", Mode: domain.WANModePPPoE, PPPoEUser: "isp-user", PPPoEPass: "SYNTHETIC_PPPOE_SECRET_999"},
		},
	}
	rawEnv, _ := json.Marshal(map[string]any{"version": 1, "config": cfg})

	// 1. ALL 3 roles MUST receive masked PPPoEPass (zero plaintext leak even for operator & superadmin normal reads)
	for _, role := range []auth.Role{auth.RoleReadOnly, auth.RoleOperator, auth.RoleSuperAdmin} {
		out := string(sanitizeBaseConfigPayload(rawEnv, role))
		if strings.Contains(out, "SYNTHETIC_PPPOE_SECRET_999") {
			t.Fatalf("role %s leaked plaintext PPPoEPass in base config payload: %s", role, out)
		}
		if !strings.Contains(out, domain.RedactedSecretMarker) {
			t.Fatalf("role %s missing RedactedSecretMarker in base config payload: %s", role, out)
		}
	}

	// 2. RestoreRedactedSecrets preserves secret on masked write, updates on new secret, clears on __CLEAR__
	nextMasked := cfg
	nextMasked.WANs = []domain.WANConfig{{Name: "wan1", PPPoEPass: domain.RedactedSecretMarker}}
	restored := domain.RestoreRedactedSecrets(cfg, nextMasked)
	if restored.WANs[0].PPPoEPass != "SYNTHETIC_PPPOE_SECRET_999" {
		t.Fatalf("expected masked write to preserve existing PPPoEPass, got %q", restored.WANs[0].PPPoEPass)
	}

	nextClear := cfg
	nextClear.WANs = []domain.WANConfig{{Name: "wan1", PPPoEPass: "__CLEAR__"}}
	cleared := domain.RestoreRedactedSecrets(cfg, nextClear)
	if cleared.WANs[0].PPPoEPass != "" {
		t.Fatalf("expected __CLEAR__ to wipe PPPoEPass, got %q", cleared.WANs[0].PPPoEPass)
	}

	// 3. sanitizeJSONSecrets scrubs nested Omnia/NexProxy credentials
	proxyPayload := json.RawMessage(`{
		"telegram_bot_token": "SYNTHETIC_TG_BOT_TOKEN_12345",
		"secret": "SYNTHETIC_CLASH_SECRET_888",
		"nodes": [{"name":"hk-1","password":"SYNTHETIC_NODE_PASS_777","uuid":"SYNTHETIC_UUID_555"}]
	}`)
	scrubbed := string(sanitizeJSONSecrets(proxyPayload))
	for _, leak := range []string{"SYNTHETIC_TG_BOT_TOKEN_12345", "SYNTHETIC_CLASH_SECRET_888", "SYNTHETIC_NODE_PASS_777", "SYNTHETIC_UUID_555"} {
		if strings.Contains(scrubbed, leak) {
			t.Fatalf("sanitizeJSONSecrets leaked %q: %s", leak, scrubbed)
		}
	}
}

func TestProjectOmniaOrdinaryRoleSecrets(t *testing.T) {
	raw := json.RawMessage(`{"clash_api_secret":"CLASH-SENSITIVE","nexbot_api_token":"BOT-SENSITIVE","content":"CONFIG-SENSITIVE","subscriptions":[{"url":"URL-SENSITIVE","payload":"PAYLOAD-SENSITIVE"}]}`)
	result := string(projectOmniaResponse(raw, auth.RoleOperator))
	for _, secret := range []string{"CLASH-SENSITIVE", "BOT-SENSITIVE", "CONFIG-SENSITIVE", "URL-SENSITIVE", "PAYLOAD-SENSITIVE"} {
		if strings.Contains(result, secret) {
			t.Fatalf("secret leaked: %s", secret)
		}
	}
}
