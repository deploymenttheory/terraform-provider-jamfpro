package provider

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/http/httpguts"
)

var (
	errDuplicateCustomHeader     = errors.New("custom header names must be unique, ignoring case")
	errBasicProxyHeader          = errors.New("a custom Authorization header requires auth_method oauth2; Jamf basic authentication needs Authorization for its token request")
	errInvalidRequestHeader      = errors.New("invalid custom request header")
	errConflictingRequestHeader  = errors.New("custom header conflicts with managed bearer-token header")
	errInvalidHeaderOrigin       = errors.New("configured request headers require an HTTP or HTTPS base URL")
	errCrossOriginHeaderRedirect = errors.New("cross-origin redirect blocked for configured request headers")
)

const authorizationHeader = "Authorization"

type customHeaderModel struct {
	Name  string `tfsdk:"name"`
	Value string `tfsdk:"value"`
}

// requestHeaderTransport adds the custom headers to every request to the Jamf
// Pro origin, token requests included, and moves the bearer token to tokenHeader.
// go-sdk-jamfpro-v2 can do neither itself: its global headers miss token requests
// and it always sends the token in Authorization.
type requestHeaderTransport struct {
	base        http.RoundTripper
	origin      *url.URL
	headers     http.Header
	tokenHeader string
}

// newRequestHeaderTransport returns nil when the settings need no header changes.
func newRequestHeaderTransport(headers []customHeaderModel, tokenHeader, authMethod, baseURL string) (http.RoundTripper, error) {
	if tokenHeader == "" {
		tokenHeader = authorizationHeader
	}
	if !httpguts.ValidHeaderFieldName(tokenHeader) {
		return nil, fmt.Errorf("%w: bearer-token header name", errInvalidRequestHeader)
	}
	tokenHeader = http.CanonicalHeaderKey(tokenHeader)

	custom := make(http.Header, len(headers))
	for _, header := range headers {
		if !httpguts.ValidHeaderFieldName(header.Name) || !httpguts.ValidHeaderFieldValue(header.Value) {
			return nil, errInvalidRequestHeader
		}
		name := http.CanonicalHeaderKey(header.Name)
		if _, exists := custom[name]; exists {
			return nil, fmt.Errorf("%w: %s", errDuplicateCustomHeader, name)
		}
		if authMethod == "basic" && name == authorizationHeader {
			return nil, errBasicProxyHeader
		}
		if name == tokenHeader {
			return nil, fmt.Errorf("%w: %s", errConflictingRequestHeader, name)
		}
		custom.Set(name, header.Value)
	}
	if len(custom) == 0 && tokenHeader == authorizationHeader {
		return nil, nil //nolint:nilnil // No transport means the SDK keeps its own.
	}

	origin, err := url.Parse(baseURL)
	if err != nil || origin.Host == "" || (origin.Scheme != "http" && origin.Scheme != "https") {
		return nil, errInvalidHeaderOrigin
	}
	return &requestHeaderTransport{base: http.DefaultTransport, origin: origin, headers: custom, tokenHeader: tokenHeader}, nil
}

// RoundTrip implements http.RoundTripper.
func (t *requestHeaderTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if !strings.EqualFold(t.origin.Scheme, req.URL.Scheme) || !strings.EqualFold(t.origin.Host, req.URL.Host) {
		// net/http sets Response only on a request that follows a redirect.
		if req.Response != nil {
			return nil, errCrossOriginHeaderRedirect
		}
		return t.base.RoundTrip(req) //nolint:wrapcheck // Passed through unchanged.
	}

	request := req.Clone(req.Context())
	scheme, _, _ := strings.Cut(request.Header.Get(authorizationHeader), " ")
	if t.tokenHeader != authorizationHeader && strings.EqualFold(scheme, "Bearer") {
		request.Header.Set(t.tokenHeader, request.Header.Get(authorizationHeader))
		request.Header.Del(authorizationHeader)
		// net/http skips the base URL's own credentials when Authorization is
		// already set, so restore them once the token has moved.
		if request.URL.User != nil {
			password, _ := request.URL.User.Password()
			request.SetBasicAuth(request.URL.User.Username(), password)
		}
	}
	for name, values := range t.headers {
		request.Header[name] = append([]string(nil), values...)
	}
	return t.base.RoundTrip(request) //nolint:wrapcheck // net/http wraps transport errors in *url.Error.
}
