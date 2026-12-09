package computer_extension_attribute

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/computer_extension_attributes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// construct builds a ResourceComputerExtensionAttribute object from the provided schema data.
func construct(d *schema.ResourceData) (*computer_extension_attributes.RequestComputerExtensionAttribute, error) {
	enabled := d.Get("enabled").(bool)
	// TODO(sdk-v2): CreateV1 and UpdateByIDV1 reject inputType DIRECTORY_SERVICE_ATTRIBUTE_MAPPING (the API value); the SDK only accepts LDAP
	resource := &computer_extension_attributes.RequestComputerExtensionAttribute{
		Name:                 d.Get("name").(string),
		Description:          d.Get("description").(string),
		DataType:             d.Get("data_type").(string),
		Enabled:              &enabled,
		InventoryDisplayType: d.Get("inventory_display_type").(string),
		InputType:            d.Get("input_type").(string),
	}

	if v, ok := d.GetOk("script_contents"); ok {
		resource.ScriptContents = v.(string)
	}

	if v, ok := d.GetOk("popup_menu_choices"); ok {
		choices := v.([]any)
		for _, choice := range choices {
			resource.PopupMenuChoices = append(resource.PopupMenuChoices, choice.(string))
		}
	}

	if v, ok := d.GetOk("ldap_attribute_mapping"); ok {
		resource.LDAPAttributeMapping = v.(string)
	}

	if v, ok := d.GetOk("ldap_extension_attribute_allowed"); ok {
		allowed := v.(bool)
		resource.LDAPExtensionAttributeAllowed = &allowed
	}

	resourceJSON, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Computer Extension Attribute to JSON: %w", err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Computer Extension Attribute JSON:\n%s\n", string(resourceJSON))

	return resource, nil
}
