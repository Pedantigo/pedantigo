package constraints

import (
	"strings"
	"testing"
)

// TestValidateTagValue tests ValidateTagValue, the construction-time check for constraint values.
func TestValidateTagValue(t *testing.T) {
	tests := []struct {
		name        string
		constraint  string
		value       string
		wantErr     bool
		wantMessage string // substring the error must contain when wantErr is true
	}{
		// datetime needs a Go layout
		{name: "datetime with no layout is an error", constraint: "datetime", value: "", wantErr: true, wantMessage: "Go time layout"},
		{name: "datetime with layout is accepted", constraint: "datetime", value: "2006-01-02", wantErr: false},
		{name: "datetime with RFC3339 layout is accepted", constraint: "datetime", value: "2006-01-02T15:04:05Z07:00", wantErr: false},

		// min, max, gt, gte, lt and lte need a number
		{name: "min with non-numeric value is an error", constraint: "min", value: "abc", wantErr: true, wantMessage: `min requires a numeric value, got "abc"`},
		{name: "min with integer is accepted", constraint: "min", value: "5", wantErr: false},
		{name: "min with decimal is accepted", constraint: "min", value: "0.5", wantErr: false},
		{name: "max with non-numeric value is an error", constraint: "max", value: "ten", wantErr: true, wantMessage: `max requires a numeric value, got "ten"`},
		{name: "max with integer is accepted", constraint: "max", value: "100", wantErr: false},
		{name: "gt with non-numeric value is an error", constraint: "gt", value: "abc", wantErr: true, wantMessage: `gt requires a numeric value, got "abc"`},
		{name: "gte with non-numeric value is an error", constraint: "gte", value: "not-a-number", wantErr: true, wantMessage: "gte requires a numeric value"},
		{name: "lt with non-numeric value is an error", constraint: "lt", value: "xyz", wantErr: true, wantMessage: "lt requires a numeric value"},
		{name: "lte with a date is an error", constraint: "lte", value: "2024-01-01", wantErr: true, wantMessage: "lte requires a numeric value"},
		{name: "gt with empty value is an error", constraint: "gt", value: "", wantErr: true, wantMessage: "gt requires a numeric value"},
		{name: "gt with integer is accepted", constraint: "gt", value: "5", wantErr: false},
		{name: "gte with negative float is accepted", constraint: "gte", value: "-1.0", wantErr: false},
		{name: "lt with zero is accepted", constraint: "lt", value: "0", wantErr: false},
		{name: "lte with decimal is accepted", constraint: "lte", value: "2.5", wantErr: false},

		// multiple_of, max_digits and decimal_places have their own numeric rules
		{name: "multiple_of with non-numeric value is an error", constraint: "multiple_of", value: "abc", wantErr: true, wantMessage: "multiple_of requires a non-zero numeric value"},
		{name: "multiple_of with zero is an error", constraint: "multiple_of", value: "0", wantErr: true, wantMessage: "multiple_of requires a non-zero numeric value"},
		{name: "multiple_of with decimal is accepted", constraint: "multiple_of", value: "2.5", wantErr: false},
		{name: "max_digits with non-numeric value is an error", constraint: "max_digits", value: "abc", wantErr: true, wantMessage: "max_digits requires a positive integer"},
		{name: "max_digits with zero is an error", constraint: "max_digits", value: "0", wantErr: true, wantMessage: "max_digits requires a positive integer"},
		{name: "max_digits with positive integer is accepted", constraint: "max_digits", value: "5", wantErr: false},
		{name: "decimal_places with negative value is an error", constraint: "decimal_places", value: "-1", wantErr: true, wantMessage: "decimal_places requires a non-negative integer"},
		{name: "decimal_places with non-numeric value is an error", constraint: "decimal_places", value: "abc", wantErr: true, wantMessage: "decimal_places requires a non-negative integer"},
		{name: "decimal_places with zero is accepted", constraint: "decimal_places", value: "0", wantErr: false},

		// len needs an integer
		{name: "len with non-numeric value is an error", constraint: "len", value: "abc", wantErr: true, wantMessage: `len requires an integer, got "abc"`},
		{name: "len with empty value is an error", constraint: "len", value: "", wantErr: true, wantMessage: "len requires an integer"},
		{name: "len with integer is accepted", constraint: "len", value: "3", wantErr: false},

		// constraints that compare against a literal need a non-empty value
		{name: "eq with empty value is an error", constraint: "eq", value: "", wantErr: true, wantMessage: "eq requires a non-empty value"},
		{name: "eq with value is accepted", constraint: "eq", value: "x", wantErr: false},
		{name: "ne with empty value is an error", constraint: "ne", value: "", wantErr: true, wantMessage: "ne requires a non-empty value"},
		{name: "ne with value is accepted", constraint: "ne", value: "x", wantErr: false},
		{name: "eq_ignore_case with empty value is an error", constraint: "eq_ignore_case", value: "", wantErr: true, wantMessage: "eq_ignore_case requires a non-empty value"},
		{name: "eq_ignore_case with value is accepted", constraint: "eq_ignore_case", value: "x", wantErr: false},
		{name: "ne_ignore_case with empty value is an error", constraint: "ne_ignore_case", value: "", wantErr: true, wantMessage: "ne_ignore_case requires a non-empty value"},
		{name: "ne_ignore_case with value is accepted", constraint: "ne_ignore_case", value: "x", wantErr: false},

		// string constraints need a non-empty literal
		{name: "contains with empty value is an error", constraint: "contains", value: "", wantErr: true, wantMessage: "contains requires a non-empty value"},
		{name: "contains with value is accepted", constraint: "contains", value: "ab", wantErr: false},
		{name: "excludes with empty value is an error", constraint: "excludes", value: "", wantErr: true, wantMessage: "excludes requires a non-empty value"},
		{name: "excludes with value is accepted", constraint: "excludes", value: "ab", wantErr: false},
		{name: "startswith with empty value is an error", constraint: "startswith", value: "", wantErr: true, wantMessage: "startswith requires a non-empty value"},
		{name: "startswith with value is accepted", constraint: "startswith", value: "ab", wantErr: false},
		{name: "endswith with empty value is an error", constraint: "endswith", value: "", wantErr: true, wantMessage: "endswith requires a non-empty value"},
		{name: "endswith with value is accepted", constraint: "endswith", value: "ab", wantErr: false},
		{name: "startsnotwith with empty value is an error", constraint: "startsnotwith", value: "", wantErr: true, wantMessage: "startsnotwith requires a non-empty value"},
		{name: "startsnotwith with value is accepted", constraint: "startsnotwith", value: "ab", wantErr: false},
		{name: "endsnotwith with empty value is an error", constraint: "endsnotwith", value: "", wantErr: true, wantMessage: "endsnotwith requires a non-empty value"},
		{name: "endsnotwith with value is accepted", constraint: "endsnotwith", value: "ab", wantErr: false},
		{name: "containsany with empty value is an error", constraint: "containsany", value: "", wantErr: true, wantMessage: "containsany requires a non-empty value"},
		{name: "containsany with value is accepted", constraint: "containsany", value: "abc", wantErr: false},
		{name: "excludesall with empty value is an error", constraint: "excludesall", value: "", wantErr: true, wantMessage: "excludesall requires a non-empty value"},
		{name: "excludesall with value is accepted", constraint: "excludesall", value: "abc", wantErr: false},
		{name: "excludesrune with empty value is an error", constraint: "excludesrune", value: "", wantErr: true, wantMessage: "excludesrune requires a non-empty value"},
		{name: "excludesrune with value is accepted", constraint: "excludesrune", value: "a", wantErr: false},
		{name: "containsrune with empty value is an error", constraint: "containsrune", value: "", wantErr: true, wantMessage: "containsrune requires a single valid character"},
		{name: "containsrune with invalid UTF-8 is an error", constraint: "containsrune", value: "\xff", wantErr: true, wantMessage: "containsrune requires a single valid character"},
		{name: "containsrune with a character is accepted", constraint: "containsrune", value: "a", wantErr: false},

		// OR expressions check the value of every part
		{name: "or-expression with a bad part is an error", constraint: "__or__min=abc|email", value: "", wantErr: true, wantMessage: `in or-expression "min=abc|email": min requires a numeric value`},
		{name: "or-expression with only valid parts is accepted", constraint: "__or__hexcolor|rgb", value: "", wantErr: false},
		{name: "or-expression with a valid valued part is accepted", constraint: "__or__min=5|max=10", value: "", wantErr: false},

		// constraints whose builder never rejects a value are not affected
		{name: "email with empty value is accepted", constraint: "email", value: "", wantErr: false},
		{name: "oneof with empty value is accepted", constraint: "oneof", value: "", wantErr: false},
		{name: "an unknown constraint is accepted", constraint: "no_such_constraint", value: "abc", wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTagValue(tt.constraint, tt.value)

			if !tt.wantErr {
				if err != nil {
					t.Errorf("ValidateTagValue(%q, %q) returned error %v, want nil", tt.constraint, tt.value, err)
				}
				return
			}

			if err == nil {
				t.Fatalf("ValidateTagValue(%q, %q) returned nil error, want error containing %q",
					tt.constraint, tt.value, tt.wantMessage)
			}
			if !strings.Contains(err.Error(), tt.wantMessage) {
				t.Errorf("ValidateTagValue(%q, %q) error = %q, want it to contain %q",
					tt.constraint, tt.value, err.Error(), tt.wantMessage)
			}
		})
	}
}

// TestValidateTagValues tests ValidateTagValues over a whole tag map: it accepts a map of valid values,
// and with several bad values it always reports the first in name order.
func TestValidateTagValues(t *testing.T) {
	tests := []struct {
		name        string
		constraints map[string]string
		wantErr     bool
		wantMessage string // substring the error must contain when wantErr is true
	}{
		{name: "empty map is accepted", constraints: map[string]string{}, wantErr: false},
		{name: "map of valid values is accepted", constraints: map[string]string{"min": "1", "max": "9", "email": ""}, wantErr: false},
		{name: "one bad value is reported", constraints: map[string]string{"min": "1", "max": "x"}, wantErr: true, wantMessage: "max requires a numeric value"},
		{
			name:        "several bad values report the first in name order",
			constraints: map[string]string{"min": "x", "max": "y", "gt": "z"},
			wantErr:     true,
			wantMessage: "gt requires a numeric value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Map iteration order is random, so repeat the call to catch an order that is not fixed.
			for run := 0; run < 20; run++ {
				err := ValidateTagValues(tt.constraints)

				if !tt.wantErr {
					if err != nil {
						t.Fatalf("ValidateTagValues(%v) returned error %v, want nil", tt.constraints, err)
					}
					continue
				}
				if err == nil {
					t.Fatalf("ValidateTagValues(%v) returned nil error, want error containing %q", tt.constraints, tt.wantMessage)
				}
				if !strings.Contains(err.Error(), tt.wantMessage) {
					t.Fatalf("ValidateTagValues(%v) error = %q, want it to contain %q", tt.constraints, err.Error(), tt.wantMessage)
				}
			}
		})
	}
}
