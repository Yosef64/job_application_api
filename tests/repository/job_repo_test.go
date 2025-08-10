package repository

import (
	"context"
	"testing"
	"time"

	"job-application-api/internal/config"
	"job-application-api/internal/models"
	"job-application-api/internal/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestNewJobRepository(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewJobRepository(db, cfg)

	if repo == nil {
		t.Error("NewJobRepository should not return nil")
	}
}

func TestJobRepository_Create(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewJobRepository(db, cfg)

	ctx := context.Background()

	// Test creating a valid job
	job := &models.Job{
		Title:       "Software Engineer",
		Description: "We are looking for a talented software engineer",
		Location:    "San Francisco, CA",
		Status:      models.JobStatusDraft,
		CreatedBy:   primitive.NewObjectID(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, job)
	if err != nil {
		t.Errorf("Failed to create job: %v", err)
	}

	if job.ID.IsZero() {
		t.Error("Job ID should be set after creation")
	}
}

func TestJobRepository_GetByID(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewJobRepository(db, cfg)

	ctx := context.Background()

	// Create a test job first
	job := &models.Job{
		Title:       "Software Engineer",
		Description: "We are looking for a talented software engineer",
		Location:    "San Francisco, CA",
		Status:      models.JobStatusOpen,
		CreatedBy:   primitive.NewObjectID(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, job)
	if err != nil {
		t.Fatalf("Failed to create test job: %v", err)
	}

	// Test getting job by ID
	retrievedJob, err := repo.GetByID(ctx, job.ID)
	if err != nil {
		t.Errorf("Failed to get job by ID: %v", err)
	}

	if retrievedJob.ID != job.ID {
		t.Errorf("Expected ID %s, got %s", job.ID.Hex(), retrievedJob.ID.Hex())
	}

	// Test getting non-existent job
	nonExistentID := primitive.NewObjectID()
	_, err = repo.GetByID(ctx, nonExistentID)
	if err == nil {
		t.Error("Should return error for non-existent job ID")
	}
}

func TestJobRepository_Update(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewJobRepository(db, cfg)

	ctx := context.Background()

	// Create a test job first
	job := &models.Job{
		Title:       "Software Engineer",
		Description: "We are looking for a talented software engineer",
		Location:    "San Francisco, CA",
		Status:      models.JobStatusDraft,
		CreatedBy:   primitive.NewObjectID(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, job)
	if err != nil {
		t.Fatalf("Failed to create test job: %v", err)
	}

	// Update job
	job.Status = models.JobStatusOpen
	job.UpdatedAt = time.Now()

	err = repo.Update(ctx, job)
	if err != nil {
		t.Errorf("Failed to update job: %v", err)
	}

	// Verify update
	retrievedJob, err := repo.GetByID(ctx, job.ID)
	if err != nil {
		t.Fatalf("Failed to get updated job: %v", err)
	}

	if retrievedJob.Status != models.JobStatusOpen {
		t.Error("Job status should be updated to Open")
	}
}

func TestJobRepository_Delete(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewJobRepository(db, cfg)

	ctx := context.Background()

	// Create a test job first
	job := &models.Job{
		Title:       "Software Engineer",
		Description: "We are looking for a talented software engineer",
		Location:    "San Francisco, CA",
		Status:      models.JobStatusOpen,
		CreatedBy:   primitive.NewObjectID(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, job)
	if err != nil {
		t.Fatalf("Failed to create test job: %v", err)
	}

	// Delete job
	err = repo.Delete(ctx, job.ID)
	if err != nil {
		t.Errorf("Failed to delete job: %v", err)
	}

	// Verify deletion
	_, err = repo.GetByID(ctx, job.ID)
	if err == nil {
		t.Error("Job should not exist after deletion")
	}
}

func TestJobRepository_GetByCompany(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewJobRepository(db, cfg)

	ctx := context.Background()

	companyID := primitive.NewObjectID()

	// Create test jobs for the same company
	job1 := &models.Job{
		Title:       "Software Engineer",
		Description: "We are looking for a talented software engineer",
		Location:    "San Francisco, CA",
		Status:      models.JobStatusOpen,
		CreatedBy:   companyID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	job2 := &models.Job{
		Title:       "Product Manager",
		Description: "We are looking for a product manager",
		Location:    "San Francisco, CA",
		Status:      models.JobStatusOpen,
		CreatedBy:   companyID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, job1)
	if err != nil {
		t.Fatalf("Failed to create test job 1: %v", err)
	}

	err = repo.Create(ctx, job2)
	if err != nil {
		t.Fatalf("Failed to create test job 2: %v", err)
	}

	// Test getting jobs by company
	jobs, err := repo.GetByCompany(ctx, companyID, 1, 10)
	if err != nil {
		t.Errorf("Failed to get jobs by company: %v", err)
	}

	if len(jobs) != 2 {
		t.Errorf("Expected 2 jobs, got %d", len(jobs))
	}
}

func TestJobRepository_Browse(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewJobRepository(db, cfg)

	ctx := context.Background()

	// Create test jobs
	job1 := &models.Job{
		Title:       "Software Engineer",
		Description: "We are looking for a talented software engineer",
		Location:    "San Francisco, CA",
		Status:      models.JobStatusOpen,
		CreatedBy:   primitive.NewObjectID(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	job2 := &models.Job{
		Title:       "Product Manager",
		Description: "We are looking for a product manager",
		Location:    "New York, NY",
		Status:      models.JobStatusOpen,
		CreatedBy:   primitive.NewObjectID(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, job1)
	if err != nil {
		t.Fatalf("Failed to create test job 1: %v", err)
	}

	err = repo.Create(ctx, job2)
	if err != nil {
		t.Fatalf("Failed to create test job 2: %v", err)
	}

	// Test browsing jobs with filters
	filters := map[string]interface{}{
		"title": "Software",
	}

	jobs, err := repo.Browse(ctx, filters, 1, 10)
	if err != nil {
		t.Errorf("Failed to browse jobs: %v", err)
	}

	if len(jobs) != 1 {
		t.Errorf("Expected 1 job with title filter, got %d", len(jobs))
	}

	// Test browsing jobs with location filter
	filters = map[string]interface{}{
		"location": "San Francisco",
	}

	jobs, err = repo.Browse(ctx, filters, 1, 10)
	if err != nil {
		t.Errorf("Failed to browse jobs with location filter: %v", err)
	}

	if len(jobs) != 1 {
		t.Errorf("Expected 1 job with location filter, got %d", len(jobs))
	}
} 