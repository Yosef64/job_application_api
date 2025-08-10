package services

import (
	"context"
	"errors"
	"time"

	"job-application-api/internal/models"
	"job-application-api/internal/repository"
	"job-application-api/internal/utils"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type jobService struct {
	jobRepo repository.JobRepository
}

func NewJobService(jobRepo repository.JobRepository) JobService {
	return &jobService{
		jobRepo: jobRepo,
	}
}

func (s *jobService) CreateJob(ctx context.Context, userID primitive.ObjectID, req CreateJobRequest) (*models.Job, error) {
	// Create job
	job := &models.Job{
		Title:       req.Title,
		Description: req.Description,
		Location:    req.Location,
		Status:      models.JobStatus(req.Status),
		CreatedBy:   userID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Save job
	if err := s.jobRepo.Create(ctx, job); err != nil {
		return nil, err
	}

	return job, nil
}

func (s *jobService) UpdateJob(ctx context.Context, userID, jobID primitive.ObjectID, req UpdateJobRequest) (*models.Job, error) {
	// Get existing job
	job, err := s.jobRepo.GetByID(ctx, jobID)
	if err != nil {
		return nil, errors.New("job not found")
	}

	// Check ownership
	if job.CreatedBy != userID {
		return nil, errors.New("unauthorized: you can only update your own jobs")
	}

	// Update fields if provided
	if req.Title != nil {
		job.Title = *req.Title
	}
	if req.Description != nil {
		job.Description = *req.Description
	}
	if req.Location != nil {
		job.Location = *req.Location
	}
	if req.Status != nil {
		job.Status = models.JobStatus(*req.Status)
	}

	job.UpdatedAt = time.Now()

	// Save updated job
	if err := s.jobRepo.Update(ctx, job); err != nil {
		return nil, err
	}

	return job, nil
}

func (s *jobService) DeleteJob(ctx context.Context, userID, jobID primitive.ObjectID) error {
	// Get existing job
	job, err := s.jobRepo.GetByID(ctx, jobID)
	if err != nil {
		return errors.New("job not found")
	}

	// Check ownership
	if job.CreatedBy != userID {
		return errors.New("unauthorized: you can only delete your own jobs")
	}

	// Delete job
	return s.jobRepo.Delete(ctx, jobID)
}

func (s *jobService) GetJobsByCompany(ctx context.Context, userID primitive.ObjectID, pagination utils.PaginationRequest, filter repository.JobFilter) (*utils.PaginatedResponse, error) {
	// Get jobs for the company
	jobs, total, err := s.jobRepo.GetByCompany(ctx, userID, pagination, filter)
	if err != nil {
		return nil, err
	}

	return utils.NewPaginatedResponse("Jobs retrieved successfully", jobs, pagination.Page, pagination.Size, total), nil
}

func (s *jobService) BrowseJobs(ctx context.Context, pagination utils.PaginationRequest, filter repository.JobBrowseFilter) (*utils.PaginatedResponse, error) {
	// Browse jobs with filters
	jobs, total, err := s.jobRepo.Browse(ctx, pagination, filter)
	if err != nil {
		return nil, err
	}

	return utils.NewPaginatedResponse("Jobs retrieved successfully", jobs, pagination.Page, pagination.Size, total), nil
}

func (s *jobService) GetJobByID(ctx context.Context, jobID primitive.ObjectID) (*models.Job, error) {
	return s.jobRepo.GetByID(ctx, jobID)
} 