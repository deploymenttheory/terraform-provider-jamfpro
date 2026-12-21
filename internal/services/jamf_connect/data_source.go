package jamf_connect

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/jamf_connect"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceJamfConnectConfigProfile provides information about Jamf Connect config profiles
func DataSourceJamfConnectConfigProfile() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceRead,
		Timeouts: &schema.ResourceTimeout{
			Read: schema.DefaultTimeout(30 * time.Second),
		},
		Schema: map[string]*schema.Schema{
			"config_profile_uuid": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The unique identifier for the Jamf Connect config profile",
			},
			"profile_id": {
				Type:        schema.TypeInt,
				Optional:    true,
				Computed:    true,
				Description: "The ID of the configuration profile",
			},
			"profile_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "The name of the configuration profile",
			},
			"scope_description": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Description of the profile's scope",
			},
			"site_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Site ID of the site this profile belongs to",
			},
			"jamf_connect_version": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Version of Jamf Connect to deploy.Versions are listed here https://www.jamf.com/resources/product-documentation/jamf-connect-administrators-guide/",
			},
			"auto_deployment_type": {
				Type:     schema.TypeString,
				Computed: true,
				Description: "Determines how the server will behave regarding application" +
					"updates and installs on the devices that have the configuration profile" +
					"installed. PATCH_UPDATES - Server handles initial installation of the" +
					"application and any patch updates. MINOR_AND_PATCH_UPDATES - Server handles" +
					"initial installation of the application and any patch and minor updates." +
					"INITIAL_INSTALLATION_ONLY - Server only handles initial installation of " +
					"the application. Updates will have to be done manually. NONE - Server does" +
					"not handle any installations or updates for the application. Version is " +
					"ignored for this type.",
			},
		},
	}
}

// dataSourceRead fetches Jamf Connect profile details
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	id := d.Get("profile_id").(int)
	name := d.Get("profile_name").(string)

	if id != 0 && name != "" {
		return diag.Errorf("please provide either 'profile_id' or 'profile_name', not both")
	}

	var getFunc func() (*jamf_connect.ResourceJamfConnectConfigProfile, error)
	var identifier string

	switch {
	case id != 0:
		getFunc = func() (*jamf_connect.ResourceJamfConnectConfigProfile, error) {
			resource, _, err := client.JamfProAPI.JamfConnect.GetConfigProfileByIDV1(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("failed to get Jamf Connect profile by ID: %w", err)
			}
			return resource, nil
		}
		identifier = strconv.Itoa(id)
	case name != "":
		getFunc = func() (*jamf_connect.ResourceJamfConnectConfigProfile, error) {
			resource, _, err := client.JamfProAPI.JamfConnect.GetConfigProfileByNameV1(ctx, name)
			if err != nil {
				return nil, fmt.Errorf("failed to get Jamf Connect profile by name: %w", err)
			}
			return resource, nil
		}
		identifier = name
	default:
		return diag.Errorf("either 'profile_id' or 'profile_name' must be provided")
	}

	var resource *jamf_connect.ResourceJamfConnectConfigProfile
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		resource, apiErr = getFunc()
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to read Jamf Connect profile with identifier '%s' after retries: %w", identifier, err))
	}

	if resource == nil {
		d.SetId("")
		return diag.Errorf("the Jamf Connect profile not found using identifier '%s'", identifier)
	}

	d.SetId(strconv.Itoa(resource.ProfileID))

	return updateState(d, resource)
}
