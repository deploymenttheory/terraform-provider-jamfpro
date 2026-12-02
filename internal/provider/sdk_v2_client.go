package provider

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/deploymenttheory/go-api-http-client/httpclient"
	jamfprov2 "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"go.uber.org/zap"
)

var errUnsupportedBySDK = errors.New("not supported by go-sdk-jamfpro-v2")

// newSDKv2Client builds the go-sdk-jamfpro-v2 client from the provider settings.
// NewClient fetches a token, so this calls Jamf.
//
// TODO(sdk-v2): go-sdk-jamfpro-v2 v0.18.0 has no platform gateway OAuth, always
// sends the bearer token in Authorization, and has no custom cookies.
func newSDKv2Client(auth *jamfprov2.AuthConfig, authProvider string, headers httpclient.RequestHeaderConfig, customCookies int, logger *zap.Logger, requestDelay time.Duration) (*jamfprov2.Client, error) {
	switch {
	case authProvider == "platform":
		return nil, fmt.Errorf("auth_provider 'platform': %w", errUnsupportedBySDK)
	case headers.BearerTokenHeader != "" && !strings.EqualFold(headers.BearerTokenHeader, "Authorization"):
		return nil, fmt.Errorf("bearer_token_header: %w", errUnsupportedBySDK)
	case customCookies > 0:
		return nil, fmt.Errorf("custom_cookies: %w", errUnsupportedBySDK)
	}
	return jamfprov2.NewClient(auth,
		jamfprov2.WithLogger(logger),
		jamfprov2.WithGlobalHeaders(headers.CustomHeaders),
		jamfprov2.WithMandatoryRequestDelay(requestDelay),
	)
}
