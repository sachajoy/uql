package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
	"path/filepath"


	"github.com/joho/godotenv"
	"github.com/jackc/pgx/v4/pgxpool"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	PostgresDB *pgxpool.Pool
	MongoDB    *mongo.Client
)

func init() {
	// Get the current working directory
	workingDir, err := os.Getwd()
	// fmt.Printf(workingDir)
	if err != nil {
		log.Fatalf("Error getting current working directory: %v", err)
	}

	// Construct the path to the .env file
	envPath := filepath.Join(workingDir, ".env")

	// Load environment variables from .env file
	err = godotenv.Load(envPath)
	if err != nil {
		log.Printf("Error loading .env file from path %s: %v", envPath, err)
	}
}


// ConnectPostgres initializes a connection to PostgreSQL.
func ConnectPostgres() {
	dsn := os.Getenv("POSTGRES_URI")
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatalf("Unable to parse DSN: %v\n", err)
	}

	PostgresDB, err = pgxpool.ConnectConfig(context.Background(), config)
	if err != nil {
		log.Fatalf("Unable to connect to PostgreSQL: %v\n", err)
	}
	fmt.Println("Connected to PostgreSQL successfully.")
}

// ConnectMongoDB initializes a connection to MongoDB.
func ConnectMongoDB() {
	clientOptions := options.Client().ApplyURI(os.Getenv("MONGODB_URI"))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	MongoDB, err = mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v\n", err)
	}

	// Check the connection
	err = MongoDB.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("MongoDB ping failed: %v\n", err)
	}
	fmt.Println("Connected to MongoDB successfully.")
}
