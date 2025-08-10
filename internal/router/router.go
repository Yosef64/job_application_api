package router

import (
	"time"

	"github.com/gin-gonic/gin"

	"job-application-api/internal/config"
	"job-application-api/internal/handlers"
	"job-application-api/internal/middleware"
)

// SetupRouter configures and returns the Gin router with all routes and middleware
func SetupRouter(
	cfg *config.Config,
	authHandler *handlers.AuthHandler,
	jobHandler *handlers.JobHandler,
	applicationHandler *handlers.ApplicationHandler,
) *gin.Engine {
	// Set Gin mode based on environment
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create router
	router := gin.New()

	// Global middleware
	router.Use(middleware.ErrorHandlerMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.SecurityHeadersMiddleware())
	router.Use(middleware.RateLimitMiddleware(cfg.RateLimitPerMinute, time.Minute))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"message": "Job Application API is running",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Authentication routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/verify-email", authHandler.VerifyEmail)
			auth.POST("/resend-verification", authHandler.ResendVerification)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			// Job routes
			jobs := protected.Group("/jobs")
			{
				jobs.POST("", middleware.RequireRole("company"), jobHandler.CreateJob)
				jobs.PUT("/:id", middleware.RequireRole("company"), jobHandler.UpdateJob)
				jobs.DELETE("/:id", middleware.RequireRole("company"), jobHandler.DeleteJob)
				jobs.GET("/browse", jobHandler.BrowseJobs)
				jobs.GET("/:id", jobHandler.GetJobByID)
				jobs.GET("/my-jobs", middleware.RequireRole("company"), jobHandler.GetMyJobs)
			}

			// Application routes
			applications := protected.Group("/applications")
			{
				applications.GET("/my-applications", middleware.RequireRole("applicant"), applicationHandler.GetMyApplications)
				applications.PUT("/:id/status", middleware.RequireRole("company"), applicationHandler.UpdateApplicationStatus)
			}

			// Job application submission (protected by job ID)
			api.POST("/jobs/:id/apply", middleware.RequireRole("applicant"), applicationHandler.ApplyForJob)
			api.GET("/jobs/:id/applications", middleware.RequireRole("company"), applicationHandler.GetJobApplications)
		}
	}

	return router
} 