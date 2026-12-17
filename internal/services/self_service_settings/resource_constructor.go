package self_service_settings

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/self_service_settings"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructSelfServiceSettings constructs a ResourceSelfServiceSettings object from the provided schema data
func constructSelfServiceSettings(d *schema.ResourceData) (*self_service_settings.ResourceSelfServiceSettings, error) {
	installSettings := self_service_settings.InstallSettings{
		InstallAutomatically: d.Get("install_automatically").(bool),
		InstallLocation:      d.Get("install_location").(string),
	}

	loginSettings := self_service_settings.LoginSettings{
		UserLoginLevel:  d.Get("user_login_level").(string),
		AllowRememberMe: d.Get("allow_remember_me").(bool),
		UseFido2:        d.Get("use_fido2").(bool),
		AuthType:        d.Get("auth_type").(string),
	}

	configSettings := self_service_settings.ConfigurationSettings{
		NotificationsEnabled:  d.Get("notifications_enabled").(bool),
		AlertUserApprovedMdm:  d.Get("alert_user_approved_mdm").(bool),
		DefaultLandingPage:    d.Get("default_landing_page").(string),
		DefaultHomeCategoryId: d.Get("default_home_category_id").(int),
		BookmarksName:         d.Get("bookmarks_name").(string),
	}

	resource := &self_service_settings.ResourceSelfServiceSettings{
		InstallSettings:       installSettings,
		LoginSettings:         loginSettings,
		ConfigurationSettings: configSettings,
	}

	resourceJSON, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Self Service Settings to JSON: %w", err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Self Service Settings JSON:\n%s\n", string(resourceJSON))

	return resource, nil
}
