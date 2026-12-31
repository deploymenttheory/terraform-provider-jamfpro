package api_integration

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestConstructOmitsFalseAndEmpty(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceJamfProApiIntegrations().Schema, map[string]any{
		"display_name":         "",
		"enabled":              false,
		"authorization_scopes": []any{"Read Buildings"},
	})

	resource, err := construct(d)
	if err != nil {
		t.Fatalf("construct() error = %v", err)
	}
	body, err := json.Marshal(resource)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	if got, want := string(body), `{"authorizationScopes":["Read Buildings"]}`; got != want {
		t.Errorf("request body = %s, want %s", got, want)
	}
}
