package static_user_group

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/static_user_groups"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	crud "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/sdkv2_crud"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"resty.dev/v3"
)

// create is responsible for creating a new Jamf Pro Static User Group in the remote system.
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {

	return crud.CreateV2(
		ctx,
		d,
		meta,
		construct,
		meta.(*clients.Clients).V2.ClassicAPI.StaticUserGroups.Create,
		readNoCleanup,
	)
}

// read is responsible for reading the current state of a Jamf Pro Static User Group Resource from the remote system.
func read(ctx context.Context, d *schema.ResourceData, meta any, cleanup bool) diag.Diagnostics {
	return crud.ReadV2(
		ctx,
		d,
		meta,
		cleanup,
		meta.(*clients.Clients).V2.ClassicAPI.StaticUserGroups.GetByID,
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

// update is responsible for updating an existing Jamf Pro Static User Group on the remote system.
func update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	// Retain prior command state if a request fails; otherwise the SDK may
	// record an unexecuted operation as already submitted.
	d.Partial(true)
	diags := crud.UpdateV2(
		ctx,
		d,
		meta,
		construct,
		func(ctx context.Context, id int, payload *static_user_groups.RequestStaticUserGroup) (*static_user_groups.CreateUpdateResponse, *resty.Response, error) {
			client := meta.(*clients.Clients).V2
			config := d.GetRawConfig()
			if !config.IsNull() && config.GetAttr("assigned_user_ids").IsNull() {
				current, _, err := client.ClassicAPI.StaticUserGroups.GetByID(ctx, id)
				if err != nil {
					return nil, nil, fmt.Errorf("get user group %d to preserve membership: %w", id, err)
				}
				// The SDK always serializes a users element. Preserve current membership
				// when applying commands so an empty element cannot clear the group first.
				preserveOperationMembership(payload, current.Users)
			}
			return client.ClassicAPI.StaticUserGroups.UpdateByID(ctx, id, payload)
		},
		readNoCleanup,
	)
	if !diags.HasError() {
		d.Partial(false)
	}
	return diags
}

// delete is responsible for deleting a Jamf Pro Static User Group.
func delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return crud.DeleteV2(
		ctx,
		d,
		meta,
		meta.(*clients.Clients).V2.ClassicAPI.StaticUserGroups.DeleteByID,
	)
}

func preserveOperationMembership(payload *static_user_groups.RequestStaticUserGroup, members []static_user_groups.UserItem) {
	payload.Users = members
	contains := func(user static_user_groups.UserItem) bool {
		for _, member := range members {
			if user.ID != 0 && user.ID == member.ID || user.ID == 0 && user.Username == member.Username {
				return true
			}
		}
		return false
	}
	additions := make([]static_user_groups.UserItem, 0, len(payload.UserAdditions))
	for _, user := range payload.UserAdditions {
		if !contains(user) {
			additions = append(additions, user)
		}
	}
	deletions := make([]static_user_groups.UserItem, 0, len(payload.UserDeletions))
	for _, user := range payload.UserDeletions {
		if contains(user) {
			deletions = append(deletions, user)
		}
	}
	payload.UserAdditions, payload.UserDeletions = additions, deletions
}
