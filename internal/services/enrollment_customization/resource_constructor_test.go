package enrollment_customization

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConstructPanesSendEmptyValues(t *testing.T) {
	text, err := constructTextPane(map[string]any{
		"display_name": "", "rank": 0, "title": "", "body": "", "subtext": "",
		"back_button_text": "", "continue_button_text": "",
	})
	require.NoError(t, err)
	body, err := json.Marshal(text)
	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"text","displayName":"","rank":0,"title":"","body":"","subtext":"","backButtonText":"","continueButtonText":""}`, string(body))

	ldap := map[string]any{
		"display_name": "", "rank": 0, "title": "", "username_label": "", "password_label": "",
		"back_button_text": "", "continue_button_text": "",
	}
	pane, err := constructLDAPPane(ldap)
	require.NoError(t, err)
	body, err = json.Marshal(pane)
	require.NoError(t, err)
	assert.Contains(t, string(body), `"ldapGroupAccess":null`)

	ldap["ldap_group_access"] = schema.NewSet(func(any) int { return 0 }, []any{
		map[string]any{"group_name": "", "ldap_server_id": 0},
	})
	pane, err = constructLDAPPane(ldap)
	require.NoError(t, err)
	body, err = json.Marshal(pane)
	require.NoError(t, err)
	assert.Contains(t, string(body), `"ldapGroupAccess":[{"ldapServerId":0,"groupName":""}]`)
}
