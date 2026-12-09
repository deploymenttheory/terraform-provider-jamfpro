// macosconfigurationprofilesplistgenerator_data_source.go
package macos_configuration_profile_plist_generator

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/macos_configuration_profiles"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceJamfProMacOSConfigurationProfilesPlistGenerator provides information about a specific macOS configuration profile in Jamf Pro.
func DataSourceJamfProMacOSConfigurationProfilesPlistGenerator() *schema.Resource {
	return &schema.Resource{
		ReadContext: DataSourceJamfProMacOSConfigurationProfilePlistRead,
		Timeouts: &schema.ResourceTimeout{
			Read: schema.DefaultTimeout(30 * time.Second),
		},
		Schema: map[string]*schema.Schema{
			"id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The unique identifier for the macOS configuration profile.",
			},
			"name": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The name of the macOS configuration profile.",
			},
		},
	}
}

// DataSourceJamfProMacOSConfigurationProfilePlistRead fetches the details of a macOS configuration profile.
func DataSourceJamfProMacOSConfigurationProfilePlistRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics
	resourceID := d.Get("id").(string)

	id, err := strconv.Atoi(resourceID)
	if err != nil {
		return diag.FromErr(err)
	}

	var resource *macos_configuration_profiles.Resource

	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		resource, _, apiErr = client.ClassicAPI.MacOSConfigurationProfiles.GetByID(ctx, id)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro macOS Configuration Profile with ID '%s' after retries: %w", resourceID, err))
	}

	if resource != nil {
		d.SetId(resourceID)
		if err := d.Set("name", resource.General.Name); err != nil {
			diags = append(diags, diag.FromErr(fmt.Errorf("error setting 'name' for Jamf Pro macOS Configuration Profile with ID '%s': %w", resourceID, err))...)
		}
	} else {
		d.SetId("")
	}

	return diags
}
