package jamf_privileges

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/accounts"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/api_role_privileges"
	"github.com/stretchr/testify/require"
	"resty.dev/v3"
)

var errTestCatalogAccess = errors.New("catalog access denied")

type fakePrivilegeCatalog struct {
	response *api_role_privileges.ListResponse
	err      error
}

func (f fakePrivilegeCatalog) ListV1(context.Context) (*api_role_privileges.ListResponse, *resty.Response, error) {
	return f.response, nil, f.err
}

func capturedCatalog(t *testing.T) *api_role_privileges.ListResponse {
	t.Helper()
	body, err := os.ReadFile("testdata/api_role_privileges_11_33_3.json")
	require.NoError(t, err)
	var catalog api_role_privileges.ListResponse
	require.NoError(t, json.Unmarshal(body, &catalog))
	return &catalog
}

func TestValidateAccountPrivilegesUsesLiveCatalogNames(t *testing.T) {
	// These user-facing values were present in the live catalog and matched
	// the corresponding search and Classic account/group responses.
	err := ValidateAccountPrivilegesV2(context.Background(), fakePrivilegeCatalog{response: capturedCatalog(t)}, accounts.PrivilegesSubset{
		JSSObjects:  []string{"Read Computers"},
		JSSSettings: []string{"Read PKI", "Update PKI", "Read User-Initiated Enrollment", "Update User-Initiated Enrollment"},
	})
	require.NoError(t, err)
}

func TestValidateAccountPrivilegesRejectsNamesAbsentFromLiveCatalog(t *testing.T) {
	for _, name := range []string{"PKI", "Update Allowed File Extension", "Read TF_TEST_NONEXISTENT"} {
		t.Run(name, func(t *testing.T) {
			err := ValidateAccountPrivilegesV2(context.Background(), fakePrivilegeCatalog{response: capturedCatalog(t)}, accounts.PrivilegesSubset{JSSSettings: []string{name}})
			require.ErrorContains(t, err, name)
			require.ErrorContains(t, err, "JSS Settings")
		})
	}
}

func TestValidateAccountPrivilegesCatalogFailure(t *testing.T) {
	err := ValidateAccountPrivilegesV2(context.Background(), fakePrivilegeCatalog{err: errTestCatalogAccess}, accounts.PrivilegesSubset{})
	require.ErrorIs(t, err, errTestCatalogAccess)
	for _, response := range []*api_role_privileges.ListResponse{nil, {}} {
		err := ValidateAccountPrivilegesV2(context.Background(), fakePrivilegeCatalog{response: response}, accounts.PrivilegesSubset{})
		require.ErrorIs(t, err, errEmptyPrivilegeCatalog)
	}
}
