package mac_application

import (
	"encoding/xml"
	"errors"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/mac_applications"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/models"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/constructors"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	errMarshalMacAppXML = errors.New("failed to marshal Mac Application to XML")
)

// construct constructs a ResourceMacApplications object from the provided schema data.
func construct(d *schema.ResourceData) (*mac_applications.Resource, error) {
	resource := &mac_applications.Resource{
		General: mac_applications.SubsetGeneral{
			Name:           d.Get("name").(string),
			Version:        d.Get("version").(string),
			BundleID:       d.Get("bundle_id").(string),
			URL:            d.Get("url").(string),
			IsFree:         new(d.Get("is_free").(bool)),
			DeploymentType: d.Get("deployment_type").(string),
		},
	}

	resource.General.Site = sharedschemas.ConstructSharedResourceSiteV2(d.Get("site_id").(int))
	resource.General.Category = sharedschemas.ConstructSharedResourceCategoryV2(d.Get("category_id").(int))

	if _, ok := d.GetOk("scope"); ok {
		resource.Scope = constructMacApplicationScope(d)
	} else {
		log.Printf("[DEBUG] construct: No scope block found or it's empty.")
	}

	if v, ok := d.GetOk("self_service"); ok && len(v.([]any)) > 0 {
		selfServiceMap := v.([]any)[0].(map[string]any)
		selfService := mac_applications.SubsetSelfService{
			InstallButtonText:           selfServiceMap["install_button_text"].(string),
			SelfServiceDescription:      selfServiceMap["self_service_description"].(string),
			ForceUsersToViewDescription: new(selfServiceMap["force_users_to_view_description"].(bool)),
			FeatureOnMainPage:           new(selfServiceMap["feature_on_main_page"].(bool)),
			Notification:                selfServiceMap["notification"].(string),
			NotificationSubject:         selfServiceMap["notification_subject"].(string),
			NotificationMessage:         selfServiceMap["notification_message"].(string),
		}

		if categories, ok := selfServiceMap["self_service_category"].(*schema.Set); ok {
			selfServiceCategories := make([]mac_applications.SelfServiceCategory, 0, categories.Len())
			for _, cat := range categories.List() {
				category := cat.(map[string]any)
				selfServiceCategories = append(selfServiceCategories, mac_applications.SelfServiceCategory{
					ID:        category["id"].(int),
					Name:      category["name"].(string),
					DisplayIn: new(category["display_in"].(bool)),
					FeatureIn: new(category["feature_in"].(bool)),
				})
			}
			selfService.SelfServiceCategories = selfServiceCategories
		}

		if icon, ok := selfServiceMap["self_service_icon"].([]any); ok && len(icon) > 0 {
			iconMap := icon[0].(map[string]any)
			selfService.SelfServiceIcon = models.SharedResourceSelfServiceIcon{
				ID:   iconMap["id"].(int),
				Data: iconMap["data"].(string),
				URI:  iconMap["uri"].(string),
			}
		}

		resource.SelfService = selfService
	}

	if v, ok := d.GetOk("vpp"); ok && len(v.([]any)) > 0 {
		vppMap := v.([]any)[0].(map[string]any)
		resource.VPP = &mac_applications.SubsetVPP{
			AssignVPPDeviceBasedLicenses: new(vppMap["assign_vpp_device_based_licenses"].(bool)),
			VPPAdminAccountID:            vppMap["vpp_admin_account_id"].(int),
		}
	} else {
		// Sent even without a vpp block: account 0 is what an update has always sent.
		resource.VPP = &mac_applications.SubsetVPP{}
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		log.Printf("[ERROR] Failed to marshal Mac Application '%s' to XML: %v", resource.General.Name, err)
		return nil, fmt.Errorf("%w", errMarshalMacAppXML)
	}

	log.Printf("[DEBUG] Constructed Mac Application XML:\n%s\n", string(resourceXML))

	return resource, nil
}

// constructMacApplicationScope constructs the scope from the provided schema data.
func constructMacApplicationScope(d *schema.ResourceData) mac_applications.SubsetScope {
	scope := mac_applications.SubsetScope{}
	scopeData := d.Get("scope").([]any)[0].(map[string]any)

	scope.AllComputers = new(scopeData["all_computers"].(bool))
	scope.AllJSSUsers = new(scopeData["all_jss_users"].(bool))

	var buildings []mac_applications.ScopeBuilding
	if err := constructors.MapSetToStructs[mac_applications.ScopeBuilding, int](
		"scope.0.building_ids", "ID", d, &buildings); err == nil {
		scope.Buildings = buildings
	}

	var departments []mac_applications.ScopeDepartment
	if err := constructors.MapSetToStructs[mac_applications.ScopeDepartment, int](
		"scope.0.department_ids", "ID", d, &departments); err == nil {
		scope.Departments = departments
	}

	var computers []mac_applications.ScopeComputer
	if err := constructors.MapSetToStructs[mac_applications.ScopeComputer, int](
		"scope.0.computer_ids", "ID", d, &computers); err == nil {
		scope.Computers = computers
	}

	var computerGroups []mac_applications.ScopeComputerGroup
	if err := constructors.MapSetToStructs[mac_applications.ScopeComputerGroup, int](
		"scope.0.computer_group_ids", "ID", d, &computerGroups); err == nil {
		scope.ComputerGroups = computerGroups
	}

	var jssUsers []mac_applications.ScopeUser
	if err := constructors.MapSetToStructs[mac_applications.ScopeUser, string](
		"scope.0.jss_user_ids", "ID", d, &jssUsers); err == nil {
		scope.JSSUsers = jssUsers
	}

	var jssUserGroups []mac_applications.ScopeJSSUserGroup
	if err := constructors.MapSetToStructs[mac_applications.ScopeJSSUserGroup, int](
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
func constructLimitations(d *schema.ResourceData) mac_applications.ScopeLimitations {
	limitations := mac_applications.ScopeLimitations{}

	var users []mac_applications.ScopeUser
	if err := constructors.MapSetToStructs[mac_applications.ScopeUser, string](
		"scope.0.limitations.0.users", "Name", d, &users); err == nil {
		limitations.Users = users
	}

	var userGroups []mac_applications.ScopeUserGroup
	if err := constructors.MapSetToStructs[mac_applications.ScopeUserGroup, string](
		"scope.0.limitations.0.directory_service_usergroup_names", "Name", d, &userGroups); err == nil {
		limitations.UserGroups = userGroups
	}

	var networkSegments []mac_applications.ScopeNetworkSegment
	if err := constructors.MapSetToStructs[mac_applications.ScopeNetworkSegment, int](
		"scope.0.limitations.0.network_segments", "ID", d, &networkSegments); err == nil {
		limitations.NetworkSegments = networkSegments
	}

	return limitations
}

// constructExclusions constructs the exclusions from the provided schema data.
func constructExclusions(d *schema.ResourceData) mac_applications.ScopeExclusions {
	exclusions := mac_applications.ScopeExclusions{}

	var buildings []mac_applications.ScopeBuilding
	if err := constructors.MapSetToStructs[mac_applications.ScopeBuilding, int](
		"scope.0.exclusions.0.building_ids", "ID", d, &buildings); err == nil {
		exclusions.Buildings = buildings
	}

	var departments []mac_applications.ScopeDepartment
	if err := constructors.MapSetToStructs[mac_applications.ScopeDepartment, int](
		"scope.0.exclusions.0.department_ids", "ID", d, &departments); err == nil {
		exclusions.Departments = departments
	}

	var users []mac_applications.ScopeUser
	if err := constructors.MapSetToStructs[mac_applications.ScopeUser, string](
		"scope.0.exclusions.0.users", "Name", d, &users); err == nil {
		exclusions.Users = users
	}

	var userGroups []mac_applications.ScopeUserGroup
	if err := constructors.MapSetToStructs[mac_applications.ScopeUserGroup, string](
		"scope.0.exclusions.0.directory_service_usergroup_names", "Name", d, &userGroups); err == nil {
		exclusions.UserGroups = userGroups
	}

	var networkSegments []mac_applications.ScopeNetworkSegment
	if err := constructors.MapSetToStructs[mac_applications.ScopeNetworkSegment, int](
		"scope.0.exclusions.0.network_segments", "ID", d, &networkSegments); err == nil {
		exclusions.NetworkSegments = networkSegments
	}

	var computers []mac_applications.ScopeComputer
	if err := constructors.MapSetToStructs[mac_applications.ScopeComputer, int](
		"scope.0.exclusions.0.computer_ids", "ID", d, &computers); err == nil {
		exclusions.Computers = computers
	}

	var computerGroups []mac_applications.ScopeComputerGroup
	if err := constructors.MapSetToStructs[mac_applications.ScopeComputerGroup, int](
		"scope.0.exclusions.0.computer_group_ids", "ID", d, &computerGroups); err == nil {
		exclusions.ComputerGroups = computerGroups
	}

	var jssUsers []mac_applications.ScopeUser
	if err := constructors.MapSetToStructs[mac_applications.ScopeUser, int](
		"scope.0.exclusions.0.jss_user_ids", "ID", d, &jssUsers); err == nil {
		exclusions.JSSUsers = jssUsers
	}

	var jssUserGroups []mac_applications.ScopeJSSUserGroup
	if err := constructors.MapSetToStructs[mac_applications.ScopeJSSUserGroup, int](
		"scope.0.exclusions.0.jss_user_group_ids", "ID", d, &jssUserGroups); err == nil {
		exclusions.JSSUserGroups = jssUserGroups
	}

	return exclusions
}
