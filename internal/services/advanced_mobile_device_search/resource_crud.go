package advanced_mobile_device_search

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/advanced_mobile_device_searches"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	crud "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/sdkv2_crud"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// create is responsible for creating a new Jamf Pro mobile device Search in the remote system.
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	resource, err := construct(d)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct Advanced Mobile Search: %w", err))
	}

	var creationResponse *advanced_mobile_device_searches.CreateResponse
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		var apiErr error
		creationResponse, _, apiErr = client.JamfProAPI.AdvancedMobileDeviceSearches.CreateV1(ctx, resource)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to create Advanced Mobile Search '%s' after retries: %w", resource.Name, err))
	}

	d.SetId(creationResponse.ID)

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// read is responsible for reading the current state of a Jamf Pro mobile device Search from the remote system.
func read(ctx context.Context, d *schema.ResourceData, meta any, cleanup bool) diag.Diagnostics {
	return crud.ReadV2(
		ctx,
		d,
		meta,
		cleanup,
		meta.(*clients.Clients).V2.JamfProAPI.AdvancedMobileDeviceSearches.GetByIDV1,
		updateState,
	)
}

// readWithCleanup reads the resource with cleanup enabled
func readWithCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, true)
}

// readNoCleanup reads the resource with cleanup disabled
func readNoCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, true)
}

// update is responsible for updating an existing Jamf Pro mobile device Search on the remote system.
func update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics
	resourceID := d.Id()

	resource, err := construct(d)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct Advanced Mobile Device Search for update: %w", err))
	}

	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
		_, _, apiErr := client.JamfProAPI.AdvancedMobileDeviceSearches.UpdateByIDV1(ctx, resourceID, resource)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to update Advanced Mobile Device Search '%s' (ID: %s) after retries: %w", resource.Name, resourceID, err))
	}

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// delete is responsible for deleting a Jamf Pro AdvancedMobileDeviceSearch.
func delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return crud.DeleteV2(
		ctx,
		d,
		meta,
		meta.(*clients.Clients).V2.JamfProAPI.AdvancedMobileDeviceSearches.DeleteByIDV1,
	)
}
