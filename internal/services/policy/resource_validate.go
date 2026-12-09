package policy

import (
	"fmt"
	"regexp"
	"time"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// validateDateTime validates the input string is in the format 'YYYY-MM-DD HH:mm:ss'
func validateDateTime(v any, k string) (warns []string, errs []error) {
	value := v.(string)
	if _, err := time.Parse("2006-01-02 15:04:05", value); err != nil {
		errs = append(errs, fmt.Errorf("%w: %q must be in the format 'YYYY-MM-DD HH:mm:ss', got: %s", errors.ErrInvalidConfig, k, value))
	}
	return
}

// validateDateTimeUTC validates the input string is in the format 'YYYY-MM-DDThh:mm:ss.sss+0000'
func validateDateTimeUTC(v any, k string) (warns []string, errs []error) {
	value := v.(string)
	if _, err := time.Parse("2006-01-02T15:04:05.000-0700", value); err != nil {
		errs = append(errs, fmt.Errorf("%w: %q must be in the format 'YYYY-MM-DDThh:mm:ss.sss+0000', got: %s", errors.ErrInvalidConfig, k, value))
	}
	return
}

// validateEpochMillis validates the input integer is a positive number
func validateEpochMillis(v any, k string) (warns []string, errs []error) {
	value := v.(int)
	if value < 0 {
		errs = append(errs, fmt.Errorf("%w: %q must be a positive integer, got: %d", errors.ErrInvalidConfig, k, value))
	}
	return
}

// validateDayOfWeek validates the input string is a valid day of the week
func validate12HourTime(v any, k string) (warns []string, errs []error) {
	value := v.(string)
	pattern := regexp.MustCompile(`^(1[0-2]|0?[1-9]):[0-5][0-9] (AM|PM)$`)
	if !pattern.MatchString(value) {
		errs = append(errs, fmt.Errorf("%w: %q must be in 12-hour format (h:mm AM/PM), got: %s", errors.ErrInvalidConfig, k, value))
	}
	return
}
