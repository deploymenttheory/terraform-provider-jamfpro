package account_driven_user_enrollment_settings

import (
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/enrollment"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// updateState updates the Terraform state with the latest Account Driven User Enrollment Settings from the Jamf Pro API.
func updateState(d *schema.ResourceData, resp *enrollment.ResourceADUESessionTokenSettings) diag.Diagnostics {
	var diags diag.Diagnostics

	if err := d.Set("enabled", resp.Enabled); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	if err := d.Set("expiration_interval_days", resp.ExpirationIntervalDays); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	if err := d.Set("expiration_interval_seconds", resp.ExpirationIntervalSeconds); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	return diags
}
