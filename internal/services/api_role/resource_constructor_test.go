package api_role

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestConstructOmitsEmptyValues(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceJamfProAPIRoles().Schema, map[string]any{
		"display_name": "",
		"privileges":   []any{},
	})

	resource, err := construct(context.Background(), d, &clients.Clients{})
	if err != nil {
		t.Fatalf("construct: %v", err)
	}

	body, err := json.Marshal(resource)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if got, want := string(body), "{}"; got != want {
		t.Errorf("request body = %s, want %s", got, want)
	}
}
