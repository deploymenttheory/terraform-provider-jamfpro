package provider

import (
	"fmt"
	"net/http"
	"time"

	jamfprov2 "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"go.uber.org/zap"
)

// newClient builds the Jamf Pro client from the provider settings. NewClient
// fetches a token, so this calls Jamf. A nil transport keeps the SDK's own.
func newClient(auth *jamfprov2.AuthConfig, transport http.RoundTripper, cookies []*http.Cookie, logger *zap.Logger, requestDelay time.Duration) (*jamfprov2.Client, error) {
	client, err := jamfprov2.NewClient(auth,
		jamfprov2.WithLogger(logger),
		jamfprov2.WithTransport(transport),
		jamfprov2.WithCustomCookies(cookies...),
		jamfprov2.WithMandatoryRequestDelay(requestDelay),
		// The SDK must not retry: the resources do it, until their timeout runs out.
		jamfprov2.WithRetryCount(-1),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create the client: %w", err)
	}
	return client, nil
}
