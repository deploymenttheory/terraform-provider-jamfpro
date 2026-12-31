package sso_certificate

import (
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/sso_certificate"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// setKeystoreData sets the keystore data in the resource data
func setKeystoreData(d *schema.ResourceData, keystore sso_certificate.ResourceSSOCertKeystore) error {
	if err := d.Set("keystore", []any{
		map[string]any{
			"key":                 keystore.Key,
			"type":                keystore.Type,
			"keystore_file_name":  keystore.KeystoreFileName,
			"keystore_setup_type": keystore.KeystoreSetupType,
			"keys":                flattenCertKeys(keystore.Keys),
		},
	}); err != nil {
		return fmt.Errorf("error setting keystore: %w", err)
	}
	return nil
}

// setKeystoreDetails sets the keystore details in the resource data
func setKeystoreDetails(d *schema.ResourceData, details *sso_certificate.ResourceSSOKeystoreDetails) error {
	if err := d.Set("keystore_details", []any{
		map[string]any{
			"keys":          details.Keys,
			"issuer":        details.Issuer,
			"subject":       details.Subject,
			"expiration":    details.Expiration,
			"serial_number": details.SerialNumber,
		},
	}); err != nil {
		return fmt.Errorf("error setting keystore details: %w", err)
	}
	return nil
}

// flattenCertKeys flattens the cert keys into a slice of interfaces
func flattenCertKeys(keys []sso_certificate.ResourceCertKey) []any {
	var result []any
	for _, key := range keys {
		result = append(result, map[string]any{
			"id":    key.ID,
			"valid": key.Valid,
		})
	}
	return result
}
