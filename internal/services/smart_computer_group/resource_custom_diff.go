// smartcomputergroup_data_validator.go
package smart_computer_group

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// mainCustomDiffFunc orchestrates all custom diff validations.
func mainCustomDiffFunc(ctx context.Context, diff *schema.ResourceDiff, i any) error {
	// Validate criteria priorities
	if err := validateCriteriaPriority(ctx, diff, i); err != nil {
		return err
	}

	return nil
}

// validateCriteriaPriority ensures the first criterion has a priority of 0 and each subsequent criterion has a priority incremented by 1.
func validateCriteriaPriority(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	criteria, ok := diff.Get("criteria").([]any)
	if !ok {
		return nil
	}

	resourceName, ok := diff.Get("name").(string)
	if !ok {
		return fmt.Errorf("%w: unable to retrieve resource name for validation", errors.ErrInternal)
	}

	expectedPriority := 0
	for index, criterion := range criteria {
		priority := criterion.(map[string]any)["priority"].(int)
		if index == 0 && priority != 0 {
			return fmt.Errorf("%w: in 'jamfpro_smart_computer_group.%s': the first criterion must have a priority of 0, got %d", errors.ErrInvalidConfig, resourceName, priority)
		} else if index > 0 && priority != expectedPriority {
			return fmt.Errorf("%w: in 'jamfpro_smart_computer_group.%s': criterion %d has an invalid priority %d, expected %d", errors.ErrInvalidConfig, resourceName, index, priority, expectedPriority)
		}
		expectedPriority++
	}

	return nil
}

// getCriteriaOperators returns a list of criteria operators for Smart Computer Groups.
func getCriteriaOperators() []string {
	out := []string{
		And,
		Or,
		SearchTypeIs,
		SearchTypeIsNot,
		SearchTypeHas,
		SearchTypeDoesNotHave,
		SearchTypeMemberOf,
		SearchTypeNotMemberOf,
		SearchTypeBeforeYYYYMMDD,
		SearchTypeAfterYYYYMMDD,
		SearchTypeMoreThanXDaysAgo,
		SearchTypeLessThanXDaysAgo,
		SearchTypeLike,
		SearchTypeNotLike,
		SearchTypeGreaterThan,
		SearchTypeMoreThan,
		SearchTypeLessThan,
		SearchTypeGreaterThanOrEqual,
		SearchTypeLessThanOrEqual,
		SearchTypeMatchesRegex,
		SearchTypeDoesNotMatch,
	}
	return out
}
