package volume_purchasing_locations

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/volume_purchasing_locations"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of a volume purchasing location from Jamf Pro using either its Name or Id.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	id := d.Get("id").(string)
	name := d.Get("name").(string)

	if id != "" && name != "" {
		return diag.Errorf("please provide either 'id' or 'name', not both")
	}

	var getFunc func() (*volume_purchasing_locations.ResourceVolumePurchasingLocation, error)
	var identifier string

	switch {
	case id != "":
		getFunc = func() (*volume_purchasing_locations.ResourceVolumePurchasingLocation, error) {
			resource, _, err := client.JamfProAPI.VolumePurchasingLocations.GetByIDV1(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("failed to get volume purchasing location by ID: %w", err)
			}
			return resource, nil
		}
		identifier = id
	case name != "":
		// Note: If GetVolumePurchasingLocationByName doesn't exist in the SDK, you'll need to implement it
		return diag.Errorf("searching by name is not currently supported for volume purchasing locations")
	default:
		return diag.Errorf("either 'id' or 'name' must be provided")
	}

	var resource *volume_purchasing_locations.ResourceVolumePurchasingLocation
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		resource, apiErr = getFunc()
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Volume Purchasing Location resource with identifier '%s' after retries: %w", identifier, err))
	}

	if resource == nil {
		d.SetId("")
		return diag.Errorf("the Jamf Pro Volume Purchasing Location resource was not found using identifier '%s'", identifier)
	}

	d.SetId(resource.ID)
	return updateState(d, resource)
}
