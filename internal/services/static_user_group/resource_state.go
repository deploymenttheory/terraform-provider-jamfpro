package static_user_group

import (
	"strconv"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/static_user_groups"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// updateState updates the Terraform state with the latest static user group information from the Jamf Pro API.
func updateState(d *schema.ResourceData, resp *static_user_groups.ResourceStaticUserGroup) diag.Diagnostics {
	var diags diag.Diagnostics

	if err := d.Set("id", strconv.Itoa(resp.ID)); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	if err := d.Set("name", resp.Name); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	if err := d.Set("is_notify_on_change", resp.IsNotifyOnChange); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	if err := d.Set("site_id", resp.Site.ID); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	userIDStrList := make([]int, 0, len(resp.Users))
	for _, v := range resp.Users {
		userIDStrList = append(userIDStrList, v.ID)
	}
	if err := d.Set("assigned_user_ids", userIDStrList); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	// Addition and deletion blocks are request operations, not response membership.
	// Keep their submitted state: GET does not echo these operations.
	for _, key := range []string{"user_additions", "user_deletions"} {
		if err := d.Set(key, d.Get(key)); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}

	return diags

}
