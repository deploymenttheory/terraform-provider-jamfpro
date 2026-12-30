// Package clients holds the Jamf Pro API client the provider hands to every
// resource and data source.
package clients

import (
	jamfprov2 "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
)

// Clients carries the go-sdk-jamfpro-v2 client.
type Clients struct {
	V2 *jamfprov2.Client
}
