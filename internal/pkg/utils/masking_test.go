package utils

import "testing"

func TestMaskBeginning(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		keepLast int
		expected string
	}{
		{
			name:     "empty string",
			input:    "",
			keepLast: 4,
			expected: "",
		},
		{
			name:     "string shorter than keepLast",
			input:    "abc",
			keepLast: 5,
			expected: "abc",
		},
		{
			name:     "string equal to keepLast",
			input:    "abcd",
			keepLast: 4,
			expected: "abcd",
		},
		{
			name:     "normal case - keep last 4",
			input:    "1234567890",
			keepLast: 4,
			expected: "******7890",
		},
		{
			name:     "normal case - keep last 2",
			input:    "password123",
			keepLast: 2,
			expected: "*********23",
		},
		{
			name:     "keep last 0 - mask all",
			input:    "secret",
			keepLast: 0,
			expected: "******",
		},
		{
			name:     "single character with keepLast 0",
			input:    "a",
			keepLast: 0,
			expected: "*",
		},
		{
			name:     "email masking",
			input:    "user@example.com",
			keepLast: 12,
			expected: "****@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaskBeginning(tt.input, tt.keepLast)
			if result != tt.expected {
				t.Errorf("MaskBeginning(%q, %d) = %q, want %q", tt.input, tt.keepLast, result, tt.expected)
			}
		})
	}
}

func TestMaskEnd(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		keepStart int
		expected  string
	}{
		{
			name:      "empty string",
			input:     "",
			keepStart: 4,
			expected:  "",
		},
		{
			name:      "string shorter than keepStart",
			input:     "abc",
			keepStart: 5,
			expected:  "abc",
		},
		{
			name:      "string equal to keepStart",
			input:     "abcd",
			keepStart: 4,
			expected:  "abcd",
		},
		{
			name:      "normal case - keep first 4",
			input:     "1234567890",
			keepStart: 4,
			expected:  "1234****",
		},
		{
			name:      "normal case - keep first 2",
			input:     "password123",
			keepStart: 2,
			expected:  "pa**",
		},
		{
			name:      "keep first 0 - no masking",
			input:     "secret",
			keepStart: 0,
			expected:  "",
		},
		{
			name:      "single character with keepStart 1",
			input:     "a",
			keepStart: 1,
			expected:  "a",
		},
		{
			name:      "credit card masking",
			input:     "1234567812345678",
			keepStart: 4,
			expected:  "1234****",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaskEnd(tt.input, tt.keepStart)
			if result != tt.expected {
				t.Errorf("MaskEnd(%q, %d) = %q, want %q", tt.input, tt.keepStart, result, tt.expected)
			}
		})
	}
}

func TestMaskAll(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: "****MASKED****",
		},
		{
			name:     "short string",
			input:    "abc",
			expected: "****MASKED****",
		},
		{
			name:     "long string",
			input:    "this is a very long sensitive string",
			expected: "****MASKED****",
		},
		{
			name:     "password",
			input:    "SuperSecret123!",
			expected: "****MASKED****",
		},
		{
			name:     "special characters",
			input:    "!@#$%^&*()",
			expected: "****MASKED****",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaskAll(tt.input)
			if result != tt.expected {
				t.Errorf("MaskAll(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
