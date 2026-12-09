package common

import (
	"fmt"
	"reflect"
	"strconv"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// getIDField returns the value of the ID field in a response.
func getIDField(response any) (any, error) {
	v := reflect.ValueOf(response).Elem()

	idField := v.FieldByName("ID")
	if !idField.IsValid() {
		return "", fmt.Errorf("%w: ID field not found in response", errors.ErrUnexpectedResponse)
	}

	str, ok := idField.Interface().(string)
	if ok {
		return str, nil
	}

	integer, ok := idField.Interface().(int)
	if ok {
		return strconv.Itoa(integer), nil
	}
	return nil, fmt.Errorf("%w: unsupported type", errors.ErrInternal)
}
