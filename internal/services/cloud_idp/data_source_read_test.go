package cloud_idp

import (
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/cloud_idp"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/cloud_idp/mocks"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Only the list response has enabled, so it shows which endpoint each lookup used.
func TestDataSourceReadEnabled(t *testing.T) {
	mock := mocks.NewCloudIdpMock()
	provider := `"id":"1","displayName":"Test Azure IDP","providerName":"AZURE"`
	mock.RegisterRawBody("GET", "/api/v1/cloud-idp", 200, []byte(`{"totalCount":1,"results":[{`+provider+`,"enabled":true}]}`))
	mock.RegisterRawBody("GET", "/api/v1/cloud-idp/1", 200, []byte(`{`+provider+`}`))
	meta := &clients.Clients{V2: &jamfpro.Client{JamfProAPI: &jamfpro.JamfProAPIClient{CloudIdp: cloud_idp.NewCloudIdp(mock)}}}

	for _, tc := range []struct {
		key, value string
		enabled    bool
	}{
		{"id", "1", false},
		{"display_name", "Test Azure IDP", true},
	} {
		d := schema.TestResourceDataRaw(t, DataSourceJamfProCloudIdp().Schema, map[string]any{tc.key: tc.value})
		if diags := dataSourceRead(t.Context(), d, meta); diags.HasError() {
			t.Fatalf("by %s: %v", tc.key, diags)
		}
		if d.Id() != "1" || d.Get("display_name") != "Test Azure IDP" || d.Get("provider_name") != "AZURE" || d.Get("enabled") != tc.enabled {
			t.Errorf("by %s: unexpected state %v", tc.key, d.State().Attributes)
		}
	}
}
