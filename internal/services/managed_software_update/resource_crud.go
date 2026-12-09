package managed_software_update

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/managed_software_updates"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// create is responsible for creating a new Jamf Pro Managed Software Update in the remote system.
// The function:
// 1. Constructs the managed software update data using the provided Terraform configuration.
// 2. Calls the API to create the managed software update in Jamf Pro.
// 3. Updates the Terraform state with the ID of the newly created managed software update.
// 4. Initiates a read operation to synchronize the Terraform state with the actual state in Jamf Pro.
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics
	err := checkAndEnableManagedSoftwareUpdateFeatureToggle(ctx, client)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to ensure Jamf Pro Managed Software Update toggle is enabled: %w", err))
	}

	resource, err := construct(d)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct Jamf Pro Managed Software Update: %w", err))
	}

	var creationResponse *managed_software_updates.ResponsePlanCreate
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		var apiErr error
		if resource.Group.GroupId != "" {
			creationResponse, _, apiErr = client.JamfProAPI.ManagedSoftwareUpdates.CreatePlanByGroupID(ctx, resource)
		} else {
			creationResponse, _, apiErr = client.JamfProAPI.ManagedSoftwareUpdates.CreatePlanByDeviceID(ctx, resource)
		}
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to create Jamf Pro Managed Software Update after retries: %w", err))
	}

	if len(creationResponse.Plans) == 0 {
		return diag.Errorf("failed to create Jamf Pro Managed Software Update: the target group or device has no members, so no plan was created")
	}

	planUUID := creationResponse.Plans[0].PlanID
	d.SetId(planUUID)
	if err := d.Set("plan_uuid", planUUID); err != nil {
		return diag.FromErr(fmt.Errorf("error setting planID as plan_uuid: %w", err))
	}

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

func read(ctx context.Context, d *schema.ResourceData, meta any, cleanup bool) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics
	resourceUUID := d.Id()

	var response *managed_software_updates.ResourcePlan

	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		response, _, apiErr = client.JamfProAPI.ManagedSoftwareUpdates.GetPlanByUUID(ctx, resourceUUID)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return append(diags, errors.HandleResourceNotFoundError(err, d, cleanup)...)
	}

	return append(diags, updateState(d, response)...)
}

// readWithCleanup reads a resources and states with cleanup
func readWithCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, true)
}

// readNoCleanup reads a resource without cleanup
func readNoCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, false)
}

// update updates a jamfpro managed software update plan
// Since there is no API endpoint to update a managed software update plan, we create a new one by calling the create function
func update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	// Call the create function to create a new plan
	return create(ctx, d, meta)
}

// delete deletes a jamfpro managed software update plan
func delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	d.SetId("")

	return nil
}
