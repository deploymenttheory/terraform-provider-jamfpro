package mobile_device_application

import (
	"context"
	"fmt"
	"strconv"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/mobile_device_applications"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of a specific Jamf Pro mobile device application
// from Jamf Pro using its ID. Once the details are fetched, they are set in the data source's state.
//
// Parameters:
// - ctx: The context within which the function is called. It's used for timeouts and cancellation.
// - d: The current state of the data source.
// - meta: The meta object that can be used to retrieve the API client connection.
//
// Returns:
// - diag.Diagnostics: Returns any diagnostics (errors or warnings) encountered during the function's execution.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	resourceID := d.Get("id").(string)
	name := d.Get("name").(string)

	if resourceID == "" && name == "" {
		return diag.Errorf("either 'id' or 'name' must be provided")
	}

	var resource *mobile_device_applications.Resource
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error

		if name != "" {
			resource, _, apiErr = client.ClassicAPI.MobileDeviceApplications.GetByName(ctx, name)
		} else {
			var id int
			id, apiErr = strconv.Atoi(resourceID)
			if apiErr != nil {
				return retry.NonRetryableError(apiErr)
			}
			resource, _, apiErr = client.ClassicAPI.MobileDeviceApplications.GetByID(ctx, id)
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
		//nolint:err113
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Mobile Device Application with %s '%s' after retries: %w", lookupMethod, lookupValue, err))
	}

	if resource == nil {
		d.SetId("")
		return diag.Errorf("the Jamf Pro Mobile Device Application was not found")
	}

	d.SetId(fmt.Sprintf("%d", resource.General.ID))
	return updateState(d, resource)
}
