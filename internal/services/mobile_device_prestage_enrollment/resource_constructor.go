// Package mobile_device_prestage_enrollment provides the schema and CRUD operations for managing Jamf Pro Mobile Device Prestage Enrollment in Terraform.
package mobile_device_prestage_enrollment

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/mobile_device_prestages"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func construct(d *schema.ResourceData, isUpdate bool) (*mobile_device_prestages.ResourceMobileDevicePrestage, error) {

	temporarySessionTimeout := d.Get("temporary_session_timeout_seconds").(int)
	userSessionTimeout := d.Get("user_session_timeout").(int)

	resource := &mobile_device_prestages.ResourceMobileDevicePrestage{
		DisplayName:                            d.Get("display_name").(string),
		Mandatory:                              new(d.Get("mandatory").(bool)),
		MdmRemovable:                           new(d.Get("mdm_removable").(bool)),
		SupportPhoneNumber:                     d.Get("support_phone_number").(string),
		SupportEmailAddress:                    d.Get("support_email_address").(string),
		Department:                             d.Get("department").(string),
		DefaultPrestage:                        new(d.Get("default_prestage").(bool)),
		EnrollmentSiteID:                       d.Get("enrollment_site_id").(string),
		KeepExistingSiteMembership:             new(d.Get("keep_existing_site_membership").(bool)),
		KeepExistingLocationInformation:        new(d.Get("keep_existing_location_information").(bool)),
		RequireAuthentication:                  new(d.Get("require_authentication").(bool)),
		AuthenticationPrompt:                   d.Get("authentication_prompt").(string),
		PreventActivationLock:                  new(d.Get("prevent_activation_lock").(bool)),
		EnableDeviceBasedActivationLock:        new(d.Get("enable_device_based_activation_lock").(bool)),
		DeviceEnrollmentProgramInstanceID:      d.Get("device_enrollment_program_instance_id").(string),
		EnrollmentCustomizationID:              d.Get("enrollment_customization_id").(string),
		Language:                               d.Get("language").(string),
		Region:                                 d.Get("region").(string),
		AutoAdvanceSetup:                       new(d.Get("auto_advance_setup").(bool)),
		AllowPairing:                           new(d.Get("allow_pairing").(bool)),
		MultiUser:                              new(d.Get("multi_user").(bool)),
		Supervised:                             new(d.Get("supervised").(bool)),
		MaximumSharedAccounts:                  d.Get("maximum_shared_accounts").(int),
		ConfigureDeviceBeforeSetupAssistant:    new(d.Get("configure_device_before_setup_assistant").(bool)),
		SendTimezone:                           new(d.Get("send_timezone").(bool)),
		Timezone:                               d.Get("timezone").(string),
		StorageQuotaSizeMegabytes:              d.Get("storage_quota_size_megabytes").(int),
		UseStorageQuotaSize:                    new(d.Get("use_storage_quota_size").(bool)),
		TemporarySessionOnly:                   new(d.Get("temporary_session_only").(bool)),
		EnforceTemporarySessionTimeout:         new(d.Get("enforce_temporary_session_timeout").(bool)),
		TemporarySessionTimeout:                &temporarySessionTimeout,
		EnforceUserSessionTimeout:              new(d.Get("enforce_user_session_timeout").(bool)),
		UserSessionTimeout:                     &userSessionTimeout,
		ProfileUuid:                            d.Get("profile_uuid").(string),
		SiteId:                                 d.Get("site_id").(string),
		PrestageMinimumOsTargetVersionTypeIos:  d.Get("prestage_minimum_os_target_version_type_ios").(string),
		MinimumOsSpecificVersionIos:            d.Get("minimum_os_specific_version_ios").(string),
		PrestageMinimumOsTargetVersionTypeIpad: d.Get("prestage_minimum_os_target_version_type_ipad").(string),
		RTSEnabled:                             new(d.Get("rts_enabled").(bool)),
		RTSConfigProfileId:                     d.Get("rts_config_profile_id").(string),
		MinimumOsSpecificVersionIpad:           d.Get("minimum_os_specific_version_ipad").(string),
		PreserveManagedApps:                    new(d.Get("preserve_managed_apps").(bool)),
		InstallAppsDuringEnrollment:            new(d.Get("install_apps_during_enrollment").(bool)),
		DoNotUseProfileFromBackup:              new(d.Get("do_not_use_profile_from_backup").(bool)),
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

	if v, ok := d.GetOk("names"); ok && len(v.([]any)) > 0 {
		namesData := v.([]any)[0].(map[string]any)
		resource.Names = constructNames(namesData, isUpdate)
	}

	if v, ok := d.GetOk("anchor_certificates"); ok {
		anchorCertificates := make([]string, len(v.([]any)))
		for i, cert := range v.([]any) {
			anchorCertificates[i] = cert.(string)
		}
		resource.AnchorCertificates = anchorCertificates
	}

	// Serialize and pretty-print the inventory collection object as JSON for logging
	resourceJSON, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Mobile Device Prestage to JSON: %w", err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Mobile Device Prestage JSON:\n%s\n", string(resourceJSON))

	return resource, nil
}

// constructSkipSetupItems constructs the SkipSetupItems subset of a Mobile Device Prestage resource.
func constructSkipSetupItems(data map[string]any) mobile_device_prestages.SubsetSkipSetupItems {
	return mobile_device_prestages.SubsetSkipSetupItems{
		Location:              new(data["location"].(bool)),
		Privacy:               new(data["privacy"].(bool)),
		Biometric:             new(data["biometric"].(bool)),
		SoftwareUpdate:        new(data["software_update"].(bool)),
		Diagnostics:           new(data["diagnostics"].(bool)),
		IMessageAndFaceTime:   new(data["imessage_and_facetime"].(bool)),
		Intelligence:          new(data["intelligence"].(bool)),
		TVRoom:                new(data["tv_room"].(bool)),
		Passcode:              new(data["passcode"].(bool)),
		SIMSetup:              new(data["sim_setup"].(bool)),
		ScreenTime:            new(data["screen_time"].(bool)),
		RestoreCompleted:      new(data["restore_completed"].(bool)),
		TVProviderSignIn:      new(data["tv_provider_sign_in"].(bool)),
		Siri:                  new(data["siri"].(bool)),
		Restore:               new(data["restore"].(bool)),
		ScreenSaver:           new(data["screen_saver"].(bool)),
		HomeButtonSensitivity: new(data["home_button_sensitivity"].(bool)),
		CloudStorage:          new(data["cloud_storage"].(bool)),
		ActionButton:          new(data["action_button"].(bool)),
		TransferData:          new(data["transfer_data"].(bool)),
		EnableLockdownMode:    new(data["enable_lockdown_mode"].(bool)),
		Zoom:                  new(data["zoom"].(bool)),
		PreferredLanguage:     new(data["preferred_language"].(bool)),
		VoiceSelection:        new(data["voice_selection"].(bool)),
		TVHomeScreenSync:      new(data["tv_home_screen_sync"].(bool)),
		Safety:                new(data["safety"].(bool)),
		TermsOfAddress:        new(data["terms_of_address"].(bool)),
		ExpressLanguage:       new(data["express_language"].(bool)),
		CameraButton:          new(data["camera_button"].(bool)),
		AppleID:               new(data["apple_id"].(bool)),
		DisplayTone:           new(data["display_tone"].(bool)),
		WatchMigration:        new(data["watch_migration"].(bool)),
		UpdateCompleted:       new(data["update_completed"].(bool)),
		Appearance:            new(data["appearance"].(bool)),
		Android:               new(data["android"].(bool)),
		Payment:               new(data["payment"].(bool)),
		OnBoarding:            new(data["onboarding"].(bool)),
		TOS:                   new(data["tos"].(bool)),
		Welcome:               new(data["welcome"].(bool)),
		SafetyAndHandling:     new(data["safety_and_handling"].(bool)),
		TapToSetup:            new(data["tap_to_setup"].(bool)),
		SpokenLanguage:        new(data["spoken_language"].(bool)),
		Keyboard:              new(data["keyboard"].(bool)),
		Multitasking:          new(data["multitasking"].(bool)),
		OSShowcase:            new(data["os_showcase"].(bool)),
	}
}

// constructLocationInformation constructs the LocationInformation subset of a Mobile Device Prestage resource.
func constructLocationInformation(data map[string]any, isUpdate bool) mobile_device_prestages.SubsetLocationInformation {
	return mobile_device_prestages.SubsetLocationInformation{
		Username:     data["username"].(string),
		Realname:     data["realname"].(string),
		Phone:        data["phone"].(string),
		Email:        data["email"].(string),
		Room:         data["room"].(string),
		Position:     data["position"].(string),
		DepartmentId: data["department_id"].(string),
		BuildingId:   data["building_id"].(string),
		ID:           "-1",
	}
}

// constructPurchasingInformation constructs the PurchasingInformation subset of a Mobile Device Prestage resource.
func constructPurchasingInformation(data map[string]any, isUpdate bool) mobile_device_prestages.SubsetPurchasingInformation {
	return mobile_device_prestages.SubsetPurchasingInformation{
		ID:                "-1",
		Leased:            new(data["leased"].(bool)),
		Purchased:         new(data["purchased"].(bool)),
		AppleCareId:       data["apple_care_id"].(string),
		PoNumber:          data["po_number"].(string),
		Vendor:            data["vendor"].(string),
		PurchasePrice:     data["purchase_price"].(string),
		LifeExpectancy:    data["life_expectancy"].(int),
		PurchasingAccount: data["purchasing_account"].(string),
		PurchasingContact: data["purchasing_contact"].(string),
		LeaseDate:         data["lease_date"].(string),
		PoDate:            data["po_date"].(string),
		WarrantyDate:      data["warranty_date"].(string),
	}
}

// constructNames constructs the Names subset of a Mobile Device Prestage resource.
func constructNames(data map[string]any, isUpdate bool) mobile_device_prestages.SubsetNames {
	names := mobile_device_prestages.SubsetNames{
		AssignNamesUsing:       data["assign_names_using"].(string),
		DeviceNamePrefix:       data["device_name_prefix"].(string),
		DeviceNameSuffix:       data["device_name_suffix"].(string),
		SingleDeviceName:       data["single_device_name"].(string),
		ManageNames:            new(data["manage_names"].(bool)),
		DeviceNamingConfigured: new(data["device_naming_configured"].(bool)),
	}

	if v, ok := data["prestage_device_names"]; ok {
		deviceNames := v.([]any)
		names.PrestageDeviceNames = make([]mobile_device_prestages.SubsetNamesName, len(deviceNames))

		for i, name := range deviceNames {
			nameMap := name.(map[string]any)
			names.PrestageDeviceNames[i] = mobile_device_prestages.SubsetNamesName{
				ID:         "-1",
				DeviceName: nameMap["device_name"].(string),
				Used:       new(nameMap["used"].(bool)),
			}
		}
	}

	return names
}
