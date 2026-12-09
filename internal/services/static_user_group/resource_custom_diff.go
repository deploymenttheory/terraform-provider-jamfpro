package static_user_group

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var errConflictingMembershipManagement = errors.New(
	"assigned_user_ids cannot be combined with user_additions or user_deletions; choose membership or operation management",
)

// validateMembershipManagement rejects mixing full membership with operation
// blocks, and marks membership as computed when only operations change.
func validateMembershipManagement(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	// Only raw configuration distinguishes an explicit membership set from
	// the computed API membership in command mode.
	assignedUserIDsConfigured := false
	if config := diff.GetRawConfig(); !config.IsNull() {
		assignedUserIDsConfigured = !config.GetAttr("assigned_user_ids").IsNull()
	}
	operationsExist := diff.Get("user_additions").(*schema.Set).Len() > 0 || diff.Get("user_deletions").(*schema.Set).Len() > 0
	if assignedUserIDsConfigured && operationsExist {
		return errConflictingMembershipManagement
	}

	if !assignedUserIDsConfigured && (diff.HasChange("user_additions") || diff.HasChange("user_deletions")) {
		if err := diff.SetNewComputed("assigned_user_ids"); err != nil {
			return fmt.Errorf("mark assigned_user_ids as computed: %w", err)
		}
	}
	return nil
}
