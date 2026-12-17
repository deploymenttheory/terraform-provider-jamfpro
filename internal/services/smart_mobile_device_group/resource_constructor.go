package smart_mobile_device_group

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/mobile_device_groups"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/models"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructJamfProSmartMobileGroup constructs a ResourceMobileDeviceGroup object from the provided schema data.
func construct(d *schema.ResourceData) (*mobile_device_groups.RequestMobileDeviceGroup, error) {
	resource := &mobile_device_groups.RequestMobileDeviceGroup{
		Name:    d.Get("name").(string),
		IsSmart: true,
	}
	if (d.Get("site_id").(int)) == 0 || (d.Get("site_id").(int)) == -1 {
		resource.Site = &models.SharedResourceSite{ID: -1, Name: ""}

	} else {
		resource.Site = &models.SharedResourceSite{ID: (d.Get("site_id").(int))}
	}

	if v, ok := d.GetOk("criteria"); ok {
		resource.Criteria = constructMobileGroupSubsetContainerCriteria(v.([]any))
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Mobile Group '%s' to XML: %w", resource.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Mobile Device Group XML:\n%s\n", string(resourceXML))

	return resource, nil
}

// constructMobileGroupSubsetContainerCriteria constructs a SharedContainerCriteria object from the provided schema data.
func constructMobileGroupSubsetContainerCriteria(criteriaList []any) *mobile_device_groups.CriteriaContainer {
	criteria := &mobile_device_groups.CriteriaContainer{
		Size:      len(criteriaList),
		Criterion: []models.SharedSubsetCriteria{},
	}

	for _, item := range criteriaList {
		criterionData := item.(map[string]any)
		criterion := models.SharedSubsetCriteria{
			Name:         criterionData["name"].(string),
			Priority:     criterionData["priority"].(int),
			AndOr:        criterionData["and_or"].(string),
			SearchType:   criterionData["search_type"].(string),
			Value:        criterionData["value"].(string),
			OpeningParen: criterionData["opening_paren"].(bool),
			ClosingParen: criterionData["closing_paren"].(bool),
		}
		criteria.Criterion = append(criteria.Criterion, criterion)
	}

	return criteria
}
