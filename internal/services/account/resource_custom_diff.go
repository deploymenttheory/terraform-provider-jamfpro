// accounts_data_handling.go
package account

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// customDiffAccounts is the top-level custom diff function.
func customDiffAccounts(ctx context.Context, d *schema.ResourceDiff, meta any) error {
	if err := validateAccessLevelSiteRequirement(ctx, d, meta); err != nil {
		return err
	}

	if err := validatePrivilegesForSiteAccess(ctx, d, meta); err != nil {
		return err
	}

	if err := validateGroupAccessPrivilegeSetRequirement(ctx, d, meta); err != nil {
		return err
	}

	if err := validateCasperAdminUsePrivileges(ctx, d, meta); err != nil {
		return err
	}

	if err := validateCasperAdminSavePrivileges(ctx, d, meta); err != nil {
		return err
	}

	if err := validateReverseDependencyChecks(ctx, d, meta); err != nil {
		return err
	}

	return nil
}

// validateAccessLevelSiteRequirement checks that the 'site' attribute is set when access_level is 'Site Access'.
func validateAccessLevelSiteRequirement(_ context.Context, d *schema.ResourceDiff, _ any) error {
	accessLevel := d.Get("access_level").(string)
	site := d.Get("site_id").(int)

	if site > 0 && accessLevel != "Site Access" {
		return fmt.Errorf("%w: cannot have site set without site access", errors.ErrInvalidConfig)
	}

	if site == -1 && accessLevel == "Site Access" {
		return fmt.Errorf("%w: cannot have site access without site set", errors.ErrInvalidConfig)
	}

	return nil
}

// validatePrivilegesForSiteAccess checks that certain privileges are not set when access_level is 'Site Access'.
func validatePrivilegesForSiteAccess(_ context.Context, d *schema.ResourceDiff, _ any) error {
	accessLevel := d.Get("access_level")
	if accessLevel.(string) != "Site Access" {
		return nil
	}

	if jssSettingsPrivileges, ok := d.GetOk("jss_settings_privileges"); ok && len(jssSettingsPrivileges.([]any)) > 0 {
		return fmt.Errorf("%w: when 'access_level' is 'Site Access', 'jss_settings_privileges' are not allowed", errors.ErrInvalidConfig)
	}

	if casperAdminPrivileges, ok := d.GetOk("casper_admin_privileges"); ok && len(casperAdminPrivileges.([]any)) > 0 {
		return fmt.Errorf("%w: when 'access_level' is 'Site Access', 'casper_admin_privileges' are not allowed", errors.ErrInvalidConfig)
	}

	return nil
}

// validateGroupAccessPrivilegeSetRequirement ensures that if access_level is "Group Access", then privilege_set must be "Custom".
func validateGroupAccessPrivilegeSetRequirement(_ context.Context, d *schema.ResourceDiff, _ any) error {
	accessLevel := d.Get("access_level").(string)
	privilegeSet := d.Get("privilege_set").(string)

	if accessLevel == "Group Access" && privilegeSet != "Custom" {
		return fmt.Errorf("%w: when 'access_level' is 'Group Access', 'privilege_set' must be 'Custom'", errors.ErrInvalidConfig)
	}

	return nil
}

// validateCasperAdminUsePrivileges checks for required privileges when "Use Casper Admin" is selected.
func validateCasperAdminUsePrivileges(_ context.Context, d *schema.ResourceDiff, _ any) error {
	if v, ok := d.GetOk("casper_admin_privileges"); ok {
		casperAdminPrivilegesSet := v.(*schema.Set)
		if casperAdminPrivilegesSet.Contains("Use Casper Admin") {
			requiredReadPrivileges := []string{
				"Read Categories",
				"Read Directory Bindings",
				"Read Dock Items",
				"Read Packages",
				"Read Printers",
				"Read Scripts",
			}

			jssObjectsPrivilegesSet, ok := d.GetOk("jss_objects_privileges")
			if !ok {
				return fmt.Errorf("%w: when 'Use Casper Admin' is selected, the following JSS Object Privileges are required: %v", errors.ErrInvalidConfig, requiredReadPrivileges)
			}

			jssPrivilegesSet := make(map[string]bool)
			for _, priv := range jssObjectsPrivilegesSet.(*schema.Set).List() {
				jssPrivilegesSet[priv.(string)] = true
			}

			for _, requiredPriv := range requiredReadPrivileges {
				if !jssPrivilegesSet[requiredPriv] {
					return fmt.Errorf("%w: missing required privilege '%s' in 'jss_objects_privileges' when 'Use Casper Admin' is selected in 'casper_admin_privileges'", errors.ErrInvalidConfig, requiredPriv)
				}
			}
		}
	}

	return nil
}

// validateCasperAdminSavePrivileges checks for required privileges when "Save With Casper Admin" is selected.
func validateCasperAdminSavePrivileges(_ context.Context, d *schema.ResourceDiff, _ any) error {
	if v, ok := d.GetOk("casper_admin_privileges"); ok {
		casperAdminPrivilegesSet := v.(*schema.Set)
		if casperAdminPrivilegesSet.Contains("Save With Casper Admin") {
			requiredCrudPrivileges := []string{
				"Create Categories", "Read Categories", "Update Categories", "Delete Categories",
				"Create Directory Bindings", "Read Directory Bindings", "Update Directory Bindings", "Delete Directory Bindings",
				"Create Dock Items", "Read Dock Items", "Update Dock Items", "Delete Dock Items",
				"Create Packages", "Read Packages", "Update Packages", "Delete Packages",
				"Create Printers", "Read Printers", "Update Printers", "Delete Printers",
				"Create Scripts", "Read Scripts", "Update Scripts", "Delete Scripts",
			}

			jssObjectsPrivilegesSet, ok := d.GetOk("jss_objects_privileges")
			if !ok {
				return fmt.Errorf("%w: when 'Save With Casper Admin' is selected, the following JSS Object Privileges are required: %v", errors.ErrInvalidConfig, requiredCrudPrivileges)
			}

			jssPrivilegesSet := make(map[string]bool)
			for _, priv := range jssObjectsPrivilegesSet.(*schema.Set).List() {
				jssPrivilegesSet[priv.(string)] = true
			}

			for _, requiredPriv := range requiredCrudPrivileges {
				if !jssPrivilegesSet[requiredPriv] {
					return fmt.Errorf("%w: missing required privilege '%s' in 'jss_objects_privileges' when 'Save With Casper Admin' is selected in 'casper_admin_privileges'", errors.ErrInvalidConfig, requiredPriv)
				}
			}
		}
	}

	return nil
}

// validateReverseDependencyChecks performs reverse dependency checks for specific privileges.
func validateReverseDependencyChecks(_ context.Context, d *schema.ResourceDiff, _ any) error {
	jssObjectsPrivileges, ok := d.GetOk("jss_objects_privileges")
	if ok {
		jssObjectsPrivilegesSet := jssObjectsPrivileges.(*schema.Set)
		jssPrivilegesSet := make(map[string]bool)
		for _, priv := range jssObjectsPrivilegesSet.List() {
			jssPrivilegesSet[priv.(string)] = true
		}

		readPrivileges := []string{"Read Categories", "Read Directory Bindings", "Read Dock Items", "Read Packages", "Read Printers", "Read Scripts"}
		allReadPrivilegesPresent := true
		for _, priv := range readPrivileges {
			if !jssPrivilegesSet[priv] {
				allReadPrivilegesPresent = false
				break
			}
		}

		if allReadPrivilegesPresent {
			casperAdminPrivileges, ok := d.GetOk("casper_admin_privileges")
			if ok {
				casperAdminPrivilegesSet := casperAdminPrivileges.(*schema.Set)
				if !casperAdminPrivilegesSet.Contains("Use Casper Admin") {
					return fmt.Errorf("%w: when the following JSS Object Privileges are set %v, 'Use Casper Admin' must be included in 'casper_admin_privileges'", errors.ErrInvalidConfig, readPrivileges)
				}
			} else {
				return fmt.Errorf("%w: when the following JSS Object Privileges are set %v, 'Use Casper Admin' must be included in 'casper_admin_privileges'", errors.ErrInvalidConfig, readPrivileges)
			}
		}

		crudPrivileges := []string{
			"Create Categories", "Read Categories", "Update Categories", "Delete Categories",
			"Create Directory Bindings", "Read Directory Bindings", "Update Directory Bindings", "Delete Directory Bindings",
			"Create Dock Items", "Read Dock Items", "Update Dock Items", "Delete Dock Items",
			"Create Packages", "Read Packages", "Update Packages", "Delete Packages",
			"Create Printers", "Read Printers", "Update Printers", "Delete Printers",
			"Create Scripts", "Read Scripts", "Update Scripts", "Delete Scripts",
		}
		allCrudPrivilegesPresent := true
		for _, priv := range crudPrivileges {
			if !jssPrivilegesSet[priv] {
				allCrudPrivilegesPresent = false
				break
			}
		}

		if allCrudPrivilegesPresent {
			casperAdminPrivileges, ok := d.GetOk("casper_admin_privileges")
			if ok {
				casperAdminPrivilegesSet := casperAdminPrivileges.(*schema.Set)
				if !casperAdminPrivilegesSet.Contains("Save With Casper Admin") {
					return fmt.Errorf("%w: when the following JSS Object Privileges are set %v, 'Save With Casper Admin' must be included in 'casper_admin_privileges'", errors.ErrInvalidConfig, crudPrivileges)
				}
			} else {
				return fmt.Errorf("%w: when the following JSS Object Privileges are set %v, 'Save With Casper Admin' must be included in 'casper_admin_privileges'", errors.ErrInvalidConfig, crudPrivileges)
			}
		}
	}

	return nil
}
