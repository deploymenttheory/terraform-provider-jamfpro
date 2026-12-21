package smart_computer_group_v3

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/client"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/computer_groups"
)

// errorBody is the body of a Jamf Pro API 400. It has no top-level code or
// message, so the SDK keeps the raw body in client.APIError.Message.
type errorBody struct {
	Errors []struct {
		Code        string `json:"code"`
		Description string `json:"description"`
	} `json:"errors"`
}

var (
	errMissingGroupID  = errors.New("jamf pro returned no valid group ID after creating the group")
	errMissingResponse = errors.New("jamf pro returned an empty response")
)

func isNotFound(err error) bool {
	var apiErr *client.APIError
	return errors.As(err, &apiErr) && (apiErr.StatusCode == http.StatusNotFound || apiErr.StatusCode == http.StatusGone)
}

func modernWriteRefused(err error) bool {
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest {
		return false
	}
	var body errorBody
	if json.Unmarshal([]byte(apiErr.Message), &body) != nil {
		return false
	}
	for _, detail := range body.Errors {
		criterionRefused := strings.Contains(detail.Description, "The criterion ")
		operatorRefused := strings.Contains(detail.Description, "The operator ")
		if strings.EqualFold(detail.Code, "INVALID_FIELD") && strings.Contains(detail.Description, "is not valid") &&
			(criterionRefused || operatorRefused) {
			return true
		}
	}
	return false
}

func (r *smartComputerGroupV3FrameworkResource) createGroup(
	ctx context.Context, input *computer_groups.RequestSmartGroupV3,
) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, fmt.Errorf("create smart computer group: %w", err)
	}
	created, _, modernErr := r.client.CreateSmartV3(ctx, input)
	if modernErr == nil {
		if created == nil || !positiveID.MatchString(created.ID) {
			return "", false, errMissingGroupID
		}
		return created.ID, false, nil
	}
	if !modernWriteRefused(modernErr) {
		return "", false, fmt.Errorf("create smart computer group: %w", modernErr)
	}
	classic, err := constructClassic(input)
	if err != nil {
		return "", true, err
	}
	if err := ctx.Err(); err != nil {
		return "", true, fmt.Errorf("create smart computer group through Classic: %w", err)
	}
	result, _, err := r.classic.Create(ctx, classic)
	if err != nil {
		return "", true, fmt.Errorf("v3 refused the criteria (%w); Classic create failed: %w", modernErr, err)
	}
	if result == nil || result.ID <= 0 {
		return "", true, errMissingGroupID
	}
	return strconv.Itoa(result.ID), true, nil
}

func (r *smartComputerGroupV3FrameworkResource) updateGroup(
	ctx context.Context, id string, input *computer_groups.RequestSmartGroupV3,
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("update smart computer group: %w", err)
	}
	_, _, modernErr := r.client.UpdateSmartByIDV3(ctx, id, input)
	if modernErr == nil {
		return false, nil
	}
	if !modernWriteRefused(modernErr) {
		return false, fmt.Errorf("update smart computer group: %w", modernErr)
	}
	classic, err := constructClassic(input)
	if err != nil {
		return true, err
	}
	if err := ctx.Err(); err != nil {
		return true, fmt.Errorf("update smart computer group through Classic: %w", err)
	}
	classicID, err := strconv.Atoi(id)
	if err != nil {
		return true, fmt.Errorf("parse group ID: %w", err)
	}
	if _, _, err := r.classic.UpdateByID(ctx, classicID, classic); err != nil {
		return true, fmt.Errorf("v3 refused the criteria (%w); Classic update failed: %w", modernErr, err)
	}
	return true, nil
}
