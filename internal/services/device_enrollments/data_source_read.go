package device_enrollments

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/device_enrollments"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of a device enrollment from Jamf Pro using either its Name or Id.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	id := d.Get("id").(string)
	name := d.Get("name").(string)

	if id != "" && name != "" {
		return diag.Errorf("please provide either 'id' or 'name', not both")
	}

	var getFunc func() (*device_enrollments.ResourceDeviceEnrollment, error)
	var identifier string

	switch {
	case id != "":
		getFunc = func() (*device_enrollments.ResourceDeviceEnrollment, error) {
			resource, _, err := client.JamfProAPI.DeviceEnrollments.GetByIDV1(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("failed to get device enrollment by ID: %w", err)
			}
			return resource, nil
		}
		identifier = id
	case name != "":
		getFunc = func() (*device_enrollments.ResourceDeviceEnrollment, error) {
			resource, _, err := client.JamfProAPI.DeviceEnrollments.GetByNameV1(ctx, name)
			if err != nil {
				return nil, fmt.Errorf("failed to get device enrollment by name: %w", err)
			}
			return resource, nil
		}
		identifier = name
	default:
		return diag.Errorf("either 'id' or 'name' must be provided")
	}

	var resource *device_enrollments.ResourceDeviceEnrollment
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		resource, apiErr = getFunc()
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Device Enrollment resource with identifier '%s' after retries: %w", identifier, err))
	}

	if resource == nil {
		d.SetId("")
		return diag.Errorf("the Jamf Pro Device Enrollment resource was not found using identifier '%s'", identifier)
	}

	d.SetId(resource.ID)
	return updateState(d, resource)
}
