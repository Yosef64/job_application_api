package middleware

import (
	"fmt"
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

// AppError represents an application-specific error
type AppError struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Type    string   `json:"type"`
	Errors  []string `json:"errors,omitempty"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if len(e.Errors) > 0 {
		return fmt.Sprintf("%s: %v", e.Message, e.Errors)
	}
	return e.Message
}

// Error constants
const (
	ErrTypeValidation   = "validation_error"
	ErrTypeAuth         = "authentication_error"
	ErrTypeAuthorization = "authorization_error"
	ErrTypeNotFound     = "not_found_error"
	ErrTypeConflict     = "conflict_error"
	ErrTypeInternal     = "internal_error"
)

// ErrorHandlerMiddleware provides centralized error handling
func ErrorHandlerMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		if err, ok := recovered.(string); ok {
			log.Printf("Panic recovered: %s", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Internal server error",
				"errors":  []string{"An unexpected error occurred"},
			})
		} else if err, ok := recovered.(error); ok {
			log.Printf("Panic recovered: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Internal server error",
				"errors":  []string{err.Error()},
			})
		} else {
			log.Printf("Panic recovered: %v", recovered)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Internal server error",
				"errors":  []string{"An unexpected error occurred"},
			})
		}
		
		// Log stack trace for debugging
		log.Printf("Stack trace: %s", debug.Stack())
	})
}

// ValidationError creates a validation error response
func ValidationError(errors []string) *AppError {
	return &AppError{
		Code:    http.StatusBadRequest,
		Message: "Validation failed",
		Type:    ErrTypeValidation,
		Errors:  errors,
	}
}

// AuthenticationError creates an authentication error response
func AuthenticationError(message string) *AppError {
	return &AppError{
		Code:    http.StatusUnauthorized,
		Message: message,
		Type:    ErrTypeAuth,
	}
}

// AuthorizationError creates an authorization error response
func AuthorizationError(message string) *AppError {
	return &AppError{
		Code:    http.StatusForbidden,
		Message: message,
		Type:    ErrTypeAuthorization,
	}
}

// NotFoundError creates a not found error response
func NotFoundError(message string) *AppError {
	return &AppError{
		Code:    http.StatusNotFound,
		Message: message,
		Type:    ErrTypeNotFound,
	}
}

// ConflictError creates a conflict error response
func ConflictError(message string) *AppError {
	return &AppError{
		Code:    http.StatusConflict,
		Message: message,
		Type:    ErrTypeConflict,
	}
}

// InternalError creates an internal error response
func InternalError(message string) *AppError {
	return &AppError{
		Code:    http.StatusInternalServerError,
		Message: message,
		Type:    ErrTypeInternal,
	}
}

// HandleError handles errors and sends appropriate HTTP responses
func HandleError(c *gin.Context, err error) {
	log.Printf("Error occurred: %v", err)
	
	// Check if it's an AppError
	if appErr, ok := err.(*AppError); ok {
		c.JSON(appErr.Code, gin.H{
			"success": false,
			"message": appErr.Message,
			"type":    appErr.Type,
			"errors":  appErr.Errors,
		})
		return
	}
	
	// Default internal server error
	c.JSON(http.StatusInternalServerError, gin.H{
		"success": false,
		"message": "Internal server error",
		"type":    ErrTypeInternal,
		"errors":  []string{"An unexpected error occurred"},
	})
} 