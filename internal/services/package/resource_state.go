// packages_state.go
package packages

import (
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/packages"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Helper function to update Terraform state
func updateState(d *schema.ResourceData, resource *packages.ResourcePackage) diag.Diagnostics {
	var diags diag.Diagnostics

	values := map[string]any{
		"package_name":          resource.PackageName,
		"filename":              resource.FileName,
		"category_id":           resource.CategoryID,
		"info":                  resource.Info,
		"notes":                 resource.Notes,
		"priority":              resource.Priority,
		"os_requirements":       resource.OSRequirements,
		"fill_user_template":    resource.FillUserTemplate,
		"indexed":               resource.Indexed,
		"fill_existing_users":   resource.FillExistingUsers,
		"swu":                   resource.SWU,
		"reboot_required":       resource.RebootRequired,
		"self_heal_notify":      resource.SelfHealNotify,
		"self_healing_action":   resource.SelfHealingAction,
		"os_install":            resource.OSInstall,
		"serial_number":         resource.SerialNumber,
		"parent_package_id":     resource.ParentPackageID,
		"base_path":             resource.BasePath,
		"suppress_updates":      resource.SuppressUpdates,
		"cloud_transfer_status": resource.CloudTransferStatus,
		"ignore_conflicts":      resource.IgnoreConflicts,
		"suppress_from_dock":    resource.SuppressFromDock,
		"suppress_eula":         resource.SuppressEula,
		"suppress_registration": resource.SuppressRegistration,
		"install_language":      resource.InstallLanguage,
		"md5":                   resource.MD5,
		"sha256":                resource.SHA256,
		"sha3512":               resource.SHA3512,
		"hash_type":             resource.HashType,
		"hash_value":            resource.HashValue,
		"size":                  resource.Size,
		"os_installer_version":  resource.OSInstallerVersion,
		"manifest":              resource.Manifest,
		"manifest_file_name":    resource.ManifestFileName,
		"format":                resource.Format,
	}

	for key, value := range values {
		if err := d.Set(key, value); err != nil {
			diags = append(diags, diag.FromErr(err)...)
		}
	}

	return diags
}
