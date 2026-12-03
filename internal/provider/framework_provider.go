package provider

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/deploymenttheory/go-api-http-client-integrations/jamf/jamfprointegration"
	"github.com/deploymenttheory/go-api-http-client/httpclient"
	"github.com/deploymenttheory/go-api-sdk-jamfpro/sdk/jamfpro"
	jamfprov2 "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"go.uber.org/zap"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ provider.Provider = &frameworkProvider{}
)

// frameworkProvider defines the provider implementation for Framework-based resources.
type frameworkProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// FrameworkProvider is a helper function to simplify provider setup.
func FrameworkProvider(version string) func() provider.Provider {
	return func() provider.Provider {
		return &frameworkProvider{
			version: version,
		}
	}
}

func (p *frameworkProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "jamfpro"
	resp.Version = p.version
}

func (p *frameworkProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"jamfpro_instance_fqdn": schema.StringAttribute{
				Optional:    true,
				Description: "The Jamf Pro FQDN (fully qualified domain name). Required when auth_provider is 'direct'. Example: https://mycompany.jamfcloud.com",
			},
			"bearer_token_header": schema.StringAttribute{
				Optional:    true,
				Description: "HTTP header used for the automatically refreshed Jamf bearer token. Defaults to Authorization. Set a custom header name when a reverse proxy requires Basic credentials in Authorization. Can also be set with JAMFPRO_BEARER_TOKEN_HEADER.",
			},
			"auth_method": schema.StringAttribute{
				Optional:    true,
				Description: "The authentication mechanism. Options are 'basic' for username/password or 'oauth2' for client credentials.",
				Validators: []validator.String{
					stringvalidator.OneOf("basic", "oauth2"),
				},
			},
			"auth_provider": schema.StringAttribute{
				Optional:    true,
				Description: "The authentication provider. 'direct' authenticates against the Jamf Pro instance directly. 'platform' authenticates via the Jamf Platform gateway. Defaults to 'direct'.",
				Validators: []validator.String{
					stringvalidator.OneOf("direct", "platform"),
				},
			},
			"client_id": schema.StringAttribute{
				Optional:    true,
				Description: "The client ID for OAuth2 authentication.",
			},
			"client_secret": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The client secret for OAuth2 authentication.",
			},
			"basic_auth_username": schema.StringAttribute{
				Optional:    true,
				Description: "The Jamf Pro username used for authentication when auth_method is 'basic'.",
			},
			"basic_auth_password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The Jamf Pro password used for authentication when auth_method is 'basic'.",
			},
			"platform_base_url": schema.StringAttribute{
				Optional:    true,
				Description: "The Jamf Platform gateway base URL. Required when auth_provider is 'platform'. Example: https://us.apigw.jamf.com",
			},
			"platform_tenant_id": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The Jamf Platform gateway tenant identifier (UUID). Required when auth_provider is 'platform'.",
			},
			"enable_client_sdk_logs": schema.BoolAttribute{
				Optional:    true,
				Description: "Debug option to propagate logs from the SDK and HttpClient",
			},
			"client_sdk_log_export_path": schema.StringAttribute{
				Optional:    true,
				Description: "Specify the path to export http client logs to.",
			},
			"hide_sensitive_data": schema.BoolAttribute{
				Optional:    true,
				Description: "Define whether sensitive fields should be hidden in logs. Default to hiding sensitive data in logs",
			},
			"jamfpro_load_balancer_lock": schema.BoolAttribute{
				Optional:    true,
				Description: "Programatically determines all available web app members in the load balancer and locks all instances of httpclient to the app for faster executions. \nTEMP SOLUTION UNTIL JAMF PROVIDES SOLUTION",
			},
			"token_refresh_buffer_period_seconds": schema.Int64Attribute{
				Optional:    true,
				Description: "The buffer period in seconds for token refresh.",
			},
			"mandatory_request_delay_milliseconds": schema.Int64Attribute{
				Optional:    true,
				Description: "A mandatory delay after each request before returning to reduce high volume of requests in a short time",
			},
		},
		Blocks: map[string]schema.Block{
			"custom_headers": schema.ListNestedBlock{
				Description: "Additional HTTP headers sent to the configured Jamf Pro or gateway origin for token requests and API calls. Use this for reverse-proxy authentication or routing headers. Header values are sensitive. Cross-origin redirects are blocked when custom headers are configured.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"name":  schema.StringAttribute{Required: true, Description: "Name of the HTTP header, for example Authorization or X-Company-Id. Header names must be unique, ignoring case."},
						"value": schema.StringAttribute{Required: true, Sensitive: true, Description: "Value of the HTTP header. May contain proxy credentials or API keys and is treated as sensitive."},
					},
				},
			},
			"custom_cookies": schema.ListNestedBlock{
				Description: "Persistent custom cookies used by HTTP Client in all requests.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "cookie key",
						},
						"value": schema.StringAttribute{
							Required:    true,
							Description: "cookie value",
						},
					},
				},
			},
		},
	}
}

func (p *frameworkProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Read configuration from the request
	var config frameworkProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get values with environment variable fallbacks
	instanceFQDN := strings.TrimRight(getStringValueWithEnvFallback(config.InstanceFQDN, "JAMFPRO_INSTANCE_FQDN"), "/")
	authMethod := getStringValueWithEnvFallback(config.AuthMethod, "JAMFPRO_AUTH_METHOD")
	authProvider := getStringValueWithEnvFallback(config.AuthProvider, "JAMFPRO_AUTH_PROVIDER")
	clientID := getStringValueWithEnvFallback(config.ClientID, "JAMFPRO_CLIENT_ID")
	clientSecret := getStringValueWithEnvFallback(config.ClientSecret, "JAMFPRO_CLIENT_SECRET")
	basicUsername := getStringValueWithEnvFallback(config.BasicAuthUsername, "JAMFPRO_BASIC_USERNAME")
	basicPassword := getStringValueWithEnvFallback(config.BasicAuthPassword, "JAMFPRO_BASIC_PASSWORD")
	platformBaseURL := strings.TrimRight(getStringValueWithEnvFallback(config.PlatformBaseURL, "JAMFPRO_PLATFORM_BASE_URL"), "/")
	platformTenantID := getStringValueWithEnvFallback(config.PlatformTenantID, "JAMFPRO_PLATFORM_TENANT_ID")

	// Default auth_provider to "direct" if not set
	if authProvider == "" {
		authProvider = "direct"
	}

	if authMethod == "" {
		resp.Diagnostics.AddError(
			"Error getting auth method",
			"auth_method must be provided either as an environment variable (JAMFPRO_AUTH_METHOD) or in the Terraform configuration",
		)
		return
	}

	// Validate auth method
	if authMethod != "basic" && authMethod != "oauth2" {
		resp.Diagnostics.AddError(
			"Invalid auth method supplied",
			"auth_method must be 'basic' or 'oauth2'",
		)
		return
	}

	// Validate auth provider
	if authProvider != "direct" && authProvider != "platform" {
		resp.Diagnostics.AddError(
			"Invalid auth provider supplied",
			"auth_provider must be 'direct' or 'platform'",
		)
		return
	}

	// Platform provider only supports oauth2
	if authProvider == "platform" && authMethod != "oauth2" {
		resp.Diagnostics.AddError(
			"Invalid auth configuration",
			"auth_provider 'platform' requires auth_method 'oauth2'. Basic authentication is not supported via the Jamf Platform gateway.",
		)
		return
	}

	// Validate required fields based on auth_provider and auth_method
	switch authProvider {
	case "platform":
		if platformBaseURL == "" {
			resp.Diagnostics.AddError(
				"Error getting platform base URL",
				"platform_base_url must be provided either as an environment variable (JAMFPRO_PLATFORM_BASE_URL) or in the Terraform configuration when auth_provider is 'platform'",
			)
		}
		if clientID == "" {
			resp.Diagnostics.AddError(
				"Error getting client ID",
				"client_id must be provided either as an environment variable (JAMFPRO_CLIENT_ID) or in the Terraform configuration when auth_provider is 'platform'",
			)
		}
		if clientSecret == "" {
			resp.Diagnostics.AddError(
				"Error getting client secret",
				"client_secret must be provided either as an environment variable (JAMFPRO_CLIENT_SECRET) or in the Terraform configuration when auth_provider is 'platform'",
			)
		}
		if platformTenantID == "" {
			resp.Diagnostics.AddError(
				"Error getting platform tenant ID",
				"platform_tenant_id must be provided either as an environment variable (JAMFPRO_PLATFORM_TENANT_ID) or in the Terraform configuration when auth_provider is 'platform'",
			)
		}
	case "direct":
		if instanceFQDN == "" {
			resp.Diagnostics.AddError(
				"Error getting instance FQDN",
				"jamfpro_instance_fqdn must be provided either as an environment variable (JAMFPRO_INSTANCE_FQDN) or in the Terraform configuration when auth_provider is 'direct'",
			)
		}
		switch authMethod {
		case "oauth2":
			if clientID == "" {
				resp.Diagnostics.AddError(
					"Error getting client ID",
					"client_id must be provided either as an environment variable (JAMFPRO_CLIENT_ID) or in the Terraform configuration when using oauth2 auth method",
				)
			}
			if clientSecret == "" {
				resp.Diagnostics.AddError(
					"Error getting client secret",
					"client_secret must be provided either as an environment variable (JAMFPRO_CLIENT_SECRET) or in the Terraform configuration when using oauth2 auth method",
				)
			}
		case "basic":
			if basicUsername == "" {
				resp.Diagnostics.AddError(
					"Error getting basic auth username",
					"basic_auth_username must be provided either as an environment variable (JAMFPRO_BASIC_USERNAME) or in the Terraform configuration when using basic auth method",
				)
			}
			if basicPassword == "" {
				resp.Diagnostics.AddError(
					"Error getting basic auth password",
					"basic_auth_password must be provided either as an environment variable (JAMFPRO_BASIC_PASSWORD) or in the Terraform configuration when using basic auth method",
				)
			}
		}
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Get configuration values with proper defaults
	enableClientSDKLogs := getBoolWithDefault(config.EnableClientSDKLogs, false)
	clientSDKLogExportPath := getStringWithDefault(config.ClientSDKLogExportPath, "")
	hideSensitiveData := getBoolWithDefault(config.HideSensitiveData, true)
	loadBalancerLock := getBoolWithDefault(config.LoadBalancerLock, false)
	tokenRefreshBuffer := time.Duration(getInt64WithDefault(config.TokenRefreshBufferPeriodSeconds, 300)) * time.Second
	mandatoryRequestDelay := time.Duration(getInt64WithDefault(config.MandatoryRequestDelayMilliseconds, 100)) * time.Millisecond

	// Create logger configuration - matching SDKv2 provider
	var sugaredLogger *zap.SugaredLogger
	if enableClientSDKLogs {
		var logger *zap.Logger
		var err error

		if clientSDKLogExportPath != "" {
			// Create file logger if path specified
			config := zap.NewProductionConfig()
			config.OutputPaths = []string{clientSDKLogExportPath}
			config.ErrorOutputPaths = []string{clientSDKLogExportPath}
			logger, err = config.Build()
		} else {
			// Use development logger for console output
			logger, err = zap.NewDevelopment()
		}

		if err != nil {
			resp.Diagnostics.AddError(
				"Error creating logger",
				fmt.Sprintf("Unable to create logger: %s", err),
			)
			return
		}

		sugaredLogger = logger.Sugar()
	} else {
		// Create no-op logger
		logger := zap.NewNop()
		sugaredLogger = logger.Sugar()
	}

	var headers []customHeaderModel
	if !config.CustomHeaders.IsNull() {
		resp.Diagnostics.Append(config.CustomHeaders.ElementsAs(ctx, &headers, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	headerConfig, err := requestHeaderConfig(headers, getStringValueWithEnvFallback(config.BearerTokenHeader, "JAMFPRO_BEARER_TOKEN_HEADER"), authMethod)
	if err != nil {
		resp.Diagnostics.AddError("Invalid request header configuration", err.Error())
		return
	}
	baseURL := instanceFQDN
	if authProvider == "platform" {
		baseURL = platformBaseURL
	}
	// Token bootstrap and SDK requests must use the same library-owned header policy.
	bootstrapClient, err := headerConfig.HTTPClient(http.Client{Timeout: 60 * time.Second}, baseURL)
	if err != nil {
		resp.Diagnostics.AddError("Invalid request header configuration", err.Error())
		return
	}
	var jamfIntegration *jamfprointegration.Integration

	switch authProvider {
	case "platform":
		jamfIntegration, err = jamfprointegration.BuildWithPlatformGatewayOAuth(
			platformBaseURL,
			sugaredLogger,
			tokenRefreshBuffer,
			clientID,
			clientSecret,
			platformTenantID,
			hideSensitiveData,
			bootstrapClient,
		)
	case "direct":
		switch authMethod {
		case "oauth2":
			jamfIntegration, err = jamfprointegration.BuildWithOAuth(
				instanceFQDN,
				sugaredLogger,
				tokenRefreshBuffer,
				clientID,
				clientSecret,
				hideSensitiveData,
				bootstrapClient,
			)
		case "basic":
			jamfIntegration, err = jamfprointegration.BuildWithBasicAuth(
				instanceFQDN,
				sugaredLogger,
				tokenRefreshBuffer,
				basicUsername,
				basicPassword,
				hideSensitiveData,
				bootstrapClient,
			)
		}
	}

	if err != nil {
		resp.Diagnostics.AddError(
			"Error building jamf integration",
			fmt.Sprintf("Error: %v", err),
		)
		return
	}

	// Handle cookies - matching SDKv2 provider logic
	var cookiesList []*http.Cookie

	if loadBalancerLock {
		cookies, err := jamfIntegration.GetSessionCookies()
		if err != nil {
			resp.Diagnostics.AddError(
				"Error getting session cookies",
				fmt.Sprintf("error: %v", err),
			)
			return
		}
		cookiesList = append(cookiesList, cookies...)
	}

	// Handle custom cookies
	if !config.CustomCookies.IsNull() && !config.CustomCookies.IsUnknown() {
		var customCookies []customCookieModel
		resp.Diagnostics.Append(config.CustomCookies.ElementsAs(ctx, &customCookies, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		jamfLoadBalancerCookieName := "jpro-ingress"
		for _, cookieConfig := range customCookies {
			cookieName := cookieConfig.Name.ValueString()
			cookieValue := cookieConfig.Value.ValueString()

			if cookieName == jamfLoadBalancerCookieName && loadBalancerLock {
				resp.Diagnostics.AddError(
					"Error: Conflicts in Load balancer configuration",
					"Both 'jamfpro_load_balancer_lock' and 'custom_cookies' with 'jpro-ingress' are set. Please use only one method.",
				)
				return
			}

			cookie := &http.Cookie{
				Name:  cookieName,
				Value: cookieValue,
			}
			cookiesList = append(cookiesList, cookie)
		}
	}

	// Build HTTP client configuration - exactly matching SDKv2 provider
	clientConfig := httpclient.ClientConfig{
		Integration:              jamfIntegration,
		Sugar:                    sugaredLogger,
		HideSensitiveData:        hideSensitiveData,
		TokenRefreshBufferPeriod: tokenRefreshBuffer,
		CustomCookies:            cookiesList,
		RequestHeaders:           headerConfig,
		MandatoryRequestDelay:    mandatoryRequestDelay,
		RetryEligiableRequests:   false, // Forced because terraform handles concurrency
		HTTP:                     http.Client{},
	}

	httpClient, err := clientConfig.Build()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error building HTTP client",
			fmt.Sprintf("Error: %v", err),
		)
		return
	}

	// Create Jamf Pro SDK client - mirroring SDKv2 provider logic
	jamfProSdk := jamfpro.Client{
		HTTP: httpClient,
	}

	// ============================================================================
	// go-sdk-jamfpro-v2 client: MIGRATION
	//
	// Built from the same provider settings as the old client above. Both are
	// handed to every resource and data source in clients.Clients: a package
	// uses V1 until it is migrated and V2 afterwards. If this client cannot be
	// built, Configure fails.
	//
	// NewClient fetches a token, so this makes one extra call to Jamf.
	// ============================================================================
	v2Auth := &jamfprov2.AuthConfig{
		InstanceDomain:           instanceFQDN,
		AuthMethod:               authMethod,
		ClientID:                 clientID,
		ClientSecret:             clientSecret,
		Username:                 basicUsername,
		Password:                 basicPassword,
		TokenRefreshBufferPeriod: tokenRefreshBuffer,
		HideSensitiveData:        hideSensitiveData,
	}
	if authProvider == "platform" {
		v2Auth.AuthMethod = "platform"
		v2Auth.InstanceDomain = platformBaseURL
		v2Auth.TenantID = platformTenantID
	}
	jamfProSdkV2, err := newSDKv2Client(v2Auth, headerConfig, cookiesList, sugaredLogger.Desugar(), mandatoryRequestDelay)
	if err != nil {
		resp.Diagnostics.AddError("Error building go-sdk-jamfpro-v2 client", err.Error())
		return
	}
	// ============================================================================
	// End of go-sdk-jamfpro-v2 client
	// ============================================================================

	warning, err := CheckJamfProVersion(&jamfProSdk)
	if err != nil {
		resp.Diagnostics.AddError(
			"Failed to verify Jamf Pro version",
			fmt.Sprintf("Could not determine Jamf Pro version: %s", err),
		)
		return
	}
	if warning != "" {
		resp.Diagnostics.AddWarning(
			"Jamf Pro Version Mismatch Detected",
			warning,
		)
	}

	// Store client for use by resources and data sources
	providedClients := &clients.Clients{V1: &jamfProSdk, V2: jamfProSdkV2}
	resp.ResourceData = providedClients
	resp.DataSourceData = providedClients
}
