package handlers

import (
	"net/http"

	"job-application-api/internal/services"
	"job-application-api/internal/utils"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService services.AuthService
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req services.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewValidationErrorResponse([]string{err.Error()}))
		return
	}

	user, err := h.authService.Register(c.Request.Context(), req)
	if err != nil {
		// Check for specific error types
		if err.Error() == "user with this email already exists" {
			c.JSON(http.StatusConflict, utils.NewConflictResponse(err.Error()))
			return
		}
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusCreated, utils.NewSuccessResponse("User registered successfully. Please check your email for verification.", user))
}

// Login handles user login
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login request"
// @Success 200 {object} utils.BaseResponse
// @Failure 400 {object} utils.BaseResponse
// @Failure 401 {object} utils.BaseResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.NewValidationErrorResponse([]string{err.Error()}))
		return
	}

	token, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if err.Error() == "email not verified" {
			c.JSON(http.StatusUnauthorized, utils.NewErrorResponse("Email not verified", []string{err.Error()}))
			return
		}
		c.JSON(http.StatusUnauthorized, utils.NewErrorResponse("Invalid credentials", []string{err.Error()}))
		return
	}

	c.JSON(http.StatusOK, utils.NewSuccessResponse("Login successful", gin.H{"token": token}))
}

// VerifyEmail handles email verification
// @Summary Verify email address
// @Description Verify user email with verification token
// @Tags auth
// @Accept json
// @Produce json
// @Param token query string true "Verification token"
// @Success 200 {object} utils.BaseResponse
// @Failure 400 {object} utils.BaseResponse
// @Failure 404 {object} utils.BaseResponse
// @Router /auth/verify-email [get]
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Verification token is required", []string{"verification token is required"}))
		return
	}

	err := h.authService.VerifyEmail(c.Request.Context(), token)
	if err != nil {
		if err.Error() == "invalid verification token" {
			c.JSON(http.StatusNotFound, utils.NewNotFoundResponse("Verification token"))
			return
		}
		if err.Error() == "verification token expired" {
			c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Verification token expired", []string{err.Error()}))
			return
		}
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusOK, utils.NewSuccessResponse("Email verified successfully", nil))
}

// ResendVerification handles resending verification email
// @Summary Resend verification email
// @Description Resend email verification token
// @Tags auth
// @Accept json
// @Produce json
// @Param email query string true "User email"
// @Success 200 {object} utils.BaseResponse
// @Failure 400 {object} utils.BaseResponse
// @Failure 404 {object} utils.BaseResponse
// @Router /auth/resend-verification [post]
func (h *AuthHandler) ResendVerification(c *gin.Context) {
	email := c.Query("email")
	if email == "" {
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Email is required", []string{"email is required"}))
		return
	}

	err := h.authService.ResendVerification(c.Request.Context(), email)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, utils.NewNotFoundResponse("User"))
			return
		}
		if err.Error() == "email already verified" {
			c.JSON(http.StatusBadRequest, utils.NewErrorResponse("Email already verified", []string{err.Error()}))
			return
		}
		c.JSON(http.StatusBadRequest, utils.NewErrorResponse(err.Error(), []string{err.Error()}))
		return
	}

	c.JSON(http.StatusOK, utils.NewSuccessResponse("Verification email sent successfully", nil))
}

// LoginRequest represents the login request structure
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
} 