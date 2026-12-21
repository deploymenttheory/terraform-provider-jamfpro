package sso_failover

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/sso_failover"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead reads the SSO failover settings from Jamf Pro
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	var response *sso_failover.FailoverSettings
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		response, _, apiErr = client.JamfProAPI.SsoFailover.GetV1(ctx)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to read SSO failover settings: %w", err))
	}

	d.SetId(fmt.Sprintf("jamfpro_sso_failover_%d", response.GenerationTime))

	if err := d.Set("failover_url", response.FailoverURL); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	if err := d.Set("generation_time", response.GenerationTime); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	return diags
}
