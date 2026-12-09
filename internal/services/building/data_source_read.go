package building

import (
	"context"
	"fmt"
	"slices"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/buildings"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of a specific building from Jamf Pro using either its unique Name or its Id.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	resourceID := d.Get("id").(string)
	name := d.Get("name").(string)

	if resourceID == "" && name == "" {
		return diag.Errorf("either 'id' or 'name' must be provided")
	}

	var resource *buildings.ResourceBuilding
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error

		if name != "" {
			var list *buildings.ListResponse
			list, _, apiErr = client.JamfProAPI.Buildings.ListV1(ctx, nil)
			if apiErr == nil {
				i := slices.IndexFunc(list.Results, func(b buildings.ResourceBuilding) bool { return b.Name == name })
				if i < 0 {
					return retry.RetryableError(fmt.Errorf("%w: building with name '%s'", errors.ErrNotFound, name))
				}
				resource = &list.Results[i]
			}
		} else {
			resource, _, apiErr = client.JamfProAPI.Buildings.GetByIDV1(ctx, resourceID)
		}

		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		lookupMethod := "ID"
		lookupValue := resourceID
		if name != "" {
			lookupMethod = "name"
			lookupValue = name
		}
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Building with %s '%s' after retries: %w", lookupMethod, lookupValue, err))
	}

	if resource == nil {
		d.SetId("")
		return diag.Errorf("the Jamf Pro Building was not found")
	}

	d.SetId(resource.ID)
	return updateState(d, resource)
}
