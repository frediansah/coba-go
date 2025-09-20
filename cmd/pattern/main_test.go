package main

// catatan

import (
	"testing"
)

func TestValidateInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
		hasError bool
		errorMsg string
	}{
		{
			name:     "Valid positive number",
			input:    "5",
			expected: 5,
			hasError: false,
		},
		{
			name:     "Valid single digit",
			input:    "1",
			expected: 1,
			hasError: false,
		},
		{
			name:     "Valid large number",
			input:    "100",
			expected: 100,
			hasError: false,
		},
		{
			name:     "Empty input",
			input:    "",
			expected: 0,
			hasError: true,
			errorMsg: "input tidak boleh kosong",
		},
		{
			name:     "Whitespace only input",
			input:    "   ",
			expected: 0,
			hasError: true,
			errorMsg: "input tidak boleh kosong",
		},
		{
			name:     "Non-numeric input",
			input:    "abc",
			expected: 0,
			hasError: true,
			errorMsg: "input harus berupa angka",
		},
		{
			name:     "Mixed alphanumeric input",
			input:    "5abc",
			expected: 0,
			hasError: true,
			errorMsg: "input harus berupa angka",
		},
		{
			name:     "Zero input",
			input:    "0",
			expected: 0,
			hasError: true,
			errorMsg: "angka harus positif",
		},
		{
			name:     "Negative number",
			input:    "-5",
			expected: 0,
			hasError: true,
			errorMsg: "angka harus positif",
		},
		{
			name:     "Decimal number",
			input:    "5.5",
			expected: 0,
			hasError: true,
			errorMsg: "input harus berupa angka",
		},
		{
			name:     "Input with leading/trailing spaces",
			input:    "  5  ",
			expected: 5,
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validateInput(tt.input)

			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got none")
					return
				}
				if err.Error() != tt.errorMsg {
					t.Errorf("Expected error message '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
					return
				}
				if result != tt.expected {
					t.Errorf("Expected %d, got %d", tt.expected, result)
				}
			}
		})
	}
}

func TestGenerateStarPattern(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected string
	}{
		{
			name:     "Pattern for 1",
			input:    1,
			expected: "*\n",
		},
		{
			name:     "Pattern for 2",
			input:    2,
			expected: "*\n**\n",
		},
		{
			name:     "Pattern for 3",
			input:    3,
			expected: "*\n**\n***\n",
		},
		{
			name:     "Pattern for 5",
			input:    5,
			expected: "*\n**\n***\n****\n*****\n",
		},
		{
			name:     "Pattern for 0",
			input:    0,
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateStarPattern(tt.input)
			if result != tt.expected {
				t.Errorf("Expected:\n%q\nGot:\n%q", tt.expected, result)
			}
		})
	}
}

func TestProcessInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		hasError bool
		errorMsg string
	}{
		{
			name:     "Valid input with pattern",
			input:    "3",
			expected: "*\n**\n***\n",
			hasError: false,
		},
		{
			name:     "Valid input single star",
			input:    "1",
			expected: "*\n",
			hasError: false,
		},
		{
			name:     "Empty input",
			input:    "",
			expected: "",
			hasError: true,
			errorMsg: "input tidak boleh kosong",
		},
		{
			name:     "Invalid input - non-numeric",
			input:    "abc",
			expected: "",
			hasError: true,
			errorMsg: "input harus berupa angka",
		},
		{
			name:     "Invalid input - negative",
			input:    "-3",
			expected: "",
			hasError: true,
			errorMsg: "angka harus positif",
		},
		{
			name:     "Invalid input - zero",
			input:    "0",
			expected: "",
			hasError: true,
			errorMsg: "angka harus positif",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := processInput(tt.input)

			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error but got none")
					return
				}
				if err.Error() != tt.errorMsg {
					t.Errorf("Expected error message '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
					return
				}
				if result != tt.expected {
					t.Errorf("Expected:\n%q\nGot:\n%q", tt.expected, result)
				}
			}
		})
	}
}

// Benchmark tests
func BenchmarkValidateInput(b *testing.B) {
	for i := 0; i < b.N; i++ {
		validateInput("5")
	}
}

func BenchmarkGenerateStarPattern(b *testing.B) {
	for i := 0; i < b.N; i++ {
		generateStarPattern(10)
	}
}

func BenchmarkProcessInput(b *testing.B) {
	for i := 0; i < b.N; i++ {
		processInput("5")
	}
}
