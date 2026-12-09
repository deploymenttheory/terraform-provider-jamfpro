// apiintegrations_data_validation.go
package api_integration

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// validateResourceAPIIntegrationsDataFields ensures that the authorization_scopes attribute always contains at least one value.
func validateResourceAPIIntegrationsDataFields(ctx context.Context, diff *schema.ResourceDiff, v any) error {
	scopes, ok := diff.GetOk("authorization_scopes")
	if !ok {
		return fmt.Errorf("%w: authorization_scopes must be provided", errors.ErrInvalidConfig)
	}

	scopesSet, ok := scopes.(*schema.Set)
	if !ok {
		return fmt.Errorf("%w: authorization_scopes is not a valid set", errors.ErrInternal)
	}

	scopesList := scopesSet.List()
	if len(scopesList) == 0 {
		return fmt.Errorf("%w: authorization_scopes must include at least one authorization scope", errors.ErrInvalidConfig)
	}

	return nil
}
