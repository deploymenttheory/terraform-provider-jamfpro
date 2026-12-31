package volume_purchasing_locations

import (
	"context"
	"fmt"
	"net/http"

	vpl "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/volume_purchasing_locations"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	crud "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/sdkv2_crud"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"resty.dev/v3"
)

// reclaim accepts only 202, as on main: any other success status is a failure.
func reclaim(ctx context.Context, api *vpl.VolumePurchasingLocations, id string) (*resty.Response, error) {
	resp, err := api.ReclaimVolumePurchasingLocationByIDV1(ctx, id)
	if err == nil && resp.StatusCode() != http.StatusAccepted {
		err = fmt.Errorf("%w: status code %d", errors.ErrUnexpectedResponse, resp.StatusCode())
	}
	if err != nil {
		return resp, fmt.Errorf("failed to reclaim volume purchasing location (ID: %s): %w", id, err)
	}
	return resp, nil
}

// createAndReclaim reclaims the service token as part of the create, so that a
// failed reclaim retries both and no ID is saved, as on main.
func createAndReclaim(api *vpl.VolumePurchasingLocations) func(context.Context, *vpl.RequestVolumePurchasingLocation) (*vpl.CreateResponse, *resty.Response, error) {
	return func(ctx context.Context, request *vpl.RequestVolumePurchasingLocation) (*vpl.CreateResponse, *resty.Response, error) {
		created, resp, err := api.CreateV1(ctx, request)
		if err != nil {
			return nil, resp, fmt.Errorf("failed to create volume purchasing location: %w", err)
		}
		if resp, err = reclaim(ctx, api, created.ID); err != nil {
			return nil, resp, err
		}
		return created, resp, nil
	}
}

// updateAndReclaim is the update counterpart of createAndReclaim.
func updateAndReclaim(api *vpl.VolumePurchasingLocations) func(context.Context, string, *vpl.RequestVolumePurchasingLocation) (*vpl.ResourceVolumePurchasingLocation, *resty.Response, error) {
	return func(ctx context.Context, id string, request *vpl.RequestVolumePurchasingLocation) (*vpl.ResourceVolumePurchasingLocation, *resty.Response, error) {
		updated, resp, err := api.UpdateByIDV1(ctx, id, request)
		if err != nil {
			return nil, resp, fmt.Errorf("failed to update volume purchasing location: %w", err)
		}
		if resp, err = reclaim(ctx, api, id); err != nil {
			return nil, resp, err
		}
		return updated, resp, nil
	}
}

// create is responsible for creating a new volume purchasing location in the remote system.
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {

	return crud.CreateV2(
		ctx,
		d,
		meta,
		construct,
		createAndReclaim(meta.(*clients.Clients).V2.JamfProAPI.VolumePurchasingLocations),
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
		updateAndReclaim(meta.(*clients.Clients).V2.JamfProAPI.VolumePurchasingLocations),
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
