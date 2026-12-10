package computer_prestage_enrollment

import (
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/computer_prestages"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/constructors"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/redact"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func construct(d *schema.ResourceData, isUpdate bool) (*computer_prestages.ResourceComputerPrestage, error) {

	resource := &computer_prestages.ResourceComputerPrestage{
		DisplayName:                        d.Get("display_name").(string),
		Mandatory:                          new(d.Get("mandatory").(bool)),
		MDMRemovable:                       new(d.Get("mdm_removable").(bool)),
		SupportPhoneNumber:                 d.Get("support_phone_number").(string),
		SupportEmailAddress:                d.Get("support_email_address").(string),
		Department:                         d.Get("department").(string),
		DefaultPrestage:                    new(d.Get("default_prestage").(bool)),
		EnrollmentSiteId:                   constructors.GetHCLStringOrDefaultInteger(d, "enrollment_site_id"),
		KeepExistingSiteMembership:         new(d.Get("keep_existing_site_membership").(bool)),
		KeepExistingLocationInformation:    new(d.Get("keep_existing_location_information").(bool)),
		RequireAuthentication:              new(d.Get("require_authentication").(bool)),
		AuthenticationPrompt:               d.Get("authentication_prompt").(string),
		PreventActivationLock:              new(d.Get("prevent_activation_lock").(bool)),
		EnableDeviceBasedActivationLock:    new(d.Get("enable_device_based_activation_lock").(bool)),
		DeviceEnrollmentProgramInstanceId:  d.Get("device_enrollment_program_instance_id").(string),
		EnableRecoveryLock:                 new(d.Get("enable_recovery_lock").(bool)),
		RecoveryLockPasswordType:           d.Get("recovery_lock_password_type").(string),
		RecoveryLockPassword:               d.Get("recovery_lock_password").(string),
		RotateRecoveryLockPassword:         new(d.Get("rotate_recovery_lock_password").(bool)),
		PrestageMinimumOsTargetVersionType: d.Get("prestage_minimum_os_target_version_type").(string),
		MinimumOsSpecificVersion:           d.Get("minimum_os_specific_version").(string),
		ProfileUuid:                        d.Get("profile_uuid").(string),
		SiteId:                             d.Get("site_id").(string),
		CustomPackageDistributionPointId:   constructors.GetHCLStringOrDefaultInteger(d, "custom_package_distribution_point_id"),
		Language:                           d.Get("language").(string),
		Region:                             d.Get("region").(string),
		AutoAdvanceSetup:                   new(d.Get("auto_advance_setup").(bool)),
		InstallProfilesDuringSetup:         new(d.Get("install_profiles_during_setup").(bool)),
		PlatformSsoAppBundleId:             d.Get("platform_sso_app_bundle_id").(string),
	}

	if customizationID := d.Get("enrollment_customization_id").(string); customizationID != "" && customizationID != "0" {
		resource.EnrollmentCustomizationId = customizationID
	}

	if configProfileID := d.Get("psso_config_profile_id").(string); configProfileID != "" && configProfileID != "-1" {
		resource.PssoConfigProfileId = configProfileID
	}

	if rawConfig := d.GetRawConfig(); !rawConfig.IsNull() {
		if raw := rawConfig.GetAttr("platform_sso_enabled"); !raw.IsNull() {
			resource.PssoEnabled = new(d.Get("platform_sso_enabled").(bool))
		}
	}

	if v, ok := d.GetOk("skip_setup_items"); ok && len(v.([]any)) > 0 {
		skipSetupItemsMap := v.([]any)[0].(map[string]any)
		resource.SkipSetupItems = constructSkipSetupItems(skipSetupItemsMap)
	}

	if v, ok := d.GetOk("location_information"); ok && len(v.([]any)) > 0 {
		locationData := v.([]any)[0].(map[string]any)
		resource.LocationInformation = constructLocationInformation(locationData, isUpdate)
	}

	if v, ok := d.GetOk("purchasing_information"); ok && len(v.([]any)) > 0 {
		purchasingData := v.([]any)[0].(map[string]any)
		resource.PurchasingInformation = constructPurchasingInformation(purchasingData, isUpdate)
	}

	if v, ok := d.GetOk("account_settings"); ok && len(v.([]any)) > 0 {
		accountData := v.([]any)[0].(map[string]any)
		resource.AccountSettings = constructAccountSettings(accountData, isUpdate)
	}

	if v, ok := d.GetOk("anchor_certificates"); ok {
		anchorCertificates := make([]string, len(v.([]any)))
		for i, cert := range v.([]any) {
			anchorCertificates[i] = cert.(string)
		}
		resource.AnchorCertificates = anchorCertificates
	}

	resource.PrestageInstalledProfileIds = make([]string, 0)
	if v, ok := d.GetOk("prestage_installed_profile_ids"); ok {
		profileSet := v.(*schema.Set)
		for _, id := range profileSet.List() {
			resource.PrestageInstalledProfileIds = append(resource.PrestageInstalledProfileIds, id.(string))
		}
	}

	resource.CustomPackageIds = make([]string, 0)
	if v, ok := d.GetOk("custom_package_ids"); ok {
		packageSet := v.(*schema.Set)
		for _, id := range packageSet.List() {
			resource.CustomPackageIds = append(resource.CustomPackageIds, id.(string))
		}
	}

	if v, ok := d.GetOk("onboarding_items"); ok {
		onboardingItems := make([]computer_prestages.OnboardingItem, len(v.([]any)))
		for i, item := range v.([]any) {
			itemMap := item.(map[string]any)
			onboardingItems[i] = computer_prestages.OnboardingItem{
				SelfServiceEntityType: itemMap["self_service_entity_type"].(string),
				ID:                    itemMap["id"].(string),
				EntityId:              itemMap["entity_id"].(string),
				Priority:              itemMap["priority"].(int),
			}
		}
		resource.OnboardingItems = onboardingItems
	}

	// Serialize and pretty-print the inventory collection object as JSON for logging
	// redact copies only the top-level struct, so copy AccountSettings too or the real credentials get redacted.
	logged := *resource
	if logged.AccountSettings != nil {
		accountSettings := *logged.AccountSettings
		logged.AccountSettings = &accountSettings
	}
	resourceJSON, err := redact.SerializeAndRedactJSON(&logged, []string{"AccountSettings.AdminPassword", "AccountSettings.AdminUsername"})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Computer Prestage to JSON: %w", err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Computer Prestage JSON:\n%s\n", string(resourceJSON))

	return resource, nil
}

// constructSkipSetupItems constructs the SkipSetupItems subset of a Computer Prestage resource.
func constructSkipSetupItems(data map[string]any) *computer_prestages.SkipSetupItems {
	return &computer_prestages.SkipSetupItems{
		Biometric:                 new(data["biometric"].(bool)),
		TermsOfAddress:            new(data["terms_of_address"].(bool)),
		FileVault:                 new(data["file_vault"].(bool)),
		ICloudDiagnostics:         new(data["icloud_diagnostics"].(bool)),
		Diagnostics:               new(data["diagnostics"].(bool)),
		Accessibility:             new(data["accessibility"].(bool)),
		AppleID:                   new(data["apple_id"].(bool)),
		ScreenTime:                new(data["screen_time"].(bool)),
		Siri:                      new(data["siri"].(bool)),
		DisplayTone:               new(data["display_tone"].(bool)),
		Restore:                   new(data["restore"].(bool)),
		Appearance:                new(data["appearance"].(bool)),
		Privacy:                   new(data["privacy"].(bool)),
		Payment:                   new(data["payment"].(bool)),
		Registration:              new(data["registration"].(bool)),
		TOS:                       new(data["tos"].(bool)),
		ICloudStorage:             new(data["icloud_storage"].(bool)),
		Location:                  new(data["location"].(bool)),
		Intelligence:              new(data["intelligence"].(bool)),
		EnableLockdownMode:        new(data["enable_lockdown_mode"].(bool)),
		Welcome:                   new(data["welcome"].(bool)),
		Wallpaper:                 new(data["wallpaper"].(bool)),
		SoftwareUpdate:            new(data["software_update"].(bool)),
		AdditionalPrivacySettings: new(data["additional_privacy_settings"].(bool)),
		OSShowcase:                new(data["os_showcase"].(bool)),
	}
}

// constructLocationInformation constructs the LocationInformation subset of a Computer Prestage resource.
func constructLocationInformation(data map[string]any, isUpdate bool) computer_prestages.LocationInformation {
	d := &schema.ResourceData{}
	for k, v := range data {
		d.Set(k, v)
	}

	return computer_prestages.LocationInformation{
		ID:           "-1",
		Username:     data["username"].(string),
		Realname:     data["realname"].(string),
		Phone:        data["phone"].(string),
		Email:        data["email"].(string),
		Room:         data["room"].(string),
		Position:     data["position"].(string),
		DepartmentId: constructors.GetHCLStringOrDefaultInteger(d, "department_id"),
		BuildingId:   constructors.GetHCLStringOrDefaultInteger(d, "building_id"),
	}
}

// constructPurchasingInformation constructs the PurchasingInformation subset of a Computer Prestage resource.
func constructPurchasingInformation(data map[string]any, isUpdate bool) computer_prestages.PurchasingInformation {
	d := &schema.ResourceData{}
	for k, v := range data {
		d.Set(k, v)
	}

	return computer_prestages.PurchasingInformation{
		ID:                "-1",
		Leased:            new(data["leased"].(bool)),
		Purchased:         new(data["purchased"].(bool)),
		AppleCareId:       data["apple_care_id"].(string),
		PONumber:          data["po_number"].(string),
		Vendor:            data["vendor"].(string),
		PurchasePrice:     data["purchase_price"].(string),
		LifeExpectancy:    data["life_expectancy"].(int),
		PurchasingAccount: data["purchasing_account"].(string),
		PurchasingContact: data["purchasing_contact"].(string),
		LeaseDate:         constructors.GetDateOrDefaultDate(d, "lease_date"),
		PODate:            constructors.GetDateOrDefaultDate(d, "po_date"),
		WarrantyDate:      constructors.GetDateOrDefaultDate(d, "warranty_date"),
	}
}

// constructAccountSettings constructs the AccountSettings subset of a Computer Prestage resource.
func constructAccountSettings(data map[string]any, isUpdate bool) *computer_prestages.AccountSettings {
	// The SDK accepts only CUSTOM, DEVICE_OWNER or no value, so UNKNOWN
	// ("leave it unconfigured") is sent as no value.
	prefillType := data["prefill_type"].(string)
	if prefillType == "UNKNOWN" {
		prefillType = ""
	}

	return &computer_prestages.AccountSettings{
		ID:                                      "-1",
		PayloadConfigured:                       new(data["payload_configured"].(bool)),
		LocalAdminAccountEnabled:                new(data["local_admin_account_enabled"].(bool)),
		AdminUsername:                           data["admin_username"].(string),
		AdminPassword:                           data["admin_password"].(string),
		HiddenAdminAccount:                      new(data["hidden_admin_account"].(bool)),
		LocalUserManaged:                        new(data["local_user_managed"].(bool)),
		UserAccountType:                         data["user_account_type"].(string),
		PrefillPrimaryAccountInfoFeatureEnabled: new(data["prefill_primary_account_info_feature_enabled"].(bool)),
		PrefillType:                             prefillType,
		PrefillAccountFullName:                  data["prefill_account_full_name"].(string),
		PrefillAccountUserName:                  data["prefill_account_user_name"].(string),
		PreventPrefillInfoFromModification:      new(data["prevent_prefill_info_from_modification"].(bool)),
	}
}
