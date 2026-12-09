package sso_certificate

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/sso_certificate"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead reads the SSO certificate settings from Jamf Pro
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	var response *sso_certificate.ResourceSSOKeystoreResponse
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		response, _, apiErr = client.JamfProAPI.SsoCertificate.GetV2(ctx)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to read SSO certificate settings: %w", err))
	}

	d.SetId(fmt.Sprintf("jamfpro_sso_certificate_%s", response.Keystore.KeystoreFileName))

	if err := d.Set("keystore", []any{
		map[string]any{
			"key":                 response.Keystore.Key,
			"type":                response.Keystore.Type,
			"keystore_file_name":  response.Keystore.KeystoreFileName,
			"keystore_setup_type": response.Keystore.KeystoreSetupType,
			"keys":                flattenCertKeys(response.Keystore.Keys),
		},
	}); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	if response.KeystoreDetails != nil {
		if err := d.Set("keystore_details", []any{
			map[string]any{
				"keys":          response.KeystoreDetails.Keys,
				"issuer":        response.KeystoreDetails.Issuer,
				"subject":       response.KeystoreDetails.Subject,
				"expiration":    response.KeystoreDetails.Expiration,
				"serial_number": response.KeystoreDetails.SerialNumber,
			},
		}); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}

	return diags
}
