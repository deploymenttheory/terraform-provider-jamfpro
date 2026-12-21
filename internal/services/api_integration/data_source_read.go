package api_integration

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/api_integrations"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of a specific API integration
// from Jamf Pro using either its unique Name or its Id. The function prioritizes the 'display_name' attribute over the 'id'
// attribute for fetching details. If neither 'display_name' nor 'id' is provided, it returns an error.
// Once the details are fetched, they are set in the data source's state.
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

	var diags diag.Diagnostics
	resourceID := d.Get("id").(string)

	var resource *api_integrations.ResourceApiIntegration

	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		resource, _, apiErr = client.JamfProAPI.ApiIntegrations.GetByIDV1(ctx, resourceID)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro API Integration with ID '%s' after retries: %w", resourceID, err))
	}

	if resource == nil {
		d.SetId("")
		return append(diags, diag.Errorf("received empty resource")...)
	}

	d.SetId(resourceID)

	var resourceClientSecret *api_integrations.ResourceClientCredentials

	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		resourceClientSecret, _, apiErr = client.JamfProAPI.ApiIntegrations.RefreshClientCredentialsByIDV1(ctx, resourceID)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to create or rotate Client secret from Jamf Pro API Integration with ID '%s' after retries: %w", resourceID, err))
	}

	if err = d.Set("display_name", resource.DisplayName); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	if err = d.Set("client_id", resource.ClientID); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	if err = d.Set("client_secret", resourceClientSecret.ClientSecret); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	return diags
}
