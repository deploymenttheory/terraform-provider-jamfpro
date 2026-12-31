package advanced_mobile_device_search

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestConstructSendsEmptyDisplayFields(t *testing.T) {
	for name, raw := range map[string]map[string]any{
		"unset": {"name": "a"},
		"empty": {"name": "a", "display_fields": []any{}},
	} {
		d := schema.TestResourceDataRaw(t, ResourceJamfProAdvancedMobileDeviceSearches().Schema, raw)
		resource, err := construct(d)
		if err != nil {
			t.Fatalf("%s: construct() error: %v", name, err)
		}
		body, err := json.Marshal(resource)
		if err != nil {
			t.Fatalf("%s: marshal: %v", name, err)
		}
		if want := `"displayFields":[]`; !strings.Contains(string(body), want) {
			t.Errorf("%s: body = %s, want it to contain %s", name, body, want)
		}
	}
}
