package computer_extension_attribute

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestConstructDataType(t *testing.T) {
	for name, tc := range map[string]struct {
		raw  map[string]any
		want string
	}{
		"default": {map[string]any{}, "String"},
		"date":    {map[string]any{"data_type": "DATE"}, "DATE"},
	} {
		got, err := construct(schema.TestResourceDataRaw(t, ResourceJamfProComputerExtensionAttributes().Schema, tc.raw))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got.DataType != tc.want {
			t.Errorf("%s: DataType = %q, want %q", name, got.DataType, tc.want)
		}
	}
}
