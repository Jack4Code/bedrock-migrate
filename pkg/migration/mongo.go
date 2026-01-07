package migration

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDriver implements DatabaseDriver for MongoDB
type MongoDriver struct {
	client *mongo.Client
	db     *mongo.Database
	ctx    context.Context
}

// SchemaMigration represents a document in the schema_migrations collection
type SchemaMigration struct {
	Version   int64     `bson:"version"`
	AppliedAt time.Time `bson:"applied_at"`
}

// NewMongoDriver creates a new MongoDB driver
func NewMongoDriver() (*MongoDriver, error) {
	ctx := context.Background()

	connStr := os.Getenv("MONGO_URL")
	if connStr == "" {
		host := os.Getenv("MONGO_HOST")
		if host == "" {
			host = "localhost"
		}
		port := os.Getenv("MONGO_PORT")
		if port == "" {
			port = "27017"
		}
		user := os.Getenv("MONGO_USER")
		password := os.Getenv("MONGO_PASSWORD")

		if user != "" && password != "" {
			connStr = fmt.Sprintf("mongodb://%s:%s@%s:%s", user, password, host, port)
		} else {
			connStr = fmt.Sprintf("mongodb://%s:%s", host, port)
		}
	}

	dbName := os.Getenv("MONGO_DATABASE")
	if dbName == "" {
		dbName = "test"
	}

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(connStr))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping to verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	db := client.Database(dbName)

	return &MongoDriver{
		client: client,
		db:     db,
		ctx:    ctx,
	}, nil
}

// Initialize creates the schema_migrations collection if it doesn't exist
func (m *MongoDriver) Initialize() error {
	// MongoDB creates collections automatically, but we'll create an index
	collection := m.db.Collection("schema_migrations")

	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "version", Value: 1}},
		Options: options.Index().SetUnique(true),
	}

	_, err := collection.Indexes().CreateOne(m.ctx, indexModel)
	if err != nil {
		// Ignore error if index already exists
		if !mongo.IsDuplicateKeyError(err) && err.Error() != "Index with name: version_1 already exists with different options" {
			return fmt.Errorf("failed to create index on schema_migrations: %w", err)
		}
	}

	return nil
}

// GetAppliedMigrations returns all applied migration versions
func (m *MongoDriver) GetAppliedMigrations() ([]int64, error) {
	collection := m.db.Collection("schema_migrations")

	cursor, err := collection.Find(m.ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "version", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("failed to query applied migrations: %w", err)
	}
	defer cursor.Close(m.ctx)

	var versions []int64
	for cursor.Next(m.ctx) {
		var migration SchemaMigration
		if err := cursor.Decode(&migration); err != nil {
			return nil, fmt.Errorf("failed to decode migration: %w", err)
		}
		versions = append(versions, migration.Version)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	return versions, nil
}

// MarkMigrationApplied marks a migration as applied
func (m *MongoDriver) MarkMigrationApplied(version int64) error {
	collection := m.db.Collection("schema_migrations")

	migration := SchemaMigration{
		Version:   version,
		AppliedAt: time.Now(),
	}

	_, err := collection.InsertOne(m.ctx, migration)
	if err != nil {
		return fmt.Errorf("failed to mark migration as applied: %w", err)
	}

	return nil
}

// MarkMigrationReverted removes a migration from applied list
func (m *MongoDriver) MarkMigrationReverted(version int64) error {
	collection := m.db.Collection("schema_migrations")

	filter := bson.D{{Key: "version", Value: version}}
	_, err := collection.DeleteOne(m.ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to mark migration as reverted: %w", err)
	}

	return nil
}

// GetCurrentVersion returns the latest applied migration version
func (m *MongoDriver) GetCurrentVersion() (int64, error) {
	collection := m.db.Collection("schema_migrations")

	opts := options.FindOne().SetSort(bson.D{{Key: "version", Value: -1}})
	var migration SchemaMigration

	err := collection.FindOne(m.ctx, bson.D{}, opts).Decode(&migration)
	if err == mongo.ErrNoDocuments {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to get current version: %w", err)
	}

	return migration.Version, nil
}

// ExecuteMigration executes a migration file using mongosh
func (m *MongoDriver) ExecuteMigration(migrationFile string, isUp bool) error {
	// Get connection details
	connStr := os.Getenv("MONGO_URL")
	if connStr == "" {
		host := os.Getenv("MONGO_HOST")
		if host == "" {
			host = "localhost"
		}
		port := os.Getenv("MONGO_PORT")
		if port == "" {
			port = "27017"
		}
		user := os.Getenv("MONGO_USER")
		password := os.Getenv("MONGO_PASSWORD")

		if user != "" && password != "" {
			connStr = fmt.Sprintf("mongodb://%s:%s@%s:%s", user, password, host, port)
		} else {
			connStr = fmt.Sprintf("mongodb://%s:%s", host, port)
		}
	}

	dbName := os.Getenv("MONGO_DATABASE")
	if dbName == "" {
		dbName = "test"
	}

	// Execute migration using mongosh
	cmd := exec.Command("mongosh", connStr+"/"+dbName, "--quiet", "--file", migrationFile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to execute migration: %w\nOutput: %s", err, string(output))
	}

	return nil
}

// GetDBType returns the database type
func (m *MongoDriver) GetDBType() string {
	return "mongo"
}

// Close closes the MongoDB connection
func (m *MongoDriver) Close() error {
	if m.client != nil {
		return m.client.Disconnect(m.ctx)
	}
	return nil
}
