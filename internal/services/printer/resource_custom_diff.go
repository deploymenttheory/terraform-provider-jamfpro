// printers_data_validator.go
package printer

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// mainCustomDiffFunc orchestrates all custom diff validations.
func mainCustomDiffFunc(ctx context.Context, diff *schema.ResourceDiff, i any) error {
	// Validate printer configuration fields
	if err := validateJamfProResourcePrinterDataFields(ctx, diff, i); err != nil {
		return err
	}

	return nil
}

// validateJamfProResourcePrinterDataFields enforces specific rules for printer configuration fields.
func validateJamfProResourcePrinterDataFields(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	resourceName := diff.Get("name").(string)

	// Retrieve the value of 'use_generic'
	useGeneric, ok := diff.GetOk("use_generic")
	if !ok {
		// If 'use_generic' is not set, no further validation is needed
		return nil
	}

	// Scenario 1: When 'use_generic' is true, 'ppd_path' must be set to the generic path
	if useGeneric.(bool) {
		expectedPPDPath := "/System/Library/Frameworks/ApplicationServices.framework/Versions/A/Frameworks/PrintCore.framework/Resources/Generic.ppd"
		if ppdPath, ok := diff.GetOk("ppd_path"); !ok || ppdPath.(string) != expectedPPDPath {
			return fmt.Errorf("%w: in 'jamfpro_printer.%s': when 'use_generic' is true, 'ppd_path' must be set to '%s'", errors.ErrInvalidConfig, resourceName, expectedPPDPath)
		}
	}

	// Scenario 2: When 'use_generic' is true, 'ppd' must be empty
	if useGeneric.(bool) {
		if ppd, ok := diff.GetOk("ppd"); ok && ppd.(string) != "" {
			return fmt.Errorf("%w: in 'jamfpro_printer.%s': when 'use_generic' is true, 'ppd' must be empty", errors.ErrInvalidConfig, resourceName)
		}
	}

	// Scenario 3: When 'use_generic' is false, 'ppd_path' must not be empty
	if !useGeneric.(bool) {
		if ppdPath, ok := diff.GetOk("ppd_path"); !ok || ppdPath == "" {
			return fmt.Errorf("%w: in 'jamfpro_printer.%s': when 'use_generic' is false, 'ppd_path' must not be empty", errors.ErrInvalidConfig, resourceName)
		}
	}

	// Scenario 4: When 'use_generic' is false, 'ppd' must not be empty
	if !useGeneric.(bool) {
		if ppd, ok := diff.GetOk("ppd"); !ok || ppd == "" {
			return fmt.Errorf("%w: in 'jamfpro_printer.%s': when 'use_generic' is false, 'ppd' must not be empty", errors.ErrInvalidConfig, resourceName)
		}
	}

	return nil
}
