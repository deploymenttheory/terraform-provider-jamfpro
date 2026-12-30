package smart_computer_group_v3

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/computer_groups"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/groups"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	frameworkcrud "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/framework_crud"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// ReadWithRetry is intentionally not used for post-write smart-group reads:
// Jamf can return HTTP 200 with stale criteria, which ReadWithRetry treats as success.
// Both v2 and v3 use WaitForWrite to compare the definition until the operation
// deadline, retaining the ID and last observed state without replaying writes.
// SDK reads also avoid Read removing state for a transient 404/410 after a write.
func (r *smartComputerGroupV3FrameworkResource) waitForWrite(
	ctx context.Context, id string, desired *computer_groups.RequestSmartGroupV3, description bool,
) (*computer_groups.ResourceSmartGroupV3, error) {
	got, err := frameworkcrud.WaitForWrite(ctx,
		func(ctx context.Context) (*computer_groups.ResourceSmartGroupV3, error) {
			got, _, err := r.client.GetSmartByIDV3(ctx, id)
			if err != nil {
				return got, fmt.Errorf("get smart computer group v3 %s: %w", id, err)
			}
			return got, nil
		},
		func(got *computer_groups.ResourceSmartGroupV3) bool {
			return groupReflectsWrite(got, desired, description)
		},
		r.pollInterval,
	)
	if err != nil {
		return got, fmt.Errorf("verify smart computer group v3 write: %w", err)
	}
	return got, nil
}

func (r *smartComputerGroupV3FrameworkResource) completeWrite(
	ctx context.Context, id string, input *computer_groups.RequestSmartGroupV3, patchDescription bool,
) (*computer_groups.ResourceSmartGroupV3, error) {
	if !patchDescription {
		return r.waitForWrite(ctx, id, input, true)
	}
	// A description PATCH can read-modify-write stale data on Jamf Pro 11.32.
	// Wait for the complete Classic write before making that separate request.
	got, err := r.waitForWrite(ctx, id, input, false)
	if err != nil {
		return got, err
	}
	list, _, err := r.groups.ListV2(ctx, map[string]string{"filter": `groupType=="COMPUTER" and isSmart=="true"`})
	if err != nil {
		return got, fmt.Errorf("resolve Platform identifier for description update: %w", err)
	}
	i := slices.IndexFunc(list.Results, func(g groups.ResourceGroup) bool {
		return g.GroupJamfProId == id && g.GroupPlatformId != "" && g.GroupType == "COMPUTER"
	})
	if i < 0 {
		return got, fmt.Errorf("resolve Platform identifier for description update: %w: computer group with Jamf Pro ID %s", errors.ErrNotFound, id)
	}
	// TODO(sdk-v2): groups.RequestUpdateGroupV2.GroupDescription in go-sdk-jamfpro-v2 v0.18.0 has omitempty, so an empty description is not sent and cannot clear the existing one.
	update := &groups.RequestUpdateGroupV2{GroupDescription: input.Description}
	if _, _, err := r.groups.UpdateByIDV2(ctx, list.Results[i].GroupPlatformId, update); err != nil {
		return got, fmt.Errorf("group saved but description update failed: %w", err)
	}
	return r.waitForWrite(ctx, id, input, true)
}

func (r *smartComputerGroupV3FrameworkResource) waitUntilGone(ctx context.Context, id string) {
	ctx, cancel := context.WithTimeout(ctx, r.deleteConfirmationTimeout)
	defer cancel()
	for ctx.Err() == nil {
		_, _, err := r.client.GetSmartByIDV3(ctx, id)
		if isNotFound(err) {
			return
		}
		if err != nil {
			tflog.Warn(ctx, "Delete succeeded but confirmation read failed", map[string]any{"id": id, "error": err.Error()})
			return
		}
		select {
		case <-ctx.Done():
		case <-time.After(r.pollInterval):
		}
	}
	tflog.Warn(ctx, "Delete succeeded but the group was still readable before the confirmation timeout", map[string]any{"id": id})
}
