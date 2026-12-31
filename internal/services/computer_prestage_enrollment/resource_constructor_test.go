package computer_prestage_enrollment

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func TestConstructSendsBlankValues(t *testing.T) {
	data := schema.TestResourceDataRaw(t, ResourceJamfProComputerPrestageEnrollment().Schema, map[string]any{
		"display_name":     "tf-testing-prestage",
		"account_settings": []any{map[string]any{"payload_configured": true}},
	})
	resource, err := construct(data, false)
	require.NoError(t, err)
	body, err := json.Marshal(resource)
	require.NoError(t, err)
	var got map[string]any
	require.NoError(t, json.Unmarshal(body, &got))

	for _, key := range []string{"supportPhoneNumber", "supportEmailAddress", "department", "authenticationPrompt", "deviceEnrollmentProgramInstanceId"} {
		require.Equal(t, "", got[key], key)
	}
	require.Equal(t, []any{}, got["prestageInstalledProfileIds"])
	require.Equal(t, []any{}, got["customPackageIds"])
	require.Equal(t, float64(0), got["versionLock"])

	account, ok := got["accountSettings"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, float64(0), account["versionLock"])
	require.Equal(t, "", account["prefillAccountFullName"])
	require.Equal(t, "", account["prefillAccountUserName"])
}
