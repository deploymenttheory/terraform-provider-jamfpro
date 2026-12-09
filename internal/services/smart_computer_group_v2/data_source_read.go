package smart_computer_group_v2

import (
	"context"
	"fmt"
	"strings"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/smart_computer_groups"
	schemahelpers "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/schema/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Read fetches the smart computer group data from Jamf Pro.
func (d *smartComputerGroupV2FrameworkDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data smartComputerGroupV2DataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resourceID := data.ID.ValueString()
	name := data.Name.ValueString()

	var resource *smart_computer_groups.ResourceSmartGroup

	switch {
	case resourceID != "":
		tflog.Debug(ctx, fmt.Sprintf("Reading Smart Computer Group by ID: %s", resourceID))
		fetchedResource, _, err := d.client.JamfProAPI.SmartComputerGroups.GetByID(ctx, resourceID)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Reading Smart Computer Group",
				fmt.Sprintf("Failed to read Smart Computer Group with ID '%s': %v", resourceID, err),
			)
			return
		}
		if fetchedResource == nil {
			resp.Diagnostics.AddError(
				"Resource Not Found",
				fmt.Sprintf("Smart Computer Group with ID '%s' was not found", resourceID),
			)
			return
		}
		resource = fetchedResource
	case name != "":
		tflog.Debug(ctx, fmt.Sprintf("Looking up Smart Computer Group by name: %s", name))
		listItem, _, err := d.client.JamfProAPI.SmartComputerGroups.GetByName(ctx, name)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Finding Smart Computer Group",
				fmt.Sprintf("Failed to find Smart Computer Group with name '%s': %v", name, err),
			)
			return
		}
		if listItem == nil {
			resp.Diagnostics.AddError(
				"Resource Not Found",
				fmt.Sprintf("Smart Computer Group with name '%s' was not found", name),
			)
			return
		}
		resourceID = listItem.ID
		tflog.Debug(ctx, fmt.Sprintf("Reading Smart Computer Group by ID: %s", resourceID))
		fetchedResource, _, err := d.client.JamfProAPI.SmartComputerGroups.GetByID(ctx, resourceID)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Reading Smart Computer Group",
				fmt.Sprintf("Failed to read Smart Computer Group with ID '%s': %v", resourceID, err),
			)
			return
		}
		if fetchedResource == nil {
			resp.Diagnostics.AddError(
				"Resource Not Found",
				fmt.Sprintf("Smart Computer Group with ID '%s' was not found", resourceID),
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

	criteriaModels := make([]smartComputerGroupV2CriteriaDataModel, 0, len(resource.Criteria))
	for _, criterion := range resource.Criteria {
		criteriaModel := smartComputerGroupV2CriteriaDataModel{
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
	if len(criteriaModels) == 0 {
		criteriaList = types.ListNull(schemahelpers.ObjectType)
	}
	resp.Diagnostics.Append(criteriaDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Criteria = criteriaList

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
