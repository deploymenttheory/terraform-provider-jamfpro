package smart_computer_group_v3

import (
	"context"
	"fmt"
	"strconv"

	classic_computer_groups "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/computer_groups"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/computer_groups"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/models"
	schemahelpers "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/schema/helpers"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func constructResource(
	ctx context.Context, data *smartComputerGroupV3ResourceModel,
) (*computer_groups.RequestSmartGroupV3, diag.Diagnostics) {
	criteria, diags := schemahelpers.Expand[criterionModel](ctx, data.Criteria)
	if diags.HasError() {
		return nil, diags
	}
	siteID := data.SiteID.ValueString()
	if siteID == "" {
		siteID = "-1"
	}
	result := &computer_groups.RequestSmartGroupV3{
		Name: data.Name.ValueString(), Description: data.Description.ValueString(), SiteID: siteID,
		Criteria: make([]computer_groups.CriterionV3, 0, len(criteria)),
	}
	for _, criterion := range criteria {
		result.Criteria = append(result.Criteria, computer_groups.CriterionV3{
			Name: criterion.Name.ValueString(), Priority: int(criterion.Priority.ValueInt64()),
			AndOr: criterion.AndOr.ValueString(), SearchType: criterion.SearchType.ValueString(),
			Value: criterion.Value.ValueString(), OpeningParen: criterion.OpeningParen.ValueBool(),
			ClosingParen: criterion.ClosingParen.ValueBool(),
		})
	}
	return result, diags
}

func constructClassic(input *computer_groups.RequestSmartGroupV3) (*classic_computer_groups.RequestComputerGroup, error) {
	siteID, err := strconv.Atoi(normalizedSiteID(input.SiteID))
	if err != nil {
		return nil, fmt.Errorf("parse site ID: %w", err)
	}
	criteria := make([]models.SharedSubsetCriteria, 0, len(input.Criteria))
	for _, criterion := range input.Criteria {
		criteria = append(criteria, models.SharedSubsetCriteria(criterion))
	}
	// A single Classic request must carry all criteria, name, and site: splitting
	// this write would expose an intermediate membership to scoped policies.
	return &classic_computer_groups.RequestComputerGroup{
		Name: input.Name, IsSmart: true, Site: &models.SharedResourceSite{ID: siteID},
		Criteria: &classic_computer_groups.CriteriaContainer{Size: len(criteria), Criterion: criteria},
	}, nil
}
