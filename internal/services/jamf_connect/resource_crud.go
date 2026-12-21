package jamf_connect

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/jamf_connect"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// create is responsible for initializing the Jamf Pro Jamf Connect configuration in Terraform.
// create doesn't follow standard crud pattern as this config is pre-existing in Jamf Pro and we must
// reference the resource by it's pre-existing UUID to update the the jamf connect update config.
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	resource, err := construct(d)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct Jamf Connect config profile for create: %w", err))
	}

	configProfileUUID := d.Get("config_profile_uuid").(string)

	var updatedProfile *jamf_connect.ResourceJamfConnectConfigProfile
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		var apiErr error
		updatedProfile, _, apiErr = client.JamfProAPI.JamfConnect.UpdateConfigProfileByUUIDV1(
			ctx,
			configProfileUUID,
			resource,
		)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to update Jamf Connect config profile after retries: %w", err))
	}

	d.SetId(updatedProfile.UUID)

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// read is responsible for reading the current state of the Jamf Pro Jamf Connect configuration.
func read(ctx context.Context, d *schema.ResourceData, meta any, cleanup bool) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	uuid := d.Id()

	var targetProfile *jamf_connect.ResourceJamfConnectConfigProfile
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		response, _, apiErr := client.JamfProAPI.JamfConnect.ListConfigProfilesV1(ctx, nil)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}

		for _, profile := range response.Results {
			if profile.UUID == uuid {
				targetProfile = &profile
				break
			}
		}

		if targetProfile == nil {
			return retry.RetryableError(fmt.Errorf("%w: jamf connect config profile with UUID %s not found", errors.ErrNotFound, uuid))
		}

		return nil
	})

	if err != nil {
		return append(diags, errors.HandleResourceNotFoundError(err, d, cleanup)...)
	}

	return append(diags, updateState(d, targetProfile)...)
}

// readWithCleanup reads the resource with cleanup enabled
func readWithCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, true)
}

// readNoCleanup reads the resource with cleanup disabled
func readNoCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, false)
}

// update is responsible for updating the Jamf Pro Jamf Connect configuration.
func update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	resource, err := construct(d)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct Jamf Connect config profile for update: %w", err))
	}

	configProfileUUID := d.Get("config_profile_uuid").(string)

	var updatedProfile *jamf_connect.ResourceJamfConnectConfigProfile
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		var apiErr error
		updatedProfile, _, apiErr = client.JamfProAPI.JamfConnect.UpdateConfigProfileByUUIDV1(
			ctx,
			configProfileUUID,
			resource,
		)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to update Jamf Connect config profile after retries: %w", err))
	}

	d.SetId(updatedProfile.UUID)

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// delete is responsible for 'deleting' the Jamf Pro Jamf Connect configuration.
// Since this resource represents a configuration and not an actual entity that can be deleted,
// this function will simply remove it from the Terraform state.
func delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	d.SetId("")

	return nil
}
