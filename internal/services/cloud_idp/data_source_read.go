package cloud_idp

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/cloud_idp"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of a specific cloud identity provider from Jamf Pro using either its display name or its ID.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	resourceID := d.Get("id").(string)
	displayName := d.Get("display_name").(string)

	if resourceID == "" && displayName == "" {
		return diag.Errorf("either 'id' or 'display_name' must be provided")
	}

	var resource *cloud_idp.ResourceCloudIdProvider
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		if displayName == "" {
			// The by-id response has no enabled field, so it stays false for an id lookup.
			details, _, apiErr := client.JamfProAPI.CloudIdp.GetByIDV1(ctx, resourceID)
			if apiErr != nil {
				return retry.RetryableError(apiErr)
			}
			resource = &cloud_idp.ResourceCloudIdProvider{
				ID:           details.ID,
				DisplayName:  details.DisplayName,
				ProviderName: details.ProviderName,
			}
			return nil
		}

		list, _, apiErr := client.JamfProAPI.CloudIdp.ListV1(ctx, nil)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}

		for i, provider := range list.Results {
			if provider.DisplayName == displayName {
				resource = &list.Results[i]
				return nil
			}
		}
		return retry.RetryableError(fmt.Errorf("%w: cloud identity provider", errors.ErrNotFound))
	})

	if err != nil {
		lookupMethod := "ID"
		lookupValue := resourceID
		if displayName != "" {
			lookupMethod = "display_name"
			lookupValue = displayName
		}
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Cloud Identity Provider with %s '%s' after retries: %w", lookupMethod, lookupValue, err))
	}

	d.SetId(resource.ID)

	return updateState(d, resource)
}
