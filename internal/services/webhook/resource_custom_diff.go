package webhook

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// mainCustomDiffFunc orchestrates all custom diff validations.
func mainCustomDiffFunc(ctx context.Context, diff *schema.ResourceDiff, i any) error {
	if err := validateAuthenticationRequirements(ctx, diff, i); err != nil {
		return err
	}

	if err := validateSmartGroupIDRequirement(ctx, diff, i); err != nil {
		return err
	}

	return nil
}

// validateAuthenticationRequirements checks the conditions related to the 'authentication_type' attribute.
func validateAuthenticationRequirements(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	resourceName := diff.Get("name").(string)
	authType, ok := diff.GetOk("authentication_type")
	if !ok || authType.(string) != "Basic Authentication" {
		return nil
	}

	username, usernameOk := diff.GetOk("username")
	password, passwordOk := diff.GetOk("password")

	if !usernameOk || username == "" {
		return fmt.Errorf("%w: in 'jamfpro_webhook.%s': when 'authentication_type' is set to 'Basic Authentication', 'username' must be provided", errors.ErrInvalidConfig, resourceName)
	}
	if !passwordOk || password == "" {
		return fmt.Errorf("%w: in 'jamfpro_webhook.%s': when 'authentication_type' is set to 'Basic Authentication', 'password' must be provided", errors.ErrInvalidConfig, resourceName)
	}

	return nil
}

// validateSmartGroupIDRequirement checks if the specified events require a smart_group_id and validates its presence.
func validateSmartGroupIDRequirement(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	resourceName := diff.Get("name").(string)
	event, ok := diff.GetOk("event")
	if !ok {
		return nil
	}

	// List of events that require a smart_group_id
	requiredEvents := []string{
		"SmartGroupComputerMembershipChange",
		"SmartGroupMobileDeviceMembershipChange",
		"SmartGroupUserMembershipChange",
	}

	// Check if the current event is in the list of required events
	for _, reqEvent := range requiredEvents {
		if event.(string) == reqEvent {
			// When smart_group_id references another resource being created in
			// the same apply (e.g. jamfpro_smart_computer_group_v2.this.id),
			// the value is unknown at plan time. Defer validation until apply
			// rather than incorrectly rejecting it as missing.
			if !diff.NewValueKnown("smart_group_id") {
				break
			}
			smartGroupID, smartGroupIDOk := diff.GetOk("smart_group_id")
			if !smartGroupIDOk || smartGroupID == 0 {
				return fmt.Errorf("%w: in 'jamfpro_webhook.%s': when 'event' is set to '%s', 'smart_group_id' must be provided and must be a valid non-zero integer", errors.ErrInvalidConfig, resourceName, event)
			}
			break
		}
	}

	return nil
}
