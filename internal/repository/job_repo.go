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

// JobRepositoryImpl implements JobRepository interface
type JobRepositoryImpl struct {
	db     *config.Database
	config *config.Config
}

// NewJobRepository creates a new job repository instance
func NewJobRepository(db *config.Database, config *config.Config) JobRepository {
	return &JobRepositoryImpl{
		db:     db,
		config: config,
	}
}

// Create creates a new job in the database
func (r *JobRepositoryImpl) Create(ctx context.Context, job *models.Job) error {
	collection := r.db.GetCollection("jobs")
	
	// Set timestamps
	now := time.Now()
	job.CreatedAt = now
	job.UpdatedAt = now
	
	// Generate ObjectID if not set
	if job.ID.IsZero() {
		job.ID = primitive.NewObjectID()
	}
	
	_, err := collection.InsertOne(ctx, job)
	return err
}

// Update updates an existing job
func (r *JobRepositoryImpl) Update(ctx context.Context, job *models.Job) error {
	collection := r.db.GetCollection("jobs")
	
	// Update timestamp
	job.UpdatedAt = time.Now()
	
	// Use upsert to handle both insert and update
	filter := bson.M{"_id": job.ID}
	update := bson.M{"$set": job}
	
	_, err := collection.UpdateOne(ctx, filter, update)
	return err
}

// Delete deletes a job by ID
func (r *JobRepositoryImpl) Delete(ctx context.Context, id primitive.ObjectID) error {
	collection := r.db.GetCollection("jobs")
	
	_, err := collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// GetByID retrieves a job by ID
func (r *JobRepositoryImpl) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Job, error) {
	collection := r.db.GetCollection("jobs")
	
	var job models.Job
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(&job)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("job not found")
		}
		return nil, err
	}
	
	return &job, nil
}

// GetByCompany retrieves jobs created by a specific company with pagination and filtering
func (r *JobRepositoryImpl) GetByCompany(ctx context.Context, userID primitive.ObjectID, pagination utils.PaginationRequest, filter JobFilter) ([]*models.Job, int64, error) {
	collection := r.db.GetCollection("jobs")
	
	// Build filter
	bsonFilter := bson.M{"created_by": userID}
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
		SetSort(bson.D{{Key: "created_at", Value: -1}}) // Sort by creation date descending
	
	// Execute query
	cursor, err := collection.Find(ctx, bsonFilter, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	
	// Decode results
	var jobs []*models.Job
	if err = cursor.All(ctx, &jobs); err != nil {
		return nil, 0, err
	}
	
	return jobs, total, nil
}

// Browse retrieves jobs with search and filtering capabilities
func (r *JobRepositoryImpl) Browse(ctx context.Context, pagination utils.PaginationRequest, filter JobBrowseFilter) ([]*models.Job, int64, error) {
	collection := r.db.GetCollection("jobs")
	
	// Build filter - only show open jobs for browsing
	bsonFilter := bson.M{"status": "open"}
	
	// Add search filters
	if filter.Title != "" {
		bsonFilter["title"] = bson.M{"$regex": filter.Title, "$options": "i"}
	}
	if filter.Location != "" {
		bsonFilter["location"] = bson.M{"$regex": filter.Location, "$options": "i"}
	}
	if filter.Company != "" {
		// This would require a join with users collection to search by company name
		// For now, we'll implement a simpler approach
		// TODO: Implement company name search through aggregation pipeline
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
		SetSort(bson.D{{Key: "created_at", Value: -1}}) // Sort by creation date descending
	
	// Execute query
	cursor, err := collection.Find(ctx, bsonFilter, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	
	// Decode results
	var jobs []*models.Job
	if err = cursor.All(ctx, &jobs); err != nil {
		return nil, 0, err
	}
	
	return jobs, total, nil
} 