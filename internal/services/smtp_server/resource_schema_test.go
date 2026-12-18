package smtp_server

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

func credentialClientIDSchema(t *testing.T, block string) *schema.Schema {
	t.Helper()
	credentials := ResourceJamfProSMTPServer().Schema[block].Elem.(*schema.Resource)
	return credentials.Schema["client_id"]
}

func TestGoogleMailClientIDValidation(t *testing.T) {
	clientID := credentialClientIDSchema(t, "google_mail_credentials")
	path := cty.GetAttrPath("google_mail_credentials").IndexInt(0).GetAttr("client_id")

	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{"Google OAuth client ID", "123456789012-abcdefghijklmnopqrstuvwxyz012345.apps.googleusercontent.com", true},
		{"GUID", "8f14e45f-ceea-4c2b-9b6d-2a1c3f9e7d10", true},
		{"wrong domain", "123456789012-abcdefghijklmnopqrstuvwxyz012345.apps.example.com", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := clientID.ValidateDiagFunc(tt.value, path)
			assert.Equal(t, !tt.valid, diags.HasError(), "client_id %q: %v", tt.value, diags)
		})
	}
}

func TestGraphAPIClientIDValidationUnchanged(t *testing.T) {
	clientID := credentialClientIDSchema(t, "graph_api_credentials")
	path := cty.GetAttrPath("graph_api_credentials").IndexInt(0).GetAttr("client_id")

	assert.False(t, clientID.ValidateDiagFunc("8f14e45f-ceea-4c2b-9b6d-2a1c3f9e7d10", path).HasError())
	assert.True(t, clientID.ValidateDiagFunc("not-a-client-id", path).HasError())
}
