package service_discovery_enrollment_well_known_settings

import (
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/service_discovery_enrollment"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func applyResponse(data *serviceDiscoveryEnrollmentWellKnownSettingsResourceModel, response *service_discovery_enrollment.WellKnownSettingsResponseV1) {
	if response == nil {
		return
	}

	data.ID = types.StringValue(serviceDiscoveryEnrollmentWellKnownSettingsSingletonID)
	data.WellKnownSettings = make([]serviceDiscoveryWellKnownSettingModel, 0, len(response.WellKnownSettings))

	for _, setting := range response.WellKnownSettings {
		model := serviceDiscoveryWellKnownSettingModel{
			OrgName:        stringValueOrNull(setting.OrgName),
			ServerUUID:     stringValueOrNull(setting.ServerUUID),
			EnrollmentType: stringValueOrNull(setting.EnrollmentType),
		}
		data.WellKnownSettings = append(data.WellKnownSettings, model)
	}
}

func stringValueOrNull(value string) types.String {
	if value == "" {
		return types.StringNull()
	}

	return types.StringValue(value)
}
