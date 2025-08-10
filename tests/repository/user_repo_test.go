package repository

import (
	"context"
	"testing"
	"time"

	"job-application-api/internal/config"
	"job-application-api/internal/models"
	"job-application-api/internal/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func setupTestDB(t *testing.T) (*config.Database, func()) {
	// Use a test MongoDB instance or mock
	// For now, we'll use a mock approach
	ctx := context.Background()
	
	// Create a mock database connection
	// In a real test environment, you'd use a test MongoDB instance
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		t.Skipf("Skipping test - MongoDB not available: %v", err)
	}

	cfg := &config.Config{
		DatabaseName: "test_db",
	}

	db := &config.Database{
		Client:   client,
		Database: client.Database(cfg.DatabaseName),
	}

	// Cleanup function
	cleanup := func() {
		client.Disconnect(ctx)
	}

	return db, cleanup
}

func TestNewUserRepository(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewUserRepository(db, cfg)

	if repo == nil {
		t.Error("NewUserRepository should not return nil")
	}
}

func TestUserRepository_Create(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewUserRepository(db, cfg)

	ctx := context.Background()

	// Test creating a valid user
	user := &models.User{
		Name:        "John Doe",
		Email:       "john@example.com",
		Password:    "hashedpassword",
		Role:        models.RoleApplicant,
		IsVerified:  false,
		VerifyToken: "test-token",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, user)
	if err != nil {
		t.Errorf("Failed to create user: %v", err)
	}

	if user.ID.IsZero() {
		t.Error("User ID should be set after creation")
	}

	// Test creating user with duplicate email
	duplicateUser := &models.User{
		Name:        "Jane Doe",
		Email:       "john@example.com", // Same email
		Password:    "hashedpassword",
		Role:        models.RoleApplicant,
		IsVerified:  false,
		VerifyToken: "test-token-2",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = repo.Create(ctx, duplicateUser)
	if err == nil {
		t.Error("Should fail when creating user with duplicate email")
	}
}

func TestUserRepository_GetByEmail(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewUserRepository(db, cfg)

	ctx := context.Background()

	// Create a test user first
	user := &models.User{
		Name:        "John Doe",
		Email:       "john@example.com",
		Password:    "hashedpassword",
		Role:        models.RoleApplicant,
		IsVerified:  false,
		VerifyToken: "test-token",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Test getting user by email
	retrievedUser, err := repo.GetByEmail(ctx, "john@example.com")
	if err != nil {
		t.Errorf("Failed to get user by email: %v", err)
	}

	if retrievedUser.Email != "john@example.com" {
		t.Errorf("Expected email %s, got %s", "john@example.com", retrievedUser.Email)
	}

	// Test getting non-existent user
	_, err = repo.GetByEmail(ctx, "nonexistent@example.com")
	if err == nil {
		t.Error("Should return error for non-existent user")
	}
}

func TestUserRepository_GetByID(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewUserRepository(db, cfg)

	ctx := context.Background()

	// Create a test user first
	user := &models.User{
		Name:        "John Doe",
		Email:       "john@example.com",
		Password:    "hashedpassword",
		Role:        models.RoleApplicant,
		IsVerified:  false,
		VerifyToken: "test-token",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Test getting user by ID
	retrievedUser, err := repo.GetByID(ctx, user.ID)
	if err != nil {
		t.Errorf("Failed to get user by ID: %v", err)
	}

	if retrievedUser.ID != user.ID {
		t.Errorf("Expected ID %s, got %s", user.ID.Hex(), retrievedUser.ID.Hex())
	}

	// Test getting non-existent user
	nonExistentID := primitive.NewObjectID()
	_, err = repo.GetByID(ctx, nonExistentID)
	if err == nil {
		t.Error("Should return error for non-existent user ID")
	}
}

func TestUserRepository_GetByVerifyToken(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewUserRepository(db, cfg)

	ctx := context.Background()

	// Create a test user first
	user := &models.User{
		Name:        "John Doe",
		Email:       "john@example.com",
		Password:    "hashedpassword",
		Role:        models.RoleApplicant,
		IsVerified:  false,
		VerifyToken: "test-verify-token",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Test getting user by verify token
	retrievedUser, err := repo.GetByVerifyToken(ctx, "test-verify-token")
	if err != nil {
		t.Errorf("Failed to get user by verify token: %v", err)
	}

	if retrievedUser.VerifyToken != "test-verify-token" {
		t.Errorf("Expected verify token %s, got %s", "test-verify-token", retrievedUser.VerifyToken)
	}

	// Test getting user with non-existent token
	_, err = repo.GetByVerifyToken(ctx, "non-existent-token")
	if err == nil {
		t.Error("Should return error for non-existent verify token")
	}
}

func TestUserRepository_Update(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewUserRepository(db, cfg)

	ctx := context.Background()

	// Create a test user first
	user := &models.User{
		Name:        "John Doe",
		Email:       "john@example.com",
		Password:    "hashedpassword",
		Role:        models.RoleApplicant,
		IsVerified:  false,
		VerifyToken: "test-token",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := repo.Create(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Update user
	user.IsVerified = true
	user.VerifyToken = ""
	user.UpdatedAt = time.Now()

	err = repo.Update(ctx, user)
	if err != nil {
		t.Errorf("Failed to update user: %v", err)
	}

	// Verify update
	retrievedUser, err := repo.GetByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("Failed to get updated user: %v", err)
	}

	if !retrievedUser.IsVerified {
		t.Error("User should be verified after update")
	}

	if retrievedUser.VerifyToken != "" {
		t.Error("Verify token should be empty after update")
	}
}

func TestUserRepository_CheckEmailExists(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	cfg := &config.Config{}
	repo := repository.NewUserRepository(db, cfg)

	ctx := context.Background()

	// Test with non-existent email
	exists, err := repo.CheckEmailExists(ctx, "nonexistent@example.com")
	if err != nil {
		t.Errorf("CheckEmailExists should not return error for non-existent email: %v", err)
	}
	if exists {
		t.Error("Non-existent email should return false")
	}

	// Create a test user
	user := &models.User{
		Name:        "John Doe",
		Email:       "john@example.com",
		Password:    "hashedpassword",
		Role:        models.RoleApplicant,
		IsVerified:  false,
		VerifyToken: "test-token",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = repo.Create(ctx, user)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Test with existing email
	exists, err = repo.CheckEmailExists(ctx, "john@example.com")
	if err != nil {
		t.Errorf("CheckEmailExists should not return error for existing email: %v", err)
	}
	if !exists {
		t.Error("Existing email should return true")
	}
} 