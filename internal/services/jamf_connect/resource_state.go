package jamf_connect

import (
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/jamf_connect"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// updateState updates the Terraform state with the latest Jamf Connect configuration profile information from the Jamf Pro API.
func updateState(d *schema.ResourceData, resp *jamf_connect.ResourceJamfConnectConfigProfile) diag.Diagnostics {
	var diags diag.Diagnostics

	profileData := map[string]any{
		"config_profile_uuid":  resp.UUID,
		"profile_id":           resp.ProfileID,
		"profile_name":         resp.ProfileName,
		"scope_description":    resp.ScopeDescription,
		"site_id":              resp.SiteID,
		"jamf_connect_version": resp.Version,
		"auto_deployment_type": resp.AutoDeploymentType,
	}

	for key, val := range profileData {
		if err := d.Set(key, val); err != nil {
			diags = append(diags, diag.FromErr(fmt.Errorf("error setting %s: %w", key, err))...)
		}
	}

	return diags
}
