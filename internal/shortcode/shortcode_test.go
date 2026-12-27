package shortcode

import (
	"errors"
	"strings"
	"testing"
)

func TestGenerateRandomCode(t *testing.T) {
	seen := make(map[string]bool)
	for range 1000 {
		code, err := GenerateRandomCode(7)
		if err != nil {
			t.Fatalf("GenerateRandomCode failed: %v", err)
		}
		if len(code) != 7 {
			t.Errorf("got length %d, want 7", len(code))
		}
		if strings.Trim(code, alphanum) != "" {
			t.Errorf("got code %q, want only alphanumeric characters", code)
		}
		if seen[code] {
			t.Errorf("Generated duplicate code: %q", code)
		}
		seen[code] = true
	}
}

func TestValidateAlias(t *testing.T) {
	// tests struct defines test cases for the IsValidAlias function and can be extended with more cases as needed.
	tests := []struct {
		name    string
		alias   string
		wantErr error
	}{
		{"plain", "go-tour", nil},
		{"underscore", "my_link", nil},
		{"too short", "ab", ErrInvalidAlias},
		{"too long", strings.Repeat("a", 33), ErrInvalidAlias},
		{"spaces", "my link", ErrInvalidAlias},
		{"slash", "my/link", ErrInvalidAlias},
		{"reserved", "api", ErrReservedAlias},
		{"reserved uppercase", "Dashboard", ErrReservedAlias},
	}

	// Run each test case in a subtest to isolate failures and provide better reporting.
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateAlias(tc.alias)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("IsValidAlias(%q) = %v, want %v", tc.alias, err, tc.wantErr)
			}
		})
	}
}
