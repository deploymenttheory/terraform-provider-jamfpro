package api_role

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-api-sdk-jamfpro/sdk/jamfpro"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of a specific API role from Jamf Pro using either its unique Name or its Id.
// The function prioritizes the 'name' attribute over the 'id' attribute for fetching details. If neither 'name' nor 'id' is provided,
// it returns an error. Once the details are fetched, they are set in the data source's state.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V1

	// Get the id and display_name from schema
	resourceID := d.Get("id").(string)
	displayName := d.Get("display_name").(string)

	// Validate that at least one identifier is provided
	if resourceID == "" && displayName == "" {
		return diag.FromErr(fmt.Errorf("either 'id' or 'display_name' must be provided"))
	}

	var resource *jamfpro.ResourceAPIRole
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error

		// Try to get by display_name first if provided
		if displayName != "" {
			resource, apiErr = client.GetJamfApiRoleByName(displayName)
		} else {
			// Fall back to ID lookup
			resource, apiErr = client.GetJamfApiRoleByID(resourceID)
		}

		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		lookupMethod := "ID"
		lookupValue := resourceID
		if displayName != "" {
			lookupMethod = "display name"
			lookupValue = displayName
		}
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro API Role with %s '%s' after retries: %v", lookupMethod, lookupValue, err))
	}

	if resource == nil {
		d.SetId("")
		return diag.FromErr(fmt.Errorf("jamf Pro API Role not found"))
	}

	d.SetId(resource.ID)
	return updateState(d, resource)
}
