package computer_prestage_enrollment

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

// recoveryLockResource holds only the attributes validateRecoveryLockPasswordType reads.
func recoveryLockResource() *schema.Resource {
	full := ResourceJamfProComputerPrestageEnrollment().Schema
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"display_name":                  full["display_name"],
			"enable_recovery_lock":          full["enable_recovery_lock"],
			"recovery_lock_password_type":   full["recovery_lock_password_type"],
			"recovery_lock_password":        full["recovery_lock_password"],
			"rotate_recovery_lock_password": full["rotate_recovery_lock_password"],
		},
		CustomizeDiff: validateRecoveryLockPasswordType,
	}
}

func manualRecoveryLock(password string) map[string]any {
	return map[string]any{
		"display_name":                  "prestage",
		"enable_recovery_lock":          true,
		"recovery_lock_password_type":   "MANUAL",
		"recovery_lock_password":        password,
		"rotate_recovery_lock_password": false,
	}
}

func randomRecoveryLock() map[string]any {
	config := manualRecoveryLock("")
	config["recovery_lock_password_type"] = "RANDOM"
	return config
}

func disabledRecoveryLock() map[string]any {
	config := manualRecoveryLock("")
	config["enable_recovery_lock"] = false
	return config
}

func TestValidateRecoveryLockPasswordManual(t *testing.T) {
	tests := []struct {
		name      string
		state     map[string]any // nil means the prestage is being created
		config    map[string]any
		expectErr bool
	}{
		{"create without password", nil, manualRecoveryLock(""), true},
		{"create with password", nil, manualRecoveryLock("secret"), false},
		{"imported prestage, password not in state or config", manualRecoveryLock(""), manualRecoveryLock(""), false},
		{"existing prestage, password set", manualRecoveryLock(""), manualRecoveryLock("secret"), false},
		{"existing prestage, password removed", manualRecoveryLock("secret"), manualRecoveryLock(""), true},
		{"switch from RANDOM to MANUAL without password", randomRecoveryLock(), manualRecoveryLock(""), true},
		{"enable MANUAL recovery lock without password", disabledRecoveryLock(), manualRecoveryLock(""), true},
		{"enable MANUAL recovery lock with password", disabledRecoveryLock(), manualRecoveryLock("secret"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := recoveryLockResource()
			var state *terraform.InstanceState
			if tt.state != nil {
				data := schema.TestResourceDataRaw(t, r.Schema, tt.state)
				data.SetId("1")
				state = data.State()
			}

			_, err := r.Diff(context.Background(), state, terraform.NewResourceConfigRaw(tt.config), nil)
			if tt.expectErr {
				require.ErrorContains(t, err, "'recovery_lock_password' must be set and non-empty")
			} else {
				require.NoError(t, err)
			}
		})
	}
}
