package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserRole represents the role of a user
type UserRole string

const (
	RoleApplicant UserRole = "applicant"
	RoleCompany   UserRole = "company"
)

// User represents a user in the system
type User struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name        string             `json:"name" bson:"name" validate:"required,alpha_space"`
	Email       string             `json:"email" bson:"email" validate:"required,email"`
	Password    string             `json:"-" bson:"password"`
	Role        UserRole           `json:"role" bson:"role" validate:"required,oneof=applicant company"`
	IsVerified  bool               `json:"is_verified" bson:"is_verified"`
	VerifyToken string             `json:"-" bson:"verify_token,omitempty"`
	TokenExpiry time.Time          `json:"-" bson:"token_expiry,omitempty"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}