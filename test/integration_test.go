package test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
	"uql/internal/database"
	"uql/internal/executor"
	"uql/internal/parser"
	"uql/internal/schema_manager"
	"uql/internal/types"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func init() {
    os.Setenv("POSTGRES_URI", "postgresql://user:password@postgres:5432/your_database")
    os.Setenv("MONGODB_URI", "mongodb://root:rootpassword@mongodb:27017")
}

func setupTest(t *testing.T) {
    fmt.Println("Initializing database connections...")
    database.ConnectPostgres()
    database.ConnectMongoDB()
    fmt.Println("Database connections initialized")
    cleanupTables(t)
}

func cleanupTables(t *testing.T) {
    tables := []string{"test_users", "users", "mongo_test", "orders"}
    
    // Cleanup PostgreSQL
    for _, table := range tables {
        err := DropTableIfExists(table)
        if err != nil {
            t.Logf("Warning: Failed to drop PostgreSQL table %s: %v", table, err)
        }
    }
    
    // Cleanup MongoDB
    for _, collection := range tables {
        err := DropMongoCollectionIfExists(collection)
        if err != nil {
            t.Logf("Warning: Failed to drop MongoDB collection %s: %v", collection, err)
        }
    }
}

func TestPostgresOperations(t *testing.T) {
    setupTest(t)
    
    // First cleanup any existing metadata.json
    err := os.Remove("metadata.json")
    if err != nil && !os.IsNotExist(err) {
        t.Fatalf("Failed to remove existing metadata.json: %v", err)
    }
    
    manager, err := schema_manager.NewManager()
    assert.NoError(t, err, "Failed to initialize schema manager")

    // Initialize the schemas map
    manager.InitializeSchemas()

    testCases := []struct {
        description string
        query       string
        expectError bool
        verify      func(t *testing.T)
    }{
        {
            description: "Create users table",
            query: `CREATE TABLE users @postgres (
                id INT primaryKey,
                name VARCHAR,
                email VARCHAR
            ) WITH (schema = "public")`,
            expectError: false,
        },
        {
            description: "Insert first user",
            query: `INSERT INTO users (id, name, email) VALUES (1, 'Dataman', 'dataman@test.com')`,
            expectError: false,
            verify: func(t *testing.T) {
                count := QueryDataInsert(t, "SELECT * FROM users")
                assert.Equal(t, 1, count, "Expected one row in users")
            },
        },
        {
            description: "Insert second user",
            query: `INSERT INTO users (id, name, email) VALUES (2, 'Datalia', 'datalia@test.com')`,
            expectError: false,
            verify: func(t *testing.T) {
                count := QueryDataInsert(t, "SELECT * FROM users")
                assert.Equal(t, 2, count, "Expected two rows in users")
            },
        },
        {
            description: "Insert second user",
            query: `INSERT INTO users (id, name, email) VALUES (10, 'harry Potter', 'hpotter@hogwarts.com')`,
            expectError: false,
            verify: func(t *testing.T) {
                count := QueryDataInsert(t, "SELECT * FROM users")
                assert.Equal(t, 3, count, "Expected three rows in users")
            },
        },
        {
            description: "Select all users",
            query: `SELECT * FROM users`,
            expectError: false,
        },
        {
            description: "Select with condition",
            query: `SELECT * FROM users WHERE id = 1`,
            expectError: false,
            verify: func(t *testing.T) {
                count := QueryData(t, "SELECT * FROM users WHERE id = 1")
                assert.Equal(t, 1, count, "Expected one matching row")
            },
        },
        {
            description: "Select with condition",
            query: `SELECT * FROM users WHERE id = 10`,
            expectError: false,
            verify: func(t *testing.T) {
                count := QueryData(t, "SELECT * FROM users WHERE id = 10")
                assert.Equal(t, 1, count, "Expected one matching row")
            },
        },
        {
            description: "Invalid column select",
            query: `SELECT nonexistent FROM users`,
            expectError: true,
        },
        {
            description: "Invalid table select",
            query: `SELECT * FROM nonexistent_table`,
            expectError: true,
        },
        // {
        //     description: "Update with UQL syntax",
        //     query: `UPDATE users @postgres SET name = 'Newdataman' WHERE id = '1'`,
        //     expectError: false,
        // },
        // {
        //     description: "Select after update",
        //     query: `SELECT * FROM users @postgres`,
        //     expectError: false,
        // },
    }

    for _, tc := range testCases {
        t.Run(tc.description, func(t *testing.T) {
            parsedQuery, err := parser.ParseUQL(tc.query)
            if tc.expectError {
                if err == nil {
                    _, err = manager.ValidateAndUpdateSchema(parsedQuery)
                }
                assert.Error(t, err, "Expected error for query: "+tc.query)
                return
            }
            
            assert.NoError(t, err, "Failed to parse query")

            validatedQuery, err := manager.ValidateAndUpdateSchema(parsedQuery)
            assert.NoError(t, err, "Failed to validate query")
            
            err = executor.ExecuteQuery(validatedQuery)
            assert.NoError(t, err, "Failed to execute query")

            if tc.verify != nil {
                tc.verify(t)
            }
        })
    }
}

func TestMongoOperations(t *testing.T) {
    setupTest(t)
    
    manager, err := schema_manager.NewManager()
    assert.NoError(t, err, "Failed to initialize schema manager")

    testCases := []struct {
        description string
        query       string
        expectError bool
        verify      func(t *testing.T)
    }{
        {
            description: "Create users collection",
            query: `CREATE TABLE mongo_test @mongo (
                id STRING indexBy,
                username STRING,
                email STRING
            ) WITH (
                database = "your_database"
            )`,
            expectError: false,
        },
        {
            description: "Insert first user",
            query: `INSERT INTO mongo_test (id, username, email) VALUES ('1', 'dataman_doe', 'dataman@test.com')`,
            expectError: false,
            verify: func(t *testing.T) {
                count, err := CountMongoDocuments("mongo_test")
                assert.NoError(t, err)
                assert.Equal(t, 1, count, "Expected one document")
            },
        },
        {
            description: "Insert second user",
            query: `INSERT INTO mongo_test (id, username, email) VALUES ('2', 'datalia_doe', 'datalia@test.com')`,
            expectError: false,
            verify: func(t *testing.T) {
                count, err := CountMongoDocuments("mongo_test")
                assert.NoError(t, err)
                assert.Equal(t, 2, count, "Expected two documents")
            },
        },
        {
            description: "Select all users",
            query: `SELECT * FROM mongo_test`,
            expectError: false,
        },
        {
            description: "Select with condition",
            query: `SELECT * FROM mongo_test WHERE id = '1'`,
            expectError: false,
            verify: func(t *testing.T) {
                count, err := CountMongoDocumentsWithFilter("mongo_test", bson.M{"id": "1"})
                assert.NoError(t, err)
                assert.Equal(t, 1, count, "Expected one matching document")
            },
        },
        {
            description: "Invalid field select",
            query: `SELECT nonexistent FROM mongo_test`,
            expectError: true,
        },
    }

    for _, tc := range testCases {
        t.Run(tc.description, func(t *testing.T) {
            parsedQuery, err := parser.ParseUQL(tc.query)
            if tc.expectError {
                if err == nil {
                    _, err = manager.ValidateAndUpdateSchema(parsedQuery)
                }
                assert.Error(t, err, "Expected error for query: "+tc.query)
                return
            }
            
            assert.NoError(t, err, "Failed to parse query")
            
            // Add database info to all queries
            if parsedQuery.Conditions == nil {
                parsedQuery.Conditions = make(map[string]string)
            }
            parsedQuery.Conditions["database"] = types.DBTypeMongoDB
            
            validatedQuery, err := manager.ValidateAndUpdateSchema(parsedQuery)
            assert.NoError(t, err, "Failed to validate query")
            
            err = executor.ExecuteQuery(validatedQuery)
            assert.NoError(t, err, "Failed to execute query")

            if tc.verify != nil {
                tc.verify(t)
            }
        })
    }
}

// Helper Functions
func TableExists(tablename string) (bool, error) {
    query := fmt.Sprintf("SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = '%s')", tablename)
    var exists bool
    err := database.PostgresDB.QueryRow(context.Background(), query).Scan(&exists)
    return exists, err
}

func DropTableIfExists(tablename string) error {
    exists, err := TableExists(tablename)
    if err != nil {
        return err
    }

    if exists {
        query := fmt.Sprintf("DROP TABLE %s", tablename)
        _, err := database.PostgresDB.Exec(context.Background(), query)
        return err
    }
    return nil
}

// Update MongoDB helper functions to use your_database
func DropMongoCollectionIfExists(collectionName string) error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    err := database.MongoDB.Database("your_database").Collection(collectionName).Drop(ctx)
    if err != nil && err != mongo.ErrNilDocument {
        return err
    }
    return nil
}

func CountMongoDocuments(collectionName string) (int, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    count, err := database.MongoDB.Database("your_database").Collection(collectionName).CountDocuments(ctx, bson.M{})
    return int(count), err
}

func CountMongoDocumentsWithFilter(collectionName string, filter bson.M) (int, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    count, err := database.MongoDB.Database("your_database").Collection(collectionName).CountDocuments(ctx, filter)
    return int(count), err
}

func QueryData(t *testing.T, selectQuery string) int {
    parsedQuery, err := parser.ParseUQL(selectQuery)
    assert.NoError(t, err, "Failed to parse SELECT query")

    var count int
    queryStr := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id = 1", parsedQuery.Tablename)
    err = database.PostgresDB.QueryRow(context.Background(), queryStr).Scan(&count)
    assert.NoError(t, err, "Failed to execute SELECT query")

    return count
}

func QueryDataInsert(t *testing.T, selectQuery string) int {
    parsedQuery, err := parser.ParseUQL(selectQuery)
    assert.NoError(t, err, "Failed to parse SELECT query")

    var count int
    queryStr := fmt.Sprintf("SELECT COUNT(*) FROM %s", parsedQuery.Tablename)
    err = database.PostgresDB.QueryRow(context.Background(), queryStr).Scan(&count)
    assert.NoError(t, err, "Failed to execute SELECT query")

    return count
}