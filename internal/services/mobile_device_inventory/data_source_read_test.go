package mobile_device_inventory

import (
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/mobile_devices"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
)

func TestSetMobileDeviceInventoryData_ExtensionAttributes(t *testing.T) {
	d := schema.TestResourceDataRaw(t, DataSourceJamfProMobileDeviceInventory().Schema, map[string]interface{}{})

	device := &mobile_devices.ResourceMobileDeviceDetail{
		MobileDeviceID: "123",
		ExtensionAttributes: []mobile_devices.MobileDeviceSubsetExtensionAttribute{
			{
				Name:  "Multiple Values",
				Value: []string{"value1", "value2", "value3"},
			},
			{
				Name:  "Single Value",
				Value: []string{"single"},
			},
			{
				Name:  "Empty Values",
				Value: []string{},
			},
			{
				Name:  "Nil Values",
				Value: nil,
			},
		},
	}

	diags := setMobileDeviceInventoryData(d, device)

	assert.False(t, diags.HasError(), "Expected no errors but got: %v", diags)

	extAttrs := d.Get("extension_attributes").([]interface{})
	assert.Equal(t, 4, len(extAttrs), "Expected 4 extension attributes")

	attr0 := extAttrs[0].(map[string]interface{})
	assert.Empty(t, attr0["display_name"])
	values0 := attr0["values"].([]interface{})
	assert.Equal(t, 3, len(values0))
	assert.Equal(t, "value1", values0[0])
	assert.Equal(t, "value2", values0[1])
	assert.Equal(t, "value3", values0[2])

	attr1 := extAttrs[1].(map[string]interface{})
	assert.Empty(t, attr1["display_name"])
	values1 := attr1["values"].([]interface{})
	assert.Equal(t, 1, len(values1))
	assert.Equal(t, "single", values1[0])

	attr2 := extAttrs[2].(map[string]interface{})
	assert.Empty(t, attr2["display_name"])
	values2 := attr2["values"].([]interface{})
	assert.Equal(t, 0, len(values2))

	attr3 := extAttrs[3].(map[string]interface{})
	assert.Empty(t, attr3["display_name"])
	values3 := attr3["values"]
	if values3 != nil {
		assert.Equal(t, 0, len(values3.([]interface{})))
	}
}

func TestSetMobileDeviceInventoryData_NoExtensionAttributes(t *testing.T) {
	d := schema.TestResourceDataRaw(t, DataSourceJamfProMobileDeviceInventory().Schema, map[string]interface{}{})

	device := &mobile_devices.ResourceMobileDeviceDetail{
		MobileDeviceID:      "123",
		ExtensionAttributes: []mobile_devices.MobileDeviceSubsetExtensionAttribute{},
	}

	diags := setMobileDeviceInventoryData(d, device)

	assert.False(t, diags.HasError(), "Expected no errors but got: %v", diags)

	extAttrs := d.Get("extension_attributes")
	if extAttrs != nil {
		extAttrsList := extAttrs.([]interface{})
		assert.Equal(t, 0, len(extAttrsList), "Expected no extension attributes")
	}
}

func TestSetMobileDeviceInventoryData_BlankFields(t *testing.T) {
	d := schema.TestResourceDataRaw(t, DataSourceJamfProMobileDeviceInventory().Schema, map[string]interface{}{})
	d.SetId("123")

	device := &mobile_devices.ResourceMobileDeviceDetail{
		MobileDeviceID: "123",
		General: &mobile_devices.MobileDeviceSubsetGeneral{
			DisplayName:              "iPad",
			EnrollmentMethodPrestage: &mobile_devices.MobileDeviceSubsetEnrollmentMethodPrestage{ProfileName: "Prestage"},
		},
		Hardware:        &mobile_devices.MobileDeviceSubsetHardware{SerialNumber: "ABC", DeviceID: "dev", ModemFirmwareVersion: "1.0"},
		UserAndLocation: &mobile_devices.MobileDeviceSubsetUserAndLocation{Username: "user", RealName: "Real Name"},
		Purchasing: &mobile_devices.MobileDeviceSubsetPurchasing{
			Purchased: true, Leased: true, PoNumber: "PO1", LifeExpectancy: 3,
			WarrantyExpiresDate: "2027-01-01", LeaseExpiresDate: "2027-01-01",
		},
		Security: &mobile_devices.MobileDeviceSubsetSecurity{
			PasscodePresent: true, DataProtected: true, BlockLevelEncryptionCapable: true,
			FileLevelEncryptionCapable: true, HardwareEncryption: 3, JailBreakDetected: true, LostModeEnabled: true,
		},
		Network: &mobile_devices.MobileDeviceSubsetNetwork{Imei: "35", PhoneNumber: "555"},
	}

	diags := setMobileDeviceInventoryData(d, device)
	assert.False(t, diags.HasError(), "Expected no errors but got: %v", diags)

	for key, want := range map[string]any{
		"display_name": "iPad", "serial_number": "ABC", "username": "user",
		"po_number": "PO1", "passcode_present": true, "imei": "35",
	} {
		assert.Equal(t, want, d.Get(key), key)
	}

	state := d.State().Attributes
	for key, want := range map[string]string{
		"device_id": "", "enrollment_method_prestage": "", "lost_mode_enabled": "false", "lost_mode_enabled_date": "",
		"full_name": "", "purchased_or_leased": "false", "warranty_expiration_date": "", "lease_expiration_date": "",
		"life_expectancy_years": "0", "data_protection": "false", "block_encryption_capable": "false",
		"file_encryption_capable": "false", "hardware_encryption_supported": "false", "jailbreak_status": "",
		"imei2": "", "device_phone_number": "", "modem_firmware_version": "",
	} {
		got, ok := state[key]
		assert.True(t, ok, "%s is not in state", key)
		assert.Equal(t, want, got, key)
	}
}
