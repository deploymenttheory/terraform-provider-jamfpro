package enrollment_customization

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/enrollment_customization_preview"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/enrollment_customizations"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// create is responsible for creating a new enrollment customization
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	// Handle image upload first if image source is provided
	imagePath, err := constructImageUpload(d)
	if err == nil && imagePath != "" {
		err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
			// #nosec G304 -- the path is the image file named in the user's Terraform configuration.
			file, err := os.Open(imagePath)
			if err != nil {
				return retry.NonRetryableError(fmt.Errorf("failed to open image file: %w", err))
			}
			defer func() { _ = file.Close() }()
			info, err := file.Stat()
			if err != nil {
				return retry.NonRetryableError(fmt.Errorf("failed to stat image file: %w", err))
			}
			uploadResponse, _, apiErr := client.JamfProAPI.EnrollmentCustomizations.UploadImageV2(ctx, file, info.Size(), filepath.Base(imagePath))
			if apiErr != nil {
				return retry.RetryableError(apiErr)
			}

			brandingSettings := d.Get("branding_settings").([]any)
			if len(brandingSettings) > 0 {
				settings := brandingSettings[0].(map[string]any)
				settings["icon_url"] = uploadResponse.URL
				brandingSettingsList := []any{settings}
				if err := d.Set("branding_settings", brandingSettingsList); err != nil {
					return retry.NonRetryableError(fmt.Errorf("failed to set icon_url in schema: %w", err))
				}
			}
			return nil
		})
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to upload enrollment customization image: %w", err))
		}
	}

	resource, err := constructBaseResource(d)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct enrollment customization: %w", err))
	}

	var response *enrollment_customizations.CreateResponse
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		var apiErr error
		response, _, apiErr = client.JamfProAPI.EnrollmentCustomizations.CreateV2(ctx, resource)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to create enrollment customization: %w", err))
	}

	d.SetId(response.ID)

	textPanes := d.Get("text_pane").([]any)
	ldapPanes := d.Get("ldap_pane").([]any)
	ssoPanes := d.Get("sso_pane").([]any)

	// Check for valid combinations
	hasSSO := len(ssoPanes) > 0
	hasLDAP := len(ldapPanes) > 0
	hasText := len(textPanes) > 0

	if hasSSO && hasLDAP {
		return diag.Errorf("invalid combination: SSO and LDAP panes cannot be used together")
	}

	// Create text panes if present
	if hasText {
		for _, paneData := range textPanes {
			textPane, err := constructTextPane(paneData.(map[string]any))
			if err != nil {
				return diag.FromErr(fmt.Errorf("failed to construct text pane: %w", err))
			}

			err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
				_, _, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.CreateTextPanel(ctx, response.ID, textPane)
				if apiErr != nil {
					return retry.RetryableError(apiErr)
				}
				return nil
			})

			if err != nil {
				return diag.FromErr(fmt.Errorf("failed to create text pane: %w", err))
			}
		}
	}

	// Create LDAP panes if present
	if hasLDAP {
		for _, paneData := range ldapPanes {
			ldapPane, err := constructLDAPPane(paneData.(map[string]any))
			if err != nil {
				return diag.FromErr(fmt.Errorf("failed to construct LDAP pane: %w", err))
			}

			err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
				_, _, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.CreateLdapPanel(ctx, response.ID, ldapPane)
				if apiErr != nil {
					return retry.RetryableError(apiErr)
				}
				return nil
			})

			if err != nil {
				return diag.FromErr(fmt.Errorf("failed to create LDAP pane: %w", err))
			}
		}
	}

	// Create SSO panes if present
	if hasSSO {
		for _, paneData := range ssoPanes {
			ssoPane, err := constructSSOPane(paneData.(map[string]any))
			if err != nil {
				return diag.FromErr(fmt.Errorf("failed to construct SSO pane: %w", err))
			}

			err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
				_, _, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.CreateSsoPanel(ctx, response.ID, ssoPane)
				if apiErr != nil {
					return retry.RetryableError(apiErr)
				}
				return nil
			})

			if err != nil {
				return diag.FromErr(fmt.Errorf("failed to create SSO pane: %w", err))
			}
		}
	}

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// read is responsible for reading the enrollment customization
func read(ctx context.Context, d *schema.ResourceData, meta any, cleanup bool) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	var response *enrollment_customizations.ResourceEnrollmentCustomization
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		response, _, apiErr = client.JamfProAPI.EnrollmentCustomizations.GetByIDV2(ctx, d.Id())
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return append(diags, errors.HandleResourceNotFoundError(err, d, cleanup)...)
	}

	// Update state with the base resource information
	if err := updateState(d, response); err != nil {
		return append(diags, err...)
	}

	// Get all prestage panes for this customization
	var panesList *enrollment_customization_preview.PanelListResponse
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		panesList, _, apiErr = client.JamfProAPI.EnrollmentCustomizationPreview.GetAllPanels(ctx, d.Id())
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to get prestage panes for enrollment customization: %w", err))
	}

	// Process and update state for each pane type
	readTextPanes(ctx, d, client, panesList)
	readLDAPPanes(ctx, d, client, panesList)
	readSSOPanes(ctx, d, client, panesList)

	return diags
}

// readTextPanes fetches text panes and updates state
func readTextPanes(ctx context.Context, d *schema.ResourceData, client *jamfpro.Client, panesList *enrollment_customization_preview.PanelListResponse) error {
	var textPanes []map[string]any

	for _, panel := range panesList.Panels {
		if panel.Type != "text" {
			continue
		}

		paneID := fmt.Sprintf("%d", panel.ID)
		var textPane *enrollment_customization_preview.ResourceTextPanel

		err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
			var apiErr error
			textPane, _, apiErr = client.JamfProAPI.EnrollmentCustomizationPreview.GetTextPanel(ctx, d.Id(), paneID)
			if apiErr != nil {
				return retry.RetryableError(apiErr)
			}
			return nil
		})

		if err != nil {
			log.Printf("[WARNING] failed to get text pane %s: %v", paneID, err)
			continue
		}

		textPaneMap := stateTextPrestagePane(textPane)
		textPanes = append(textPanes, textPaneMap)
	}

	if len(textPanes) > 0 {
		if err := d.Set("text_pane", textPanes); err != nil {
			return fmt.Errorf("error setting text_pane: %w", err)
		}
	}

	return nil
}

// readLDAPPanes fetches LDAP panes and updates state
func readLDAPPanes(ctx context.Context, d *schema.ResourceData, client *jamfpro.Client, panesList *enrollment_customization_preview.PanelListResponse) error {
	var ldapPanes []map[string]any

	for _, panel := range panesList.Panels {
		if panel.Type != "ldap" {
			continue
		}

		paneID := fmt.Sprintf("%d", panel.ID)
		var ldapPane *enrollment_customization_preview.ResourceLdapPanel

		err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
			var apiErr error
			ldapPane, _, apiErr = client.JamfProAPI.EnrollmentCustomizationPreview.GetLdapPanel(ctx, d.Id(), paneID)
			if apiErr != nil {
				return retry.RetryableError(apiErr)
			}
			return nil
		})

		if err != nil {
			log.Printf("[WARNING] failed to get LDAP pane %s: %v", paneID, err)
			continue
		}

		ldapPaneMap := stateLDAPPrestagePane(ldapPane)
		ldapPanes = append(ldapPanes, ldapPaneMap)
	}

	if len(ldapPanes) > 0 {
		if err := d.Set("ldap_pane", ldapPanes); err != nil {
			return fmt.Errorf("error setting ldap_pane: %w", err)
		}
	}

	return nil
}

// readSSOPanes fetches SSO panes and updates state
func readSSOPanes(ctx context.Context, d *schema.ResourceData, client *jamfpro.Client, panesList *enrollment_customization_preview.PanelListResponse) error {
	var ssoPanes []map[string]any

	for _, panel := range panesList.Panels {
		if panel.Type != "sso" {
			continue
		}

		paneID := fmt.Sprintf("%d", panel.ID)
		var ssoPane *enrollment_customization_preview.ResourceSsoPanel

		err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
			var apiErr error
			ssoPane, _, apiErr = client.JamfProAPI.EnrollmentCustomizationPreview.GetSsoPanel(ctx, d.Id(), paneID)
			if apiErr != nil {
				return retry.RetryableError(apiErr)
			}
			return nil
		})

		if err != nil {
			log.Printf("[WARNING] failed to get SSO pane %s: %v", paneID, err)
			continue
		}

		ssoPaneMap := stateSSOPrestagePane(ssoPane)
		ssoPanes = append(ssoPanes, ssoPaneMap)
	}

	if len(ssoPanes) > 0 {
		if err := d.Set("sso_pane", ssoPanes); err != nil {
			return fmt.Errorf("error setting sso_pane: %w", err)
		}
	}

	return nil
}

func readWithCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, true)
}

func readNoCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, false)
}

// update is responsible for updating the enrollment customization
func update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	// Handle image upload if image source has changed
	if d.HasChange("enrollment_customization_image_source") {
		imagePath, err := constructImageUpload(d)
		if err == nil && imagePath != "" {
			err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				// #nosec G304 -- the path is the image file named in the user's Terraform configuration.
				file, err := os.Open(imagePath)
				if err != nil {
					return retry.NonRetryableError(fmt.Errorf("failed to open image file: %w", err))
				}
				defer func() { _ = file.Close() }()
				info, err := file.Stat()
				if err != nil {
					return retry.NonRetryableError(fmt.Errorf("failed to stat image file: %w", err))
				}
				uploadResponse, _, apiErr := client.JamfProAPI.EnrollmentCustomizations.UploadImageV2(ctx, file, info.Size(), filepath.Base(imagePath))
				if apiErr != nil {
					return retry.RetryableError(apiErr)
				}
				// Store the URL in the schema for the main resource construction
				brandingSettings := d.Get("branding_settings").([]any)
				if len(brandingSettings) > 0 {
					settings := brandingSettings[0].(map[string]any)
					settings["icon_url"] = uploadResponse.URL
					brandingSettingsList := []any{settings}
					if err := d.Set("branding_settings", brandingSettingsList); err != nil {
						return retry.NonRetryableError(fmt.Errorf("failed to set icon_url in schema: %w", err))
					}
				}
				return nil
			})
			if err != nil {
				return diag.FromErr(fmt.Errorf("failed to upload enrollment customization image: %w", err))
			}
		}
	}

	resource, err := constructBaseResource(d)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct enrollment customization: %w", err))
	}

	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
		_, _, apiErr := client.JamfProAPI.EnrollmentCustomizations.UpdateByIDV2(ctx, d.Id(), resource)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to update enrollment customization: %w", err))
	}

	// Handle changes to panes
	if d.HasChange("text_pane") || d.HasChange("ldap_pane") || d.HasChange("sso_pane") {
		// Validate pane combinations
		if err := validatePaneCombinations(d); err != nil {
			return diag.FromErr(err)
		}

		// Get current panes to determine what needs to be added, updated, or removed
		var panesList *enrollment_customization_preview.PanelListResponse
		err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			var apiErr error
			panesList, _, apiErr = client.JamfProAPI.EnrollmentCustomizationPreview.GetAllPanels(ctx, d.Id())
			if apiErr != nil {
				return retry.RetryableError(apiErr)
			}
			return nil
		})

		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to get prestage panes for enrollment customization: %w", err))
		}

		// Create maps of existing panes by type
		existingPanes := mapExistingPanesByType(panesList)

		// Handle each pane type
		if d.HasChange("text_pane") {
			if err := handleTextPaneChanges(ctx, d, client, existingPanes["text"]); err != nil {
				return diag.FromErr(err)
			}
		}

		if d.HasChange("ldap_pane") {
			if err := handleLDAPPaneChanges(ctx, d, client, existingPanes["ldap"]); err != nil {
				return diag.FromErr(err)
			}
		}

		if d.HasChange("sso_pane") {
			if err := handleSSOPaneChanges(ctx, d, client, existingPanes["sso"]); err != nil {
				return diag.FromErr(err)
			}
		}
	}

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// mapExistingPanesByType organizes existing panes by their type
func mapExistingPanesByType(panesList *enrollment_customization_preview.PanelListResponse) map[string]map[int]enrollment_customization_preview.ResourcePanel {
	result := map[string]map[int]enrollment_customization_preview.ResourcePanel{
		"text": make(map[int]enrollment_customization_preview.ResourcePanel),
		"ldap": make(map[int]enrollment_customization_preview.ResourcePanel),
		"sso":  make(map[int]enrollment_customization_preview.ResourcePanel),
	}

	for _, panel := range panesList.Panels {
		if panel.Type == "text" || panel.Type == "ldap" || panel.Type == "sso" {
			result[panel.Type][panel.ID] = panel
		}
	}

	return result
}

// handleTextPaneChanges processes changes to text panes
func handleTextPaneChanges(ctx context.Context, d *schema.ResourceData, client *jamfpro.Client, existingPanes map[int]enrollment_customization_preview.ResourcePanel) error {
	old, new := d.GetChange("text_pane")
	oldPanes := old.([]any)
	newPanes := new.([]any)

	// Process deletions - panes that exist in old but not in new
	for _, oldPane := range oldPanes {
		oldPaneMap := oldPane.(map[string]any)
		if id, ok := oldPaneMap["id"].(int); ok && id > 0 {
			// Check if this pane exists in the current API state
			if _, exists := existingPanes[id]; !exists {
				continue // Skip if not found in API
			}

			// Check if this pane still exists in new config
			found := false
			for _, newPane := range newPanes {
				newPaneMap := newPane.(map[string]any)
				if newID, ok := newPaneMap["id"].(int); ok && newID == id {
					found = true
					break
				}
			}

			// If not found in new config, delete it
			if !found {
				paneIDStr := fmt.Sprintf("%d", id)
				err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					_, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.DeletePanel(ctx, d.Id(), paneIDStr)
					if apiErr != nil {
						return retry.RetryableError(apiErr)
					}
					return nil
				})

				if err != nil {
					return fmt.Errorf("failed to delete text pane %d: %w", id, err)
				}
			}
		}
	}

	// Process additions and updates
	for _, newPane := range newPanes {
		newPaneMap := newPane.(map[string]any)

		textPane, err := constructTextPane(newPaneMap)
		if err != nil {
			return fmt.Errorf("failed to construct text pane: %w", err)
		}

		isUpdate := false
		var paneID int

		if id, ok := newPaneMap["id"].(int); ok && id > 0 {
			paneID = id
			if _, exists := existingPanes[id]; exists {
				isUpdate = true
			}
		}

		if isUpdate {
			paneIDStr := fmt.Sprintf("%d", paneID)
			err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				_, _, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.UpdateTextPanel(ctx, d.Id(), paneIDStr, textPane)
				if apiErr != nil {
					return retry.RetryableError(apiErr)
				}
				return nil
			})

			if err != nil {
				return fmt.Errorf("failed to update text pane %d: %w", paneID, err)
			}
		} else {
			err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				_, _, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.CreateTextPanel(ctx, d.Id(), textPane)
				if apiErr != nil {
					return retry.RetryableError(apiErr)
				}
				return nil
			})

			if err != nil {
				return fmt.Errorf("failed to create text pane: %w", err)
			}
		}
	}

	return nil
}

// handleLDAPPaneChanges processes changes to LDAP panes
func handleLDAPPaneChanges(ctx context.Context, d *schema.ResourceData, client *jamfpro.Client, existingPanes map[int]enrollment_customization_preview.ResourcePanel) error {
	old, new := d.GetChange("ldap_pane")
	oldPanes := old.([]any)
	newPanes := new.([]any)

	// Process deletions - panes that exist in old but not in new
	for _, oldPane := range oldPanes {
		oldPaneMap := oldPane.(map[string]any)
		if id, ok := oldPaneMap["id"].(int); ok && id > 0 {
			// Check if this pane exists in the current API state
			if _, exists := existingPanes[id]; !exists {
				continue // Skip if not found in API
			}

			// Check if this pane still exists in new config
			found := false
			for _, newPane := range newPanes {
				newPaneMap := newPane.(map[string]any)
				if newID, ok := newPaneMap["id"].(int); ok && newID == id {
					found = true
					break
				}
			}

			// If not found in new config, delete it
			if !found {
				paneIDStr := fmt.Sprintf("%d", id)
				err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					_, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.DeletePanel(ctx, d.Id(), paneIDStr)
					if apiErr != nil {
						return retry.RetryableError(apiErr)
					}
					return nil
				})

				if err != nil {
					return fmt.Errorf("failed to delete LDAP pane %d: %w", id, err)
				}
			}
		}
	}

	// Process additions and updates
	for _, newPane := range newPanes {
		newPaneMap := newPane.(map[string]any)

		ldapPane, err := constructLDAPPane(newPaneMap)
		if err != nil {
			return fmt.Errorf("failed to construct LDAP pane: %w", err)
		}

		isUpdate := false
		var paneID int

		if id, ok := newPaneMap["id"].(int); ok && id > 0 {
			paneID = id
			if _, exists := existingPanes[id]; exists {
				isUpdate = true
			}
		}

		if isUpdate {
			paneIDStr := fmt.Sprintf("%d", paneID)
			err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				_, _, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.UpdateLdapPanel(ctx, d.Id(), paneIDStr, ldapPane)
				if apiErr != nil {
					return retry.RetryableError(apiErr)
				}
				return nil
			})

			if err != nil {
				return fmt.Errorf("failed to update LDAP pane %d: %w", paneID, err)
			}
		} else {
			err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				_, _, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.CreateLdapPanel(ctx, d.Id(), ldapPane)
				if apiErr != nil {
					return retry.RetryableError(apiErr)
				}
				return nil
			})

			if err != nil {
				return fmt.Errorf("failed to create LDAP pane: %w", err)
			}
		}
	}

	return nil
}

// handleSSOPaneChanges processes changes to SSO panes
func handleSSOPaneChanges(ctx context.Context, d *schema.ResourceData, client *jamfpro.Client, existingPanes map[int]enrollment_customization_preview.ResourcePanel) error {
	old, new := d.GetChange("sso_pane")
	oldPanes := old.([]any)
	newPanes := new.([]any)

	// Process deletions - panes that exist in old but not in new
	for _, oldPane := range oldPanes {
		oldPaneMap := oldPane.(map[string]any)
		if id, ok := oldPaneMap["id"].(int); ok && id > 0 {
			// Check if this pane exists in the current API state
			if _, exists := existingPanes[id]; !exists {
				continue // Skip if not found in API
			}

			// Check if this pane still exists in new config
			found := false
			for _, newPane := range newPanes {
				newPaneMap := newPane.(map[string]any)
				if newID, ok := newPaneMap["id"].(int); ok && newID == id {
					found = true
					break
				}
			}

			// If not found in new config, delete it
			if !found {
				paneIDStr := fmt.Sprintf("%d", id)
				err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					_, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.DeleteSsoPanel(ctx, d.Id(), paneIDStr)
					if apiErr != nil {
						return retry.RetryableError(apiErr)
					}
					return nil
				})

				if err != nil {
					return fmt.Errorf("failed to delete SSO pane %d: %w", id, err)
				}
			}
		}
	}

	// Process additions and updates
	for _, newPane := range newPanes {
		newPaneMap := newPane.(map[string]any)

		// Build the pane object
		ssoPane, err := constructSSOPane(newPaneMap)
		if err != nil {
			return fmt.Errorf("failed to construct SSO pane: %w", err)
		}

		// Check if this is an update or create
		isUpdate := false
		var paneID int

		if id, ok := newPaneMap["id"].(int); ok && id > 0 {
			paneID = id
			if _, exists := existingPanes[id]; exists {
				isUpdate = true
			}
		}

		if isUpdate {
			// Update existing pane
			paneIDStr := fmt.Sprintf("%d", paneID)
			err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				_, _, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.UpdateSsoPanel(ctx, d.Id(), paneIDStr, ssoPane)
				if apiErr != nil {
					return retry.RetryableError(apiErr)
				}
				return nil
			})

			if err != nil {
				return fmt.Errorf("failed to update SSO pane %d: %w", paneID, err)
			}
		} else {
			// Create new pane
			err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				_, _, apiErr := client.JamfProAPI.EnrollmentCustomizationPreview.CreateSsoPanel(ctx, d.Id(), ssoPane)
				if apiErr != nil {
					return retry.RetryableError(apiErr)
				}
				return nil
			})

			if err != nil {
				return fmt.Errorf("failed to create SSO pane: %w", err)
			}
		}
	}

	return nil
}

// delete is responsible for removing the enrollment customization
func delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		_, apiErr := client.JamfProAPI.EnrollmentCustomizations.DeleteByIDV2(ctx, d.Id())
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to delete enrollment customization: %w", err))
	}

	d.SetId("")
	return diags
}
