package validator

import (
	"fmt"
	"strings"
	"testing"
)

// Types used by the construction-time tag value tests. Each one exercises a single tag.

type tagValueCaseBareDatetime struct {
	When string `json:"when" validate:"datetime"`
}

type tagValueCaseDatetimeLayout struct {
	When string `json:"when" validate:"datetime=2006-01-02"`
}

type tagValueCaseGtNonNumeric struct {
	Score float64 `json:"score" validate:"gt=abc"`
}

type tagValueCaseLteDate struct {
	Count int `json:"count" validate:"lte=2024-01-01"`
}

type tagValueCaseGtInt struct {
	Count int `json:"count" validate:"gt=5"`
}

type tagValueCaseDiveBareDatetime struct {
	Dates []string `json:"dates" validate:"dive,datetime"`
}

type tagValueCaseMinNonNumeric struct {
	Age int `json:"age" validate:"min=abc"`
}

type tagValueCaseLenNonNumeric struct {
	Code string `json:"code" validate:"len=abc"`
}

type tagValueCaseOrBadPart struct {
	Contact string `json:"contact" validate:"len|email"`
}

type tagValueCaseOrValidParts struct {
	Contact string `json:"contact" validate:"email|url"`
}

// tagValueCaseUnionContainer is the type parameter of the union validators below.
type tagValueCaseUnionContainer struct{}

type tagValueCaseUnionBadVariant struct {
	Name string `json:"name" validate:"min=abc"`
}

type tagValueCaseUnionGoodVariant struct {
	Name string `json:"name" validate:"min=1"`
}

// panicMessageOf runs fn and returns the panic message, or "" with false when fn does not panic.
func panicMessageOf(fn func()) (message string, panicked bool) {
	defer func() {
		if r := recover(); r != nil {
			message = fmt.Sprint(r)
			panicked = true
		}
	}()
	fn()
	return "", false
}

// TestNew_ConstraintValueErrors tests that New panics at construction when a constraint value
// cannot be built, and names the field in the message.
func TestNew_ConstraintValueErrors(t *testing.T) {
	tests := []struct {
		name         string
		build        func()
		wantPanic    bool
		wantContains string
	}{
		{
			name:         "bare datetime panics and names the field",
			build:        func() { New[tagValueCaseBareDatetime]() },
			wantPanic:    true,
			wantContains: "field tagValueCaseBareDatetime.When: datetime requires a Go time layout",
		},
		{
			name:      "datetime with a layout does not panic",
			build:     func() { New[tagValueCaseDatetimeLayout]() },
			wantPanic: false,
		},
		{
			name:         "gt with a non-numeric value panics and names the field",
			build:        func() { New[tagValueCaseGtNonNumeric]() },
			wantPanic:    true,
			wantContains: `field tagValueCaseGtNonNumeric.Score: gt requires a numeric value, got "abc"`,
		},
		{
			name:         "lte with a date panics and names the field",
			build:        func() { New[tagValueCaseLteDate]() },
			wantPanic:    true,
			wantContains: `field tagValueCaseLteDate.Count: lte requires a numeric value, got "2024-01-01"`,
		},
		{
			name:      "gt with a numeric value does not panic",
			build:     func() { New[tagValueCaseGtInt]() },
			wantPanic: false,
		},
		{
			name:         "bare datetime inside a dive element panics and names the field",
			build:        func() { New[tagValueCaseDiveBareDatetime]() },
			wantPanic:    true,
			wantContains: "field tagValueCaseDiveBareDatetime.Dates: datetime requires a Go time layout",
		},
		{
			name:         "min with a non-numeric value panics and names the field",
			build:        func() { New[tagValueCaseMinNonNumeric]() },
			wantPanic:    true,
			wantContains: `field tagValueCaseMinNonNumeric.Age: min requires a numeric value, got "abc"`,
		},
		{
			name:         "len with a non-numeric value panics and names the field",
			build:        func() { New[tagValueCaseLenNonNumeric]() },
			wantPanic:    true,
			wantContains: `field tagValueCaseLenNonNumeric.Code: len requires an integer, got "abc"`,
		},
		{
			name:         "or-expression with a bad part panics and names the field",
			build:        func() { New[tagValueCaseOrBadPart]() },
			wantPanic:    true,
			wantContains: `field tagValueCaseOrBadPart.Contact: in or-expression "len|email": len requires an integer`,
		},
		{
			name:      "or-expression with valid parts does not panic",
			build:     func() { New[tagValueCaseOrValidParts]() },
			wantPanic: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message, panicked := panicMessageOf(tt.build)

			if panicked != tt.wantPanic {
				t.Fatalf("New panicked = %v, want %v (message %q)", panicked, tt.wantPanic, message)
			}
			if tt.wantPanic && !strings.Contains(message, tt.wantContains) {
				t.Errorf("panic message = %q, want it to contain %q", message, tt.wantContains)
			}
		})
	}
}

// TestVar_ConstraintValueErrors tests that Var returns an error, not a silent pass, when a constraint
// value cannot be built, and still validates when the values are valid.
func TestVar_ConstraintValueErrors(t *testing.T) {
	tests := []struct {
		name         string
		value        any
		tag          string
		wantErr      bool
		wantContains string // substring the error must contain when wantErr is true
	}{
		{
			name:         "min with a non-numeric value returns an error",
			value:        5,
			tag:          "min=abc",
			wantErr:      true,
			wantContains: `invalid constraint tag "min=abc": min requires a numeric value, got "abc"`,
		},
		{
			name:         "bare datetime returns an error",
			value:        "2024-01-01",
			tag:          "datetime",
			wantErr:      true,
			wantContains: "datetime requires a Go time layout",
		},
		{
			name:         "or-expression with a bad part returns an error",
			value:        "a@b.co",
			tag:          "len|email",
			wantErr:      true,
			wantContains: `in or-expression "len|email": len requires an integer`,
		},
		{
			name:    "valid values that the value satisfies pass",
			value:   25,
			tag:     "min=18,max=120",
			wantErr: false,
		},
		{
			name:         "valid values that the value breaks return a validation error",
			value:        3,
			tag:          "min=18",
			wantErr:      true,
			wantContains: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Var(tt.value, tt.tag)

			if !tt.wantErr {
				if err != nil {
					t.Fatalf("Var(%v, %q) returned error %v, want nil", tt.value, tt.tag, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Var(%v, %q) returned nil error, want an error", tt.value, tt.tag)
			}
			if !strings.Contains(err.Error(), tt.wantContains) {
				t.Errorf("Var(%v, %q) error = %q, want it to contain %q", tt.value, tt.tag, err.Error(), tt.wantContains)
			}
			if tt.wantContains == "" && strings.Contains(err.Error(), "invalid constraint tag") {
				t.Errorf("Var(%v, %q) error = %q, want a validation error, not a tag error", tt.value, tt.tag, err.Error())
			}
		})
	}
}

// TestUnionValidate_ConstraintValueErrors tests that a union variant whose field tag has a value that
// cannot be built returns an error naming the field, while a valid variant still validates.
func TestUnionValidate_ConstraintValueErrors(t *testing.T) {
	union, err := NewUnion[tagValueCaseUnionContainer](UnionOptions{
		DiscriminatorField: "kind",
		Variants: []UnionVariant{
			VariantFor[tagValueCaseUnionBadVariant]("bad"),
			VariantFor[tagValueCaseUnionGoodVariant]("good"),
		},
	})
	if err != nil {
		t.Fatalf("NewUnion returned error %v, want nil", err)
	}

	tests := []struct {
		name         string
		variant      any
		wantErr      bool
		wantContains string
	}{
		{
			name:         "variant with a non-numeric min returns an error naming the field",
			variant:      tagValueCaseUnionBadVariant{Name: "x"},
			wantErr:      true,
			wantContains: `field tagValueCaseUnionBadVariant.Name: min requires a numeric value, got "abc"`,
		},
		{
			name:    "variant with a valid min passes",
			variant: tagValueCaseUnionGoodVariant{Name: "x"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := union.Validate(tt.variant)

			if !tt.wantErr {
				if err != nil {
					t.Fatalf("Validate(%v) returned error %v, want nil", tt.variant, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate(%v) returned nil error, want error containing %q", tt.variant, tt.wantContains)
			}
			if !strings.Contains(err.Error(), tt.wantContains) {
				t.Errorf("Validate(%v) error = %q, want it to contain %q", tt.variant, err.Error(), tt.wantContains)
			}
		})
	}
}

// TestValidator_NumericAndLayoutConstraintsStillValidate tests that valid constraint values keep
// validating values after construction.
func TestValidator_NumericAndLayoutConstraintsStillValidate(t *testing.T) {
	tests := []struct {
		name     string
		validate func() error
		wantErr  bool
	}{
		{
			name: "gt=5 rejects 3 on an int field",
			validate: func() error {
				return New[tagValueCaseGtInt]().Validate(&tagValueCaseGtInt{Count: 3})
			},
			wantErr: true,
		},
		{
			name: "gt=5 accepts 6 on an int field",
			validate: func() error {
				return New[tagValueCaseGtInt]().Validate(&tagValueCaseGtInt{Count: 6})
			},
			wantErr: false,
		},
		{
			name: "datetime layout rejects a value in the wrong format",
			validate: func() error {
				return New[tagValueCaseDatetimeLayout]().Validate(&tagValueCaseDatetimeLayout{When: "21-12-2024"})
			},
			wantErr: true,
		},
		{
			name: "datetime layout accepts a value in the layout format",
			validate: func() error {
				return New[tagValueCaseDatetimeLayout]().Validate(&tagValueCaseDatetimeLayout{When: "2024-12-21"})
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.validate()
			if tt.wantErr && err == nil {
				t.Errorf("Validate returned nil error, want error")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Validate returned error %v, want nil", err)
			}
		})
	}
}
