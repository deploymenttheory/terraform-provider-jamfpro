package disk_encryption_configuration

import (
	"context"
	"fmt"
	"strconv"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/disk_encryption_configurations"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of a specific Jamf Pro disk encryption configuration
// from Jamf Pro and returns the details of the disk encryption configuration in the Terraform state.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	id := d.Get("id").(string)
	name := d.Get("name").(string)

	if id != "" && name != "" {
		return diag.Errorf("please provide either 'id' or 'name', not both")
	}

	var getFunc func() (*disk_encryption_configurations.ResourceDiskEncryptionConfiguration, error)
	var identifier string

	switch {
	case id != "":
		intID, err := strconv.Atoi(id)
		if err != nil {
			return diag.FromErr(fmt.Errorf("'id' must be a number: %w", err))
		}
		getFunc = func() (*disk_encryption_configurations.ResourceDiskEncryptionConfiguration, error) {
			resource, _, err := client.ClassicAPI.DiskEncryptionConfigurations.GetByID(ctx, intID)
			if err != nil {
				return nil, fmt.Errorf("failed to get disk encryption configuration by ID: %w", err)
			}
			return resource, nil
		}
		identifier = id
	case name != "":
		getFunc = func() (*disk_encryption_configurations.ResourceDiskEncryptionConfiguration, error) {
			resource, _, err := client.ClassicAPI.DiskEncryptionConfigurations.GetByName(ctx, name)
			if err != nil {
				return nil, fmt.Errorf("failed to get disk encryption configuration by name: %w", err)
			}
			return resource, nil
		}
		identifier = name
	default:
		return diag.Errorf("either 'id' or 'name' must be provided")
	}

	var resource *disk_encryption_configurations.ResourceDiskEncryptionConfiguration
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		resource, apiErr = getFunc()
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Disk Encryption Configuration resource with identifier '%s' after retries: %w", identifier, err))
	}

	if resource == nil {
		d.SetId("")
		return diag.Errorf("the Jamf Pro Disk Encryption Configuration resource was not found using identifier '%s'", identifier)
	}

	d.SetId(strconv.Itoa(resource.ID))
	return updateState(d, resource)
}
