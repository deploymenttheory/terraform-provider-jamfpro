package smart_mobile_device_group_v1

import (
	"context"
	"fmt"
	"strings"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/mobile_device_groups"
	schemahelpers "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/schema/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"resty.dev/v3"
)

// findByName lets the server match the name, unescaped, so wildcards and case behave as they always have.
func findByName(
	ctx context.Context,
	list func(context.Context, map[string]string) (*mobile_device_groups.ListSmartResponse, *resty.Response, error),
	name string,
) ([]mobile_device_groups.ResourceSmartMobileDeviceGroup, error) {
	result, _, err := list(ctx, map[string]string{"filter": fmt.Sprintf("groupName==\"%s\"", name)})
	if err != nil {
		return nil, err
	}
	return result.Results, nil
}

// Read fetches the smart mobile device group data from Jamf Pro.
func (d *smartMobileDeviceGroupV1FrameworkDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data smartMobileDeviceGroupV1DataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resourceID := data.ID.ValueString()
	name := data.Name.ValueString()

	var resource *mobile_device_groups.ResourceSmartMobileDeviceGroup

	switch {
	case resourceID != "":
		tflog.Debug(ctx, fmt.Sprintf("Reading Smart Mobile Device Group by ID: %s", resourceID))
		fetchedResource, _, err := d.client.JamfProAPI.MobileDeviceGroups.GetSmartByIDV1(ctx, resourceID) //nolint:staticcheck // this data source reads the v1 endpoint, the same one its resource writes to
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Reading Smart Mobile Device Group",
				fmt.Sprintf("Failed to read Smart Mobile Device Group with ID '%s': %v", resourceID, err),
			)
			return
		}
		if fetchedResource == nil {
			resp.Diagnostics.AddError(
				"Resource Not Found",
				fmt.Sprintf("Smart Mobile Device Group with ID '%s' was not found", resourceID),
			)
			return
		}
		resource = fetchedResource
	case name != "":
		tflog.Debug(ctx, fmt.Sprintf("Looking up Smart Mobile Device Group by name: %s", name))
		matches, err := findByName(ctx, d.client.JamfProAPI.MobileDeviceGroups.ListSmartV1, name) //nolint:staticcheck // this data source reads the v1 endpoint, the same one its resource writes to
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Finding Smart Mobile Device Group",
				fmt.Sprintf("Failed to find Smart Mobile Device Group with name '%s': %v", name, err),
			)
			return
		}
		if len(matches) == 0 {
			resp.Diagnostics.AddError(
				"Resource Not Found",
				fmt.Sprintf("Smart Mobile Device Group with name '%s' was not found", name),
			)
			return
		}
		resourceID = matches[0].ID
		tflog.Debug(ctx, fmt.Sprintf("Reading Smart Mobile Device Group by ID: %s", resourceID))
		fetchedResource, _, err := d.client.JamfProAPI.MobileDeviceGroups.GetSmartByIDV1(ctx, resourceID) //nolint:staticcheck // this data source reads the v1 endpoint, the same one its resource writes to
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Reading Smart Mobile Device Group",
				fmt.Sprintf("Failed to read Smart Mobile Device Group with ID '%s': %v", resourceID, err),
			)
			return
		}
		if fetchedResource == nil {
			resp.Diagnostics.AddError(
				"Resource Not Found",
				fmt.Sprintf("Smart Mobile Device Group with ID '%s' was not found", resourceID),
			)
			return
		}
		resource = fetchedResource
	default:
		resp.Diagnostics.AddError(
			"Missing Required Attribute",
			"Either 'id' or 'name' must be provided",
		)
		return
	}

	data.ID = types.StringValue(resourceID)

	data.Name = types.StringValue(resource.Name)

	if resource.Description != "" {
		data.Description = types.StringValue(resource.Description)
	} else {
		data.Description = types.StringNull()
	}

	if resource.SiteId != "" {
		data.SiteID = types.StringValue(resource.SiteId)
	} else {
		data.SiteID = types.StringNull()
	}

	criteriaModels := make([]smartMobileDeviceGroupV1CriteriaDataModel, 0, len(resource.Criteria))
	for _, criterion := range resource.Criteria {
		criteriaModel := smartMobileDeviceGroupV1CriteriaDataModel{
			Name:       types.StringValue(criterion.Name),
			Priority:   types.Int64Value(int64(criterion.Priority)),
			AndOr:      types.StringValue(strings.ToLower(criterion.AndOr)),
			SearchType: types.StringValue(criterion.SearchType),
			Value:      types.StringValue(criterion.Value),
		}

		if criterion.OpeningParen != nil {
			criteriaModel.OpeningParen = types.BoolValue(*criterion.OpeningParen)
		} else {
			criteriaModel.OpeningParen = types.BoolValue(false)
		}

		if criterion.ClosingParen != nil {
			criteriaModel.ClosingParen = types.BoolValue(*criterion.ClosingParen)
		} else {
			criteriaModel.ClosingParen = types.BoolValue(false)
		}

		criteriaModels = append(criteriaModels, criteriaModel)
	}

	criteriaList, criteriaDiags := schemahelpers.Flatten(ctx, criteriaModels)
	resp.Diagnostics.Append(criteriaDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Criteria = criteriaList

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
