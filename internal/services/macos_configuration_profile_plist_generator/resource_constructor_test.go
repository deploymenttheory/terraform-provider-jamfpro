package macos_configuration_profile_plist_generator

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/macos_configuration_profiles"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/mocks"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func TestUpdateSendsEscapedPayloadAndEmptyBlocks(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceSchema().Schema, setFixture())
	resource, err := constructJamfProMacOSConfigurationProfilesPlistGenerator(d)
	require.NoError(t, err)
	want := resource.General.Payloads
	require.True(t, strings.HasPrefix(want, "&lt;?xml"), want)

	// Only the PUT is registered, so a fetch of the existing profile would fail.
	mock := mocks.NewXMLMock("profiles")
	mock.RegisterRawBody("PUT", "/JSSResource/osxconfigurationprofiles/id/1", 200, []byte("<os_x_configuration_profile><id>1</id></os_x_configuration_profile>"))
	_, _, err = macos_configuration_profiles.NewMacosConfigurationProfiles(mock).UpdateByID(t.Context(), 1, resource)
	require.NoError(t, err)
	require.Equal(t, want, resource.General.Payloads)

	body, err := xml.Marshal(resource)
	require.NoError(t, err)
	require.Contains(t, string(body), "<limitations><users></users><user_groups></user_groups><network_segments></network_segments><ibeacons></ibeacons></limitations>")
	require.Contains(t, string(body), "<exclusions><computers></computers><computer_groups></computer_groups><users></users><user_groups></user_groups><buildings></buildings><departments></departments><network_segments></network_segments><jss_users></jss_users><jss_user_groups></jss_user_groups><ibeacons></ibeacons></exclusions>")
	require.Contains(t, string(body), "<self_service><force_users_to_view_description>false</force_users_to_view_description><self_service_icon></self_service_icon><feature_on_main_page>false</feature_on_main_page><self_service_categories></self_service_categories></self_service>")
}
