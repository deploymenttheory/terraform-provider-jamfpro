package mac_application

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestConstructVPPWithoutBlock(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceSchema().Schema, map[string]any{"name": "app"})

	resource, err := construct(d)
	if err != nil {
		t.Fatal(err)
	}

	body, err := xml.Marshal(resource)
	if err != nil {
		t.Fatal(err)
	}

	if want := "<vpp><vpp_admin_account_id>0</vpp_admin_account_id></vpp>"; !strings.Contains(string(body), want) {
		t.Errorf("body %s does not contain %s", body, want)
	}
}
