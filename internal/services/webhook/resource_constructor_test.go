package webhook

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestConstructAuthenticationType(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceJamfProWebhooks().Schema, map[string]any{"name": "test"})

	got, err := construct(d)
	if err != nil {
		t.Fatalf("construct() error = %v", err)
	}
	if got.AuthenticationType != "None" {
		t.Errorf("AuthenticationType = %q, want %q", got.AuthenticationType, "None")
	}

	validate := ResourceJamfProWebhooks().Schema["authentication_type"].ValidateFunc
	if _, errs := validate("NONE", "authentication_type"); len(errs) == 0 {
		t.Error(`validate("NONE") accepted, want error`)
	}
}
