package common

import (
	"context"
	"fmt"
	"reflect"
	"strconv"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"resty.dev/v3"
)

// payoadConstructorFunc defines a function type that builds an SDK payload from ResourceData
type payoadConstructorFunc[T any] func(*schema.ResourceData) (*T, error)

// providerStateFunc defines a function type for updating Terraform state from SDK response
type providerStateFunc[resourceType any] func(d *schema.ResourceData, resource *resourceType) diag.Diagnostics

// providerReadFunc defines a function type for reading resource state
type providerReadFunc func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics

// sdkID is the type an SDK call takes for a resource ID: string in the Jamf Pro API, int in the Classic API.
type sdkID interface{ string | int }

// sdkCreateUpdateFuncV2 defines a function type for SDK create/update operations
type sdkCreateUpdateFuncV2[PayloadType any, ResponseType any] func(ctx context.Context, Payload *PayloadType) (*ResponseType, *resty.Response, error)

// sdkUpdateFuncV2 defines a function type for SDK update operations requiring a resource ID
type sdkUpdateFuncV2[idType sdkID, PayloadType any, ResponseType any] func(ctx context.Context, resourceID idType, Payload *PayloadType) (*ResponseType, *resty.Response, error)

// sdkGetFuncV2 defines a function type for SDK read operations
type sdkGetFuncV2[idType sdkID, responseType any] func(ctx context.Context, resourceID idType) (*responseType, *resty.Response, error)

// sdkDeleteFuncV2 defines a function type for SDK delete operations
type sdkDeleteFuncV2[idType sdkID] func(ctx context.Context, resourceID idType) (*resty.Response, error)

// CreateV2 builds the payload, creates the resource with retries, sets its ID and reads it back.
// It converts the resource ID to the type the call takes.
func CreateV2[sdkPayloadType any, sdkResponseType any](
	ctx context.Context,
	d *schema.ResourceData,
	meta any,
	construct payoadConstructorFunc[sdkPayloadType],
	serverOutcomeFunc sdkCreateUpdateFuncV2[sdkPayloadType, sdkResponseType],
	reader providerReadFunc,
) diag.Diagnostics {

	var diags diag.Diagnostics

	payload, err := construct(d)
	payloadtypeName := reflect.TypeOf(payload).Name()

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct %s: %w", payloadtypeName, err))
	}

	var outcomeResponse *sdkResponseType
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		var apiErr error
		outcomeResponse, _, apiErr = serverOutcomeFunc(ctx, payload)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return append(diags, diag.FromErr(fmt.Errorf("failed to create %s after retries: %w", payloadtypeName, err))...)
	}

	idField, err := getIDField(outcomeResponse)
	if err != nil {
		return append(diags, diag.FromErr(fmt.Errorf("error getting ID field from response: %w", err))...)
	}

	d.SetId(idField.(string))

	return append(diags, reader(ctx, d, meta)...)
}

// UpdateV2 builds the payload, updates the resource with retries and reads it back.
// It converts the resource ID to the type the call takes.
func UpdateV2[idType sdkID, sdkPayloadType any, sdkResponseType any](
	ctx context.Context,
	d *schema.ResourceData,
	meta any,
	constructor payoadConstructorFunc[sdkPayloadType],
	outcomeFunc sdkUpdateFuncV2[idType, sdkPayloadType, sdkResponseType],
	reader providerReadFunc,

) diag.Diagnostics {

	resourceID := d.Id()

	payload, err := constructor(d)
	payloadtypeName := reflect.TypeOf(payload).Name()

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to construct Jamf Pro %s for update: %w", payloadtypeName, err))
	}

	id, err := parseID[idType](resourceID)
	if err != nil {
		return diag.FromErr(err)
	}

	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
		_, _, apiErr := outcomeFunc(ctx, id, payload)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to update Jamf pro %s (ID: %s) after retries: %w", payloadtypeName, resourceID, err))
	}

	return reader(ctx, d, meta)
}

// ReadV2 reads the resource with retries and writes it to state.
// It converts the resource ID to the type the call takes.
func ReadV2[idType sdkID, sdkResponseType any](
	ctx context.Context,
	d *schema.ResourceData,
	meta any,
	removeDeleteResourcesFromState bool,
	serverOutcomeFunc sdkGetFuncV2[idType, sdkResponseType],
	providerStateFunc providerStateFunc[sdkResponseType],
) diag.Diagnostics {

	var diags diag.Diagnostics
	resourceID := d.Id()

	id, err := parseID[idType](resourceID)
	if err != nil {
		return diag.FromErr(err)
	}

	var response *sdkResponseType
	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		response, _, apiErr = serverOutcomeFunc(ctx, id)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return append(diags, errors.HandleResourceNotFoundError(err, d, removeDeleteResourcesFromState)...)
	}

	return append(diags, providerStateFunc(d, response)...)
}

// DeleteV2 deletes the resource with retries.
// It converts the resource ID to the type the call takes.
func DeleteV2[idType sdkID](ctx context.Context, d *schema.ResourceData, meta any, serverOutcomeFunc sdkDeleteFuncV2[idType]) diag.Diagnostics {
	var diags diag.Diagnostics
	resourceID := d.Id()

	id, err := parseID[idType](resourceID)
	if err != nil {
		return diag.FromErr(err)
	}

	err = retry.RetryContext(ctx, d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		_, apiErr := serverOutcomeFunc(ctx, id)
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		resourceName := ""
		if nameVal := d.Get("name"); nameVal != nil {
			resourceName = nameVal.(string)
		}
		if resourceName != "" {
			return diag.FromErr(fmt.Errorf("failed to delete Jamf Pro resource '%s' (ID: %s) after retries: %w", resourceName, resourceID, err))
		}
		return diag.FromErr(fmt.Errorf("failed to delete Jamf Pro resource (ID: %s) after retries: %w", resourceID, err))
	}

	d.SetId("")

	return diags
}

// parseID converts a Terraform resource ID to the type the SDK call takes.
func parseID[idType sdkID](resourceID string) (idType, error) {
	var id idType
	switch p := any(&id).(type) {
	case *string:
		*p = resourceID
	case *int:
		n, err := strconv.Atoi(resourceID)
		if err != nil {
			return id, fmt.Errorf("resource ID %q is not a number: %w", resourceID, err)
		}
		*p = n
	}
	return id, nil
}
