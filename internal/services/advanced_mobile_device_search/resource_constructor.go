// advancedmobiledevicesearches_object.go
package advanced_mobile_device_search

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/advanced_mobile_device_searches"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructJamfProAdvancedMobileDeviceSearch constructs a mobile device search object for create and update operations.
func construct(d *schema.ResourceData) (*advanced_mobile_device_searches.ResourceAdvancedMobileDeviceSearch, error) {
	siteId := d.Get("site_id").(string)

	resource := &advanced_mobile_device_searches.ResourceAdvancedMobileDeviceSearch{
		Name:          d.Get("name").(string),
		SiteId:        &siteId,
		DisplayFields: []string{}, // Initialize to empty slice to avoid null in JSON
	}

	if v, ok := d.GetOk("criteria"); ok {
		criteriaList := v.([]any)
		criteria := make([]advanced_mobile_device_searches.CriteriaJamfProAPI, len(criteriaList))
		for i, crit := range criteriaList {
			criterionMap := crit.(map[string]any)

			criteria[i] = advanced_mobile_device_searches.CriteriaJamfProAPI{
				Name:         criterionMap["name"].(string),
				Priority:     criterionMap["priority"].(int),
				AndOr:        criterionMap["and_or"].(string),
				SearchType:   criterionMap["search_type"].(string),
				Value:        criterionMap["value"].(string),
				OpeningParen: new(criterionMap["opening_paren"].(bool)),
				ClosingParen: new(criterionMap["closing_paren"].(bool)),
			}
		}
		resource.Criteria = criteria
	}

	if v, ok := d.GetOk("display_fields"); ok {
		displayFieldsSet := v.(*schema.Set)
		displayFields := make([]string, displayFieldsSet.Len())

		for i, field := range displayFieldsSet.List() {
			displayFields[i] = field.(string)
		}
		resource.DisplayFields = displayFields
	}

	resourceJSON, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Advanced Mobile Searches '%s' to JSON: %w", resource.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Advanced Mobile Searches JSON:\n%s\n", string(resourceJSON))

	return resource, nil
}
