package webhook

import (
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/webhooks"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/redact"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructJamfProWebhook constructs a ResourceWebhook object from the provided schema data.
func construct(d *schema.ResourceData) (*webhooks.RequestWebhook, error) {
	resource := &webhooks.RequestWebhook{
		Name:                        d.Get("name").(string),
		Enabled:                     d.Get("enabled").(bool),
		URL:                         d.Get("url").(string),
		ContentType:                 d.Get("content_type").(string),
		Event:                       d.Get("event").(string),
		ConnectionTimeout:           d.Get("connection_timeout").(int),
		ReadTimeout:                 d.Get("read_timeout").(int),
		AuthenticationType:          d.Get("authentication_type").(string),
		Username:                    d.Get("username").(string),
		Password:                    d.Get("password").(string),
		EnableDisplayFieldsForGroup: d.Get("enable_display_fields_for_group").(bool),
		Header:                      d.Get("header").(string),
		SmartGroupID:                d.Get("smart_group_id").(int),
	}

	displayFieldsHcl := d.Get("display_fields").([]any)
	if len(displayFieldsHcl) > 0 {
		for _, v := range displayFieldsHcl {
			resource.DisplayFields = append(resource.DisplayFields, webhooks.DisplayField{Name: v.(string)})
		}
	}

	xmlOutput, err := redact.SerializeAndRedactXML(resource, []string{"Password"})
	if err != nil {
		log.Fatalf("Error serializing webhook to XML: %v", err)
	}
	log.Printf("[DEBUG] Constructed Jamf Pro Webhook XML:\n%s\n", xmlOutput)

	return resource, nil
}
