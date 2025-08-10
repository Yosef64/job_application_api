package repository

import (
	"context"

	"job-application-api/internal/models"
	"job-application-api/internal/utils"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.User, error)
	GetByVerifyToken(ctx context.Context, token string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	CheckEmailExists(ctx context.Context, email string) (bool, error)
}

// JobRepository defines the interface for job data operations
type JobRepository interface {
	Create(ctx context.Context, job *models.Job) error
	Update(ctx context.Context, job *models.Job) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.Job, error)
	GetByCompany(ctx context.Context, userID primitive.ObjectID, pagination utils.PaginationRequest, filter JobFilter) ([]*models.Job, int64, error)
	Browse(ctx context.Context, pagination utils.PaginationRequest, filter JobBrowseFilter) ([]*models.Job, int64, error)
}

// ApplicationRepository defines the interface for application data operations
type ApplicationRepository interface {
	Create(ctx context.Context, application *models.Application) error
	Update(ctx context.Context, application *models.Application) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.Application, error)
	GetByUserAndJob(ctx context.Context, userID, jobID primitive.ObjectID) (*models.Application, error)
	GetByUser(ctx context.Context, userID primitive.ObjectID, pagination utils.PaginationRequest, filter ApplicationFilter) ([]*models.Application, int64, error)
	GetByJob(ctx context.Context, jobID primitive.ObjectID, pagination utils.PaginationRequest, filter ApplicationStatusFilter) ([]*models.Application, int64, error)
}

// JobFilter represents filters for job queries
type JobFilter struct {
	Status string `json:"status"`
}

// JobBrowseFilter represents filters for job browsing
type JobBrowseFilter struct {
	Title    string `json:"title"`
	Location string `json:"location"`
	Company  string `json:"company"`
}

// ApplicationFilter represents filters for application queries
type ApplicationFilter struct {
	Company string `json:"company"`
	Status  string `json:"status"`
}

// ApplicationStatusFilter represents filters for application status queries
type ApplicationStatusFilter struct {
	Status string `json:"status"`
} 