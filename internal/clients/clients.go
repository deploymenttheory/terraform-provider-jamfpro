// Package clients holds the Jamf Pro API clients the provider hands to every
// resource and data source.
package clients

import (
	"github.com/deploymenttheory/go-api-sdk-jamfpro/sdk/jamfpro"
	jamfprov2 "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
)

// Clients carries both SDK clients while packages move from go-api-sdk-jamfpro
// to go-sdk-jamfpro-v2 one at a time. A package uses V1 until it is migrated
// and V2 afterwards.
type Clients struct {
	V1 *jamfpro.Client
	V2 *jamfprov2.Client
}
