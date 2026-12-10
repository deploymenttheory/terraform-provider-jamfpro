package mobile_device_prestage_enrollment

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/mobile_device_prestages"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	crud "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/sdkv2_crud"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// create is responsible for creating a new mobile device prestage enrollment in the remote system.
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	isUpdate := false

	resource, err := construct(d, isUpdate)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct Jamf Pro Mobile Device Prestage Enrollment: %w", err))
	}

	var creationResponse *mobile_device_prestages.CreateResponse
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		var apiErr error
		creationResponse, _, apiErr = client.JamfProAPI.MobileDevicePrestages.CreateV3(ctx, resource)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to create Jamf Pro Mobile Device Prestage Enrollment '%s' after retries: %w", resource.DisplayName, err))
	}

	d.SetId(creationResponse.ID)

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// read is responsible for reading the current state of a Mobile Device Prestage Enrollment from the remote system.
func read(ctx context.Context, d *schema.ResourceData, meta any, cleanup bool) diag.Diagnostics {
	return crud.ReadV2(
		ctx,
		d,
		meta,
		cleanup,
		meta.(*clients.Clients).V2.JamfProAPI.MobileDevicePrestages.GetByIDV3,
		updateState,
	)
}

// readWithCleanup reads the resource with cleanup enabled
func readWithCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, true)
}

// readNoCleanup reads the resource with cleanup disabled
func readNoCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, false)
}

// update is responsible for updating an existing Jamf Pro Mobile Device Prestage Enrollment on the remote system.
func update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics
	resourceID := d.Id()
	isUpdate := true

	resource, err := construct(d, isUpdate)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct Jamf Pro Mobile Device Prestage Enrollment for update: %w", err))
	}

	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
		_, _, apiErr := client.JamfProAPI.MobileDevicePrestages.UpdateByIDV3(ctx, resourceID, resource)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to update Jamf Pro Mobile Device Prestage Enrollment '%s' (ID: %s) after retries: %w", resource.DisplayName, resourceID, err))
	}

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// delete is responsible for deleting a Jamf Pro Mobile Device Prestage.
func delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return crud.DeleteV2(
		ctx,
		d,
		meta,
		meta.(*clients.Clients).V2.JamfProAPI.MobileDevicePrestages.DeleteByIDV3,
	)
}
