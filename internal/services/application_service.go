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

type applicationService struct {
	appRepo  repository.ApplicationRepository
	jobRepo  repository.JobRepository
	userRepo repository.UserRepository
}

func NewApplicationService(appRepo repository.ApplicationRepository, jobRepo repository.JobRepository, userRepo repository.UserRepository) ApplicationService {
	return &applicationService{
		appRepo:  appRepo,
		jobRepo:  jobRepo,
		userRepo: userRepo,
	}
}

func (s *applicationService) ApplyForJob(ctx context.Context, userID, jobID primitive.ObjectID, req ApplicationRequest) (*models.Application, error) {
	// Check if user is an applicant
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.New("user not found")
	}
	if user.Role != models.RoleApplicant {
		return nil, errors.New("only applicants can apply for jobs")
	}

	// Check if job exists and is open
	job, err := s.jobRepo.GetByID(ctx, jobID)
	if err != nil {
		return nil, errors.New("job not found")
	}
	if job.Status != models.JobStatusOpen {
		return nil, errors.New("can only apply to open jobs")
	}

	// Check if user already applied for this job
	existingApp, err := s.appRepo.GetByUserAndJob(ctx, userID, jobID)
	if err == nil && existingApp != nil {
		return nil, errors.New("you have already applied for this job")
	}

	// Create application
	application := &models.Application{
		JobID:       jobID,
		ApplicantID: userID,
		CoverLetter: req.CoverLetter,
		Status:      models.StatusApplied,
		AppliedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Save application
	if err := s.appRepo.Create(ctx, application); err != nil {
		return nil, err
	}

	// TODO: Send notification email to company
	// s.emailService.SendApplicationNotification(ctx, companyEmail, job.Title, user.Name)

	return application, nil
}

func (s *applicationService) GetUserApplications(ctx context.Context, userID primitive.ObjectID, pagination utils.PaginationRequest, filter repository.ApplicationFilter) (*utils.PaginatedResponse, error) {
	// Check if user is an applicant
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.New("user not found")
	}
	if user.Role != models.RoleApplicant {
		return nil, errors.New("only applicants can view their applications")
	}

	// Get applications for the user
	applications, total, err := s.appRepo.GetByUser(ctx, userID, pagination, filter)
	if err != nil {
		return nil, err
	}

	return utils.NewPaginatedResponse("Applications retrieved successfully", applications, pagination.Page, pagination.Size, total), nil
}

func (s *applicationService) GetJobApplications(ctx context.Context, userID, jobID primitive.ObjectID, pagination utils.PaginationRequest, filter repository.ApplicationStatusFilter) (*utils.PaginatedResponse, error) {
	// Check if user is a company and owns the job
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.New("user not found")
	}
	if user.Role != models.RoleCompany {
		return nil, errors.New("only companies can view job applications")
	}

	job, err := s.jobRepo.GetByID(ctx, jobID)
	if err != nil {
		return nil, errors.New("job not found")
	}
	if job.CreatedBy != userID {
		return nil, errors.New("unauthorized: you can only view applications for your own jobs")
	}

	// Get applications for the job
	applications, total, err := s.appRepo.GetByJob(ctx, jobID, pagination, filter)
	if err != nil {
		return nil, err
	}

	return utils.NewPaginatedResponse("Applications retrieved successfully", applications, pagination.Page, pagination.Size, total), nil
}

func (s *applicationService) UpdateApplicationStatus(ctx context.Context, userID, applicationID primitive.ObjectID, status models.ApplicationStatus) (*models.Application, error) {
	// Get application
	application, err := s.appRepo.GetByID(ctx, applicationID)
	if err != nil {
		return nil, errors.New("application not found")
	}

	// Check if user is a company and owns the job
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.New("user not found")
	}
	if user.Role != models.RoleCompany {
		return nil, errors.New("only companies can update application status")
	}

	job, err := s.jobRepo.GetByID(ctx, application.JobID)
	if err != nil {
		return nil, errors.New("job not found")
	}
	if job.CreatedBy != userID {
		return nil, errors.New("unauthorized: you can only update applications for your own jobs")
	}

	// Update application status
	application.Status = status
	application.UpdatedAt = time.Now()

	if err := s.appRepo.Update(ctx, application); err != nil {
		return nil, err
	}

	// TODO: Send status update notification to applicant
	// s.emailService.SendStatusUpdateNotification(ctx, applicantEmail, job.Title, status)

	return application, nil
} 