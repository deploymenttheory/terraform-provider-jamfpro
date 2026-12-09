package volume_purchasing_locations

import (
	"context"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	crud "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/sdkv2_crud"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// create is responsible for creating a new volume purchasing location in the remote system.
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {

	return crud.CreateV2(
		ctx,
		d,
		meta,
		construct,
		meta.(*clients.Clients).V2.JamfProAPI.VolumePurchasingLocations.CreateV1,
		readNoCleanup,
	)
}

// read is responsible for reading the current state of a Volume Purchasing Location from the remote system.
func read(ctx context.Context, d *schema.ResourceData, meta any, cleanup bool) diag.Diagnostics {
	return crud.ReadV2(
		ctx,
		d,
		meta,
		cleanup,
		meta.(*clients.Clients).V2.JamfProAPI.VolumePurchasingLocations.GetByIDV1,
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

// update is responsible for updating an existing volume purchasing location on the remote system.
func update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return crud.UpdateV2(
		ctx,
		d,
		meta,
		construct,
		meta.(*clients.Clients).V2.JamfProAPI.VolumePurchasingLocations.UpdateByIDV1,
		readNoCleanup,
	)
}

// delete is responsible for deleting a volume purchasing location.
func delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return crud.DeleteV2(
		ctx,
		d,
		meta,
		meta.(*clients.Clients).V2.JamfProAPI.VolumePurchasingLocations.DeleteByIDV1,
	)
}
