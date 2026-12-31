package macos_configuration_profile_plist

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"log"
	"strconv"
	"strings"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/macos_configuration_profiles"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/models"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/constructors"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	helpers "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/plist"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"howett.net/plist"
)

// constructJamfProMacOSConfigurationProfilePlist constructs a ResourceMacOSConfigurationProfile object from schema data.
// It supports two modes:
//   - create: Builds profile from schema data only
//   - update: Fetches existing profile from Jamf Pro, extracts PayloadUUID/PayloadIdentifier values from existing plist,
//     injects them into the new plist to maintain UUID continuity
//
// The function:
// 1. For update mode:
//   - Retrieves existing profile from Jamf Pro API
//   - Decodes existing plist to extract UUIDs
//
// 2. Constructs base profile from schema data (name, description, etc)
// 3. Builds scope and self-service sections if configured
// 4. For update mode:
//   - Maps existing UUIDs by PayloadDisplayName
//   - Updates PayloadUUID/PayloadIdentifier in new plist to match existing
//   - Re-encodes updated plist
//
// Parameters:
// - d: Schema ResourceData containing configuration
// - mode: "create" or "update" to control UUID handling
// - meta: Provider meta containing client for API calls
//
// Returns:
// - Constructed ResourceMacOSConfigurationProfile
// - Error if construction or API calls fail
//
// Jamf Pro modifies the top-level PayloadUUID and PayloadIdentifier upon profile creation.
// Nested payload identifiers and UUIDs remain unchanged from the original request.
// Therefore, when performing profile updates, only top-level PayloadUUID and PayloadIdentifier
// need to be synced from Jamf Pro's existing profile state.
func constructJamfProMacOSConfigurationProfilePlist(ctx context.Context, d *schema.ResourceData, mode string, meta any) (*macos_configuration_profiles.RequestResource, error) {
	var existingProfile *macos_configuration_profiles.Resource
	var buf bytes.Buffer

	resource := &macos_configuration_profiles.RequestResource{
		General: macos_configuration_profiles.SubsetGeneral{
			Name:               d.Get("name").(string),
			Description:        d.Get("description").(string),
			DistributionMethod: d.Get("distribution_method").(string),
			UserRemovable:      d.Get("user_removable").(bool),
			Level:              d.Get("level").(string),
			UUID:               d.Get("uuid").(string),
			RedeployOnUpdate:   d.Get("redeploy_on_update").(string),
			// We'll handle payloads att differently based on mode
		},
		Scope:       &macos_configuration_profiles.SubsetScope{},
		SelfService: &macos_configuration_profiles.SubsetSelfService{},
		// The update branch below already matches the UUIDs and identifiers.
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

	if mode != "update" {
		raw := []byte(d.Get("payloads").(string))
		if compacted, err := helpers.CompactStructuralWhitespace(raw); err == nil {
			raw = compacted
		} else {
			log.Printf("[WARN] constructJamfProMacOSConfigurationProfilePlist: could not compact payload whitespace, sending as-is: %v", err)
		}
		resource.General.Payloads = html.EscapeString(string(raw))

	} else if mode == "update" {
		var existingPlist map[string]any
		var newPlist map[string]any

		client := meta.(*clients.Clients).V2
		resourceID, err := strconv.Atoi(d.Id())
		if err != nil {
			return nil, fmt.Errorf("invalid configuration profile ID '%s': %w", d.Id(), err)
		}
		existingProfile, _, err = client.ClassicAPI.MacOSConfigurationProfiles.GetByID(ctx, resourceID)
		if err != nil {
			return nil, fmt.Errorf("failed to get existing configuration profile by ID for update operation: %w", err)
		}

		// Decode existing payload from Jamf Pro which has the jamf pro post processed uuid's etc
		existingPayload := existingProfile.General.Payloads
		if err := plist.NewDecoder(strings.NewReader(existingPayload)).Decode(&existingPlist); err != nil {
			return nil, fmt.Errorf("failed to decode existing plist payload stored in jamf pro for update operation: %w", err)
		}

		// Decode payloads field from Terraform state ready for injection
		newPayload := d.Get("payloads").(string)
		if err := plist.NewDecoder(strings.NewReader(newPayload)).Decode(&newPlist); err != nil {
			return nil, fmt.Errorf("failed to decode new plist payload from terraform state for update operation: %w", err)
		}

		// Jamf Pro modifies only the top-level PayloadUUID and PayloadIdentifier upon profile creation.
		// All nested payload UUIDs/identifiers remain unchanged.
		// Copy top-level PayloadUUID and PayloadIdentifier from existing (Jamf Pro) to new (Terraform)
		newPlist["PayloadUUID"] = existingPlist["PayloadUUID"]
		newPlist["PayloadIdentifier"] = existingPlist["PayloadIdentifier"]

		// Ensure nested UUIDs and PayloadIdentifiers are also matched properly
		uuidMap := make(map[string]string)
		identifierMap := make(map[string]string)
		helpers.ExtractUUIDs(existingPlist, uuidMap, true)
		helpers.ExtractPayloadIdentifiers(existingPlist, identifierMap, true)
		helpers.UpdateUUIDs(newPlist, uuidMap, identifierMap, true)

		var mismatches []string
		helpers.ValidatePayloadUUIDsMatch(existingPlist, newPlist, "Payload", &mismatches)

		if len(mismatches) > 0 {
			return nil, fmt.Errorf("%w: configuration profile UUID mismatch found:\n%s", errors.ErrInvalidConfig, strings.Join(mismatches, "\n"))
		}

		// Encode the plist with injections

		encoder := plist.NewEncoder(&buf)
		if err := encoder.Encode(newPlist); err != nil {
			return nil, fmt.Errorf("failed to encode plist payload with injected PayloadUUID and PayloadIdentifier: %w", err)
		}

		// Since we're embedding a Plist (which is XML) inside another XML document (the request),
		// we need to properly correctly normalize the XML for the xml.MarshalIndent and also for jamf pro.
		if buf.Len() > 0 {
			unquotedContent := preMarshallingXMLPayloadUnescaping(buf.String())
			if compacted, err := helpers.CompactStructuralWhitespace([]byte(unquotedContent)); err == nil {
				unquotedContent = string(compacted)
			} else {
				log.Printf("[WARN] constructJamfProMacOSConfigurationProfilePlist: could not compact payload whitespace, sending as-is: %v", err)
			}
			resource.General.Payloads = preMarshallingXMLPayloadEscaping(unquotedContent)
		}
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro macOS Configuration Profile '%s' to XML: %w", resource.General.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro macOS Configuration Profile XML:\n%s\n", resourceXML)

	return resource, nil
}

// preMarshallingXMLPayloadUnescaping unescapes content ready for jamf pro based on plist reqs
func preMarshallingXMLPayloadUnescaping(input string) string {
	input = strings.ReplaceAll(input, "&#34;", "\"")
	return input
}

// preMarshallingXMLPayloadEscaping ensures that the XML marshaller (used in xml.MarshalIndent)
// doesn't choke on special XML characters (&) inside the payload
func preMarshallingXMLPayloadEscaping(input string) string {
	input = strings.ReplaceAll(input, "&", "&amp;")
	return input
}

// constructMacOSConfigurationProfileSubsetScope reads the scope map and calls helpers
func constructMacOSConfigurationProfileSubsetScope(d *schema.ResourceData) *macos_configuration_profiles.SubsetScope {
	// Empty limitations and exclusions are sent so that removing a block clears it in Jamf Pro.
	scope := &macos_configuration_profiles.SubsetScope{
		Limitations: &macos_configuration_profiles.SubsetLimitations{},
		Exclusions:  &macos_configuration_profiles.SubsetExclusions{},
	}

	scopeData := d.Get("scope").([]any)[0].(map[string]any)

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
		log.Printf("[WARN] Error mapping user group IDs: %v", err)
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
		log.Printf("[WARN] Error mapping excluded user group IDs: %v", err)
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
				continue
			}
		} else {
			log.Printf("[WARN] constructSelfServiceCategories: Missing 'id' key in category map at index %d. Skipping.", i)
			continue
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
