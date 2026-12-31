package packages

import (
	"encoding/json"
	"testing"

	sdkpackages "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/packages"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func TestConstructCreateRequestCarriesAllFields(t *testing.T) {
	data := schema.TestResourceDataRaw(t, ResourceJamfProPackages().Schema, map[string]any{
		"package_name": "tf-testing-package", "filename": "test.pkg", "category_id": "-1", "priority": 10,
		"swu": true, "self_heal_notify": true, "self_healing_action": "nothing", "serial_number": "1234",
		"parent_package_id": "3", "base_path": "my/path", "ignore_conflicts": true, "install_language": "en_US",
		"hash_type": "MD5", "hash_value": "abc", "os_installer_version": "10.3.x",
		"manifest": "manifest", "manifest_file_name": "manifest.plist",
	})
	resource, _, err := construct(data)
	require.NoError(t, err)

	body, err := json.Marshal((*sdkpackages.RequestPackage)(resource))
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(body, &got))
	for key, want := range map[string]any{
		"indexed": false, "swu": true, "selfHealNotify": true, "selfHealingAction": "nothing", "serialNumber": "1234",
		"parentPackageId": "3", "basePath": "my/path", "ignoreConflicts": true, "installLanguage": "en_US",
		"hashType": "MD5", "hashValue": "abc", "osInstallerVersion": "10.3.x",
		"manifest": "manifest", "manifestFileName": "manifest.plist",
	} {
		require.Equal(t, want, got[key], key)
	}
}
