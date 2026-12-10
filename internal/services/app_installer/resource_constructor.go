package app_installer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/app_installers"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// construct constructs an AppCatalogDeployment object from the provided schema data.
func construct(ctx context.Context, d *schema.ResourceData, client *jamfpro.Client) (*app_installers.RequestDeployment, error) {
	appTitleName := d.Get("app_title_name").(string)

	// Fetch app titles dynamically from the API and resolve the app_title_id
	titlesResp, _, err := client.JamfProAPI.AppInstallers.ListTitlesV1(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch app titles from Jamf Pro: %w", err)
	}

	var appTitleID string
	var validTitles []string
	for _, result := range titlesResp.Results {
		validTitles = append(validTitles, result.TitleName)
		if result.TitleName == appTitleName {
			appTitleID = result.ID
		}
	}
	if appTitleID == "" {
		return nil, fmt.Errorf("%w: in 'jamfpro_app_installer.%s': 'app_title_name' must be one of the following values: %s", errors.ErrInvalidConfig, appTitleName, strings.Join(validTitles, ", "))
	}

	resource := &app_installers.RequestDeployment{
		Name:                            d.Get("name").(string),
		Enabled:                         new(d.Get("enabled").(bool)),
		AppTitleId:                      appTitleID,
		DeploymentType:                  d.Get("deployment_type").(string),
		UpdateBehavior:                  d.Get("update_behavior").(string),
		CategoryId:                      d.Get("category_id").(string),
		SiteId:                          d.Get("site_id").(string),
		SmartGroupId:                    d.Get("smart_group_id").(string),
		InstallPredefinedConfigProfiles: new(d.Get("install_predefined_config_profiles").(bool)),
		TriggerAdminNotifications:       new(d.Get("trigger_admin_notifications").(bool)),
		SelectedVersion:                 d.Get("selected_version").(string),
	}

	// Construct notification settings
	if v, ok := d.GetOk("notification_settings"); ok && len(v.([]any)) > 0 {
		if ns, ok := v.([]any)[0].(map[string]any); ok {
			resource.NotificationSettings = &app_installers.DeploymentSubsetNotificationSettings{
				NotificationMessage:  ns["notification_message"].(string),
				NotificationInterval: ns["notification_interval"].(int),
				DeadlineMessage:      ns["deadline_message"].(string),
				Deadline:             ns["deadline"].(int),
				QuitDelay:            ns["quit_delay"].(int),
				CompleteMessage:      ns["complete_message"].(string),
				Relaunch:             new(ns["relaunch"].(bool)),
				Suppress:             new(ns["suppress"].(bool)),
			}
		}
	}

	// Construct self-service settings
	if v, ok := d.GetOk("self_service_settings"); ok && len(v.([]any)) > 0 {
		ss := v.([]any)[0].(map[string]any)
		resource.SelfServiceSettings = &app_installers.DeploymentSubsetSelfServiceSettings{
			IncludeInFeaturedCategory:   new(ss["include_in_featured_category"].(bool)),
			IncludeInComplianceCategory: new(ss["include_in_compliance_category"].(bool)),
			ForceViewDescription:        new(ss["force_view_description"].(bool)),
			Description:                 ss["description"].(string),
		}

		// Construct categories
		if categories, ok := ss["categories"].(*schema.Set); ok {
			for _, cat := range categories.List() {
				category := cat.(map[string]any)
				resource.SelfServiceSettings.Categories = append(resource.SelfServiceSettings.Categories, app_installers.DeploymentSubsetCategory{
					ID:       category["id"].(string),
					Featured: new(category["featured"].(bool)),
				})
			}
		}
	}

	resourceJSON, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro App Installer Deployment '%s' to JSON: %w", resource.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro App Installer Deployment JSON:\n%s\n", string(resourceJSON))

	return resource, nil
}
