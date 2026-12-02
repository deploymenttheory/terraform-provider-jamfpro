package provider

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

var (
	errDuplicateCustomHeader = errors.New("custom header names must be unique, ignoring case")
	errBasicProxyHeader      = errors.New("a custom Authorization header requires auth_method oauth2; Jamf basic authentication needs Authorization for its token request")
	errUnsupportedBySDK      = errors.New("not supported by go-sdk-jamfpro-v2 yet")
)

type customHeaderModel struct {
	Name  string `tfsdk:"name"`
	Value string `tfsdk:"value"`
}

// unsupportedConfig rejects settings the new SDK cannot honour.
//
// TODO(sdk-v2): go-sdk-jamfpro-v2 v0.18.0 has no platform gateway OAuth, always
// sends the bearer token in Authorization, and has no custom cookies.
func unsupportedConfig(authProvider, tokenHeader string, customCookies int) error {
	switch {
	case authProvider == "platform":
		return fmt.Errorf("auth_provider 'platform': %w", errUnsupportedBySDK)
	case tokenHeader != "" && !strings.EqualFold(tokenHeader, "Authorization"):
		return fmt.Errorf("bearer_token_header: %w", errUnsupportedBySDK)
	case customCookies > 0:
		return fmt.Errorf("custom_cookies: %w", errUnsupportedBySDK)
	}
	return nil
}

func requestHeaderConfig(headers []customHeaderModel, authMethod string) (map[string]string, error) {
	result := make(map[string]string, len(headers))
	for _, header := range headers {
		name := http.CanonicalHeaderKey(header.Name)
		if _, exists := result[name]; exists {
			return nil, fmt.Errorf("%w: %s", errDuplicateCustomHeader, name)
		}
		if authMethod == "basic" && strings.EqualFold(name, "Authorization") {
			return nil, errBasicProxyHeader
		}
		result[name] = header.Value
	}
	return result, nil
}
