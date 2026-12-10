// packages_crud.go
package packages

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/packages"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/crypto"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/files"
	crud "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/sdkv2_crud"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// A separate, shorter timeout for the metadata call which does not have a large payload
const PackagesMetaTimeout time.Duration = 10 * time.Minute

// create handles the creation of a Jamf Pro package resource:
// 1. Constructs the attribute data using the provided Terraform configuration.
// 2. Calculates initial SHA3-512 hash of the package file.
// 3. Calculates the MD5 hash of the package file.
// 4. Creates the package metadata in Jamf Pro, then updates it with the fields the create request cannot carry.
// 5. Uploads the package file to the Jamf Pro server.
// 6. Verifies the uploaded package hash matches the initial hash.
// 7. If verification fails, deletes the package from Jamf Pro.
// 8. If verification succeeds, sets the package ID in Terraform state.
// 8. Performs cleanup of downloaded package if it was from an HTTP(s) source.
// 9. Reads the created package to ensure the Terraform state is up-to-date.
func create(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics
	var packageID string

	resource, localFilePath, err := construct(d)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct Jamf Pro Package: %w", err))
	}

	if localFilePath != "" {
		initialHash, err := crypto.CalculateSHA3_512(localFilePath)
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to calculate SHA3-512: %w", err))
		}
		resource.SHA3512 = initialHash
		resource.HashType = "SHA3_512"
		resource.HashValue = initialHash

		sha256Hash, err := calculateSHA256(localFilePath)
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to calculate SHA-256: %w", err))
		}
		resource.SHA256 = sha256Hash

		md5Hash, err := crypto.CalculateMD5(localFilePath)
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to calculate MD5: %w", err))
		}
		resource.MD5 = md5Hash
	}

	// Meta
	err = retry.RetryContext(ctx, PackagesMetaTimeout, func() *retry.RetryError {
		creationResponse, _, err := client.JamfProAPI.Packages.CreateV1(ctx, &packages.RequestPackage{
			PackageName:          resource.PackageName,
			FileName:             resource.FileName,
			CategoryID:           resource.CategoryID,
			Info:                 resource.Info,
			Notes:                resource.Notes,
			Priority:             resource.Priority,
			MD5:                  resource.MD5,
			SHA256:               resource.SHA256,
			SHA3512:              resource.SHA3512,
			OSRequirements:       resource.OSRequirements,
			FillUserTemplate:     resource.FillUserTemplate,
			FillExistingUsers:    resource.FillExistingUsers,
			RebootRequired:       resource.RebootRequired,
			OSInstall:            resource.OSInstall,
			SuppressUpdates:      resource.SuppressUpdates,
			SuppressFromDock:     resource.SuppressFromDock,
			SuppressEula:         resource.SuppressEula,
			SuppressRegistration: resource.SuppressRegistration,
		})

		if err != nil {
			return retry.RetryableError(fmt.Errorf("failed to create package metadata in Jamf Pro: %w", err))
		}

		packageID = creationResponse.ID

		log.Printf("[INFO] Jamf Pro package metadata created successfully with package ID: %s", packageID)

		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to make the metadata, exiting: %w", err))
	}

	// packages.RequestPackage carries only some of the fields the API takes on
	// create (no swu, serial_number, manifest, hash_type and others), so the
	// rest are set with an update before the file goes up.
	err = retry.RetryContext(ctx, PackagesMetaTimeout, func() *retry.RetryError {
		if _, _, err := client.JamfProAPI.Packages.UpdateByIDV1(ctx, packageID, resource); err != nil {
			return retry.RetryableError(fmt.Errorf("failed to set remaining package metadata in Jamf Pro: %w", err))
		}
		return nil
	})

	if err != nil {
		// Cleans up the metadata so the next run doesn't hit an error trying to remake it, duplicate names are not allowed
		if _, cleanupErr := client.JamfProAPI.Packages.DeleteByIDV1(ctx, packageID); cleanupErr != nil {
			return diag.FromErr(fmt.Errorf("failed to set package metadata: %w and failed to delete metadata: %w", err, cleanupErr))
		}
		return diag.FromErr(fmt.Errorf("failed to set metadata for Jamf Pro Package '%s': %w", resource.PackageName, err))
	}

	// Package file upload (skipped for metadata-only packages)
	if localFilePath != "" {
		// shortcut: timeout is client-wide while an upload runs, move to a per-request timeout when the SDK has one
		httpClient := client.GetTransport().GetHTTPClient()
		previousTimeout := httpClient.Timeout()
		httpClient.SetTimeout(d.Timeout(schema.TimeoutCreate))
		defer httpClient.SetTimeout(previousTimeout)

		err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
			_, _, err = client.JamfProAPI.Packages.UploadV1(ctx, packageID, localFilePath)

			if err != nil {
				log.Printf("[ERROR] Failed to upload package file '%s': %v", resource.FileName, err)
				return retry.NonRetryableError(fmt.Errorf("failed to upload package file: %w", err))
			}

			log.Printf("[INFO] Package %s file uploaded successfully", resource.FileName)

			return nil
		})

		if err != nil {
			// Cleans up the metadata so the next run doesn't hit an error trying to remake it, duplicate names are not allowed
			_, cleanupErr := client.JamfProAPI.Packages.DeleteByIDV1(ctx, packageID)

			if cleanupErr != nil {
				return diag.FromErr(fmt.Errorf("failed to upload package: %w and failed to delete metadata: %w", err, cleanupErr))
			}
			return diag.FromErr(fmt.Errorf("failed to upload Jamf Pro Package '%s': %w", resource.PackageName, err))
		}

		if err := verifyPackageUpload(ctx, client, packageID, resource.FileName, resource.SHA3512,
			d.Timeout(schema.TimeoutCreate), true, false); err != nil {
			return diag.FromErr(fmt.Errorf("failed to verify Jamf Pro Package '%s': %w", resource.PackageName, err))
		}

		files.CleanupDownloadedPackage(d.Get("package_file_source").(string), localFilePath)
	}

	d.SetId(packageID)

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// read is responsible for reading the current state of a Jamf Pro Site Resource from the remote system.
func read(ctx context.Context, d *schema.ResourceData, meta any, cleanup bool) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	resourceID := d.Id()
	var diags diag.Diagnostics

	var response *packages.ResourcePackage

	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		response, _, apiErr = client.JamfProAPI.Packages.GetByIDV1(ctx, resourceID)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return append(diags, errors.HandleResourceNotFoundError(err, d, cleanup)...)
	}

	return append(diags, updateState(d, response)...)
}

// readWithCleanup reads the resource with cleanup enabled
func readWithCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, true)
}

// readNoCleanup reads the resource with cleanup disabled
func readNoCleanup(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return read(ctx, d, meta, false)
}

// update handles the updating of a Jamf Pro package resource:
//  1. Constructs the updated attribute data from the Terraform configuration.
//  2. If the file has changed, calculates SHA3-512, SHA-256, and MD5 hashes of the new package file.
//  3. If the file was changed, uploads the new package file to JCDS.
//  4. Updates the package metadata in Jamf Pro (with new hashes if file changed).
//  5. Refreshes the JCDS inventory for the package file to trigger reprocessing.
//  6. Verifies the uploaded package hash matches the expected hash.
//  7. Performs cleanup of downloaded package if it was from an HTTP(s) source.
//  8. Reads the updated package to ensure the Terraform state is up-to-date.
func update(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics
	resourceID := d.Id()

	resource, localFilePath, err := construct(d)
	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct Jamf Pro Package for update: %w", err))
	}

	// Check if this is a file-related update or metadata-only update
	fileChanged := localFilePath != "" && (d.HasChange("package_file_source") || d.HasChange("hash_value") || d.HasChange("package_file_source_checksum"))

	// Compute new hashes if file changed
	if fileChanged {
		newSHA3512, err := crypto.CalculateSHA3_512(localFilePath)
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to calculate SHA3-512 hash for %s: %w", localFilePath, err))
		}
		resource.SHA3512 = newSHA3512
		resource.HashType = "SHA3_512"
		resource.HashValue = newSHA3512

		newSHA256, err := calculateSHA256(localFilePath)
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to calculate SHA-256: %w", err))
		}
		resource.SHA256 = newSHA256

		newMD5, err := crypto.CalculateMD5(localFilePath)
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to calculate MD5: %w", err))
		}
		resource.MD5 = newMD5
	}

	// Metadata PUT — sends new hashes and any other metadata changes
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
		_, _, err := client.JamfProAPI.Packages.UpdateByIDV1(ctx, resourceID, resource)
		if err != nil {
			return retry.RetryableError(fmt.Errorf("failed to update package metadata: %w", err))
		}
		log.Printf("[INFO] Package metadata updated successfully")
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to update Jamf Pro Package metadata '%s' (ID: %s): %w",
			resource.PackageName, resourceID, err))
	}

	// Upload package file
	if fileChanged {
		// shortcut: timeout is client-wide while an upload runs, move to a per-request timeout when the SDK has one
		httpClient := client.GetTransport().GetHTTPClient()
		previousTimeout := httpClient.Timeout()
		httpClient.SetTimeout(d.Timeout(schema.TimeoutUpdate))
		defer httpClient.SetTimeout(previousTimeout)

		err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			_, _, err := client.JamfProAPI.Packages.UploadV1(ctx, resourceID, localFilePath)
			if err != nil {
				return retry.RetryableError(fmt.Errorf("failed to upload package file: %w", err))
			}
			log.Printf("[INFO] Package file uploaded successfully")
			return nil
		})

		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to upload Jamf Pro Package '%s': %w", resource.PackageName, err))
		}
	}

	// Verify upload (refresh is called inside the verify retry loop)
	if fileChanged {
		if err := verifyPackageUpload(ctx, client, resourceID, resource.FileName, resource.SHA3512,
			d.Timeout(schema.TimeoutUpdate), false, true); err != nil {
			return diag.FromErr(fmt.Errorf("failed to verify updated package file: %w", err))
		}

		files.CleanupDownloadedPackage(d.Get("package_file_source").(string), localFilePath)
	}

	return append(diags, readNoCleanup(ctx, d, meta)...)
}

// delete is responsible for deleting a Jamf Pro Package.
func delete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	return crud.DeleteV2(
		ctx,
		d,
		meta,
		meta.(*clients.Clients).V2.JamfProAPI.Packages.DeleteByIDV1,
	)
}
