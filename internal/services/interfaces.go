package services

import (
	"context"
	"mime/multipart"

	"job-application-api/internal/models"
	"job-application-api/internal/repository"
	"job-application-api/internal/utils"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AuthService defines the interface for authentication operations
type AuthService interface {
	Register(ctx context.Context, req RegisterRequest) (*models.User, error)
	VerifyEmail(ctx context.Context, token string) error
	Login(ctx context.Context, email, password string) (string, error)
	ResendVerification(ctx context.Context, email string) error
}

// JobService defines the interface for job operations
type JobService interface {
	CreateJob(ctx context.Context, userID primitive.ObjectID, req CreateJobRequest) (*models.Job, error)
	UpdateJob(ctx context.Context, userID, jobID primitive.ObjectID, req UpdateJobRequest) (*models.Job, error)
	DeleteJob(ctx context.Context, userID, jobID primitive.ObjectID) error
	GetJobsByCompany(ctx context.Context, userID primitive.ObjectID, pagination utils.PaginationRequest, filter repository.JobFilter) (*utils.PaginatedResponse, error)
	BrowseJobs(ctx context.Context, pagination utils.PaginationRequest, filter repository.JobBrowseFilter) (*utils.PaginatedResponse, error)
	GetJobByID(ctx context.Context, jobID primitive.ObjectID) (*models.Job, error)
}

// ApplicationService defines the interface for application operations
type ApplicationService interface {
	ApplyForJob(ctx context.Context, userID, jobID primitive.ObjectID, req ApplicationRequest) (*models.Application, error)
	GetUserApplications(ctx context.Context, userID primitive.ObjectID, pagination utils.PaginationRequest, filter repository.ApplicationFilter) (*utils.PaginatedResponse, error)
	GetJobApplications(ctx context.Context, userID, jobID primitive.ObjectID, pagination utils.PaginationRequest, filter repository.ApplicationStatusFilter) (*utils.PaginatedResponse, error)
	UpdateApplicationStatus(ctx context.Context, userID, applicationID primitive.ObjectID, status models.ApplicationStatus) (*models.Application, error)
}

// EmailService defines the interface for email operations
type EmailService interface {
	SendVerificationEmail(ctx context.Context, email, token string) error
	SendApplicationNotification(ctx context.Context, companyEmail, jobTitle, applicantName string) error
	SendStatusUpdateNotification(ctx context.Context, applicantEmail, jobTitle string, status models.ApplicationStatus) error
}

// FileService defines the interface for file operations
type FileService interface {
	UploadResume(ctx context.Context, file multipart.File, filename string) (string, error)
	ValidateFileType(filename string) error
	ValidateFileSize(size int64) error
}

// Request/Response structures

// RegisterRequest represents user registration request
type RegisterRequest struct {
	Name     string `json:"name" binding:"required,alpha_space"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Role     string `json:"role" binding:"required,oneof=applicant company"`
}

// CreateJobRequest represents job creation request
type CreateJobRequest struct {
	Title       string `json:"title" binding:"required,min=1,max=100"`
	Description string `json:"description" binding:"required,min=20,max=2000"`
	Location    string `json:"location"`
	Status      string `json:"status" binding:"oneof=draft open"`
}

// UpdateJobRequest represents job update request
type UpdateJobRequest struct {
	Title       *string `json:"title" binding:"omitempty,min=1,max=100"`
	Description *string `json:"description" binding:"omitempty,min=20,max=2000"`
	Location    *string `json:"location"`
	Status      *string `json:"status" binding:"omitempty,oneof=draft open closed"`
}

// ApplicationRequest represents job application request
type ApplicationRequest struct {
	CoverLetter string `json:"cover_letter" binding:"max=200"`
	// Resume file will be handled separately in the handler
} 