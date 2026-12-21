package user_initiated_enrollment_settings

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
)

// getLanguageCodesMap fetches language codes from the Jamf Pro API
// processes each language code adds lowercase version for case-insensitive matching
// and creates a map of language names to their codes
func getLanguageCodesMap(ctx context.Context, client *jamfpro.Client) (map[string]string, error) {
	languageCodes, _, err := client.JamfProAPI.Enrollment.ListLanguageCodesV3(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch language codes from Jamf Pro API: %w", err)
	}

	codeMap := make(map[string]string)

	for _, code := range languageCodes {
		if code.Name != "" && code.Value != "" {
			codeMap[strings.ToLower(strings.TrimSpace(code.Name))] = code.Value
		}
	}

	log.Printf("[DEBUG] Loaded %d language codes from Jamf Pro API", len(languageCodes))
	return codeMap, nil
}
