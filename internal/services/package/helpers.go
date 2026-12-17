// packages_helpers.go
package packages

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// verifyPackageUpload attempts to verify a package upload by comparing SHA3-512 hashes.
// The function will:
// 1. Continuously retry while the server hash is empty
// 2. Once a hash value is present, verify it against the expected hash
// 3. If deleteOnFailure is true and verification fails, attempt to delete the package
//
// If refreshInventory is true, each retry iteration will call RefreshCloudDistributionPointInventoryV1
// to trigger JCDS hash recomputation. This is needed for updates where an existing file is replaced,
// but not for creates where JCDS processes the file automatically.
func verifyPackageUpload(ctx context.Context, client *jamfpro.Client, packageID string, fileName string, expectedHash string, timeout time.Duration, deleteOnFailure bool, refreshInventory bool) error {
	err := retry.RetryContext(ctx, timeout, func() *retry.RetryError {
		if refreshInventory {
			time.Sleep(5 * time.Second)
			if _, err := client.JamfProAPI.CloudDistributionPoint.RefreshInventoryV1(ctx, fileName); err != nil {
				log.Printf("[WARN] Failed to refresh JCDS inventory for %s during verification: %v", fileName, err)
			}
		}

		uploadedPackage, _, err := client.JamfProAPI.Packages.GetByIDV1(ctx, packageID)
		if err != nil {
			return retry.RetryableError(fmt.Errorf("failed to verify uploaded package: %w", err))
		}

		if uploadedPackage.HashValue == "" {
			return retry.RetryableError(fmt.Errorf("%w: waiting for package hash calculation to complete", errors.ErrNotReady))
		}

		if uploadedPackage.HashType != "SHA3_512" || uploadedPackage.HashValue != expectedHash {
			return retry.RetryableError(fmt.Errorf("%w: package hash verification pending: expected=%s, got=%s (type: %s)", errors.ErrNotReady,
				expectedHash, uploadedPackage.HashValue, uploadedPackage.HashType))
		}

		log.Printf("[INFO] Package %s SHA3-512 verification successful with hash: %s",
			fileName, uploadedPackage.HashValue)
		return nil
	})

	if err != nil {
		if deleteOnFailure {
			cleanupErr := retry.RetryContext(ctx, timeout, func() *retry.RetryError {
				if packageID == "" {
					return nil
				}

				if _, err := client.JamfProAPI.Packages.DeleteByIDV1(ctx, packageID); err != nil {
					return retry.RetryableError(fmt.Errorf("failed to clean up package %s: %w", packageID, err))
				}

				log.Printf("[INFO] Successfully cleaned up package %s after verification failure", packageID)
				return nil
			})

			if cleanupErr != nil {
				log.Printf("[WARN] Failed to clean up package %s after verification failure: %v", packageID, cleanupErr)
			}
		}

		return fmt.Errorf("failed to verify package upload: %w", err)
	}

	return nil
}

// calculateSHA256 returns the hex SHA-256 of the file, as the old SDK's CalculateSHA256 did.
func calculateSHA256(filePath string) (string, error) {
	// #nosec G304 -- the path is the package file named in the user's Terraform configuration.
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file for SHA-256 calculation: %w", err)
	}
	// The file is only read, so a failed close loses nothing.
	defer func() { _ = file.Close() }()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("failed to calculate SHA-256: %w", err)
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}
