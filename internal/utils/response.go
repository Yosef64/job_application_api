package utils

// BaseResponse represents the standard API response format
type BaseResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Object  interface{} `json:"object"`
	Errors  []string    `json:"errors,omitempty"`
}

// PaginatedResponse represents the paginated API response format
type PaginatedResponse struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message"`
	Object     interface{} `json:"object"`
	PageNumber int         `json:"page_number"`
	PageSize   int         `json:"page_size"`
	TotalSize  int64       `json:"total_size"`
	Errors     []string    `json:"errors,omitempty"`
}

// PaginationRequest represents pagination parameters
type PaginationRequest struct {
	Page int `json:"page" form:"page" binding:"min=1"`
	Size int `json:"size" form:"size" binding:"min=1,max=100"`
}

// NewSuccessResponse creates a successful base response
func NewSuccessResponse(message string, data interface{}) *BaseResponse {
	return &BaseResponse{
		Success: true,
		Message: message,
		Object:  data,
	}
}

// NewErrorResponse creates an error base response
func NewErrorResponse(message string, errors []string) *BaseResponse {
	return &BaseResponse{
		Success: false,
		Message: message,
		Errors:  errors,
	}
}

// NewPaginatedResponse creates a successful paginated response
func NewPaginatedResponse(message string, data interface{}, page, size int, total int64) *PaginatedResponse {
	return &PaginatedResponse{
		Success:    true,
		Message:    message,
		Object:     data,
		PageNumber: page,
		PageSize:   size,
		TotalSize:  total,
	}
}

// NewPaginatedErrorResponse creates an error paginated response
func NewPaginatedErrorResponse(message string, errors []string) *PaginatedResponse {
	return &PaginatedResponse{
		Success: false,
		Message: message,
		Errors:  errors,
	}
}

// NewValidationErrorResponse creates a validation error response
func NewValidationErrorResponse(errors []string) *BaseResponse {
	return &BaseResponse{
		Success: false,
		Message: "Validation failed",
		Errors:  errors,
	}
}

// NewUnauthorizedResponse creates an unauthorized error response
func NewUnauthorizedResponse(message string) *BaseResponse {
	if message == "" {
		message = "Unauthorized access"
	}
	return &BaseResponse{
		Success: false,
		Message: message,
		Errors:  []string{message},
	}
}

// NewForbiddenResponse creates a forbidden error response
func NewForbiddenResponse(message string) *BaseResponse {
	if message == "" {
		message = "Forbidden: Insufficient permissions"
	}
	return &BaseResponse{
		Success: false,
		Message: message,
		Errors:  []string{message},
	}
}

// NewNotFoundResponse creates a not found error response
func NewNotFoundResponse(resource string) *BaseResponse {
	message := "Resource not found"
	if resource != "" {
		message = resource + " not found"
	}
	return &BaseResponse{
		Success: false,
		Message: message,
		Errors:  []string{message},
	}
}

// NewConflictResponse creates a conflict error response
func NewConflictResponse(message string) *BaseResponse {
	if message == "" {
		message = "Resource conflict"
	}
	return &BaseResponse{
		Success: false,
		Message: message,
		Errors:  []string{message},
	}
}

// NewInternalErrorResponse creates an internal server error response
func NewInternalErrorResponse() *BaseResponse {
	return &BaseResponse{
		Success: false,
		Message: "Internal server error",
		Errors:  []string{"An unexpected error occurred"},
	}
}