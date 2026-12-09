package local_admin_password_settings

import (
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/local_admin_password"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// updateState updates the Terraform state with the latest local account password settings information from the Jamf Pro API.
func updateState(d *schema.ResourceData, resp *local_admin_password.SettingsResource) diag.Diagnostics {
	var diags diag.Diagnostics

	localAdminPasswordSettingsConfig := map[string]any{
		"auto_deploy_enabled":                 resp.AutoDeployEnabled,
		"password_rotation_time_seconds":      resp.PasswordRotationTime,
		"auto_rotate_enabled":                 resp.AutoRotateEnabled,
		"auto_rotate_expiration_time_seconds": resp.AutoRotateExpirationTime,
	}

	for key, val := range localAdminPasswordSettingsConfig {
		if err := d.Set(key, val); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}

	return diags
}
