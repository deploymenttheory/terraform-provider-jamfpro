package static_user_group

import (
	"encoding/xml"
	"errors"
	"fmt"
	"log"
	"strconv"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/static_user_groups"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	errInvalidUserID       = errors.New("user ID must be a positive integer")
	errMissingUserIdentity = errors.New("user operation requires id or username")
)

// construct builds a RequestStaticUserGroup object from the provided schema data.
func construct(d *schema.ResourceData) (*static_user_groups.RequestStaticUserGroup, error) {
	resource := &static_user_groups.RequestStaticUserGroup{
		Name:             d.Get("name").(string),
		IsSmart:          false,
		IsNotifyOnChange: d.Get("is_notify_on_change").(bool),
	}

	resource.Site = sharedschemas.ConstructSharedResourceSiteV2(d.Get("site_id").(int))

	assignedUsers := d.Get("assigned_user_ids").(*schema.Set).List()
	for _, v := range assignedUsers {
		resource.Users = append(resource.Users, static_user_groups.UserItem{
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
// of static_user_groups.UserItem for use in a RequestStaticUserGroup.
func extractUsers(usersInterface []any) ([]static_user_groups.UserItem, error) {
	var users []static_user_groups.UserItem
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
		userItem := static_user_groups.UserItem{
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
