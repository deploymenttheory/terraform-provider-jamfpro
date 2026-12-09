package app_installer_global_settings

import (
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// updateState updates the Terraform state with the latest Client Check-In information from the Jamf Pro API.
// TODO(sdk-v2): ResponseJamfAppCatalogGlobalSettings (wrapper with EndUserExperienceSettings) is missing in go-sdk-jamfpro-v2 v0.18.0
func updateState(d *schema.ResourceData, resp *jamfpro.ResponseJamfAppCatalogGlobalSettings) diag.Diagnostics {
	var diags diag.Diagnostics
	settings := resp.EndUserExperienceSettings

	stateData := map[string]any{
		"notification_message":  settings.NotificationMessage,
		"notification_interval": settings.NotificationInterval,
		"deadline_message":      settings.DeadlineMessage,
		"deadline":              settings.Deadline,
		"quit_delay":            settings.QuitDelay,
		"complete_message":      settings.CompleteMessage,
		"relaunch":              settings.Relaunch,
		"suppress":              settings.Suppress,
	}

	for key, val := range stateData {
		if err := d.Set(key, val); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}

	return diags
}
