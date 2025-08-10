package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"job-application-api/internal/config"
	"job-application-api/internal/utils"
)

// AuthMiddleware validates JWT tokens and sets user context
func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		
		token, err := utils.ExtractTokenFromHeader(authHeader)
		if err != nil {
			c.JSON(http.StatusUnauthorized, utils.BaseResponse{
				Success: false,
				Message: "Unauthorized: " + err.Error(),
				Object:  nil,
				Errors:  []string{err.Error()},
			})
			c.Abort()
			return
		}

		claims, err := utils.ValidateJWT(token, cfg.JWTSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, utils.BaseResponse{
				Success: false,
				Message: "Unauthorized: Invalid token",
				Object:  nil,
				Errors:  []string{err.Error()},
			})
			c.Abort()
			return
		}

		// Set user context for use in handlers
		c.Set("user_id", claims.UserID)
		c.Set("user_role", claims.Role)
		
		c.Next()
	}
}

// RequireRole middleware ensures user has specific role
func RequireRole(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			c.JSON(http.StatusUnauthorized, utils.BaseResponse{
				Success: false,
				Message: "Unauthorized: User role not found",
				Object:  nil,
				Errors:  []string{"User role not found in context"},
			})
			c.Abort()
			return
		}

		if userRole != requiredRole {
			c.JSON(http.StatusForbidden, utils.BaseResponse{
				Success: false,
				Message: "Forbidden: Insufficient permissions",
				Object:  nil,
				Errors:  []string{"User does not have required role: " + requiredRole},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// GetUserIDFromContext extracts user ID from gin context
func GetUserIDFromContext(c *gin.Context) (primitive.ObjectID, error) {
	userID, exists := c.Get("user_id")
	if !exists {
		return primitive.NilObjectID, errors.New("user ID not found in context")
	}

	objectID, ok := userID.(primitive.ObjectID)
	if !ok {
		return primitive.NilObjectID, errors.New("invalid user ID format")
	}

	return objectID, nil
}

// GetUserRoleFromContext extracts user role from gin context
func GetUserRoleFromContext(c *gin.Context) (string, error) {
	userRole, exists := c.Get("user_role")
	if !exists {
		return "", errors.New("user role not found in context")
	}
	
	role, ok := userRole.(string)
	if !ok {
		return "", errors.New("invalid user role format")
	}

	return role, nil
}