package category

import (
	"context"
	"fmt"
	"slices"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/categories"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	resourceID := d.Get("id").(string)
	name := d.Get("name").(string)

	if resourceID == "" && name == "" {
		return diag.Errorf("either 'id' or 'name' must be provided")
	}

	var resource *categories.ResourceCategory
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error

		if name != "" {
			var list *categories.ListResponse
			list, _, apiErr = client.JamfProAPI.Categories.ListV1(ctx, nil)
			if apiErr == nil {
				i := slices.IndexFunc(list.Results, func(c categories.ResourceCategory) bool { return c.Name == name })
				if i < 0 {
					apiErr = fmt.Errorf("%w: category with name '%s'", errors.ErrNotFound, name)
				} else {
					resource = &list.Results[i]
				}
			}
		} else {
			resource, _, apiErr = client.JamfProAPI.Categories.GetByIDV1(ctx, resourceID)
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
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Category with %s '%s' after retries: %w", lookupMethod, lookupValue, err))
	}

	if resource == nil {
		d.SetId("")
		return diag.Errorf("the Jamf Pro Category was not found")
	}

	d.SetId(resource.ID)
	return updateState(d, resource)
}
