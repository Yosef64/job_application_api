package utils

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
)

// CustomValidator wraps the validator instance with custom validation rules
type CustomValidator struct {
	validator *validator.Validate
}

// NewCustomValidator creates a new custom validator instance
func NewCustomValidator() *CustomValidator {
	v := validator.New()
	
	// Register custom validation functions
	v.RegisterValidation("alpha_space", validateAlphaSpace)
	v.RegisterValidation("strong_password", validateStrongPassword)
	
	return &CustomValidator{
		validator: v,
	}
}

// Validate validates a struct using the custom validator
func (cv *CustomValidator) Validate(i interface{}) error {
	return cv.validator.Struct(i)
}

// validateAlphaSpace validates that a string contains only alphabets and single spaces
// Format: alphabets with single space between first and last name
func validateAlphaSpace(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	
	// Check if empty
	if value == "" {
		return false
	}
	
	// Trim spaces and check if it's not empty after trimming
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return false
	}
	
	// Check for multiple consecutive spaces
	if strings.Contains(trimmed, "  ") {
		return false
	}
	
	// Check if starts or ends with space (after initial trim, this shouldn't happen)
	if strings.HasPrefix(trimmed, " ") || strings.HasSuffix(trimmed, " ") {
		return false
	}
	
	// Split by space and validate each part
	parts := strings.Split(trimmed, " ")
	
	// Should have exactly 2 parts (first name and last name)
	if len(parts) != 2 {
		return false
	}
	
	// Each part should contain only alphabets
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, char := range part {
			if !unicode.IsLetter(char) {
				return false
			}
		}
	}
	
	return true
}

// validateStrongPassword validates password strength
// Requirements: 8+ chars, uppercase, lowercase, number, special char
func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	
	// Check minimum length
	if len(password) < 8 {
		return false
	}
	
	var (
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)
	
	// Check each character
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}
	
	return hasUpper && hasLower && hasNumber && hasSpecial
}

// ValidateNameFormat validates name format (alphabets with single space)
func ValidateNameFormat(name string) bool {
	if name == "" {
		return false
	}
	
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return false
	}
	
	// Check for multiple consecutive spaces
	if strings.Contains(trimmed, "  ") {
		return false
	}
	
	// Split by space and validate each part
	parts := strings.Split(trimmed, " ")
	
	// Should have exactly 2 parts (first name and last name)
	if len(parts) != 2 {
		return false
	}
	
	// Each part should contain only alphabets
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, char := range part {
			if !unicode.IsLetter(char) {
				return false
			}
		}
	}
	
	return true
}

// ValidateEmail validates email format using regex
func ValidateEmail(email string) bool {
	if email == "" {
		return false
	}
	
	// Basic email regex pattern
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// GetPasswordStrengthErrors returns specific password strength error messages
func GetPasswordStrengthErrors(password string) []string {
	var errors []string
	
	if len(password) < 8 {
		errors = append(errors, "Password must be at least 8 characters long")
	}
	
	var (
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)
	
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}
	
	if !hasUpper {
		errors = append(errors, "Password must contain at least one uppercase letter")
	}
	if !hasLower {
		errors = append(errors, "Password must contain at least one lowercase letter")
	}
	if !hasNumber {
		errors = append(errors, "Password must contain at least one number")
	}
	if !hasSpecial {
		errors = append(errors, "Password must contain at least one special character")
	}
	
	return errors
}

// GetNameFormatError returns name format error message
func GetNameFormatError(name string) string {
	if name == "" {
		return "Name is required"
	}
	
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "Name cannot be empty or contain only spaces"
	}
	
	if strings.Contains(trimmed, "  ") {
		return "Name cannot contain multiple consecutive spaces"
	}
	
	parts := strings.Split(trimmed, " ")
	if len(parts) != 2 {
		return "Name must contain exactly first name and last name separated by a single space"
	}
	
	for _, part := range parts {
		if part == "" {
			return "Both first name and last name are required"
		}
		for _, char := range part {
			if !unicode.IsLetter(char) {
				return "Name must contain only alphabetic characters"
			}
		}
	}
	
	return ""
}