package managed_software_update

import (
	"context"
	"fmt"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/managed_software_updates"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// checkAndEnableManagedSoftwareUpdateFeatureToggle checks the status of the Managed Software Update
// Feature Toggle and enables it if it's not already enabled.
func checkAndEnableManagedSoftwareUpdateFeatureToggle(ctx context.Context, client *jamfpro.Client) error {
	status, _, err := client.JamfProAPI.ManagedSoftwareUpdates.GetFeatureToggle(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch Managed Software Update Feature Toggle status: %w", err)
	}
	fmt.Printf("Fetched Feature Toggle Status: %+v\n", status)

	// If feature toggle is already enabled, no further action is needed
	if status.Toggle {
		return nil
	}

	// Enable the feature toggle
	_, _, err = client.JamfProAPI.ManagedSoftwareUpdates.UpdateFeatureToggle(ctx, &managed_software_updates.RequestFeatureToggle{Toggle: true})
	if err != nil {
		return fmt.Errorf("failed to enable Managed Software Update Feature Toggle: %w", err)
	}

	const maxRetries = 5
	var retryInterval = 2 * time.Second

	return retry.RetryContext(ctx, time.Duration(maxRetries)*retryInterval, func() *retry.RetryError {
		status, _, err := client.JamfProAPI.ManagedSoftwareUpdates.GetFeatureToggle(ctx)
		if err != nil {
			return retry.RetryableError(fmt.Errorf("failed to fetch Managed Software Update Feature Toggle status: %w", err))
		}
		fmt.Printf("Retry Fetched Feature Toggle Status: %+v\n", status)

		if !status.Toggle {
			time.Sleep(retryInterval)
			retryInterval *= 2
			return retry.RetryableError(fmt.Errorf("%w: managed Software Update Feature Toggle is not yet enabled", errors.ErrNotReady))
		}

		return nil
	})
}
