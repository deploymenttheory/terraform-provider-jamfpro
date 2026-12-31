package macos_configuration_profile_plist

import (
	"encoding/xml"
	"testing"

	jamfpro "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/macos_configuration_profiles"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/mocks"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

// Two nested payloads share a name, and one is named like the profile.
const (
	newPlist = `<plist version="1.0"><dict><key>PayloadContent</key><array>` +
		`<dict><key>PayloadDisplayName</key><string>P</string><key>PayloadIdentifier</key><string>a</string><key>PayloadUUID</key><string>a</string></dict>` +
		`<dict><key>PayloadDisplayName</key><string>P</string><key>PayloadIdentifier</key><string>b</string><key>PayloadUUID</key><string>b</string><key>Q</key><string>"x" &amp; y</string></dict>` +
		`</array><key>PayloadDisplayName</key><string>P</string><key>PayloadIdentifier</key><string>new</string><key>PayloadUUID</key><string>new</string></dict></plist>`
	existingPlist = `<plist version="1.0"><dict><key>PayloadContent</key><array>` +
		`<dict><key>PayloadDisplayName</key><string>P</string><key>PayloadIdentifier</key><string>a</string><key>PayloadUUID</key><string>a</string></dict>` +
		`<dict><key>PayloadDisplayName</key><string>P</string><key>PayloadIdentifier</key><string>b</string><key>PayloadUUID</key><string>b</string></dict>` +
		`</array><key>PayloadDisplayName</key><string>P</string><key>PayloadIdentifier</key><string>root</string><key>PayloadUUID</key><string>root</string></dict></plist>`
)

func TestUpdateSendsProviderPayload(t *testing.T) {
	existing, err := xml.Marshal(macos_configuration_profiles.Resource{General: macos_configuration_profiles.SubsetGeneral{Name: "p", Payloads: existingPlist}})
	require.NoError(t, err)
	mock := mocks.NewXMLMock("profiles")
	mock.RegisterRawBody("GET", "/JSSResource/osxconfigurationprofiles/id/1", 200, existing)
	mock.RegisterRawBody("PUT", "/JSSResource/osxconfigurationprofiles/id/1", 200, []byte("<os_x_configuration_profile><id>1</id></os_x_configuration_profile>"))
	sdk := macos_configuration_profiles.NewMacosConfigurationProfiles(mock)
	meta := &clients.Clients{V2: &jamfpro.Client{ClassicAPI: &jamfpro.ClassicAPIClient{MacOSConfigurationProfiles: sdk}}}

	d := schema.TestResourceDataRaw(t, ResourceJamfProMacOSConfigurationProfilesPlist().Schema, map[string]any{
		"name": "p", "payloads": newPlist, "scope": []any{map[string]any{"all_computers": false}},
	})
	d.SetId("1")
	resource, err := constructJamfProMacOSConfigurationProfilePlist(t.Context(), d, "update", meta)
	require.NoError(t, err)
	_, _, err = sdk.UpdateByID(t.Context(), 1, resource)
	require.NoError(t, err)

	// Still compact and escaped as the constructor made it, with each nested UUID its own.
	payload := resource.General.Payloads
	require.NotContains(t, payload, "\n\t")
	require.Contains(t, payload, `<string>"x" &amp;amp; y</string>`)
	for _, id := range []string{"a", "b", "root"} {
		require.Contains(t, payload, "<key>PayloadIdentifier</key><string>"+id+"</string><key>PayloadUUID</key><string>"+id+"</string>")
	}

	body, err := xml.Marshal(resource)
	require.NoError(t, err)
	require.Contains(t, string(body), "<limitations><users></users><user_groups></user_groups><network_segments></network_segments><ibeacons></ibeacons></limitations>")
	require.Contains(t, string(body), "<exclusions><computers></computers><computer_groups></computer_groups><users></users><user_groups></user_groups><buildings></buildings><departments></departments><network_segments></network_segments><jss_users></jss_users><jss_user_groups></jss_user_groups><ibeacons></ibeacons></exclusions>")
	require.Contains(t, string(body), "<self_service><force_users_to_view_description>false</force_users_to_view_description><self_service_icon></self_service_icon><feature_on_main_page>false</feature_on_main_page><self_service_categories></self_service_categories></self_service>")
}
