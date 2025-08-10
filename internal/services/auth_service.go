package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"job-application-api/internal/models"
	"job-application-api/internal/repository"
	"job-application-api/internal/utils"
)

type authService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) AuthService {
	return &authService{
		userRepo: userRepo,
	}
}

func (s *authService) Register(ctx context.Context, req RegisterRequest) (*models.User, error) {
	// Check if user already exists
	existingUser, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Generate verification token
	verifyToken, err := generateVerificationToken()
	if err != nil {
		return nil, err
	}

	// Create user
	user := &models.User{
		Name:         req.Name,
		Email:        req.Email,
		Password:     hashedPassword,
		Role:         models.UserRole(req.Role),
		VerifyToken:  verifyToken,
		IsVerified:   false,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Save user
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// TODO: Send verification email
	// s.emailService.SendVerificationEmail(user.Email, verifyToken)

	return user, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (string, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	// Check if user is verified
	if !user.IsVerified {
		return "", errors.New("email not verified")
	}

	// Verify password
	if err := utils.VerifyPassword(user.Password, password); err != nil {
		return "", errors.New("invalid credentials")
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(user.ID, string(user.Role), "your-secret-key") // TODO: Get from config
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *authService) VerifyEmail(ctx context.Context, token string) error {
	// Get user by verification token
	user, err := s.userRepo.GetByVerifyToken(ctx, token)
	if err != nil {
		return errors.New("invalid verification token")
	}

	// Check if token is expired (24 hours)
	if time.Since(user.CreatedAt) > 24*time.Hour {
		return errors.New("verification token expired")
	}

	// Update user as verified
	user.IsVerified = true
	user.VerifyToken = ""
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	return nil
}

func (s *authService) ResendVerification(ctx context.Context, email string) error {
	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return errors.New("user not found")
	}

	// Check if already verified
	if user.IsVerified {
		return errors.New("email already verified")
	}

	// Generate new verification token
	verifyToken, err := generateVerificationToken()
	if err != nil {
		return err
	}

	// Update user with new token
	user.VerifyToken = verifyToken
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	// TODO: Send verification email
	// s.emailService.SendVerificationEmail(user.Email, verifyToken)

	return nil
}

func generateVerificationToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
} 