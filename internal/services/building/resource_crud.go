package building

import (
	"context"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	crud "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/sdkv2_crud"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// create creates and states a jamfpro building
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return crud.CreateV2(
		ctx,
		d,
		meta,
		construct,
		meta.(*clients.Clients).V2.JamfProAPI.Buildings.CreateV1,
		readNoCleanup,
	)
}

// read reads and states a jamfpro building
func read(ctx context.Context, d *schema.ResourceData, meta any, cleanup bool) diag.Diagnostics {
	return crud.ReadV2(
		ctx,
		d,
		meta,
		cleanup,
		meta.(*clients.Clients).V2.JamfProAPI.Buildings.GetByIDV1,
		updateState,
	)
}

// readWithCleanup reads a resources and states with cleanup
func readWithCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, true)
}

// readNoCleanup reads a resource without cleanup
func readNoCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, false)
}

// update updates a jamfpro building
func update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return crud.UpdateV2(
		ctx,
		d,
		meta,
		construct,
		meta.(*clients.Clients).V2.JamfProAPI.Buildings.UpdateByIDV1,
		readNoCleanup,
	)
}

func delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return crud.DeleteV2(
		ctx,
		d,
		meta,
		meta.(*clients.Clients).V2.JamfProAPI.Buildings.DeleteByIDV1,
	)
}
