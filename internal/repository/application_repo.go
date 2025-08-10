package repository

import (
	"context"
	"errors"
	"time"

	"job-application-api/internal/config"
	"job-application-api/internal/models"
	"job-application-api/internal/utils"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ApplicationRepositoryImpl implements ApplicationRepository interface
type ApplicationRepositoryImpl struct {
	db     *config.Database
	config *config.Config
}

// NewApplicationRepository creates a new application repository instance
func NewApplicationRepository(db *config.Database, config *config.Config) ApplicationRepository {
	return &ApplicationRepositoryImpl{
		db:     db,
		config: config,
	}
}

// Create creates a new application in the database
func (r *ApplicationRepositoryImpl) Create(ctx context.Context, application *models.Application) error {
	collection := r.db.GetCollection("applications")
	
	// Set timestamps
	now := time.Now()
	application.AppliedAt = now
	application.UpdatedAt = now
	
	// Generate ObjectID if not set
	if application.ID.IsZero() {
		application.ID = primitive.NewObjectID()
	}
	
	// Check if application already exists for this user and job
	existing, err := r.GetByUserAndJob(ctx, application.ApplicantID, application.JobID)
	if err == nil && existing != nil {
		return errors.New("application already exists for this job")
	}
	
	_, err = collection.InsertOne(ctx, application)
	return err
}

// Update updates an existing application
func (r *ApplicationRepositoryImpl) Update(ctx context.Context, application *models.Application) error {
	collection := r.db.GetCollection("applications")
	
	// Update timestamp
	application.UpdatedAt = time.Now()
	
	// Use upsert to handle both insert and update
	filter := bson.M{"_id": application.ID}
	update := bson.M{"$set": application}
	
	_, err := collection.UpdateOne(ctx, filter, update)
	return err
}

// GetByID retrieves an application by ID
func (r *ApplicationRepositoryImpl) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Application, error) {
	collection := r.db.GetCollection("applications")
	
	var application models.Application
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(&application)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("application not found")
		}
		return nil, err
	}
	
	return &application, nil
}

// GetByUserAndJob retrieves an application by user ID and job ID
func (r *ApplicationRepositoryImpl) GetByUserAndJob(ctx context.Context, userID, jobID primitive.ObjectID) (*models.Application, error) {
	collection := r.db.GetCollection("applications")
	
	var application models.Application
	err := collection.FindOne(ctx, bson.M{
		"applicant_id": userID,
		"job_id":       jobID,
	}).Decode(&application)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil // Return nil if no application found (not an error)
		}
		return nil, err
	}
	
	return &application, nil
}

// GetByUser retrieves applications submitted by a specific user with pagination and filtering
func (r *ApplicationRepositoryImpl) GetByUser(ctx context.Context, userID primitive.ObjectID, pagination utils.PaginationRequest, filter ApplicationFilter) ([]*models.Application, int64, error) {
	collection := r.db.GetCollection("applications")
	
	// Build filter
	bsonFilter := bson.M{"applicant_id": userID}
	if filter.Status != "" {
		bsonFilter["status"] = filter.Status
	}
	if filter.Company != "" {
		// This would require a join with jobs and users collections
		// For now, we'll implement a simpler approach
		// TODO: Implement company name filtering through aggregation pipeline
	}
	
	// Get total count
	total, err := collection.CountDocuments(ctx, bsonFilter)
	if err != nil {
		return nil, 0, err
	}
	
	// Set default pagination values
	if pagination.Page < 1 {
		pagination.Page = 1
	}
	if pagination.Size < 1 {
		pagination.Size = 10
	}
	
	// Calculate skip value
	skip := int64((pagination.Page - 1) * pagination.Size)
	
	// Find options
	findOptions := options.Find().
		SetSkip(skip).
		SetLimit(int64(pagination.Size)).
		SetSort(bson.D{{Key: "applied_at", Value: -1}}) // Sort by application date descending
	
	// Execute query
	cursor, err := collection.Find(ctx, bsonFilter, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	
	// Decode results
	var applications []*models.Application
	if err = cursor.All(ctx, &applications); err != nil {
		return nil, 0, err
	}
	
	return applications, total, nil
}

// GetByJob retrieves applications for a specific job with pagination and status filtering
func (r *ApplicationRepositoryImpl) GetByJob(ctx context.Context, jobID primitive.ObjectID, pagination utils.PaginationRequest, filter ApplicationStatusFilter) ([]*models.Application, int64, error) {
	collection := r.db.GetCollection("applications")
	
	// Build filter
	bsonFilter := bson.M{"job_id": jobID}
	if filter.Status != "" {
		bsonFilter["status"] = filter.Status
	}
	
	// Get total count
	total, err := collection.CountDocuments(ctx, bsonFilter)
	if err != nil {
		return nil, 0, err
	}
	
	// Set default pagination values
	if pagination.Page < 1 {
		pagination.Page = 1
	}
	if pagination.Size < 1 {
		pagination.Size = 10
	}
	
	// Calculate skip value
	skip := int64((pagination.Page - 1) * pagination.Size)
	
	// Find options
	findOptions := options.Find().
		SetSkip(skip).
		SetLimit(int64(pagination.Size)).
		SetSort(bson.D{{Key: "applied_at", Value: -1}}) // Sort by application date descending
	
	// Execute query
	cursor, err := collection.Find(ctx, bsonFilter, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	
	// Decode results
	var applications []*models.Application
	if err = cursor.All(ctx, &applications); err != nil {
		return nil, 0, err
	}
	
	return applications, total, nil
} 