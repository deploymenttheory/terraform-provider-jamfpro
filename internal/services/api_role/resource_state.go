// apiroles_state.go
package api_role

import (
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/api_roles"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// updateState updates the Terraform state with the latest API Role information from the Jamf Pro API.
func updateState(d *schema.ResourceData, resp *api_roles.ResourceAPIRole) diag.Diagnostics {
	var diags diag.Diagnostics

	apiRoleData := map[string]any{
		"id":           resp.ID,
		"display_name": resp.DisplayName,
		"privileges":   resp.Privileges,
	}

	for key, val := range apiRoleData {
		if err := d.Set(key, val); err != nil {
			diags = append(diags, diag.FromErr(fmt.Errorf("failed to set '%s': %w", key, err))...)
		}
	}

	return diags
}
