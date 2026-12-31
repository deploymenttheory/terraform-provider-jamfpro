package printer

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestConstructSendsEmptyFields(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceJamfProPrinters().Schema, map[string]any{
		"name":          "tf-testing-printer",
		"category_name": "",
		"ppd_path":      "",
	})

	resource, err := construct(d)
	if err != nil {
		t.Fatalf("construct() error = %v", err)
	}
	body, err := xml.Marshal(resource)
	if err != nil {
		t.Fatalf("xml.Marshal() error = %v", err)
	}

	for _, field := range []string{"category", "uri", "CUPS_name", "location", "model", "info", "notes", "ppd", "ppd_path", "ppd_contents"} {
		if want := "<" + field + "></" + field + ">"; !strings.Contains(string(body), want) {
			t.Errorf("body = %s, want it to contain %s", body, want)
		}
	}
}
