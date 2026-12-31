// macosconfigurationprofilesplistgenerator_constructor.go
package macos_configuration_profile_plist_generator

import (
	"encoding/xml"
	"fmt"
	"html"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/macos_configuration_profiles"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/models"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/constructors"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/plist"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructJamfProMacOSConfigurationProfilesPlistGenerator constructs a ResourceMacOSConfigurationProfile object from the provided schema data.
func constructJamfProMacOSConfigurationProfilesPlistGenerator(d *schema.ResourceData) (*macos_configuration_profiles.RequestResource, error) {
	var resource *macos_configuration_profiles.RequestResource

	plistXML, err := plist.ConvertHCLToPlist(d)
	if err != nil {
		return nil, fmt.Errorf("failed to generate plist from payloads: %w", err)
	}

	resource = &macos_configuration_profiles.RequestResource{
		General: macos_configuration_profiles.SubsetGeneral{
			Name:               d.Get("name").(string),
			Description:        d.Get("description").(string),
			DistributionMethod: d.Get("distribution_method").(string),
			UserRemovable:      d.Get("user_removable").(bool),
			Level:              d.Get("level").(string),
			UUID:               d.Get("uuid").(string),
			RedeployOnUpdate:   d.Get("redeploy_on_update").(string),
			Payloads:           html.EscapeString(plistXML),
		},
		// Sent even without a block so that removing it clears the settings in Jamf Pro.
		SelfService: &macos_configuration_profiles.SubsetSelfService{},
		// The payload is escaped, so the SDK cannot decode it as a plist.
		SkipUUIDPreservation: true,
	}

	resource.General.Site = sharedschemas.ConstructSharedResourceSiteV2(d.Get("site_id").(int))
	resource.General.Category = sharedschemas.ConstructSharedResourceCategoryV2(d.Get("category_id").(int))

	if _, ok := d.GetOk("scope"); ok {
		resource.Scope = constructMacOSConfigurationProfileSubsetScope(d)
	}

	if v, ok := d.GetOk("self_service"); ok {
		selfServiceData := v.([]any)[0].(map[string]any)
		if selfServiceData["notification"] != nil {
			log.Println("[WARN] Self Service notification bool key is temporarily disabled, please review the docs.")

		}
		resource.SelfService = constructMacOSConfigurationProfileSubsetSelfService(selfServiceData)
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro macOS Configuration Profile '%s' to XML: %w", resource.General.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro macOS Configuration Profile XML:\n%s\n", string(resourceXML))

	return resource, nil
}

// --- Scope Construction Functions (Adapted for TypeSet) ---

// constructMacOSConfigurationProfileSubsetScope reads the scope map and calls helpers
func constructMacOSConfigurationProfileSubsetScope(d *schema.ResourceData) *macos_configuration_profiles.SubsetScope {
	// Empty limitations and exclusions are sent so that removing a block clears it in Jamf Pro.
	scope := &macos_configuration_profiles.SubsetScope{
		Limitations: &macos_configuration_profiles.SubsetLimitations{},
		Exclusions:  &macos_configuration_profiles.SubsetExclusions{},
	}

	// Get the scope data from the resource data
	scopeData := d.Get("scope").([]any)[0].(map[string]any)

	// Set basic boolean fields
	scope.AllComputers = scopeData["all_computers"].(bool)
	scope.AllJSSUsers = scopeData["all_jss_users"].(bool)

	// Use MapSetToStructs for computer IDs
	var computers []macos_configuration_profiles.ScopeComputer
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeComputer, int]("scope.0.computer_ids", "ID", d, &computers); err != nil {
		log.Printf("[WARN] Error mapping computer IDs: %v", err)
	}
	scope.Computers = computers

	// Computer groups
	var computerGroups []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int]("scope.0.computer_group_ids", "ID", d, &computerGroups); err != nil {
		log.Printf("[WARN] Error mapping computer group IDs: %v", err)
	}
	scope.ComputerGroups = computerGroups

	// Buildings
	var buildings []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int]("scope.0.building_ids", "ID", d, &buildings); err != nil {
		log.Printf("[WARN] Error mapping building IDs: %v", err)
	}
	scope.Buildings = buildings

	// Departments
	var departments []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int]("scope.0.department_ids", "ID", d, &departments); err != nil {
		log.Printf("[WARN] Error mapping department IDs: %v", err)
	}
	scope.Departments = departments

	// JSS Users
	var jssUsers []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int]("scope.0.jss_user_ids", "ID", d, &jssUsers); err != nil {
		log.Printf("[WARN] Error mapping JSS user IDs: %v", err)
	}
	scope.JSSUsers = jssUsers

	// JSS User Groups
	var jssUserGroups []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int]("scope.0.jss_user_group_ids", "ID", d, &jssUserGroups); err != nil {
		log.Printf("[WARN] Error mapping JSS user group IDs: %v", err)
	}
	scope.JSSUserGroups = jssUserGroups

	// Handle Limitations
	if _, ok := d.GetOk("scope.0.limitations"); ok {
		scope.Limitations = constructLimitations(d)
	}

	// Handle Exclusions
	if _, ok := d.GetOk("scope.0.exclusions"); ok {
		scope.Exclusions = constructExclusions(d)
	}

	return scope
}

// constructLimitations builds the limitations object using MapSetToStructs
func constructLimitations(d *schema.ResourceData) *macos_configuration_profiles.SubsetLimitations {
	limitations := &macos_configuration_profiles.SubsetLimitations{}

	// Directory service users (strings)
	var users []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, string](
		"scope.0.limitations.0.directory_service_or_local_usernames", "Name", d, &users); err != nil {
		log.Printf("[WARN] Error mapping user names: %v", err)
	}
	limitations.Users = users

	// Directory service user groups
	var userGroups []macos_configuration_profiles.ScopeUserGroup
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeUserGroup, string](
		"scope.0.limitations.0.directory_service_usergroup_names", "Name", d, &userGroups); err != nil {
		log.Printf("[WARN] Error mapping user group Names: %v", err)
	}
	limitations.UserGroups = userGroups

	// Network segments
	var networkSegments []macos_configuration_profiles.ScopeNetworkSegment
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeNetworkSegment, int](
		"scope.0.limitations.0.network_segment_ids", "ID", d, &networkSegments); err != nil {
		log.Printf("[WARN] Error mapping network segment IDs: %v", err)
	}
	limitations.NetworkSegments = networkSegments

	// iBeacons
	var iBeacons []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int](
		"scope.0.limitations.0.ibeacon_ids", "ID", d, &iBeacons); err != nil {
		log.Printf("[WARN] Error mapping iBeacon IDs: %v", err)
	}
	limitations.IBeacons = iBeacons

	return limitations
}

// constructExclusions builds the exclusions object using MapSetToStructs
func constructExclusions(d *schema.ResourceData) *macos_configuration_profiles.SubsetExclusions {
	exclusions := &macos_configuration_profiles.SubsetExclusions{}

	// Computers
	var computers []macos_configuration_profiles.ScopeComputer
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeComputer, int](
		"scope.0.exclusions.0.computer_ids", "ID", d, &computers); err != nil {
		log.Printf("[WARN] Error mapping excluded computer IDs: %v", err)
	}
	exclusions.Computers = computers

	// Computer groups
	var computerGroups []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int](
		"scope.0.exclusions.0.computer_group_ids", "ID", d, &computerGroups); err != nil {
		log.Printf("[WARN] Error mapping excluded computer group IDs: %v", err)
	}
	exclusions.ComputerGroups = computerGroups

	// JSS Users
	var jssUsers []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int](
		"scope.0.exclusions.0.jss_user_ids", "ID", d, &jssUsers); err != nil {
		log.Printf("[WARN] Error mapping excluded JSS user IDs: %v", err)
	}
	exclusions.JSSUsers = jssUsers

	// JSS User Groups
	var jssUserGroups []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int](
		"scope.0.exclusions.0.jss_user_group_ids", "ID", d, &jssUserGroups); err != nil {
		log.Printf("[WARN] Error mapping excluded JSS user group IDs: %v", err)
	}
	exclusions.JSSUserGroups = jssUserGroups

	// Buildings
	var buildings []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int](
		"scope.0.exclusions.0.building_ids", "ID", d, &buildings); err != nil {
		log.Printf("[WARN] Error mapping excluded building IDs: %v", err)
	}
	exclusions.Buildings = buildings

	// Departments
	var departments []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int](
		"scope.0.exclusions.0.department_ids", "ID", d, &departments); err != nil {
		log.Printf("[WARN] Error mapping excluded department IDs: %v", err)
	}
	exclusions.Departments = departments

	// Network segments
	var networkSegments []macos_configuration_profiles.ScopeNetworkSegment
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeNetworkSegment, int](
		"scope.0.exclusions.0.network_segment_ids", "ID", d, &networkSegments); err != nil {
		log.Printf("[WARN] Error mapping excluded network segment IDs: %v", err)
	}
	exclusions.NetworkSegments = networkSegments

	// User names (strings)
	var users []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, string](
		"scope.0.exclusions.0.directory_service_or_local_usernames", "Name", d, &users); err != nil {
		log.Printf("[WARN] Error mapping excluded user names: %v", err)
	}
	exclusions.Users = users

	// User groups
	var userGroups []macos_configuration_profiles.ScopeUserGroup
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeUserGroup, string](
		"scope.0.exclusions.0.directory_service_usergroup_names", "Name", d, &userGroups); err != nil {
		log.Printf("[WARN] Error mapping excluded user group Names: %v", err)
	}
	exclusions.UserGroups = userGroups

	// iBeacons
	var iBeacons []macos_configuration_profiles.ScopeEntity
	if err := constructors.MapSetToStructs[macos_configuration_profiles.ScopeEntity, int](
		"scope.0.exclusions.0.ibeacon_ids", "ID", d, &iBeacons); err != nil {
		log.Printf("[WARN] Error mapping excluded iBeacon IDs: %v", err)
	}
	exclusions.IBeacons = iBeacons

	return exclusions
}

// --- Self Service Construction Functions (Adapted for TypeSet) ---

// constructMacOSConfigurationProfileSubsetSelfService reads the self_service map.
func constructMacOSConfigurationProfileSubsetSelfService(data map[string]any) *macos_configuration_profiles.SubsetSelfService {
	selfService := &macos_configuration_profiles.SubsetSelfService{}

	// Use type assertion with ok check for safety
	if val, ok := data["self_service_display_name"].(string); ok {
		selfService.SelfServiceDisplayName = val
	}
	if val, ok := data["install_button_text"].(string); ok {
		selfService.InstallButtonText = val
	}
	if val, ok := data["self_service_description"].(string); ok {
		selfService.SelfServiceDescription = val
	}
	if val, ok := data["force_users_to_view_description"].(bool); ok {
		selfService.ForceUsersToViewDescription = val
	}
	if val, ok := data["feature_on_main_page"].(bool); ok {
		selfService.FeatureOnMainPage = val
	}
	// Removed because there are several issues with this payload in the API
	// Will be reimplemented once those have been fixed.
	// if val, ok := data["notification"].(string); ok {
	// 	selfService.NotificationSubject = val
	// }
	if val, ok := data["notification_subject"].(string); ok {
		selfService.NotificationSubject = val
	}
	if val, ok := data["notification_message"].(string); ok {
		selfService.NotificationMessage = val
	}

	if iconID, ok := data["self_service_icon_id"].(int); ok && iconID != 0 {
		selfService.SelfServiceIcon = models.SharedResourceSelfServiceIcon{ID: iconID}
	}

	if categoriesList := constructors.GetListFromSet(data, "self_service_category"); len(categoriesList) > 0 {
		selfService.SelfServiceCategories = constructSelfServiceCategories(categoriesList)
	}

	return selfService
}

// constructSelfServiceCategories processes the list from constructors.GetListFromSet.
func constructSelfServiceCategories(categoryList []any) []macos_configuration_profiles.SelfServiceCategory {
	selfServiceCategories := make([]macos_configuration_profiles.SelfServiceCategory, 0, len(categoryList))
	for i, category := range categoryList {
		catData, mapOk := category.(map[string]any)
		if !mapOk {
			log.Printf("[WARN] constructSelfServiceCategories: Could not cast category data to map at index %d. Skipping.", i)
			continue
		}

		cat := macos_configuration_profiles.SelfServiceCategory{}
		idOk := false
		if idVal, ok := catData["id"]; ok {
			if cat.ID, idOk = constructors.ParseResourceID(idVal, "self service category", i); !idOk {
				continue // Skip if ID conversion fails
			}
		} else {
			log.Printf("[WARN] constructSelfServiceCategories: Missing 'id' key in category map at index %d. Skipping.", i)
			continue // Skip if ID is missing
		}

		if displayInVal, ok := catData["display_in"].(bool); ok {
			cat.DisplayIn = displayInVal
		}
		if featureInVal, ok := catData["feature_in"].(bool); ok {
			cat.FeatureIn = featureInVal
		}
		// Name is read-only from API, not set here

		selfServiceCategories = append(selfServiceCategories, cat)
	}
	log.Printf("[DEBUG] constructSelfServiceCategories: Input count %d, Output count %d", len(categoryList), len(selfServiceCategories))
	return selfServiceCategories
}
