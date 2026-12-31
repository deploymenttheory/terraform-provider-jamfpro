package file_share_distribution_point

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Unset values are sent as empty elements, not left out.
func TestConstructSendsEmptyElements(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceJamfProFileShareDistributionPoints().Schema, map[string]any{"name": "dp"})
	resource, err := construct(d)
	if err != nil {
		t.Fatal(err)
	}
	body, err := xml.Marshal(resource) //nolint:gosec // The password is empty.
	if err != nil {
		t.Fatal(err)
	}
	for _, element := range []string{
		"ipAddress", "failover_point_url", "local_path", "ssh_username", "password", "protocol", "http_url",
	} {
		if want := "<" + element + "></" + element + ">"; !strings.Contains(string(body), want) {
			t.Errorf("body is missing %s: %s", want, body)
		}
	}
}
