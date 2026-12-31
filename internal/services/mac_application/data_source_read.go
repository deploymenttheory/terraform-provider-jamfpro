package mac_application

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/mac_applications"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	errMissingIDOrName = errors.New("either 'id' or 'name' must be provided")
	errReadMacApp      = errors.New("failed to read Mac Application after retries")
	errMacAppNotFound  = errors.New("the Jamf Pro Mac Application was not found")
)

// dataSourceRead fetches the details of a specific Jamf Pro mac application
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
		return diag.FromErr(errMissingIDOrName)
	}

	var resource *mac_applications.Resource
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error

		if name != "" {
			resource, _, apiErr = client.ClassicAPI.MacApplications.GetByName(ctx, name)
		} else {
			id, convErr := strconv.Atoi(resourceID)
			if convErr != nil {
				return retry.NonRetryableError(convErr)
			}
			resource, _, apiErr = client.ClassicAPI.MacApplications.GetByID(ctx, id)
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
		log.Printf("[ERROR] Lookup failed for Mac Application by %s '%s': %v", lookupMethod, lookupValue, err)
		return diag.FromErr(fmt.Errorf("%w", errReadMacApp))
	}

	if resource == nil {
		d.SetId("")
		return diag.FromErr(fmt.Errorf("%w", errMacAppNotFound))
	}

	d.SetId(fmt.Sprintf("%d", resource.General.ID))
	return updateState(d, resource)
}
