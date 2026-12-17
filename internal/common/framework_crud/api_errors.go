package framework_crud

import (
	"errors"
	"net/http"

	apiresponse "github.com/deploymenttheory/go-api-http-client/response"
	jamfprov2client "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/client"
)

// APIStatusCode returns a wrapped SDK API error's HTTP status, or zero for a transport error.
// It reads the errors of both SDKs while packages move from one to the other.
func APIStatusCode(err error) int {
	var apiErr *apiresponse.APIError
	if errors.As(err, &apiErr) && apiErr != nil {
		return apiErr.StatusCode
	}
	var apiErrV2 *jamfprov2client.APIError
	if errors.As(err, &apiErrV2) && apiErrV2 != nil {
		return apiErrV2.StatusCode
	}
	return 0
}

// IsNotFound identifies a missing remote resource without matching text in unrelated errors.
func IsNotFound(err error) bool {
	code := APIStatusCode(err)
	return code == http.StatusNotFound || code == http.StatusGone
}
