package static_user_group

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/static_user_groups"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

func setFixture() map[string]any {
	return map[string]any{"name": "set-test", "site_id": -1, "assigned_user_ids": []any{3, 1, 2}, "user_additions": []any{map[string]any{"id": "5", "username": "bravo"}, map[string]any{"id": "4", "username": "alpha"}}, "user_deletions": []any{map[string]any{"id": "7", "username": "delta"}, map[string]any{"id": "6", "username": "charlie"}}}
}

func reverseCollections(value any) {
	switch v := value.(type) {
	case map[string]any:
		for _, child := range v {
			reverseCollections(child)
		}
	case []any:
		for _, child := range v {
			reverseCollections(child)
		}
		for left, right := 0, len(v)-1; left < right; left, right = left+1, right-1 {
			v[left], v[right] = v[right], v[left]
		}
	}
}

func mutateCollection(value any, key, action string) bool {
	switch v := value.(type) {
	case map[string]any:
		if items, ok := v[key].([]any); ok && len(items) > 0 {
			switch action {
			case "remove":
				v[key] = items[1:]
			case "clear":
				v[key] = []any{}
			case "duplicate":
				v[key] = append(items, items[0])
			default:
				var changed any
				switch item := items[0].(type) {
				case int:
					changed = item + 100
				case map[string]any:
					m := map[string]any{}
					for k, val := range item {
						m[k] = val
					}
					if id, ok := m["id"].(int); ok {
						m["id"] = id + 100
					} else {
						m["username"] = "changed"
					}
					changed = m
				}
				if action == "add" {
					v[key] = append(items, changed)
				} else {
					items[0] = changed
				}
			}
			return true
		}
		for _, child := range v {
			if mutateCollection(child, key, action) {
				return true
			}
		}
	case []any:
		for _, child := range v {
			if mutateCollection(child, key, action) {
				return true
			}
		}
	}
	return false
}

func TestSetReorderingDoesNotChange(t *testing.T) {
	r := ResourceJamfProStaticUserGroups()
	r.CustomizeDiff = nil
	input := setFixture()
	data := schema.TestResourceDataRaw(t, r.Schema, input)
	data.SetId("42")
	reverseCollections(input)
	diff, err := r.Diff(context.Background(), data.State(), terraform.NewResourceConfigRaw(input), nil)
	require.NoError(t, err)
	require.True(t, diff == nil || diff.Empty())
}

func TestSetMembershipChanges(t *testing.T) {
	for _, key := range []string{"assigned_user_ids", "user_additions", "user_deletions"} {
		for _, action := range []string{"change", "add", "remove", "clear", "duplicate"} {
			t.Run(key+"/"+action, func(t *testing.T) {
				r := ResourceJamfProStaticUserGroups()
				r.CustomizeDiff = nil
				input := setFixture()
				data := schema.TestResourceDataRaw(t, r.Schema, input)
				data.SetId("42")
				require.True(t, mutateCollection(input, key, action))
				diff, err := r.Diff(context.Background(), data.State(), terraform.NewResourceConfigRaw(input), nil)
				require.NoError(t, err)
				require.Equal(t, action != "duplicate", diff != nil && !diff.Empty())
			})
		}
	}
}

func TestOperationReadAndReapply(t *testing.T) {
	r := ResourceJamfProStaticUserGroups()
	input := map[string]any{}
	for k, v := range setFixture() {
		if k != "assigned_user_ids" {
			input[k] = v
		}
	}
	data := schema.TestResourceDataRaw(t, r.Schema, input)
	data.SetId("42")
	payload, err := construct(data)
	require.NoError(t, err)
	require.Len(t, payload.UserAdditions, 2)
	require.Len(t, payload.UserDeletions, 2)
	response := &static_user_groups.ResourceStaticUserGroup{ID: 42, Name: "set-test", Users: []static_user_groups.UserItem{{ID: 4}, {ID: 5}}}
	response.Site = sharedschemas.ConstructSharedResourceSiteV2(-1)
	require.Empty(t, updateState(data, response))
	require.Equal(t, 2, data.Get("user_additions").(*schema.Set).Len())
	require.Equal(t, 2, data.Get("user_deletions").(*schema.Set).Len())
	require.Equal(t, 2, data.Get("assigned_user_ids").(*schema.Set).Len())
	reverseCollections(input)
	diff, err := r.Diff(context.Background(), data.State(), terraform.NewResourceConfigRaw(input), nil)
	require.NoError(t, err)
	require.True(t, diff == nil || diff.Empty())
	// A subsequent metadata-only update does not replay historical commands.
	restored := r.Data(data.State())
	payload, err = construct(restored)
	require.NoError(t, err)
	require.Empty(t, payload.UserAdditions)
	require.Empty(t, payload.UserDeletions)
}

func TestOperationIdentityExcludesComputedFields(t *testing.T) {
	r := ResourceJamfProStaticUserGroups()
	input := setFixture()
	data := schema.TestResourceDataRaw(t, r.Schema, input)
	before := data.Get("user_additions").(*schema.Set)
	values := before.List()
	values[0].(map[string]any)["full_name"] = "Resolved name"
	values[0].(map[string]any)["email_address"] = "test@example.invalid"
	require.NoError(t, data.Set("user_additions", values))
	require.True(t, before.Equal(data.Get("user_additions").(*schema.Set)))
	users, err := extractUsers([]any{map[string]any{"id": "12", "username": "", "full_name": "", "phone_number": "", "email_address": ""}})
	require.NoError(t, err)
	require.Equal(t, 12, users[0].ID)
	_, err = extractUsers([]any{map[string]any{"id": "invalid"}})
	require.Error(t, err)
}

func TestOperationUpdatesPreserveMembershipAndFilterAlreadyAppliedCommands(t *testing.T) {
	payload := &static_user_groups.RequestStaticUserGroup{
		UserAdditions: []static_user_groups.UserItem{{ID: 1}, {Username: "bravo"}, {ID: 3}},
		UserDeletions: []static_user_groups.UserItem{{ID: 1}, {ID: 9}},
	}
	members := []static_user_groups.UserItem{{ID: 1}, {ID: 2, Username: "bravo"}}
	preserveOperationMembership(payload, members)
	require.Equal(t, members, payload.Users)
	require.Equal(t, []static_user_groups.UserItem{{ID: 3}}, payload.UserAdditions)
	require.Equal(t, []static_user_groups.UserItem{{ID: 1}}, payload.UserDeletions)
	preserveOperationMembership(payload, []static_user_groups.UserItem{{ID: 2}, {ID: 3}})
	require.Empty(t, payload.UserAdditions)
	require.Empty(t, payload.UserDeletions)
}

func TestFailedOperationDoesNotBecomeSubmittedState(t *testing.T) {
	r := ResourceJamfProStaticUserGroups()
	input := map[string]any{"name": "operations", "user_additions": []any{map[string]any{"id": "1"}}}
	data := schema.TestResourceDataRaw(t, r.Schema, input)
	data.SetId("42")
	prior := data.State()
	input["user_additions"] = []any{map[string]any{"id": "invalid"}}
	diff, err := r.Diff(context.Background(), prior, terraform.NewResourceConfigRaw(input), nil)
	require.NoError(t, err)
	state, diags := r.Apply(context.Background(), prior, diff, nil)
	require.True(t, diags.HasError())
	require.NotNil(t, state)
	require.Equal(t, prior.Attributes, state.Attributes)
}
