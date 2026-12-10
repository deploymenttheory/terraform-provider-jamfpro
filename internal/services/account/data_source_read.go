// accounts_data_source.go
package account

import (
	"context"
	"fmt"
	"strconv"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/accounts"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of specific account from Jamf Pro using either their unique Name or Id.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics
	resourceID := d.Get("id").(string)
	userName := d.Get("name").(string)

	if resourceID == "" && userName == "" {
		return diag.FromErr(errIDOrNameRequired)
	}

	var resource *accounts.ResourceAccount
	if userName != "" {
		var apiErr error
		resource, _, apiErr = client.ClassicAPI.Accounts.GetByName(ctx, userName)
		if apiErr != nil {
			diags = append(diags, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  fmt.Sprintf("Could not find Jamf Pro Account with Name '%s': %v", userName, apiErr),
			})
			d.SetId("")
			return diags
		}
	} else if resourceID != "" {
		id, err := strconv.Atoi(resourceID)
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Account with ID '%s': %w", resourceID, err))
		}
		var apiErr error
		resource, _, apiErr = client.ClassicAPI.Accounts.GetByID(ctx, id)
		if apiErr != nil {
			return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Account with ID '%s': %w", resourceID, apiErr))
		}
	}

	if resource != nil {
		d.SetId(fmt.Sprintf("%d", resource.ID)) // or resource.ID if it's a string
		if err := d.Set("name", resource.Name); err != nil {
			diags = append(diags, diag.FromErr(fmt.Errorf("error setting 'name' for Jamf Pro Account with ID '%v': %w", resource.ID, err))...)
		}
	} else {
		d.SetId("")
	}

	return diags
}
