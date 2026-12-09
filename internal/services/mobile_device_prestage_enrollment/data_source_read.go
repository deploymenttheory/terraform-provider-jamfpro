package mobile_device_prestage_enrollment

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/mobile_device_prestages"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of a specific mobile device prestage enrollment from Jamf Pro using its unique ID.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics
	resourceID := d.Get("id").(string)

	var resource *mobile_device_prestages.ResourceMobileDevicePrestage

	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		resource, _, apiErr = client.JamfProAPI.MobileDevicePrestages.GetByIDV3(ctx, resourceID)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro mobile device prestage enrollment with ID '%s' after retries: %w", resourceID, err))
	}

	if resource != nil {
		d.SetId(resourceID)
		if err := d.Set("display_name", resource.DisplayName); err != nil {
			diags = append(diags, diag.FromErr(fmt.Errorf("error setting 'display_name' for Jamf Pro mobile device prestage enrollment with ID '%s': %w", resourceID, err))...)
		}
	} else {
		d.SetId("")
	}

	return diags
}
