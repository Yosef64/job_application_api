package repository

import (
	"context"
	"errors"
	"time"

	"job-application-api/internal/config"
	"job-application-api/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// UserRepositoryImpl implements UserRepository interface
type UserRepositoryImpl struct {
	db     *config.Database
	config *config.Config
}

// NewUserRepository creates a new user repository instance
func NewUserRepository(db *config.Database, config *config.Config) UserRepository {
	return &UserRepositoryImpl{
		db:     db,
		config: config,
	}
}

// Create creates a new user in the database
func (r *UserRepositoryImpl) Create(ctx context.Context, user *models.User) error {
	collection := r.db.GetCollection("users")
	
	// Set timestamps
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now
	
	// Generate ObjectID if not set
	if user.ID.IsZero() {
		user.ID = primitive.NewObjectID()
	}
	
	// Check if email already exists
	exists, err := r.CheckEmailExists(ctx, user.Email)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("email already exists")
	}
	
	_, err = collection.InsertOne(ctx, user)
	return err
}

// GetByEmail retrieves a user by email
func (r *UserRepositoryImpl) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	collection := r.db.GetCollection("users")
	
	var user models.User
	err := collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	
	return &user, nil
}

// GetByID retrieves a user by ID
func (r *UserRepositoryImpl) GetByID(ctx context.Context, id primitive.ObjectID) (*models.User, error) {
	collection := r.db.GetCollection("users")
	
	var user models.User
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	
	return &user, nil
}

// GetByVerifyToken retrieves a user by verification token
func (r *UserRepositoryImpl) GetByVerifyToken(ctx context.Context, token string) (*models.User, error) {
	collection := r.db.GetCollection("users")
	
	var user models.User
	err := collection.FindOne(ctx, bson.M{"verify_token": token}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("invalid verification token")
		}
		return nil, err
	}
	
	return &user, nil
}

// Update updates an existing user
func (r *UserRepositoryImpl) Update(ctx context.Context, user *models.User) error {
	collection := r.db.GetCollection("users")
	
	// Update timestamp
	user.UpdatedAt = time.Now()
	
	// Use upsert to handle both insert and update
	filter := bson.M{"_id": user.ID}
	update := bson.M{"$set": user}
	
	_, err := collection.UpdateOne(ctx, filter, update)
	return err
}

// CheckEmailExists checks if an email already exists in the database
func (r *UserRepositoryImpl) CheckEmailExists(ctx context.Context, email string) (bool, error) {
	collection := r.db.GetCollection("users")
	
	count, err := collection.CountDocuments(ctx, bson.M{"email": email})
	if err != nil {
		return false, err
	}
	
	return count > 0, nil
} 