package common

import (
	"fmt"
	"reflect"
	"strconv"
)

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

// getIDField returns the value of the ID field in a response.
func getIDField(response any) (any, error) {
	v := reflect.ValueOf(response).Elem()

	idField := v.FieldByName("ID")
	if !idField.IsValid() {
		return "", fmt.Errorf("ID field not found in response")
	}

	str, ok := idField.Interface().(string)
	if ok {
		return str, nil
	}

	integer, ok := idField.Interface().(int)
	if ok {
		return strconv.Itoa(integer), nil
	}
	return nil, fmt.Errorf("unsupported type")
}
