package managed_software_update_feature_toggle

import (
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/managed_software_updates"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// updateState updates the Terraform state with the latest Managed Software Update Feature Toggle information from the Jamf Pro API.
func updateState(d *schema.ResourceData, resp *managed_software_updates.RequestFeatureToggle) diag.Diagnostics {
	var diags diag.Diagnostics

	if err := d.Set("toggle", resp.Toggle); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	return diags
}
