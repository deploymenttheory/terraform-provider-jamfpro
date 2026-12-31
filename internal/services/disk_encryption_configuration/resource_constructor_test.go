package disk_encryption_configuration

import (
	"encoding/xml"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func TestConstructSendsBlankRecoveryKeyFields(t *testing.T) {
	data := schema.TestResourceDataRaw(t, ResourceJamfProDiskEncryptionConfigurations().Schema, map[string]any{
		"name": "tf-testing-filevault", "key_type": "Institutional", "file_vault_enabled_users": "Management Account",
		"institutional_recovery_key": []any{map[string]any{"certificate_type": "PKCS12", "data": "dGVzdA=="}},
	})
	resource, err := construct(data)
	require.NoError(t, err)
	body, err := xml.Marshal(resource)
	require.NoError(t, err)
	require.Contains(t, string(body), "<institutional_recovery_key><key></key><certificate_type>PKCS12</certificate_type><password></password><data>dGVzdA==</data></institutional_recovery_key>")
}
