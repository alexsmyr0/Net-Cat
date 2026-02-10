package service

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateName_ValidNames(t *testing.T) {
	validNames := []string{
		"Alice",
		"Bob123",
		"user_name",
		"test-user",
		"a",
		"User.Name",
		"name123_test",
		strings.Repeat("a", 25), // exactly 25 characters
	}

	for _, name := range validNames {
		t.Run(name, func(t *testing.T) {
			result, err := ValidateName(name)
			if err != nil {
				t.Errorf("ValidateName(%q) returned error: %v", name, err)
			}
			if result != name {
				t.Errorf("ValidateName(%q) = %q, want %q", name, result, name)
			}
		})
	}
}

func TestValidateName_EmptyName(t *testing.T) {
	testCases := []string{
		"",
		"   ",
		"\t",
		"\n",
		"  \t  \n  ",
	}

	for _, name := range testCases {
		t.Run("empty_"+name, func(t *testing.T) {
			_, err := ValidateName(name)
			if err == nil {
				t.Errorf("ValidateName(%q) should return error for empty name", name)
			}
			if !errors.Is(err, ErrNameEmpty) {
				t.Errorf("ValidateName(%q) should return ErrNameEmpty, got %v", name, err)
			}
		})
	}
}

func TestValidateName_TooLongName(t *testing.T) {
	testCases := []string{
		strings.Repeat("a", 26),    // 26 characters
		strings.Repeat("x", 50),    // 50 characters
		strings.Repeat("long", 10), // 40 characters
	}

	for _, name := range testCases {
		t.Run("toolong_"+name[:10]+"...", func(t *testing.T) {
			_, err := ValidateName(name)
			if err == nil {
				t.Errorf("ValidateName(%q) should return error for name too long", name)
			}
			if !errors.Is(err, ErrNameTooLong) {
				t.Errorf("ValidateName(%q) should return ErrNameTooLong, got %v", name, err)
			}
		})
	}
}

func TestValidateName_TrimWhitespace(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"  Alice  ", "Alice"},
		{"\tBob\n", "Bob"},
		{"  user_name  ", "user_name"},
		{" \t test \n ", "test"},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			result, err := ValidateName(tc.input)
			if err != nil {
				t.Errorf("ValidateName(%q) returned error: %v", tc.input, err)
			}
			if result != tc.expected {
				t.Errorf("ValidateName(%q) = %q, want %q", tc.input, result, tc.expected)
			}
		})
	}
}

func TestValidateName_EdgeCases(t *testing.T) {
	testCases := []struct {
		name        string
		input       string
		expectError bool
		errorType   error
	}{
		{"exactly_25_chars", strings.Repeat("a", 25), false, nil},
		{"whitespace_trimmed_to_empty", "   ", true, ErrNameEmpty},
		{"whitespace_trimmed_to_valid", "  valid  ", false, nil},
		{"single_char", "a", false, nil},
		{"numbers_only", "123", false, nil},
		{"special_chars", "user_name-123.test", false, nil},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ValidateName(tc.input)

			if tc.expectError {
				if err == nil {
					t.Errorf("ValidateName(%q) should return error", tc.input)
				}
				if tc.errorType != nil && !errors.Is(err, tc.errorType) {
					t.Errorf("ValidateName(%q) should return %v, got %v", tc.input, tc.errorType, err)
				}
			} else {
				if err != nil {
					t.Errorf("ValidateName(%q) should not return error, got %v", tc.input, err)
				}
				if result == "" {
					t.Errorf("ValidateName(%q) should return non-empty result", tc.input)
				}
			}
		})
	}
}

func TestValidateName_ConcurrentAccess(t *testing.T) {
	// Test that ValidateName is safe for concurrent use
	const numGoroutines = 100
	const numIterations = 10

	done := make(chan bool, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer func() { done <- true }()

			for j := 0; j < numIterations; j++ {
				name := strings.Repeat("a", (id%25)+1) // 1-25 characters
				_, err := ValidateName(name)
				if err != nil {
					t.Errorf("Concurrent ValidateName failed: %v", err)
					return
				}
			}
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		<-done
	}
}

func TestValidateName_BoundaryConditions(t *testing.T) {
	testCases := []struct {
		name        string
		input       string
		expectError bool
		errorType   error
	}{
		{"empty_string", "", true, ErrNameEmpty},
		{"single_space", " ", true, ErrNameEmpty},
		{"single_char", "a", false, nil},
		{"max_length", strings.Repeat("a", 25), false, nil},
		{"over_max_length", strings.Repeat("a", 26), true, ErrNameTooLong},
		{"whitespace_only", "   \t\n   ", true, ErrNameEmpty},
		{"leading_trailing_spaces", "  valid  ", false, nil},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ValidateName(tc.input)

			if tc.expectError {
				if err == nil {
					t.Errorf("ValidateName(%q) should return error", tc.input)
				}
				if tc.errorType != nil && !errors.Is(err, tc.errorType) {
					t.Errorf("ValidateName(%q) should return %v, got %v", tc.input, tc.errorType, err)
				}
			} else {
				if err != nil {
					t.Errorf("ValidateName(%q) should not return error, got %v", tc.input, err)
				}
				if result == "" {
					t.Errorf("ValidateName(%q) should return non-empty result", tc.input)
				}
				// Verify trimming worked correctly
				if strings.TrimSpace(tc.input) != result {
					t.Errorf("ValidateName(%q) should return trimmed result %q, got %q", tc.input, strings.TrimSpace(tc.input), result)
				}
			}
		})
	}
}

func TestValidateName_SpecialCharacters(t *testing.T) {
	// Test various special characters that should be allowed
	validSpecialChars := []string{
		"user_name",
		"test-user",
		"user.name",
		"user123",
		"123user",
		"user_123-test.name",
	}

	for _, name := range validSpecialChars {
		t.Run(name, func(t *testing.T) {
			result, err := ValidateName(name)
			if err != nil {
				t.Errorf("ValidateName(%q) should accept special characters, got error: %v", name, err)
			}
			if result != name {
				t.Errorf("ValidateName(%q) = %q, want %q", name, result, name)
			}
		})
	}
}
