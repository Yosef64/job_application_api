package config

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Database holds the MongoDB client and database instance
type Database struct {
	Client   *mongo.Client
	Database *mongo.Database
}

// Connect establishes connection to MongoDB
func Connect(cfg *Config) (*Database, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Set client options
	clientOptions := options.Client().ApplyURI(cfg.MongoURI)
	
	// Connect to MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Ping the database
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}

	log.Println("Connected to MongoDB successfully")

	// Get database instance
	database := client.Database(cfg.DatabaseName)

	return &Database{
		Client:   client,
		Database: database,
	}, nil
}

// Disconnect closes the MongoDB connection
func (db *Database) Disconnect(ctx context.Context) error {
	return db.Client.Disconnect(ctx)
}

// GetCollection returns a MongoDB collection
func (db *Database) GetCollection(name string) *mongo.Collection {
	return db.Database.Collection(name)
}

// CreateIndexes creates necessary indexes for the application
func (db *Database) CreateIndexes() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Users collection indexes
	usersCollection := db.GetCollection("users")
	
	// Email index (unique)
	emailIndex := mongo.IndexModel{
		Keys: map[string]interface{}{
			"email": 1,
		},
		Options: options.Index().SetUnique(true),
	}
	
	// Verify token index
	verifyTokenIndex := mongo.IndexModel{
		Keys: map[string]interface{}{
			"verify_token": 1,
		},
		Options: options.Index().SetExpireAfterSeconds(3600), // 1 hour TTL
	}

	_, err := usersCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{emailIndex, verifyTokenIndex})
	if err != nil {
		return err
	}

	// Jobs collection indexes
	jobsCollection := db.GetCollection("jobs")
	
	// CreatedBy index
	createdByIndex := mongo.IndexModel{
		Keys: map[string]interface{}{
			"created_by": 1,
		},
	}
	
	// Status index
	statusIndex := mongo.IndexModel{
		Keys: map[string]interface{}{
			"status": 1,
		},
	}
	
	// Title text index for search
	titleIndex := mongo.IndexModel{
		Keys: map[string]interface{}{
			"title": "text",
		},
	}

	_, err = jobsCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{createdByIndex, statusIndex, titleIndex})
	if err != nil {
		return err
	}

	// Applications collection indexes
	applicationsCollection := db.GetCollection("applications")
	
	// Compound index for applicant and job (unique)
	applicantJobIndex := mongo.IndexModel{
		Keys: map[string]interface{}{
			"applicant_id": 1,
			"job_id":       1,
		},
		Options: options.Index().SetUnique(true),
	}
	
	// Applicant index
	applicantIndex := mongo.IndexModel{
		Keys: map[string]interface{}{
			"applicant_id": 1,
		},
	}
	
	// Job index
	jobIndex := mongo.IndexModel{
		Keys: map[string]interface{}{
			"job_id": 1,
		},
	}
	
	// Status index
	appStatusIndex := mongo.IndexModel{
		Keys: map[string]interface{}{
			"status": 1,
		},
	}

	_, err = applicationsCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		applicantJobIndex, applicantIndex, jobIndex, appStatusIndex,
	})
	if err != nil {
		return err
	}

	log.Println("Database indexes created successfully")
	return nil
} 