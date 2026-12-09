package smart_user_group

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// validateCriteriaPrioritySequence checks that the 'priority' fields in the 'criteria' blocks are sequential starting from 0.
func validateCriteriaPrioritySequence(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	resourceName := diff.Get("name").(string)

	if criteriaBlocks, ok := diff.GetOk("criteria"); ok {
		criteriaList := criteriaBlocks.([]any)

		for expectedPriority, criteria := range criteriaList {
			criteriaMap := criteria.(map[string]any)

			if actualPriority, ok := criteriaMap["priority"].(int); !ok || actualPriority != expectedPriority {
				return fmt.Errorf("%w: in 'jamfpro_smart_user_group.%s': 'priority' value in 'criteria' block must be sequential starting from 0, found priority '%d' at position '%d'", errors.ErrInvalidConfig, resourceName, actualPriority, expectedPriority)
			}
		}
	}

	return nil
}
