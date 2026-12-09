package enrollment_customization

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// validatePaneCombinations ensures that only valid combinations of pane types are configured
func validatePaneCombinations(d *schema.ResourceData) error {
	hasSSO := len(d.Get("sso_pane").([]any)) > 0
	hasLDAP := len(d.Get("ldap_pane").([]any)) > 0

	if hasSSO && hasLDAP {
		return fmt.Errorf("%w: invalid combination: SSO and LDAP panes cannot be used together", errors.ErrInvalidConfig)
	}

	return nil
}

// validateHexColor validates a hex color code without the # prefix
func validateHexColor(val any, key string) (warns []string, errs []error) {
	v := val.(string)

	// Check length (6 characters for hex without #)
	if len(v) != 6 {
		errs = append(errs, fmt.Errorf("%w: %q must be exactly 6 characters (without #), got: %d characters", errors.ErrInvalidConfig, key, len(v)))
		return
	}

	// Check if all characters are valid hex
	for _, c := range v {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			errs = append(errs, fmt.Errorf("%w: %q contains invalid hex character: %c", errors.ErrInvalidConfig, key, c))
			return
		}
	}

	return
}
