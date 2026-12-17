package smart_mobile_device_group_v1

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/mobile_device_groups"
	schemahelpers "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/schema/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// constructResource constructs a RequestSmartMobileDeviceGroup object from the provided framework resource model.
func constructResource(ctx context.Context, data *smartMobileDeviceGroupV1ResourceModel) (*mobile_device_groups.RequestSmartMobileDeviceGroup, diag.Diagnostics) {
	var diags diag.Diagnostics

	resource := &mobile_device_groups.RequestSmartMobileDeviceGroup{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
		SiteId:      data.SiteID.ValueStringPointer(),
	}

	criteriaModels, critDiags := schemahelpers.Expand[smartMobileDeviceGroupV1CriteriaDataModel](ctx, data.Criteria)
	diags.Append(critDiags...)
	if diags.HasError() {
		return nil, diags
	}

	if len(criteriaModels) > 0 {
		resource.Criteria = make([]mobile_device_groups.CriteriaJamfProAPI, len(criteriaModels))
		for i, criterion := range criteriaModels {
			apiCriterion := mobile_device_groups.CriteriaJamfProAPI{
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
			"Failed to marshal Smart Mobile Device Group",
			fmt.Sprintf("Failed to marshal Smart Mobile Device Group '%s' to JSON: %v", resource.Name, err),
		)
		return nil, diags
	}

	log.Printf("[DEBUG] Constructed Smart Mobile Device Group JSON:\n%s\n", string(resourceJSON))

	return resource, diags
}
