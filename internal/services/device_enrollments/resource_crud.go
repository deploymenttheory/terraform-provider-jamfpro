package device_enrollments

import (
	"context"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/device_enrollments"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	crud "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/sdkv2_crud"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"resty.dev/v3"
)

// create is responsible for creating a new Jamf Pro Device Enrollment in the remote system.
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	tokenUpload := &device_enrollments.RequestTokenUpload{
		EncodedToken: d.Get("encoded_token").(string),
	}

	client := meta.(*clients.Clients).V2
	enrollment, _, err := client.JamfProAPI.DeviceEnrollments.CreateWithTokenV1(ctx, tokenUpload)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(enrollment.ID)

	wrappedUpdate := func(ctx context.Context, payload *device_enrollments.RequestUpdate) (*device_enrollments.ResourceDeviceEnrollment, *resty.Response, error) {
		return client.JamfProAPI.DeviceEnrollments.UpdateByIDV1(ctx, enrollment.ID, payload)
	}

	return crud.CreateV2(
		ctx,
		d,
		meta,
		construct,
		wrappedUpdate,
		readNoCleanup,
	)
}

// read is responsible for reading the current state of a Jamf Pro Device Enrollment from Jamf Pro
func read(ctx context.Context, d *schema.ResourceData, meta any, cleanup bool) diag.Diagnostics {
	return crud.ReadV2(
		ctx,
		d,
		meta,
		cleanup,
		meta.(*clients.Clients).V2.JamfProAPI.DeviceEnrollments.GetByIDV1,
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

// update is responsible for updating an existing Jamf Pro Device Enrollment on the remote system
func update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	if d.HasChange("encoded_token") {
		tokenUpload := &device_enrollments.RequestTokenUpload{
			EncodedToken: d.Get("encoded_token").(string),
		}
		_, _, err := client.JamfProAPI.DeviceEnrollments.UpdateTokenByIDV1(ctx, d.Id(), tokenUpload)
		if err != nil {
			return diag.FromErr(err)
		}
	}

	return crud.UpdateV2(
		ctx,
		d,
		meta,
		construct,
		client.JamfProAPI.DeviceEnrollments.UpdateByIDV1,
		readNoCleanup,
	)
}

// delete is responsible for deleting a Jamf Pro Device Enrollment
func delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return crud.DeleteV2(
		ctx,
		d,
		meta,
		meta.(*clients.Clients).V2.JamfProAPI.DeviceEnrollments.DeleteByIDV1,
	)
}
