package provider

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/deploymenttheory/go-api-http-client/httpclient"
	jamfprov2 "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"go.uber.org/zap"
)

var errUnsupportedBySDK = errors.New("not supported by go-sdk-jamfpro-v2")

// newSDKv2Client builds the go-sdk-jamfpro-v2 client from the provider settings.
// It is given the old client's cookies, so with the load balancer lock on both
// clients talk to the same Jamf Pro node. NewClient fetches a token, so this
// calls Jamf.
//
// TODO(sdk-v2): go-sdk-jamfpro-v2 always sends the bearer token in Authorization.
func newSDKv2Client(auth *jamfprov2.AuthConfig, headers httpclient.RequestHeaderConfig, cookies []*http.Cookie, logger *zap.Logger, requestDelay time.Duration) (*jamfprov2.Client, error) {
	if headers.BearerTokenHeader != "" && !strings.EqualFold(headers.BearerTokenHeader, "Authorization") {
		return nil, fmt.Errorf("bearer_token_header: %w", errUnsupportedBySDK)
	}
	client, err := jamfprov2.NewClient(auth,
		jamfprov2.WithLogger(logger),
		jamfprov2.WithGlobalHeaders(headers.CustomHeaders),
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
