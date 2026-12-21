package mobile_device_application

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/mobile_device_applications"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/constructors"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructMobileDeviceApplication constructs a MobileDeviceApplication object from the provided schema data.
func construct(d *schema.ResourceData) (*mobile_device_applications.Resource, error) {
	resource := &mobile_device_applications.Resource{
		General: mobile_device_applications.SubsetGeneral{
			Name:                             d.Get("name").(string),
			DisplayName:                      d.Get("display_name").(string),
			Description:                      d.Get("description").(string),
			BundleID:                         d.Get("bundle_id").(string),
			Version:                          d.Get("version").(string),
			InternalApp:                      new(d.Get("internal_app").(bool)),
			ITunesStoreURL:                   d.Get("itunes_store_url").(string),
			MakeAvailableAfterInstall:        d.Get("make_available_after_install").(bool),
			ITunesCountryRegion:              d.Get("itunes_country_region").(string),
			ITunesSyncTime:                   d.Get("itunes_sync_time").(int),
			DeploymentType:                   d.Get("deployment_type").(string),
			DeployAutomatically:              new(d.Get("deploy_automatically").(bool)),
			DeployAsManagedApp:               new(d.Get("deploy_as_managed_app").(bool)),
			RemoveAppWhenMDMProfileIsRemoved: new(d.Get("remove_app_when_mdm_profile_is_removed").(bool)),
			AllowUserToDelete:                new(d.Get("allow_user_to_delete").(bool)),
			PreventBackupOfAppData:           new(d.Get("prevent_backup_of_app_data").(bool)),
			KeepDescriptionAndIconUpToDate:   new(d.Get("keep_description_and_icon_up_to_date").(bool)),
			KeepAppUpdatedOnDevices:          new(d.Get("keep_app_updated_on_devices").(bool)),
			Free:                             new(d.Get("free").(bool)),
			TakeOverManagement:               new(d.Get("take_over_management").(bool)),
			HostExternally:                   new(d.Get("host_externally").(bool)),
			ExternalURL:                      d.Get("external_url").(string),
			ProvisioningProfile:              d.Get("mobile_device_provisioning_profile").(int),
		},
	}

	if v, ok := d.GetOk("ipa"); ok && len(v.([]any)) > 0 {
		ipaMap := v.([]any)[0].(map[string]any)
		resource.General.IPA = mobile_device_applications.SubsetIPA{
			Name: ipaMap["name"].(string),
			URI:  ipaMap["uri"].(string),
			Data: ipaMap["data"].(string),
		}
	}

	if v, ok := d.GetOk("icon"); ok && len(v.([]any)) > 0 {
		iconMap := v.([]any)[0].(map[string]any)
		resource.General.Icon = mobile_device_applications.SubsetIcon{
			ID:   iconMap["id"].(int),
			Name: iconMap["name"].(string),
			URI:  iconMap["uri"].(string),
		}
	}

	resource.General.Site = sharedschemas.ConstructSharedResourceSiteV2(d.Get("site_id").(int))
	resource.General.Category = sharedschemas.ConstructSharedResourceCategoryV2(d.Get("category_id").(int))

	if _, ok := d.GetOk("scope"); ok {
		resource.Scope = constructMobileDeviceApplicationSubsetScope(d)
	} else {
		log.Printf("[DEBUG] constructJamfProMobileDeviceApplication: No scope block found or it's empty.")
	}

	if v, ok := d.GetOk("self_service"); ok && len(v.([]any)) > 0 {
		selfServiceMap := v.([]any)[0].(map[string]any)
		selfService := mobile_device_applications.SubsetSelfService{
			SelfServiceDescription: selfServiceMap["self_service_description"].(string),
			FeatureOnMainPage:      new(selfServiceMap["feature_on_main_page"].(bool)),
			Notification:           new(selfServiceMap["notification"].(bool)),
			NotificationSubject:    selfServiceMap["notification_subject"].(string),
			NotificationMessage:    selfServiceMap["notification_message"].(string),
		}
		if icon, ok := selfServiceMap["self_service_icon"].([]any); ok && len(icon) > 0 {
			iconMap := icon[0].(map[string]any)
			selfService.SelfServiceIcon = mobile_device_applications.SubsetIcon{
				ID:   iconMap["id"].(int),
				Name: iconMap["filename"].(string),
				URI:  iconMap["uri"].(string),
			}
		}

		resource.SelfService = selfService
	}

	// Always send both elements, empty when not configured, so removing a block clears it in Jamf.
	resource.VPP = &mobile_device_applications.SubsetVPP{}
	if v, ok := d.GetOk("vpp"); ok && len(v.([]any)) > 0 {
		vppMap := v.([]any)[0].(map[string]any)
		resource.VPP.AssignVPPDeviceBasedLicenses = new(vppMap["assign_vpp_device_based_licenses"].(bool))
		resource.VPP.VPPAdminAccountID = vppMap["vpp_admin_account_id"].(int)
	}

	resource.AppConfiguration = &mobile_device_applications.SubsetAppConfiguration{}
	if v, ok := d.GetOk("app_configuration"); ok && len(v.([]any)) > 0 {
		appConfigMap := v.([]any)[0].(map[string]any)
		resource.AppConfiguration.Preferences = appConfigMap["preferences"].(string)
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Mobile Device Application '%s' to XML: %w", resource.General.Name, err)
	}

	log.Printf("[DEBUG] Constructed Mobile Device Application XML:\n%s\n", string(resourceXML))

	return resource, nil
}

// constructMobileDeviceApplicationSubsetScope constructs the scope from the provided schema data.
func constructMobileDeviceApplicationSubsetScope(d *schema.ResourceData) mobile_device_applications.SubsetScope {
	scope := mobile_device_applications.SubsetScope{}
	scopeData := d.Get("scope").([]any)[0].(map[string]any)

	scope.AllMobileDevices = new(scopeData["all_mobile_devices"].(bool))
	scope.AllJSSUsers = new(scopeData["all_jss_users"].(bool))

	var mobileDevices []mobile_device_applications.ScopeMobileDevice
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeMobileDevice, int](
		"scope.0.mobile_device_ids", "ID", d, &mobileDevices); err == nil {
		scope.MobileDevices = mobileDevices
	}

	var mobileDeviceGroups []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, int](
		"scope.0.mobile_device_group_ids", "ID", d, &mobileDeviceGroups); err == nil {
		scope.MobileDeviceGroups = mobileDeviceGroups
	}

	var buildings []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, int](
		"scope.0.building_ids", "ID", d, &buildings); err == nil {
		scope.Buildings = buildings
	}

	var departments []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, int](
		"scope.0.department_ids", "ID", d, &departments); err == nil {
		scope.Departments = departments
	}

	var jssUsers []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, int](
		"scope.0.jss_user_ids", "ID", d, &jssUsers); err == nil {
		scope.JSSUsers = jssUsers
	}

	var jssUserGroups []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, int](
		"scope.0.jss_user_group_ids", "ID", d, &jssUserGroups); err == nil {
		scope.JSSUserGroups = jssUserGroups
	}

	if _, ok := d.GetOk("scope.0.limitations"); ok {
		scope.Limitations = constructLimitations(d)
	}

	if _, ok := d.GetOk("scope.0.exclusions"); ok {
		scope.Exclusions = constructExclusions(d)
	}

	return scope
}

// constructLimitations constructs the limitations from the provided schema data.
func constructLimitations(d *schema.ResourceData) mobile_device_applications.SubsetLimitation {
	limitations := mobile_device_applications.SubsetLimitation{}

	var users []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, string](
		"scope.0.limitations.0.directory_service_or_local_usernames", "Name", d, &users); err == nil {
		limitations.Users = users
	}

	var userGroups []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, string](
		"scope.0.limitations.0.directory_service_usergroup_names", "Name", d, &userGroups); err == nil {
		limitations.UserGroups = userGroups
	}

	var networkSegments []mobile_device_applications.ScopeNetworkSegment
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeNetworkSegment, int](
		"scope.0.limitations.0.network_segment_ids", "ID", d, &networkSegments); err == nil {
		limitations.NetworkSegments = networkSegments
	}

	return limitations
}

// constructExclusions constructs the exclusions from the provided schema data.
func constructExclusions(d *schema.ResourceData) mobile_device_applications.SubsetExclusion {
	exclusions := mobile_device_applications.SubsetExclusion{}

	var mobileDevices []mobile_device_applications.ScopeMobileDevice
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeMobileDevice, int](
		"scope.0.exclusions.0.mobile_device_ids", "ID", d, &mobileDevices); err == nil {
		exclusions.MobileDevices = mobileDevices
	}

	var mobileDeviceGroups []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, int](
		"scope.0.exclusions.0.mobile_device_group_ids", "ID", d, &mobileDeviceGroups); err == nil {
		exclusions.MobileDeviceGroups = mobileDeviceGroups
	}

	var users []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, string](
		"scope.0.exclusions.0.directory_service_or_local_usernames", "Name", d, &users); err == nil {
		exclusions.Users = users
	}

	var userGroups []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, string](
		"scope.0.exclusions.0.directory_service_usergroup_names", "Name", d, &userGroups); err == nil {
		exclusions.UserGroups = userGroups
	}

	var buildings []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, int](
		"scope.0.exclusions.0.building_ids", "ID", d, &buildings); err == nil {
		exclusions.Buildings = buildings
	}

	var departments []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, int](
		"scope.0.exclusions.0.department_ids", "ID", d, &departments); err == nil {
		exclusions.Departments = departments
	}

	var networkSegments []mobile_device_applications.ScopeNetworkSegment
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeNetworkSegment, int](
		"scope.0.exclusions.0.network_segment_ids", "ID", d, &networkSegments); err == nil {
		exclusions.NetworkSegments = networkSegments
	}

	var jssUsers []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, int](
		"scope.0.exclusions.0.jss_user_ids", "ID", d, &jssUsers); err == nil {
		exclusions.JSSUsers = jssUsers
	}

	var jssUserGroups []mobile_device_applications.ScopeEntity
	if err := constructors.MapSetToStructs[mobile_device_applications.ScopeEntity, int](
		"scope.0.exclusions.0.jss_user_group_ids", "ID", d, &jssUserGroups); err == nil {
		exclusions.JSSUserGroups = jssUserGroups
	}

	return exclusions
}
