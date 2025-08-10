package utils

import (
	"testing"
)

func TestValidateNameFormat(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"Valid name", "John Doe", true},
		{"Valid name with different case", "jane smith", true},
		{"Empty string", "", false},
		{"Only spaces", "   ", false},
		{"Single name", "John", false},
		{"Three names", "John Middle Doe", false},
		{"Name with numbers", "John2 Doe", false},
		{"Name with special chars", "John@ Doe", false},
		{"Multiple spaces", "John  Doe", false},
		{"Leading space", " John Doe", true}, // Function trims spaces
		{"Trailing space", "John Doe ", true}, // Function trims spaces
		{"Empty first name", " Doe", false},
		{"Empty last name", "John ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateNameFormat(tt.input)
			if result != tt.expected {
				t.Errorf("ValidateNameFormat(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestValidatePasswordStrength(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"Valid password", "Password123!", true},
		{"Too short", "Pass1!", false},
		{"No uppercase", "password123!", false},
		{"No lowercase", "PASSWORD123!", false},
		{"No number", "Password!", false},
		{"No special char", "Password123", false},
		{"Multiple issues", "pass", false},
		{"Empty", "", false},
		{"Minimum valid length", "Aa1!Aa1!", true}, // 8 chars with all requirements
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsPasswordSecure(tt.input)
			if result != tt.expected {
				t.Errorf("IsPasswordSecure(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"Valid email", "test@example.com", true},
		{"Valid email with subdomain", "user@mail.example.com", true},
		{"Valid email with numbers", "user123@example.com", true},
		{"Valid email with dots", "user.name@example.com", true},
		{"Valid email with plus", "user+tag@example.com", true},
		{"Empty string", "", false},
		{"No @ symbol", "testexample.com", false},
		{"No domain", "test@", false},
		{"No local part", "@example.com", false},
		{"Multiple @ symbols", "test@@example.com", false},
		{"No TLD", "test@example", false},
		{"Invalid TLD", "test@example.c", false},
		{"Spaces", "test @example.com", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateEmail(tt.input)
			if result != tt.expected {
				t.Errorf("ValidateEmail(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestGetPasswordStrengthErrors(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int // number of errors expected
	}{
		{"Valid password", "Password123!", 0},
		{"Too short", "Pass1!", 1},
		{"No uppercase", "password123!", 1},
		{"No lowercase", "PASSWORD123!", 1},
		{"No number", "Password!", 1},
		{"No special char", "Password123", 1},
		{"Multiple issues", "pass", 4}, // short, no upper, no number, no special
		{"Empty", "", 5},               // short, no upper, no lower, no number, no special
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := GetPasswordStrengthErrors(tt.input)
			if len(errors) != tt.expected {
				t.Errorf("GetPasswordStrengthErrors(%q) returned %d errors, want %d. Errors: %v", 
					tt.input, len(errors), tt.expected, errors)
			}
		})
	}
}

func TestGetNameFormatError(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		hasError bool
	}{
		{"Valid name", "John Doe", false},
		{"Empty string", "", true},
		{"Only spaces", "   ", true},
		{"Single name", "John", true},
		{"Multiple spaces", "John  Doe", true},
		{"Numbers in name", "John2 Doe", true},
		{"Special chars", "John@ Doe", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			error := GetNameFormatError(tt.input)
			hasError := error != ""
			if hasError != tt.hasError {
				t.Errorf("GetNameFormatError(%q) hasError = %v, want %v. Error: %s", 
					tt.input, hasError, tt.hasError, error)
			}
		})
	}
}

func TestCustomValidator(t *testing.T) {
	validator := NewCustomValidator()

	// Test struct for validation
	type TestStruct struct {
		Name     string `validate:"required,alpha_space"`
		Password string `validate:"required,strong_password"`
		Email    string `validate:"required,email"`
	}

	tests := []struct {
		name      string
		input     TestStruct
		shouldErr bool
	}{
		{
			name: "Valid struct",
			input: TestStruct{
				Name:     "John Doe",
				Password: "Password123!",
				Email:    "john@example.com",
			},
			shouldErr: false,
		},
		{
			name: "Invalid name",
			input: TestStruct{
				Name:     "John",
				Password: "Password123!",
				Email:    "john@example.com",
			},
			shouldErr: true,
		},
		{
			name: "Invalid password",
			input: TestStruct{
				Name:     "John Doe",
				Password: "weak",
				Email:    "john@example.com",
			},
			shouldErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.Validate(tt.input)
			hasError := err != nil
			if hasError != tt.shouldErr {
				t.Errorf("CustomValidator.Validate() error = %v, shouldErr %v", err, tt.shouldErr)
			}
		})
	}
}