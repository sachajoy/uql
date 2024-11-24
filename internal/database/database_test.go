package database

import (
	"context"
	// "fmt"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/jackc/pgx/v4/pgxpool"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func init() {
	log.Println("Starting initialization...")

	// Debugging: Print current working directory
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("Unable to get working directory: %v", err)
	} else {
		log.Printf("Current working directory: %s\n", cwd)
	}

	// Debugging: Check if .env file exists in the current directory
	envPath := filepath.Join(cwd, ".env")
	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		log.Printf(".env file does not exist at: %s\n", envPath)
	} else {
		log.Printf(".env file found at: %s\n", envPath)
	}

	// Load environment variables from the absolute path for the .env file
	log.Println("Attempting to load .env file from /app/.env...")
	err = godotenv.Load("/app/.env")
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	} else {
		log.Println("Successfully loaded .env file.")
	}
}

func TestConnectPostgres(t *testing.T) {
	t.Log("Starting PostgreSQL connection test...")

	// Attempt to connect to PostgreSQL
	dsn := os.Getenv("POSTGRES_URI")
	if dsn == "" {
		t.Fatal("POSTGRES_URI is not set")
	}

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("Unable to parse DSN: %v", err)
	}

	PostgresDB, err := pgxpool.ConnectConfig(context.Background(), config)
	if err != nil {
		t.Fatalf("Unable to connect to PostgreSQL: %v", err)
	}
	defer PostgresDB.Close()

	// Ping the database to ensure it's reachable
	if err := PostgresDB.Ping(context.Background()); err != nil {
		t.Errorf("Failed to ping PostgreSQL: %v", err)
	} else {
		t.Log("Connected to PostgreSQL successfully.")
	}
}

func TestConnectMongoDB(t *testing.T) {
	t.Log("Starting MongoDB connection test...")

	// Attempt to connect to MongoDB
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		t.Fatal("MONGODB_URI is not set")
	}

	clientOptions := options.Client().ApplyURI(mongoURI)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		t.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer func() {
		if err := client.Disconnect(ctx); err != nil {
			t.Fatalf("Failed to disconnect MongoDB client: %v", err)
		}
	}()

	// Ping MongoDB to ensure it's reachable
	if err := client.Ping(ctx, nil); err != nil {
		t.Errorf("Failed to ping MongoDB: %v", err)
	} else {
		t.Log("Connected to MongoDB successfully.")
	}
}
