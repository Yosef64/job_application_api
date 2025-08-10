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

func TestNewApplicationRepository(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewApplicationRepository(db, cfg)

	if repo == nil {
		t.Error("NewApplicationRepository should not return nil")
	}
}

func TestApplicationRepository_Create(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewApplicationRepository(db, cfg)

	ctx := context.Background()

	// Test creating a valid application
	application := &models.Application{
		JobID:       primitive.NewObjectID(),
		ApplicantID: primitive.NewObjectID(),
		ResumeLink:  "https://example.com/resume.pdf",
		CoverLetter: "I am very interested in this position",
		Status:      models.StatusApplied,
		AppliedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, application)
	if err != nil {
		t.Errorf("Failed to create application: %v", err)
	}

	if application.ID.IsZero() {
		t.Error("Application ID should be set after creation")
	}

	// Test creating application with duplicate user-job combination
	duplicateApplication := &models.Application{
		JobID:       application.JobID,
		ApplicantID: application.ApplicantID,
		ResumeLink:  "https://example.com/resume2.pdf",
		CoverLetter: "Another application for the same job",
		Status:      models.StatusApplied,
		AppliedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = repo.Create(ctx, duplicateApplication)
	if err == nil {
		t.Error("Should fail when creating application with duplicate user-job combination")
	}
}

func TestApplicationRepository_GetByID(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewApplicationRepository(db, cfg)

	ctx := context.Background()

	// Create a test application first
	application := &models.Application{
		JobID:       primitive.NewObjectID(),
		ApplicantID: primitive.NewObjectID(),
		ResumeLink:  "https://example.com/resume.pdf",
		CoverLetter: "I am very interested in this position",
		Status:      models.StatusApplied,
		AppliedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, application)
	if err != nil {
		t.Fatalf("Failed to create test application: %v", err)
	}

	// Test getting application by ID
	retrievedApplication, err := repo.GetByID(ctx, application.ID)
	if err != nil {
		t.Errorf("Failed to get application by ID: %v", err)
	}

	if retrievedApplication.ID != application.ID {
		t.Errorf("Expected ID %s, got %s", application.ID.Hex(), retrievedApplication.ID.Hex())
	}

	// Test getting non-existent application
	nonExistentID := primitive.NewObjectID()
	_, err = repo.GetByID(ctx, nonExistentID)
	if err == nil {
		t.Error("Should return error for non-existent application ID")
	}
}

func TestApplicationRepository_Update(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewApplicationRepository(db, cfg)

	ctx := context.Background()

	// Create a test application first
	application := &models.Application{
		JobID:       primitive.NewObjectID(),
		ApplicantID: primitive.NewObjectID(),
		ResumeLink:  "https://example.com/resume.pdf",
		CoverLetter: "I am very interested in this position",
		Status:      models.StatusApplied,
		AppliedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, application)
	if err != nil {
		t.Fatalf("Failed to create test application: %v", err)
	}

	// Update application
	application.Status = models.StatusReviewed
	application.UpdatedAt = time.Now()

	err = repo.Update(ctx, application)
	if err != nil {
		t.Errorf("Failed to update application: %v", err)
	}

	// Verify update
	retrievedApplication, err := repo.GetByID(ctx, application.ID)
	if err != nil {
		t.Fatalf("Failed to get updated application: %v", err)
	}

	if retrievedApplication.Status != models.StatusReviewed {
		t.Error("Application status should be updated to Reviewed")
	}
}

func TestApplicationRepository_GetByUserAndJob(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewApplicationRepository(db, cfg)

	ctx := context.Background()

	jobID := primitive.NewObjectID()
	applicantID := primitive.NewObjectID()

	// Create a test application first
	application := &models.Application{
		JobID:       jobID,
		ApplicantID: applicantID,
		ResumeLink:  "https://example.com/resume.pdf",
		CoverLetter: "I am very interested in this position",
		Status:      models.StatusApplied,
		AppliedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, application)
	if err != nil {
		t.Fatalf("Failed to create test application: %v", err)
	}

	// Test getting application by user and job
	retrievedApplication, err := repo.GetByUserAndJob(ctx, applicantID, jobID)
	if err != nil {
		t.Errorf("Failed to get application by user and job: %v", err)
	}

	if retrievedApplication.JobID != jobID {
		t.Errorf("Expected job ID %s, got %s", jobID.Hex(), retrievedApplication.JobID.Hex())
	}

	if retrievedApplication.ApplicantID != applicantID {
		t.Errorf("Expected applicant ID %s, got %s", applicantID.Hex(), retrievedApplication.ApplicantID.Hex())
	}

	// Test getting non-existent application
	_, err = repo.GetByUserAndJob(ctx, primitive.NewObjectID(), primitive.NewObjectID())
	if err == nil {
		t.Error("Should return error for non-existent user-job combination")
	}
}

func TestApplicationRepository_GetByUser(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewApplicationRepository(db, cfg)

	ctx := context.Background()

	applicantID := primitive.NewObjectID()

	// Create test applications for the same user
	application1 := &models.Application{
		JobID:       primitive.NewObjectID(),
		ApplicantID: applicantID,
		ResumeLink:  "https://example.com/resume1.pdf",
		CoverLetter: "First application",
		Status:      models.StatusApplied,
		AppliedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	application2 := &models.Application{
		JobID:       primitive.NewObjectID(),
		ApplicantID: applicantID,
		ResumeLink:  "https://example.com/resume2.pdf",
		CoverLetter: "Second application",
		Status:      models.StatusReviewed,
		AppliedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, application1)
	if err != nil {
		t.Fatalf("Failed to create test application 1: %v", err)
	}

	err = repo.Create(ctx, application2)
	if err != nil {
		t.Fatalf("Failed to create test application 2: %v", err)
	}

	// Test getting applications by user
	applications, err := repo.GetByUser(ctx, applicantID, 1, 10)
	if err != nil {
		t.Errorf("Failed to get applications by user: %v", err)
	}

	if len(applications) != 2 {
		t.Errorf("Expected 2 applications, got %d", len(applications))
	}

	// Test with status filter
	applications, err = repo.GetByUser(ctx, applicantID, 1, 10, models.StatusReviewed)
	if err != nil {
		t.Errorf("Failed to get applications by user with status filter: %v", err)
	}

	if len(applications) != 1 {
		t.Errorf("Expected 1 reviewed application, got %d", len(applications))
	}
}

func TestApplicationRepository_GetByJob(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewApplicationRepository(db, cfg)

	ctx := context.Background()

	jobID := primitive.NewObjectID()

	// Create test applications for the same job
	application1 := &models.Application{
		JobID:       jobID,
		ApplicantID: primitive.NewObjectID(),
		ResumeLink:  "https://example.com/resume1.pdf",
		CoverLetter: "First application for the job",
		Status:      models.StatusApplied,
		AppliedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	application2 := &models.Application{
		JobID:       jobID,
		ApplicantID: primitive.NewObjectID(),
		ResumeLink:  "https://example.com/resume2.pdf",
		CoverLetter: "Second application for the job",
		Status:      models.StatusRejected,
		AppliedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, application1)
	if err != nil {
		t.Fatalf("Failed to create test application 1: %v", err)
	}

	err = repo.Create(ctx, application2)
	if err != nil {
		t.Fatalf("Failed to create test application 2: %v", err)
	}

	// Test getting applications by job
	applications, err := repo.GetByJob(ctx, jobID, 1, 10)
	if err != nil {
		t.Errorf("Failed to get applications by job: %v", err)
	}

	if len(applications) != 2 {
		t.Errorf("Expected 2 applications, got %d", len(applications))
	}

	// Test with status filter
	applications, err = repo.GetByJob(ctx, jobID, 1, 10, models.StatusApplied)
	if err != nil {
		t.Errorf("Failed to get applications by job with status filter: %v", err)
	}

	if len(applications) != 1 {
		t.Errorf("Expected 1 applied application, got %d", len(applications))
	}
} 