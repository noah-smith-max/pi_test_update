package flutter_utils

import (
	"testing"
)

func TestParseVersionConstraint(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "GreaterThanOrEqual",
			input:    ">=3.24.0",
			expected: "3.24.0",
		},
		{
			name:     "GreaterThanOrEqualWithRange",
			input:    ">=3.24.0 <4.0.0",
			expected: "3.24.0",
		},
		{
			name:     "SimpleVersion",
			input:    "3.24.0",
			expected: "3.24.0",
		},
		{
			name:     "CaretVersion",
			input:    "^3.24.0",
			expected: "3.24.0",
		},
		{
			name:     "TildeVersion",
			input:    "~3.24.0",
			expected: "3.24.0",
		},
		{
			name:     "GreaterThan",
			input:    ">3.24.0",
			expected: "3.24.0",
		},
		{
			name:     "LessThan",
			input:    "<4.0.0",
			expected: "4.0.0",
		},
		{
			name:     "LessThanOrEqual",
			input:    "<=4.0.0",
			expected: "4.0.0",
		},
		{
			name:     "WithQuotes",
			input:    "\"3.24.0\"",
			expected: "3.24.0",
		},
		{
			name:     "WithSingleQuotes",
			input:    "'3.24.0'",
			expected: "3.24.0",
		},
		{
			name:     "WithSpaces",
			input:    "  3.24.0  ",
			expected: "3.24.0",
		},
		{
			name:     "ComplexRange",
			input:    ">=3.5.0 <4.0.0",
			expected: "3.5.0",
		},
		{
			name:     "CaretWithQuotes",
			input:    "^3.24.0",
			expected: "3.24.0",
		},
		{
			name:     "TildeWithQuotes",
			input:    "~3.24.0",
			expected: "3.24.0",
		},
		{
			name:     "EmptyString",
			input:    "",
			expected: "",
		},
		{
			name:     "OnlyWhitespace",
			input:    "   ",
			expected: "",
		},
		{
			name:     "OnlyQuotes",
			input:    "\"\"",
			expected: "",
		},
		{
			name:     "GreaterThanOrEqualWithQuotes",
			input:    "\">=3.24.0\"",
			expected: "3.24.0",
		},
		{
			name:     "CaretWithRange",
			input:    "^3.24.0 <4.0.0",
			expected: "3.24.0",
		},
		{
			name:     "TildeWithRange",
			input:    "~3.24.0 <4.0.0",
			expected: "3.24.0",
		},
		{
			name:     "TwoPartVersion",
			input:    ">=3.24",
			expected: "3.24",
		},
		{
			name:     "OnePartVersion",
			input:    "3",
			expected: "3",
		},
		{
			name:     "GreaterThanWithRange",
			input:    ">3.24.0 <4.0.0",
			expected: "3.24.0",
		},
		{
			name:     "LessThanOnly",
			input:    "<4.0.0",
			expected: "4.0.0",
		},
		{
			name:     "LessThanOrEqualOnly",
			input:    "<=4.0.0",
			expected: "4.0.0",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ParseVersionConstraint(tc.input)
			if result != tc.expected {
				t.Errorf("ParseVersionConstraint(%q) = %q, expected %q", tc.input, result, tc.expected)
			}
		})
	}
}
