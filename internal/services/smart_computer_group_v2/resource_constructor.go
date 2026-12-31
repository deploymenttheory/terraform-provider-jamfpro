package smart_computer_group_v2

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/smart_computer_groups"
	schemahelpers "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/schema/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// constructResource constructs a ResourceSmartComputerGroupV2 object from the provided framework resource model.
func constructResource(ctx context.Context, data *smartComputerGroupV2ResourceModel) (*smart_computer_groups.RequestSmartGroup, diag.Diagnostics) {
	var diags diag.Diagnostics

	resource := &smart_computer_groups.RequestSmartGroup{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
		SiteId:      data.SiteID.ValueStringPointer(),
	}

	criteriaModels, critDiags := schemahelpers.Expand[smartComputerGroupV2CriteriaDataModel](ctx, data.Criteria)
	diags.Append(critDiags...)
	if diags.HasError() {
		return nil, diags
	}

	if len(criteriaModels) > 0 {
		resource.Criteria = make([]smart_computer_groups.SubsetCriteria, len(criteriaModels))
		for i, criterion := range criteriaModels {
			apiCriterion := smart_computer_groups.SubsetCriteria{
				Name:       criterion.Name.ValueString(),
				Priority:   int(criterion.Priority.ValueInt64()),
				AndOr:      criterion.AndOr.ValueString(),
				SearchType: criterion.SearchType.ValueString(),
				Value:      criterion.Value.ValueString(),
			}

			if !criterion.OpeningParen.IsNull() && !criterion.OpeningParen.IsUnknown() {
				val := criterion.OpeningParen.ValueBool()
				apiCriterion.OpeningParen = &val
			}

			if !criterion.ClosingParen.IsNull() && !criterion.ClosingParen.IsUnknown() {
				val := criterion.ClosingParen.ValueBool()
				apiCriterion.ClosingParen = &val
			}

			resource.Criteria[i] = apiCriterion
		}
	}

	resourceJSON, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		diags.AddError(
			"Failed to marshal Smart Computer Group",
			fmt.Sprintf("Failed to marshal Smart Computer Group '%s' to JSON: %v", resource.Name, err),
		)
		return nil, diags
	}

	log.Printf("[DEBUG] Constructed Smart Computer Group JSON:\n%s\n", string(resourceJSON))

	return resource, diags
}
