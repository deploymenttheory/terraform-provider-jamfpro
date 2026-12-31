package group

import (
	"context"
	"fmt"
	"slices"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/groups"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of a specific group from Jamf Pro using either its unique Name or its Id.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	name := d.Get("name").(string)
	groupPlatformId := d.Get("group_platform_id").(string)
	groupJamfProId := d.Get("group_jamfpro_id").(string)
	groupType := d.Get("group_type").(string)

	if name == "" && groupPlatformId == "" && groupJamfProId == "" {
		return diag.FromErr(errMustProvideOne)
	}

	if name != "" && groupJamfProId != "" {
		return diag.FromErr(errNameAndIDConflict)
	}

	if (name != "" || groupJamfProId != "") && groupType == "" {
		return diag.FromErr(errGroupTypeRequired)
	}

	var resource *groups.ResourceGroup
	var lookupMethod, lookupValue string
	var apiErr error

	switch {
	case name != "" && (groupType == "COMPUTER" || groupType == "MOBILE"):
		// The name is not re-checked: the server filter decides, so "*" wildcards work.
		resource, apiErr = findGroup(ctx, client.JamfProAPI.Groups,
			map[string]string{"filter": fmt.Sprintf(`groupName=="%s"`, name)},
			func(g groups.ResourceGroup) bool { return g.GroupType == groupType })
		lookupMethod = fmt.Sprintf("name (%s)", groupType)
		lookupValue = name
	case groupPlatformId != "":
		resource, _, apiErr = client.JamfProAPI.Groups.GetByIDV2(ctx, groupPlatformId)
		lookupMethod = "group_platform_id"
		lookupValue = groupPlatformId
	case groupJamfProId != "" && (groupType == "COMPUTER" || groupType == "MOBILE"):
		resource, apiErr = findGroup(ctx, client.JamfProAPI.Groups, nil,
			func(g groups.ResourceGroup) bool {
				return g.GroupJamfProId == groupJamfProId && g.GroupType == groupType
			})
		lookupMethod = fmt.Sprintf("group_jamfpro_id (%s)", groupType)
		lookupValue = groupJamfProId
	}

	if apiErr != nil {
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Group with %s '%s': %w", lookupMethod, lookupValue, apiErr))
	}

	d.SetId(resource.GroupPlatformId)
	return updateState(d, resource)
}

// findGroup returns the first group in the v2 list that match accepts. The SDK's
// own lookups by name and by Jamf Pro ID read the v1 list, which Jamf deprecated
// in Jamf Pro 11.28.
func findGroup(ctx context.Context, api *groups.Groups, rsqlQuery map[string]string, match func(groups.ResourceGroup) bool) (*groups.ResourceGroup, error) {
	list, _, err := api.ListV2(ctx, rsqlQuery)
	if err != nil {
		return nil, fmt.Errorf("group lookup: %w", err)
	}
	i := slices.IndexFunc(list.Results, match)
	if i < 0 {
		return nil, fmt.Errorf("%w: no group matches", errors.ErrNotFound)
	}
	return &list.Results[i], nil
}

// updateState sets the Terraform state from the ResourceGroup object.
func updateState(d *schema.ResourceData, resource *groups.ResourceGroup) diag.Diagnostics {
	fields := map[string]any{
		"group_platform_id": resource.GroupPlatformId,
		"group_jamfpro_id":  resource.GroupJamfProId,
		"name":              resource.GroupName,
		"group_type":        resource.GroupType,
		"group_description": resource.GroupDescription,
		"smart":             resource.Smart,
		"membership_count":  resource.MembershipCount,
	}

	for k, v := range fields {
		if err := d.Set(k, v); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set %s: %w", k, err))
		}
	}

	return nil
}
