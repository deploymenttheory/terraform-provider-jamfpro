package access_management_settings

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/deploymenttheory/go-api-http-client/httpclient"
	"github.com/deploymenttheory/go-api-sdk-jamfpro/sdk/jamfpro"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// forbiddenIntegration sends every request, unauthenticated, to a local test server.
type forbiddenIntegration struct{ baseURL string }

func (i forbiddenIntegration) GetFQDN() string                     { return i.baseURL }
func (i forbiddenIntegration) ConstructURL(endpoint string) string { return i.baseURL + endpoint }
func (forbiddenIntegration) GetAuthMethodDescriptor() string       { return "test" }
func (forbiddenIntegration) CheckRefreshToken() error              { return nil }
func (forbiddenIntegration) PrepRequestParamsAndAuth(*http.Request) error {
	return nil
}
func (forbiddenIntegration) PrepRequestBody(any, string, string) ([]byte, error) {
	return nil, nil
}
func (forbiddenIntegration) MarshalMultipartRequest(map[string]string, map[string]string) ([]byte, string, error) {
	return nil, "", nil
}
func (forbiddenIntegration) GetSessionCookies() ([]*http.Cookie, error) { return nil, nil }

func TestReadReturnsAPIErrorInsteadOfPanicking(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"httpStatus":403,"errors":[{"code":"INVALID_PRIVILEGE","description":"Forbidden"}]}`))
	}))
	defer server.Close()

	config := httpclient.ClientConfig{
		Integration:           forbiddenIntegration{baseURL: server.URL},
		Sugar:                 zap.NewNop().Sugar(),
		HideSensitiveData:     true,
		MaxRetryAttempts:      1,
		MaxConcurrentRequests: 1,
		Timeout:               5 * time.Second,
		TotalRetryDuration:    5 * time.Second,
	}
	httpClient, err := config.Build()
	require.NoError(t, err)
	client := &jamfpro.Client{HTTP: httpClient}

	d := schema.TestResourceDataRaw(t, ResourceAccessManagementSettings().Schema, map[string]any{})

	// read retries API errors until its context ends; keep the test short.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	diags := func() diag.Diagnostics {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("read panicked on an API error: %v", r)
			}
		}()
		return read(ctx, d, client)
	}()

	require.True(t, diags.HasError(), "read must return the API error as a diagnostic")
}
