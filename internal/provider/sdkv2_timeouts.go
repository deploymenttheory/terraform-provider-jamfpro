package provider

import (
	"time"
)

// DefaultContextTimeout is the create, read, update and delete timeout for
// resources without an override.
const DefaultContextTimeout = 75 * time.Second

// resourceTimeout holds timeouts, used in overrides
type resourceTimeout struct {
	Create, Read, Update, Delete time.Duration
}

// Overrides returns a list of timeout overrides by their resource key
func TimeoutOverrides() map[string]resourceTimeout {
	return map[string]resourceTimeout{
		"jamfpro_package": {
			Create: 45 * time.Minute,
			Read:   DefaultContextTimeout,
			Update: 45 * time.Minute,
			Delete: DefaultContextTimeout,
		},
		"jamfpro_smart_computer_group": {
			Create: 75 * time.Second,
			Read:   75 * time.Second,
			Update: 75 * time.Second,
			Delete: 75 * time.Second,
		},
		"jamfpro_static_computer_group": {
			Create: 75 * time.Second,
			Read:   75 * time.Second,
			Update: 75 * time.Second,
			Delete: 75 * time.Second,
		},
	}
}
