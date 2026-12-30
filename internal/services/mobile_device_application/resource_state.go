package mobile_device_application

import (
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/mobile_device_applications"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/utils"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// updateState updates the Terraform state with the latest ResourceMobileDeviceApplication
func updateState(d *schema.ResourceData, resp *mobile_device_applications.Resource) diag.Diagnostics {
	var diags diag.Diagnostics

	d.Set("name", resp.General.Name)
	d.Set("display_name", resp.General.DisplayName)
	d.Set("description", utils.NormalizeWhitespace(resp.General.Description))
	d.Set("bundle_id", resp.General.BundleID)
	d.Set("version", resp.General.Version)
	d.Set("internal_app", resp.General.InternalApp)
	d.Set("itunes_store_url", resp.General.ITunesStoreURL)
	d.Set("make_available_after_install", resp.General.MakeAvailableAfterInstall)
	d.Set("itunes_country_region", resp.General.ITunesCountryRegion)
	d.Set("itunes_sync_time", resp.General.ITunesSyncTime)
	d.Set("deployment_type", resp.General.DeploymentType)
	d.Set("deploy_automatically", resp.General.DeployAutomatically)
	d.Set("deploy_as_managed_app", resp.General.DeployAsManagedApp)
	d.Set("remove_app_when_mdm_profile_is_removed", resp.General.RemoveAppWhenMDMProfileIsRemoved)
	d.Set("prevent_backup_of_app_data", resp.General.PreventBackupOfAppData)
	d.Set("allow_user_to_delete", resp.General.AllowUserToDelete)
	d.Set("keep_description_and_icon_up_to_date", resp.General.KeepDescriptionAndIconUpToDate)
	d.Set("keep_app_updated_on_devices", resp.General.KeepAppUpdatedOnDevices)
	d.Set("free", resp.General.Free)
	d.Set("take_over_management", resp.General.TakeOverManagement)
	d.Set("host_externally", resp.General.HostExternally)
	d.Set("external_url", resp.General.ExternalURL)
	d.Set("mobile_device_provisioning_profile", resp.General.ProvisioningProfile)
	d.Set("site_id", resp.General.Site.ID)
	d.Set("category_id", resp.General.Category.ID)

	if resp.General.IPA.Name != "" || resp.General.IPA.URI != "" || resp.General.IPA.Data != "" {
		ipa := []map[string]any{
			{
				"name": resp.General.IPA.Name,
				"uri":  resp.General.IPA.URI,
				"data": resp.General.IPA.Data,
			},
		}
		d.Set("ipa", ipa)
	}

	// icon is computed only, so leaving it unset would plan "known after apply" every time.
	icon := []map[string]any{}
	if resp.General.Icon.ID != 0 || resp.General.Icon.Name != "" || resp.General.Icon.URI != "" {
		icon = append(icon, map[string]any{
			"id":   resp.General.Icon.ID,
			"name": resp.General.Icon.Name,
			"uri":  resp.General.Icon.URI,
		})
	}
	// The data source shares this function and has no icon, so the error is ignored.
	_ = d.Set("icon", icon)

	if resp.SelfService.SelfServiceDescription != "" || resp.SelfService.NotificationMessage != "" {
		selfService := []map[string]any{
			{
				"self_service_description": utils.NormalizeWhitespace(resp.SelfService.SelfServiceDescription),
				"feature_on_main_page":     resp.SelfService.FeatureOnMainPage,
				"notification":             resp.SelfService.Notification,
				"notification_subject":     resp.SelfService.NotificationSubject,
				"notification_message":     resp.SelfService.NotificationMessage,
			},
		}

		if resp.SelfService.SelfServiceIcon.ID != 0 || resp.SelfService.SelfServiceIcon.Name != "" || resp.SelfService.SelfServiceIcon.URI != "" {
			selfService[0]["self_service_icon"] = []map[string]any{
				{
					"id":       resp.SelfService.SelfServiceIcon.ID,
					"filename": resp.SelfService.SelfServiceIcon.Name,
					"uri":      resp.SelfService.SelfServiceIcon.URI,
				},
			}
		}

		d.Set("self_service", selfService)
	}

	// Jamf answers -1 when the app has no VPP account.
	if resp.VPP != nil && resp.VPP.VPPAdminAccountID > 0 {
		vpp := []map[string]any{
			{
				"assign_vpp_device_based_licenses": resp.VPP.AssignVPPDeviceBasedLicenses,
				"vpp_admin_account_id":             resp.VPP.VPPAdminAccountID,
			},
		}
		d.Set("vpp", vpp)
	}

	if resp.AppConfiguration != nil && resp.AppConfiguration.Preferences != "" {
		appConfig := []map[string]any{
			{
				"preferences": utils.NormalizeWhitespace(resp.AppConfiguration.Preferences),
			},
		}
		d.Set("app_configuration", appConfig)
	}

	if scopeData, err := setScope(resp); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	} else if err := d.Set("scope", []any{scopeData}); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	return diags
}

// setScope converts the scope structure into a format suitable for setting in the Terraform state.
func setScope(resp *mobile_device_applications.Resource) (map[string]any, error) {
	scopeData := map[string]any{
		"all_mobile_devices": resp.Scope.AllMobileDevices,
		"all_jss_users":      resp.Scope.AllJSSUsers,
	}

	scopeData["mobile_device_ids"] = utils.FlattenSortIDs(
		resp.Scope.MobileDevices,
		func(device mobile_device_applications.ScopeMobileDevice) int { return device.ID },
	)
	scopeData["mobile_device_group_ids"] = utils.FlattenSortIDs(
		resp.Scope.MobileDeviceGroups,
		func(entity mobile_device_applications.ScopeEntity) int { return entity.ID },
	)
	scopeData["jss_user_ids"] = utils.FlattenSortIDs(
		resp.Scope.JSSUsers,
		func(entity mobile_device_applications.ScopeEntity) int { return entity.ID },
	)
	scopeData["jss_user_group_ids"] = utils.FlattenSortIDs(
		resp.Scope.JSSUserGroups,
		func(entity mobile_device_applications.ScopeEntity) int { return entity.ID },
	)
	scopeData["building_ids"] = utils.FlattenSortIDs(
		resp.Scope.Buildings,
		func(entity mobile_device_applications.ScopeEntity) int { return entity.ID },
	)
	scopeData["department_ids"] = utils.FlattenSortIDs(
		resp.Scope.Departments,
		func(entity mobile_device_applications.ScopeEntity) int { return entity.ID },
	)

	limitationsData, err := setLimitations(resp.Scope.Limitations)
	if err != nil {
		return nil, err
	}
	if limitationsData != nil {
		scopeData["limitations"] = limitationsData
	}

	exclusionsData, err := setExclusions(resp.Scope.Exclusions)
	if err != nil {
		return nil, err
	}
	if exclusionsData != nil {
		scopeData["exclusions"] = exclusionsData
	}

	return scopeData, nil
}

// setLimitations collects and formats limitations data for the Terraform state.
func setLimitations(limitations mobile_device_applications.SubsetLimitation) ([]map[string]any, error) {
	result := map[string]any{}

	if len(limitations.NetworkSegments) > 0 {
		networkSegmentIDs := utils.FlattenSortIDs(
			limitations.NetworkSegments,
			func(segment mobile_device_applications.ScopeNetworkSegment) int { return segment.ID },
		)
		if len(networkSegmentIDs) > 0 {
			result["network_segment_ids"] = networkSegmentIDs
		}
	}

	if len(limitations.Users) > 0 {
		userNames := utils.FlattenSortStrings(
			limitations.Users,
			func(entity mobile_device_applications.ScopeEntity) string { return entity.Name },
		)
		if len(userNames) > 0 {
			result["directory_service_or_local_usernames"] = userNames
		}
	}

	if len(limitations.UserGroups) > 0 {
		userGroupNames := utils.FlattenSortStrings(
			limitations.UserGroups,
			func(entity mobile_device_applications.ScopeEntity) string { return entity.Name },
		)
		if len(userGroupNames) > 0 {
			result["directory_service_usergroup_names"] = userGroupNames
		}
	}

	if len(result) == 0 {
		return nil, nil
	}

	return []map[string]any{result}, nil
}

// setExclusions collects and formats exclusion data for the Terraform state.
func setExclusions(exclusions mobile_device_applications.SubsetExclusion) ([]map[string]any, error) {
	result := map[string]any{}

	if len(exclusions.MobileDevices) > 0 {
		computerIDs := utils.FlattenSortIDs(
			exclusions.MobileDevices,
			func(device mobile_device_applications.ScopeMobileDevice) int { return device.ID },
		)
		if len(computerIDs) > 0 {
			result["mobile_device_ids"] = computerIDs
		}
	}

	if len(exclusions.MobileDeviceGroups) > 0 {
		computerGroupIDs := utils.FlattenSortIDs(
			exclusions.MobileDeviceGroups,
			func(entity mobile_device_applications.ScopeEntity) int { return entity.ID },
		)
		if len(computerGroupIDs) > 0 {
			result["mobile_device_group_ids"] = computerGroupIDs
		}
	}

	if len(exclusions.Buildings) > 0 {
		buildingIDs := utils.FlattenSortIDs(
			exclusions.Buildings,
			func(entity mobile_device_applications.ScopeEntity) int { return entity.ID },
		)
		if len(buildingIDs) > 0 {
			result["building_ids"] = buildingIDs
		}
	}

	if len(exclusions.JSSUsers) > 0 {
		jssUserIDs := utils.FlattenSortIDs(
			exclusions.JSSUsers,
			func(entity mobile_device_applications.ScopeEntity) int { return entity.ID },
		)
		if len(jssUserIDs) > 0 {
			result["jss_user_ids"] = jssUserIDs
		}
	}

	if len(exclusions.JSSUserGroups) > 0 {
		jssUserGroupIDs := utils.FlattenSortIDs(
			exclusions.JSSUserGroups,
			func(entity mobile_device_applications.ScopeEntity) int { return entity.ID },
		)
		if len(jssUserGroupIDs) > 0 {
			result["jss_user_group_ids"] = jssUserGroupIDs
		}
	}

	if len(exclusions.Departments) > 0 {
		departmentIDs := utils.FlattenSortIDs(
			exclusions.Departments,
			func(entity mobile_device_applications.ScopeEntity) int { return entity.ID },
		)
		if len(departmentIDs) > 0 {
			result["department_ids"] = departmentIDs
		}
	}

	if len(exclusions.NetworkSegments) > 0 {
		networkSegmentIDs := utils.FlattenSortIDs(
			exclusions.NetworkSegments,
			func(segment mobile_device_applications.ScopeNetworkSegment) int { return segment.ID },
		)
		if len(networkSegmentIDs) > 0 {
			result["network_segment_ids"] = networkSegmentIDs
		}
	}

	if len(exclusions.Users) > 0 {
		userNames := utils.FlattenSortStrings(
			exclusions.Users,
			func(entity mobile_device_applications.ScopeEntity) string { return entity.Name },
		)
		if len(userNames) > 0 {
			result["directory_service_or_local_usernames"] = userNames
		}
	}

	if len(exclusions.UserGroups) > 0 {
		userGroupNames := utils.FlattenSortStrings(
			exclusions.UserGroups,
			func(entity mobile_device_applications.ScopeEntity) string { return entity.Name },
		)
		if len(userGroupNames) > 0 {
			result["directory_service_usergroup_names"] = userGroupNames
		}
	}

	if len(result) == 0 {
		return nil, nil
	}

	return []map[string]any{result}, nil
}
