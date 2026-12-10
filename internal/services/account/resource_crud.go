package account

import (
	"context"
	"fmt"
	"strconv"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/accounts"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	crud "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/sdkv2_crud"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// create is responsible for creating a new Jamf Pro account in the remote system.
// it follows a non standard pattern to allow for the client to be passed
// in as a parameter to the constructor to perform dynamic lookup for valid
// account privileges.
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	resource, err := construct(ctx, d, meta)
	if err != nil {
		//nolint:err113
		return diag.FromErr(fmt.Errorf("failed to construct Jamf Pro Account for create: %v", err))
	}

	var createdRole *accounts.ResourceAccount
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		var apiErr error
		createdRole, _, apiErr = client.ClassicAPI.Accounts.Create(ctx, resource)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		//nolint:err113
		return diag.FromErr(fmt.Errorf("failed to create Jamf Pro Account after retries: %v", err))
	}

	d.SetId(strconv.Itoa(createdRole.ID))

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// read is responsible for reading the current state of a Jamf Pro Account Group Resource from the remote system.
func read(ctx context.Context, d *schema.ResourceData, meta any, cleanup bool) diag.Diagnostics {
	return crud.ReadV2(
		ctx,
		d,
		meta,
		cleanup,
		meta.(*clients.Clients).V2.ClassicAPI.Accounts.GetByID,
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

// update is responsible for updating an existing Jamf Pro Account Group on the remote system.
// it follows a non standard pattern to allow for the client to be passed
// in as a parameter to the constructor to perform dynamic lookup for valid
// account privileges.
func update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	resource, err := construct(ctx, d, meta)
	if err != nil {
		//nolint:err113
		return diag.FromErr(fmt.Errorf("failed to construct Jamf Pro Account for update: %v", err))
	}

	roleID, err := strconv.Atoi(d.Id())
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to parse Jamf Pro Account ID '%s' for update: %w", d.Id(), err))
	}

	var updatedRole *accounts.ResourceAccount
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		var apiErr error
		updatedRole, _, apiErr = client.ClassicAPI.Accounts.UpdateByID(
			ctx,
			roleID,
			resource,
		)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		//nolint:err113
		return diag.FromErr(fmt.Errorf("failed to update Jamf Pro Account after retries: %w", err))
	}

	d.SetId(strconv.Itoa(updatedRole.ID))

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// delete is responsible for deleting a Jamf Pro account .
func delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return crud.DeleteV2(
		ctx,
		d,
		meta,
		meta.(*clients.Clients).V2.ClassicAPI.Accounts.DeleteByID,
	)
}
