package constraints

import (
	"errors"
	"fmt"
	"time"
)

// errDatetimeLayoutRequired is returned when a datetime tag has no Go layout to parse against.
var errDatetimeLayoutRequired = errors.New(
	"datetime requires a Go time layout, for example datetime=2006-01-02T15:04:05Z07:00")

// datetimeConstraint validates strings against a Go time layout format.
type datetimeConstraint struct {
	layout string // Go time layout (e.g., "2006-01-02")
}

// Validate checks if the value is a valid datetime string matching the layout.
func (c datetimeConstraint) Validate(value any) error {
	str, isValid, err := extractString(value)
	if !isValid {
		return nil // Skip validation for nil/invalid values
	}
	if err != nil {
		return fmt.Errorf("datetime constraint %w", err)
	}

	if str == "" {
		return nil // Empty strings handled by required constraint
	}

	_, err = time.Parse(c.layout, str)
	if err != nil {
		return NewConstraintErrorf(CodeInvalidDatetime,
			"must be a valid datetime matching layout %q", c.layout)
	}
	return nil
}

// buildDatetimeConstraint creates a datetime constraint from the layout value.
// An empty layout is an error: time.Parse needs a Go layout to check the value against.
func buildDatetimeConstraint(layout string) (Constraint, error) {
	if layout == "" {
		return nil, errDatetimeLayoutRequired
	}
	return datetimeConstraint{layout: layout}, nil
}
