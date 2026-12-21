package app_installer

import (
	"context"
	"fmt"
	"slices"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/app_installers"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	// Check if either ID or name is provided
	resourceID := d.Get("id").(string)
	name := d.Get("name").(string)

	if resourceID == "" && name == "" {
		return diag.Errorf("either id or name must be provided")
	}

	var appInstaller *app_installers.ResourceJamfAppCatalogDeployment
	var err error

	if resourceID != "" {
		// Get deployment directly by ID
		appInstaller, _, err = client.JamfProAPI.AppInstallers.GetDeploymentByIDV1(ctx, resourceID)
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to fetch Jamf Pro App Installer Deployment by ID %s: %w", resourceID, err))
		}
	} else {
		// Get deployment by name
		deployments, _, err := client.JamfProAPI.AppInstallers.ListDeploymentsV1(ctx, nil)
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to fetch Jamf Pro App Installer Deployment by name %s: %w", name, err))
		}
		i := slices.IndexFunc(deployments.Results, func(dep app_installers.ResourceJamfAppCatalogDeployment) bool {
			return dep.Name == name
		})
		if i == -1 {
			return diag.Errorf("no Jamf Pro App Installer Deployment found with name %s", name)
		}
		appInstaller = &deployments.Results[i]
	}

	// Set ID from the deployment
	d.SetId(appInstaller.ID)

	// Update state using the same function as the resource
	return append(diags, updateState(d, appInstaller)...)
}
