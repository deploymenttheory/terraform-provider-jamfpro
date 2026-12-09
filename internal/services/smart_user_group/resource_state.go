package smart_user_group

import (
	"strconv"

	"github.com/deploymenttheory/go-api-sdk-jamfpro/sdk/jamfpro"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// updateState updates the Terraform state with the latest Smart User Group information from the Jamf Pro API.
func updateState(d *schema.ResourceData, resp *jamfpro.ResourceUserGroup) diag.Diagnostics {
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

	criteria := make([]any, 0, len(resp.Criteria))
	for _, criterion := range resp.Criteria {
		criteria = append(criteria, map[string]any{
			"name":          criterion.Name,
			"priority":      criterion.Priority,
			"and_or":        criterion.AndOr,
			"search_type":   criterion.SearchType,
			"value":         criterion.Value,
			"opening_paren": criterion.OpeningParen,
			"closing_paren": criterion.ClosingParen,
		})
	}

	if err := d.Set("criteria", criteria); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	return diags
}
