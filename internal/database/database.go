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
	// Load environment variables from .env file
	absPath, err := filepath.Abs("../../.env")
	if err != nil {
		log.Fatalf("Error finding absolute path for .env file: %v", err)
	}

	err = godotenv.Load(absPath)
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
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
	// fmt.Println("Connected to PostgreSQL successfully.")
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
