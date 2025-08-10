package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ApplicationStatus represents the status of a job application
type ApplicationStatus string

const (
	StatusApplied   ApplicationStatus = "applied"
	StatusReviewed  ApplicationStatus = "reviewed"
	StatusInterview ApplicationStatus = "interview"
	StatusRejected  ApplicationStatus = "rejected"
	StatusHired     ApplicationStatus = "hired"
)

// Application represents a job application in the system
type Application struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	ApplicantID primitive.ObjectID `json:"applicant_id" bson:"applicant_id"`
	JobID       primitive.ObjectID `json:"job_id" bson:"job_id"`
	ResumeLink  string             `json:"resume_link" bson:"resume_link" validate:"required,url"`
	CoverLetter string             `json:"cover_letter" bson:"cover_letter" validate:"max=200"`
	Status      ApplicationStatus  `json:"status" bson:"status"`
	AppliedAt   time.Time          `json:"applied_at" bson:"applied_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}