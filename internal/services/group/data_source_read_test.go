package group

import (
	"testing"

	jamfpro "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/groups"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/groups/mocks"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
)

// The server filter decides which names match, so the first result of the
// wanted type wins even when its name differs from the one asked for.
func TestDataSourceReadByNameTakesFirstOfType(t *testing.T) {
	mock := mocks.NewGroupsMock()
	mock.RegisterV2Mocks()
	meta := &clients.Clients{V2: &jamfpro.Client{
		JamfProAPI: &jamfpro.JamfProAPIClient{Groups: groups.NewGroups(mock)},
	}}

	for groupType, want := range map[string]string{"COMPUTER": "platform-1", "MOBILE": "platform-2"} {
		d := DataSourceJamfProGroups().TestResourceData()
		for k, v := range map[string]string{"name": "Test*", "group_type": groupType} {
			if err := d.Set(k, v); err != nil {
				t.Fatal(err)
			}
		}

		if diags := dataSourceRead(t.Context(), d, meta); diags.HasError() {
			t.Fatalf("%s: %v", groupType, diags)
		}
		if d.Id() != want {
			t.Errorf("%s: id = %q, want %q", groupType, d.Id(), want)
		}
	}
}
