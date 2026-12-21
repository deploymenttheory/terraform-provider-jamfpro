package webhook

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// unknownValue is how the SDK marks a value not known until apply (hcl2shim.UnknownVariableValue).
const unknownValue = "74D93920-ED26-11E3-AC10-0800200C9A66"

func TestValidateAuthenticationRequirements(t *testing.T) {
	base := map[string]any{
		"name":         "example",
		"enabled":      true,
		"url":          "https://example.com/hook",
		"content_type": "application/json",
		"event":        "ComputerAdded",
	}
	tests := []struct {
		name    string
		config  map[string]any
		wantErr string
	}{
		{name: "basic without username", config: map[string]any{"authentication_type": "BASIC", "password": "secret"}, wantErr: "'username' must be provided"},
		{name: "basic without password", config: map[string]any{"authentication_type": "BASIC", "username": "hook"}, wantErr: "'password' must be provided"},
		{name: "basic with credentials", config: map[string]any{"authentication_type": "BASIC", "username": "hook", "password": "secret"}},
		{name: "basic with unknown password", config: map[string]any{"authentication_type": "BASIC", "username": "hook", "password": unknownValue}},
		{name: "header without credentials", config: map[string]any{"authentication_type": "HEADER", "header": "X-Token: abc"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := map[string]any{}
			for k, v := range base {
				raw[k] = v
			}
			for k, v := range tt.config {
				raw[k] = v
			}
			cfg := terraform.NewResourceConfigRaw(raw)
			_, err := ResourceJamfProWebhooks().Diff(context.Background(), nil, cfg, nil)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("want error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}
