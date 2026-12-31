package smart_computer_group_v2

import (
	"context"
	"strings"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/smart_computer_groups"
	schemahelpers "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/schema/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// state updates the Terraform model with the latest Smart Computer Group V2 information from the Jamf Pro API.
func state(ctx context.Context, data *smartComputerGroupV2ResourceModel, resourceID string, resp *smart_computer_groups.ResourceSmartGroup) diag.Diagnostics {
	var diags diag.Diagnostics

	data.ID = types.StringValue(resourceID)
	data.Name = types.StringValue(resp.Name)

	if resp.Description == "" && (data.Description.IsNull() || data.Description.IsUnknown()) {
		data.Description = types.StringNull()
	} else {
		data.Description = types.StringValue(resp.Description)
	}

	if resp.SiteId != "" {
		data.SiteID = types.StringValue(resp.SiteId)
	} else {
		data.SiteID = types.StringNull()
	}

	if len(resp.Criteria) == 0 && data.Criteria.IsNull() {
		data.Criteria = types.ListNull(schemahelpers.ObjectType)
		return diags
	}

	criteriaModels := make([]smartComputerGroupV2CriteriaDataModel, 0, len(resp.Criteria))
	for _, criterion := range orderedCriteria(resp.Criteria) {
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
	diags.Append(criteriaDiags...)
	if diags.HasError() {
		return diags
	}

	data.Criteria = criteriaList

	return diags
}
