package is

import (
	"testing"
)

// TestTaskOZZ05E164RequiresPlusPrefix verifies the E.164 phone number rule
// through the public E164 rule. An E.164 number MUST start with the "+"
// international prefix, so numbers without it must be rejected.
func TestTaskOZZ05E164RequiresPlusPrefix(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{"with plus prefix", "+14155552671", true},
		{"without plus prefix", "14155552671", false},
		{"without plus prefix short", "15552671", false},
		{"with plus and leading zero", "+012345678901234", false},
		{"without plus and leading zero", "012345678901234", false},
		{"too long with plus", "+1234567890123456", false},
		{"too long without plus", "1234567890123456", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := E164.Validate(tt.value)
			if tt.valid && err != nil {
				t.Errorf("E164.Validate(%q) returned error %v, want nil", tt.value, err)
			}
			if !tt.valid && err == nil {
				t.Errorf("E164.Validate(%q) returned nil, want rejection", tt.value)
			}
		})
	}
}
