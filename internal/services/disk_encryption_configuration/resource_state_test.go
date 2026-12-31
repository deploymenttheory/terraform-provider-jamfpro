package disk_encryption_configuration

import (
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/disk_encryption_configurations"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func TestUpdateStateOmitsEmptyInstitutionalRecoveryKey(t *testing.T) {
	for _, test := range []struct {
		name  string
		key   *disk_encryption_configurations.InstitutionalRecoveryKey
		count int
	}{
		{name: "omitted"},
		{name: "empty response object", key: &disk_encryption_configurations.InstitutionalRecoveryKey{}},
		{name: "certificate", key: &disk_encryption_configurations.InstitutionalRecoveryKey{CertificateType: "PK12", Data: "dGVzdA=="}, count: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			data := schema.TestResourceDataRaw(t, ResourceJamfProDiskEncryptionConfigurations().Schema, map[string]any{
				"name": "tf-testing-filevault", "key_type": "Individual", "file_vault_enabled_users": "Current or Next User",
			})
			diags := updateState(data, &disk_encryption_configurations.ResourceDiskEncryptionConfiguration{
				ID: 1, Name: "tf-testing-filevault", KeyType: "Individual", FileVaultEnabledUsers: "Current or Next User", InstitutionalRecoveryKey: test.key,
			})
			require.False(t, diags.HasError(), "%v", diags)
			require.Len(t, data.Get("institutional_recovery_key").([]any), test.count)
		})
	}
}
