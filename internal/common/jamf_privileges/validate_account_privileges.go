package jamf_privileges

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/deploymenttheory/go-api-sdk-jamfpro/sdk/jamfpro"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/accounts"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/api_role_privileges"
	"resty.dev/v3"

	commonerrors "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

var errEmptyPrivilegeCatalog = errors.New("cannot validate privileges: the Jamf Pro privilege catalog is empty")

type invalidPrivInfo struct {
	privileges  []string
	suggestions map[string]string
}

type privilegeCatalog interface {
	GetJamfAPIPrivileges() (*jamfpro.ResourceApiRolePrivilegesList, error)
}

// privilegeCatalogV2 is privilegeCatalog for go-sdk-jamfpro-v2; client.JamfProAPI.ApiRolePrivileges satisfies it.
type privilegeCatalogV2 interface {
	ListV1(ctx context.Context) (*api_role_privileges.ListResponse, *resty.Response, error)
}

// ValidateAccountPrivileges validates names against the connected server's privilege
// catalog. An administrator's assigned privileges are not a complete catalog.
func ValidateAccountPrivileges(client privilegeCatalog, privileges jamfpro.AccountSubsetPrivileges) error {
	catalog, err := client.GetJamfAPIPrivileges()
	if err != nil {
		return fmt.Errorf("failed to fetch the Jamf Pro privilege catalog (requires Read API Roles): %w", err)
	}
	if catalog == nil {
		return errEmptyPrivilegeCatalog
	}
	return validateAgainstCatalog(catalog.Privileges, accounts.PrivilegesSubset(privileges))
}

// ValidateAccountPrivilegesV2 is ValidateAccountPrivileges for go-sdk-jamfpro-v2.
func ValidateAccountPrivilegesV2(ctx context.Context, client privilegeCatalogV2, privileges accounts.PrivilegesSubset) error {
	catalog, _, err := client.ListV1(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch the Jamf Pro privilege catalog (requires Read API Roles): %w", err)
	}
	if catalog == nil {
		return errEmptyPrivilegeCatalog
	}
	return validateAgainstCatalog(catalog.Privileges, privileges)
}

func validateAgainstCatalog(reference []string, privileges accounts.PrivilegesSubset) error {
	if len(reference) == 0 {
		return errEmptyPrivilegeCatalog
	}

	invalidPrivileges := make(map[string]invalidPrivInfo)

	validatePrivilegeSet := func(supplied []string, reference []string, category string) {
		for _, priv := range supplied {
			found := false
			for _, refPriv := range reference {
				if priv == refPriv {
					found = true
					break
				}
			}
			if !found {
				info, exists := invalidPrivileges[category]
				if !exists {
					info = invalidPrivInfo{
						privileges:  make([]string, 0),
						suggestions: make(map[string]string),
					}
				}
				info.privileges = append(info.privileges, priv)

				suggestions := FindSimilarPrivileges(priv, reference)
				if len(suggestions) > 0 {
					info.suggestions[priv] = suggestions[0]
				}

				invalidPrivileges[category] = info
			}
		}
	}

	validatePrivilegeSet(privileges.JSSObjects, reference, "JSS Objects")
	validatePrivilegeSet(privileges.JSSSettings, reference, "JSS Settings")
	validatePrivilegeSet(privileges.JSSActions, reference, "JSS Actions")
	validatePrivilegeSet(privileges.Recon, reference, "Recon")
	validatePrivilegeSet(privileges.CasperAdmin, reference, "Casper Admin")
	validatePrivilegeSet(privileges.CasperRemote, reference, "Casper Remote")
	validatePrivilegeSet(privileges.CasperImaging, reference, "Casper Imaging")

	if len(invalidPrivileges) > 0 {
		var msg strings.Builder
		msg.WriteString("Invalid privilege names absent from this Jamf Pro server's privilege catalog:\n")

		for category, info := range invalidPrivileges {
			msg.WriteString(fmt.Sprintf("\nInvalid %s privileges:\n", category))
			for _, priv := range info.privileges {
				msg.WriteString(fmt.Sprintf("- %s\n", priv))
				if suggestion, ok := info.suggestions[priv]; ok {
					msg.WriteString(fmt.Sprintf("  Did you mean: %s?\n", suggestion))
				}
			}
		}
		return fmt.Errorf("%w: %s", commonerrors.ErrInvalidConfig, msg.String())
	}

	return nil
}
