package errors

import "errors"

// The errors below are the ones the provider creates itself. Wrap one with %w
// and add the detail in the message, for example:
//
//	fmt.Errorf("%w: script with name '%s'", errors.ErrNotFound, name)
var (
	// ErrInvalidConfig means the Terraform configuration breaks a rule the
	// provider checks before it calls Jamf Pro.
	ErrInvalidConfig = errors.New("invalid configuration")

	// ErrNotFound means a lookup in Jamf Pro returned no match.
	ErrNotFound = errors.New("not found")

	// ErrNotReady means Jamf Pro has not finished something the provider is
	// waiting for.
	ErrNotReady = errors.New("not ready")

	// ErrUnexpectedResponse means Jamf Pro or another server answered with
	// something the provider cannot use.
	ErrUnexpectedResponse = errors.New("unexpected response")

	// ErrInternal means a fault in the provider, such as a value of the
	// wrong type.
	ErrInternal = errors.New("internal provider error")
)
