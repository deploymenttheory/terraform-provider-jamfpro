package ldap_server

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/ldap_servers"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// construct constructs a ResourceLDAPServers object from the provided schema data.
func construct(d *schema.ResourceData) (*ldap_servers.RequestLDAPServer, error) {
	resource := &ldap_servers.RequestLDAPServer{
		Connection:       constructConnection(d),
		MappingsForUsers: constructMappings(d),
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro LDAP Server '%s' to XML: %w", resource.Connection.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro LDAP Server XML:\n%s\n", string(resourceXML))

	return resource, nil
}

// Helper functions for nested structures

func constructConnection(d *schema.ResourceData) ldap_servers.RequestConnection {
	connection := ldap_servers.RequestConnection{
		Name:               d.Get("name").(string),
		Hostname:           d.Get("hostname").(string),
		ServerType:         d.Get("server_type").(string),
		Port:               d.Get("port").(int),
		UseSSL:             d.Get("use_ssl").(bool),
		AuthenticationType: d.Get("authentication_type").(string),
		OpenCloseTimeout:   d.Get("open_close_timeout").(int),
		SearchTimeout:      d.Get("search_timeout").(int),
		ReferralResponse:   d.Get("referral_response").(string),
		UseWildcards:       d.Get("use_wildcards").(bool),
	}

	// Handle account credentials
	if v, ok := d.GetOk("account"); ok && len(v.([]any)) > 0 {
		accountMap := v.([]any)[0].(map[string]any)
		connection.Account = ldap_servers.Account{
			DistinguishedUsername: accountMap["distinguished_username"].(string),
			Password:              accountMap["password"].(string),
		}
	}

	return connection
}

func constructMappings(d *schema.ResourceData) ldap_servers.Mappings {
	return ldap_servers.Mappings{
		UserMappings:                constructUserMappings(d),
		UserGroupMappings:           constructUserGroupMappings(d),
		UserGroupMembershipMappings: constructUserGroupMembershipMappings(d),
	}
}

func constructUserMappings(d *schema.ResourceData) ldap_servers.UserMappings {
	if v, ok := d.GetOk("user_mappings"); ok && len(v.([]any)) > 0 {
		mappingMap := v.([]any)[0].(map[string]any)
		return ldap_servers.UserMappings{
			MapObjectClassToAnyOrAll: mappingMap["map_object_class_to_any_or_all"].(string),
			ObjectClasses:            mappingMap["object_classes"].(string),
			SearchBase:               mappingMap["search_base"].(string),
			SearchScope:              mappingMap["search_scope"].(string),
			MapUserID:                mappingMap["map_user_id"].(string),
			MapUsername:              mappingMap["map_username"].(string),
			MapRealName:              mappingMap["map_realname"].(string),
			MapEmailAddress:          mappingMap["map_email_address"].(string),
			AppendToEmailResults:     mappingMap["append_to_email_results"].(string),
			MapDepartment:            mappingMap["map_department"].(string),
			MapBuilding:              mappingMap["map_building"].(string),
			MapRoom:                  mappingMap["map_room"].(string),
			MapPhone:                 mappingMap["map_phone"].(string),
			MapPosition:              mappingMap["map_position"].(string),
			MapUserUUID:              mappingMap["map_user_uuid"].(string),
		}
	}
	return ldap_servers.UserMappings{}
}

func constructUserGroupMappings(d *schema.ResourceData) ldap_servers.UserGroupMappings {
	if v, ok := d.GetOk("user_group_mappings"); ok && len(v.([]any)) > 0 {
		mappingMap := v.([]any)[0].(map[string]any)
		return ldap_servers.UserGroupMappings{
			MapObjectClassToAnyOrAll: mappingMap["map_object_class_to_any_or_all"].(string),
			ObjectClasses:            mappingMap["object_classes"].(string),
			SearchBase:               mappingMap["search_base"].(string),
			SearchScope:              mappingMap["search_scope"].(string),
			MapGroupID:               mappingMap["map_group_id"].(string),
			MapGroupName:             mappingMap["map_group_name"].(string),
			MapGroupUUID:             mappingMap["map_group_uuid"].(string),
		}
	}
	return ldap_servers.UserGroupMappings{}
}

func constructUserGroupMembershipMappings(d *schema.ResourceData) ldap_servers.UserGroupMembershipMappings {
	if v, ok := d.GetOk("user_group_membership_mappings"); ok && len(v.([]any)) > 0 {
		mappingMap := v.([]any)[0].(map[string]any)
		return ldap_servers.UserGroupMembershipMappings{
			UserGroupMembershipStoredIn:   mappingMap["user_group_membership_stored_in"].(string),
			MapGroupMembershipToUserField: mappingMap["map_group_membership_to_user_field"].(string),
			AppendToUsername:              mappingMap["append_to_username"].(string),
			UseDN:                         mappingMap["use_dn"].(bool),
			RecursiveLookups:              mappingMap["recursive_lookups"].(bool),
			GroupMembershipEnabledWhenUserMembershipSelected: mappingMap["group_membership_enabled_when_user_membership_selected"].(bool),
			MapUserMembershipToGroupField:                    mappingMap["map_user_membership_to_group_field"].(string),
			MapUserMembershipUseDN:                           mappingMap["map_user_membership_use_dn"].(bool),
			MapObjectClassToAnyOrAll:                         mappingMap["map_object_class_to_any_or_all"].(string),
			ObjectClasses:                                    mappingMap["object_classes"].(string),
			SearchBase:                                       mappingMap["search_base"].(string),
			SearchScope:                                      mappingMap["search_scope"].(string),
			Username:                                         mappingMap["username"].(string),
			GroupID:                                          mappingMap["group_id"].(string),
			UserGroupMembershipUseLDAPCompare:                mappingMap["user_group_membership_use_ldap_compare"].(bool),
			MembershipScopingOptimization:                    mappingMap["membership_scoping_optimization"].(bool),
		}
	}
	return ldap_servers.UserGroupMembershipMappings{}
}
