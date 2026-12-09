// mobiledeviceconfigurationprofilesplist_data_validator.go
package mobile_device_configuration_profile_plist

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/plist"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// mainCustomDiffFunc orchestrates all custom diff validations.
func mainCustomDiffFunc(ctx context.Context, diff *schema.ResourceDiff, i any) error {
	if diff.Get("payload_validate").(bool) {
		if err := validatePayload(ctx, diff, i); err != nil {
			return err
		}

		if err := normalizePayloadState(ctx, diff, i); err != nil {
			return err
		}

		if err := validateMobileDeviceConfigurationProfileLevel(ctx, diff, i); err != nil {
			return err
		}

		if err := sharedschemas.ValidateScopeDirectoryServiceUserGroupNames(ctx, diff, i); err != nil {
			return fmt.Errorf("validating scope directory service user/group names: %w", err)
		}

	}

	return nil
}

func normalizePayloadState(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	diff.SetNew("payloads", plist.NormalizePayloadState(diff.Get("payloads").(string)))
	return nil
}

// validatePayload performs the payload validation that was previously in the ValidateFunc.
func validatePayload(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	resourceName := diff.Get("name").(string)
	payload := diff.Get("payloads").(string)

	profile, err := plist.UnmarshalPayload(payload)
	if err != nil {
		return fmt.Errorf("in 'jamfpro_mobile_device_configuration_profile_plist.%s': error unmarshalling payload: %w", resourceName, err)
	}

	if profile.PayloadIdentifier != profile.PayloadUUID {
		return fmt.Errorf("%w: in 'jamfpro_mobile_device_configuration_profile_plist.%s': Top-level PayloadIdentifier should match top-level PayloadUUID", errors.ErrInvalidConfig, resourceName)
	}

	errs := plist.ValidatePayloadFields(profile)
	if len(errs) > 0 {
		return fmt.Errorf("%w: in 'jamfpro_mobile_device_configuration_profile_plist.%s': %v", errors.ErrInvalidConfig, resourceName, errs)
	}

	return nil
}

// validateMobileDeviceConfigurationProfileLevel validates that the 'PayloadScope' key in the payload matches the 'level' attribute.
func validateMobileDeviceConfigurationProfileLevel(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	resourceName := diff.Get("name").(string)
	level := diff.Get("level").(string)
	payloads := diff.Get("payloads").(string)

	plistData, err := plist.DecodePlist([]byte(payloads))
	if err != nil {
		return fmt.Errorf("in 'jamfpro_mobile_device_configuration_profile.%s': error decoding plist data: %w", resourceName, err)
	}

	payloadScope, err := plist.GetPayloadScope(plistData)
	if err != nil {
		return fmt.Errorf("in 'jamfpro_mobile_device_configuration_profile.%s': error getting 'PayloadScope' from plist: %w", resourceName, err)
	}

	expectedScope := ""
	switch level {
	case "Device Level":
		expectedScope = "System"
	case "User Level":
		expectedScope = "User"
	default:
		return fmt.Errorf("%w: in 'jamfpro_mobile_device_configuration_profile.%s': invalid 'level' attribute (%s)", errors.ErrInvalidConfig, resourceName, level)
	}

	if payloadScope != expectedScope {
		return fmt.Errorf("%w: in 'jamfpro_mobile_device_configuration_profile.%s': .hcl 'level' attribute (%s) does not match the 'PayloadScope' in the plist (%s). When .hcl 'level' attribute is 'Device Level', the payload value must be 'System'. When .hcl 'level' attribute is 'User Level', the payload value must be 'User'", errors.ErrInvalidConfig, resourceName, level, payloadScope)
	}

	return nil
}
