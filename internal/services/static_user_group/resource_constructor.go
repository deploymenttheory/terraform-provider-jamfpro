package static_user_group

import (
	"encoding/xml"
	"errors"
	"fmt"
	"log"
	"strconv"

	"github.com/deploymenttheory/go-api-sdk-jamfpro/sdk/jamfpro"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	errInvalidUserID       = errors.New("user ID must be a positive integer")
	errMissingUserIdentity = errors.New("user operation requires id or username")
)

// construct builds a ResourceUserGroup object for a static user group from the provided schema data.
func construct(d *schema.ResourceData) (*jamfpro.ResourceUserGroup, error) {
	resource := &jamfpro.ResourceUserGroup{
		Name:             d.Get("name").(string),
		IsSmart:          false,
		IsNotifyOnChange: d.Get("is_notify_on_change").(bool),
	}

	resource.Site = sharedschemas.ConstructSharedResourceSite(d.Get("site_id").(int))

	assignedUsers := d.Get("assigned_user_ids").(*schema.Set).List()
	for _, v := range assignedUsers {
		resource.Users = append(resource.Users, jamfpro.UserGroupSubsetUserItem{
			ID: v.(int),
		})
	}

	var err error
	resource.UserAdditions, err = extractUsers(newUserOperations(d, "user_additions"))
	if err != nil {
		return resource, err
	}
	resource.UserDeletions, err = extractUsers(newUserOperations(d, "user_deletions"))
	if err != nil {
		return resource, err
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Static User Group '%s' to XML: %w", resource.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Static User Group XML:\n%s\n", string(resourceXML))

	return resource, nil
}

// extractUsers converts the user operation blocks from the schema into a slice
// of jamfpro.UserGroupSubsetUserItem for use in a ResourceUserGroup.
func extractUsers(usersInterface []any) ([]jamfpro.UserGroupSubsetUserItem, error) {
	var users []jamfpro.UserGroupSubsetUserItem
	for _, user := range usersInterface {
		u := user.(map[string]any)
		id := 0
		if raw := u["id"].(string); raw != "" {
			var err error
			id, err = strconv.Atoi(raw)
			if err != nil || id <= 0 {
				return nil, fmt.Errorf("%w: %q", errInvalidUserID, raw)
			}
		}
		if id == 0 && u["username"].(string) == "" {
			return nil, errMissingUserIdentity
		}
		userItem := jamfpro.UserGroupSubsetUserItem{
			ID:           id,
			Username:     u["username"].(string),
			FullName:     u["full_name"].(string),
			PhoneNumber:  u["phone_number"].(string),
			EmailAddress: u["email_address"].(string),
		}
		users = append(users, userItem)
	}
	return users, nil
}

// Operation blocks record submitted commands. Removing a block does not invert it.
func newUserOperations(d *schema.ResourceData, key string) []any {
	if !d.HasChange(key) {
		return nil
	}
	old, next := d.GetChange(key)
	return next.(*schema.Set).Difference(old.(*schema.Set)).List()
}
