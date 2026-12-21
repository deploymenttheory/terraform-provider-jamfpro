package dock_item

import (
	"context"
	"fmt"
	"strconv"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/dock_items"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of specific dock items from Jamf Pro using either their unique Name or Id.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	id := d.Get("id").(string)
	name := d.Get("name").(string)

	if id != "" && name != "" {
		return diag.Errorf("please provide either 'id' or 'name', not both")
	}

	var getFunc func() (*dock_items.Resource, error)
	var identifier string

	switch {
	case id != "":
		idInt, err := strconv.Atoi(id)
		if err != nil {
			return diag.FromErr(fmt.Errorf("invalid dock item ID '%s': %w", id, err))
		}
		getFunc = func() (*dock_items.Resource, error) {
			resource, _, err := client.ClassicAPI.DockItems.GetByID(ctx, idInt)
			if err != nil {
				return nil, fmt.Errorf("failed to get dock item by ID: %w", err)
			}
			return resource, nil
		}
		identifier = id
	case name != "":
		getFunc = func() (*dock_items.Resource, error) {
			resource, _, err := client.ClassicAPI.DockItems.GetByName(ctx, name)
			if err != nil {
				return nil, fmt.Errorf("failed to get dock item by name: %w", err)
			}
			return resource, nil
		}
		identifier = name
	default:
		return diag.Errorf("either 'id' or 'name' must be provided")
	}

	var resource *dock_items.Resource
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		resource, apiErr = getFunc()
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Dock Item Configuration resource with identifier '%s' after retries: %w", identifier, err))
	}

	if resource == nil {
		d.SetId("")
		return diag.Errorf("the Jamf Pro Dock Item Configuration resource was not found using identifier '%s'", identifier)
	}

	d.SetId(strconv.Itoa(resource.ID))
	return updateState(d, resource)
}
