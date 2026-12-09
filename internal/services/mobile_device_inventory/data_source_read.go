package mobile_device_inventory

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/mobile_devices"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const mobileDeviceInventorySections = "GENERAL,HARDWARE,USER_AND_LOCATION,PURCHASING,SECURITY,APPLICATIONS,EBOOKS,NETWORK,SERVICE_SUBSCRIPTIONS,CERTIFICATES,PROFILES,USER_PROFILES,PROVISIONING_PROFILES,SHARED_USERS,GROUPS,EXTENSION_ATTRIBUTES"

func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	var ident string

	providerClients, ok := meta.(*clients.Clients)
	if !ok {
		return diag.Errorf("error asserting meta as *client.client")
	}
	client := providerClients.V2

	var mobileDevice *mobile_devices.ResourceMobileDeviceDetail
	query := map[string]string{"section": mobileDeviceInventorySections}

	warn_if_not_found := d.Get("warn_if_not_found").(bool)

	if val, ok := d.GetOk("name"); ok {
		ident = val.(string)

	} else if val, ok := d.GetOk("serial_number"); ok {
		ident = val.(string)
		query["filter"] = fmt.Sprintf("serialNumber==\"%s\"", ident)

	} else if val, ok := d.GetOk("id"); ok {
		ident = val.(string)
		query["filter"] = fmt.Sprintf("mobileDeviceId==\"%s\"", ident)

	} else {
		return diag.Errorf("Either 'name', 'serial_number', or 'id' must be provided")
	}

	devices, _, err := client.JamfProAPI.MobileDevices.GetDetailV2(ctx, query)
	if err == nil {
		i := slices.IndexFunc(devices.Results, func(device mobile_devices.ResourceMobileDeviceDetail) bool {
			return query["filter"] != "" || (device.General != nil && device.General.DisplayName == ident)
		})
		if i == -1 {
			err = fmt.Errorf("%w: mobile device inventory '%s'", errors.ErrNotFound, ident)
		} else {
			mobileDevice = &devices.Results[i]
		}
	}

	if err != nil {
		if warn_if_not_found {
			return append(diags, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  fmt.Sprintf("Mobile device at %s not found", ident),
				Detail:   fmt.Sprintf("Not erroring due to warn_if_not_found enabled\nerr: %v", err),
			})
		}

		return diag.FromErr(fmt.Errorf("failed to fetch mobile device inventory: %w", err))
	}

	d.SetId(mobileDevice.MobileDeviceID)

	return setMobileDeviceInventoryData(d, mobileDevice)
}

func setMobileDeviceInventoryData(d *schema.ResourceData, device *mobile_devices.ResourceMobileDeviceDetail) diag.Diagnostics {
	var diags diag.Diagnostics

	device.General = cmp.Or(device.General, &mobile_devices.MobileDeviceSubsetGeneral{})
	device.Hardware = cmp.Or(device.Hardware, &mobile_devices.MobileDeviceSubsetHardware{})
	device.UserAndLocation = cmp.Or(device.UserAndLocation, &mobile_devices.MobileDeviceSubsetUserAndLocation{})
	device.Purchasing = cmp.Or(device.Purchasing, &mobile_devices.MobileDeviceSubsetPurchasing{})
	device.Security = cmp.Or(device.Security, &mobile_devices.MobileDeviceSubsetSecurity{})
	device.Network = cmp.Or(device.Network, &mobile_devices.MobileDeviceSubsetNetwork{})

	attributes := map[string]interface{}{
		"id":                                    device.MobileDeviceID,
		"mobile_device_id":                      device.MobileDeviceID,
		"serial_number":                         device.Hardware.SerialNumber,
		"model":                                 device.Hardware.Model,
		"model_identifier":                      device.Hardware.ModelIdentifier,
		"model_number":                          device.Hardware.ModelNumber,
		"capacity_mb":                           device.Hardware.CapacityMb,
		"available_space_mb":                    device.Hardware.AvailableSpaceMb,
		"used_space_percentage":                 device.Hardware.UsedSpacePercentage,
		"battery_level":                         device.Hardware.BatteryLevel,
		"battery_health":                        device.Hardware.BatteryHealth,
		"wifi_mac_address":                      device.Hardware.WifiMacAddress,
		"bluetooth_mac_address":                 device.Hardware.BluetoothMacAddress,
		"bluetooth_low_energy_capable":          device.Hardware.BluetoothLowEnergyCapable,
		"udid":                                  device.General.Udid,
		"display_name":                          device.General.DisplayName,
		"asset_tag":                             device.General.AssetTag,
		"device_id":                             device.Hardware.DeviceID,
		"management_id":                         device.General.ManagementID,
		"ip_address":                            device.General.IPAddress,
		"managed":                               device.General.Managed,
		"supervised":                            device.General.Supervised,
		"device_ownership_type":                 device.General.DeviceOwnershipType,
		"enrollment_method_prestage":            cmp.Or(device.General.EnrollmentMethodPrestage, &mobile_devices.MobileDeviceSubsetEnrollmentMethodPrestage{}).ProfileName,
		"enrollment_session_token_valid":        device.General.EnrollmentSessionTokenValid,
		"last_enrolled_date":                    device.General.LastEnrolledDate,
		"mdm_profile_expiration_date":           device.General.MdmProfileExpirationDate,
		"time_zone":                             device.General.TimeZone,
		"declarative_device_management_enabled": device.General.DeclarativeDeviceManagementEnabled,
		"os_version":                            device.General.OsVersion,
		"os_build":                              device.General.OsBuild,
		"os_supplemental_build_version":         device.General.OsSupplementalBuildVersion,
		"os_rapid_security_response":            device.General.OsRapidSecurityResponse,
		"last_inventory_update_date":            device.General.LastInventoryUpdateDate,
		"last_cloud_backup_date":                device.General.LastCloudBackupDate,
		"last_backup_date":                      device.General.LastBackupDate,
		"cloud_backup_enabled":                  device.General.CloudBackupEnabled,
		"device_locator_service_enabled":        device.General.DeviceLocatorServiceEnabled,
		"do_not_disturb_enabled":                device.General.DoNotDisturbEnabled,
		"lost_mode_enabled":                     device.Security.LostModeEnabled,
		"itunes_store_account_active":           device.General.ItunesStoreAccountActive,
		"languages":                             device.General.Languages,
		"locales":                               device.General.Locales,
		"shared_ipad":                           device.General.SharedIpad,
		"quota_size":                            device.General.QuotaSize,
		"resident_users":                        device.General.ResidentUsers,
		"exchange_device_id":                    device.General.ExchangeDeviceID,
		"tethered":                              device.General.Tethered,
		"username":                              device.UserAndLocation.Username,
		"full_name":                             device.UserAndLocation.RealName,
		"email_address":                         device.UserAndLocation.EmailAddress,
		"phone_number":                          device.UserAndLocation.PhoneNumber,
		"position":                              device.UserAndLocation.Position,
		"department":                            device.UserAndLocation.Department,
		"building":                              device.UserAndLocation.Building,
		"room":                                  device.UserAndLocation.Room,
		"purchased_or_leased":                   device.Purchasing.Purchased || device.Purchasing.Leased,
		"po_number":                             device.Purchasing.PoNumber,
		"po_date":                               device.Purchasing.PoDate,
		"vendor":                                device.Purchasing.Vendor,
		"purchase_price":                        device.Purchasing.PurchasePrice,
		"purchasing_account":                    device.Purchasing.PurchasingAccount,
		"purchasing_contact":                    device.Purchasing.PurchasingContact,
		"warranty_expiration_date":              device.Purchasing.WarrantyExpiresDate,
		"apple_care_id":                         device.Purchasing.AppleCareID,
		"lease_expiration_date":                 device.Purchasing.LeaseExpiresDate,
		"life_expectancy_years":                 device.Purchasing.LifeExpectancy,
		"activation_lock_enabled":               device.Security.ActivationLockEnabled,
		"data_protection":                       device.Security.DataProtected,
		"block_encryption_capable":              device.Security.BlockLevelEncryptionCapable,
		"file_encryption_capable":               device.Security.FileLevelEncryptionCapable,
		"hardware_encryption_supported":         device.Security.HardwareEncryption != 0,
		"passcode_present":                      device.Security.PasscodePresent,
		"passcode_compliant":                    device.Security.PasscodeCompliant,
		"passcode_compliant_with_profile":       device.Security.PasscodeCompliantWithProfile,
		"passcode_lock_grace_period_enforced_seconds": device.Security.PasscodeLockGracePeriodEnforcedSeconds,
		"personal_device_profile_current":             device.Security.PersonalDeviceProfileCurrent,
		"jailbreak_status":                            strconv.FormatBool(device.Security.JailBreakDetected),
		"cellular_technology":                         device.Network.CellularTechnology,
		"voice_roaming_enabled":                       device.Network.VoiceRoamingEnabled,
		"imei":                                        device.Network.Imei,
		"iccid":                                       device.Network.Iccid,
		"eid":                                         device.Network.Eid,
		"meid":                                        device.Network.Meid,
		"current_carrier_network":                     device.Network.CurrentCarrierNetwork,
		"home_carrier_network":                        device.Network.HomeCarrierNetwork,
		"current_mobile_country_code":                 device.Network.CurrentMobileCountryCode,
		"current_mobile_network_code":                 device.Network.CurrentMobileNetworkCode,
		"home_mobile_country_code":                    device.Network.HomeMobileCountryCode,
		"home_mobile_network_code":                    device.Network.HomeMobileNetworkCode,
		"carrier_settings_version":                    device.Network.CarrierSettingsVersion,
		"data_roaming_enabled":                        device.Network.DataRoamingEnabled,
		"roaming":                                     device.Network.Roaming,
		"personal_hotspot_enabled":                    device.Network.PersonalHotspotEnabled,
		"device_phone_number":                         device.Network.PhoneNumber,
		"modem_firmware_version":                      device.Hardware.ModemFirmwareVersion,
	}

	for key, val := range attributes {
		if err := d.Set(key, val); err != nil {
			return append(diags, diag.FromErr(fmt.Errorf("failed to set %s: %w", key, err))...)
		}
	}

	if len(device.ExtensionAttributes) > 0 {
		extAttrs := make([]map[string]interface{}, len(device.ExtensionAttributes))
		for i, attr := range device.ExtensionAttributes {
			extAttrs[i] = map[string]interface{}{
				"display_name": attr.Name,
				"values":       attr.Value,
			}
		}
		if err := d.Set("extension_attributes", extAttrs); err != nil {
			return append(diags, diag.FromErr(fmt.Errorf("failed to set extension_attributes: %w", err))...)
		}
	}

	return diags
}
