package test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"uql/internal/database"
	"uql/internal/executor"
	"uql/internal/parser"
	"uql/internal/schema_manager"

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

// PostgreSQL Tests
func TestPostgresOperations(t *testing.T) {
    setupTest(t)
    
    schemaMgr, err := schema_manager.NewManager()
    assert.NoError(t, err, "Failed to initialize schema manager")

    testCases := []struct {
        description string
        query       string
        expectError bool
        verify      func(t *testing.T) // Optional verification function
    }{
        {
            description: "Create test_users table",
            query: `CREATE TABLE test_users @postgres (
                id INT primaryKey,
                name VARCHAR,
                email VARCHAR
            ) WITH (schema = "public")`,
            expectError: false,
        },
        {
            description: "Insert first user",
            query: `INSERT INTO test_users (id, name, email) VALUES (1, 'John Doe', 'john@test.com')`,
            expectError: false,
            verify: func(t *testing.T) {
                count := QueryDataInsert(t, "SELECT * FROM test_users")
                assert.Equal(t, 1, count, "Expected one row in test_users")
            },
        },
        {
            description: "Insert second user",
            query: `INSERT INTO test_users (id, name, email) VALUES (2, 'Jane Smith', 'jane@test.com')`,
            expectError: false,
            verify: func(t *testing.T) {
                count := QueryDataInsert(t, "SELECT * FROM test_users")
                assert.Equal(t, 2, count, "Expected two rows in test_users")
            },
        },
        {
            description: "Select specific user",
            query: `SELECT * FROM test_users @postgres WHERE id = 1`,
            expectError: false,
            verify: func(t *testing.T) {
                count := QueryData(t, "SELECT * FROM test_users WHERE id = 1")
                assert.Equal(t, 1, count, "Expected one matching row")
            },
        },
    }

    for _, tc := range testCases {
        t.Run(tc.description, func(t *testing.T) {
            parsedQuery, err := parser.ParseUQL(tc.query)
            if tc.expectError {
                assert.Error(t, err)
                return
            }
            
            assert.NoError(t, err, "Failed to parse query")
            
            validatedQuery, err := schemaMgr.ValidateAndUpdateSchema(parsedQuery)
            assert.NoError(t, err, "Failed to validate query")
            
            err = executor.ExecuteQuery(validatedQuery)
            assert.NoError(t, err, "Failed to execute query")

            if tc.verify != nil {
                tc.verify(t)
            }
        })
    }
}

// MongoDB Tests
func TestMongoOperations(t *testing.T) {
    setupTest(t)
    
    schemaMgr, err := schema_manager.NewManager()
    assert.NoError(t, err, "Failed to initialize schema manager")

    testCases := []struct {
        description string
        query       string
        expectError bool
        verify      func(t *testing.T)
    }{
        {
            description: "Create collection",
            query: `CREATE TABLE test_users @mongodb (
                id STRING indexBy,
                name STRING,
                age INT
            ) WITH (
                database = "mongodb",
                collection = "test_users"
            )`,
            expectError: false,
        },
        {
            description: "Insert first document",
            query: `INSERT INTO test_users (id, name, age) VALUES ("1", "John Doe", 30)`,
            expectError: false,
            verify: func(t *testing.T) {
                count, err := CountMongoDocuments("test_users")
                assert.NoError(t, err)
                assert.Equal(t, 1, count, "Expected one document")
            },
        },
        {
            description: "Insert second document",
            query: `INSERT INTO test_users (id, name, age) VALUES ("2", "Jane Smith", 25)`,
            expectError: false,
            verify: func(t *testing.T) {
                count, err := CountMongoDocuments("test_users")
                assert.NoError(t, err)
                assert.Equal(t, 2, count, "Expected two documents")
            },
        },
        {
            description: "Select specific document",
            query: `SELECT * FROM test_users @mongodb WHERE id = "1"`,
            expectError: false,
            verify: func(t *testing.T) {
                count, err := CountMongoDocumentsWithFilter("test_users", bson.M{"id": "1"})
                assert.NoError(t, err)
                assert.Equal(t, 1, count, "Expected one matching document")
            },
        },
    }

    for _, tc := range testCases {
        t.Run(tc.description, func(t *testing.T) {
            parsedQuery, err := parser.ParseUQL(tc.query)
            if tc.expectError {
                assert.Error(t, err)
                return
            }
            
            assert.NoError(t, err, "Failed to parse query")
            
            if strings.Contains(tc.query, "@mongodb") {
                parsedQuery.Conditions = map[string]string{"database": "mongodb"}
            }
            
            validatedQuery, err := schemaMgr.ValidateAndUpdateSchema(parsedQuery)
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

func DropMongoCollectionIfExists(collectionName string) error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    err := database.MongoDB.Database("mongodb").Collection(collectionName).Drop(ctx)
    if err != nil && err != mongo.ErrNilDocument {
        return err
    }
    return nil
}

func CountMongoDocuments(collectionName string) (int, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    count, err := database.MongoDB.Database("mongodb").Collection(collectionName).CountDocuments(ctx, bson.M{})
    return int(count), err
}

func CountMongoDocumentsWithFilter(collectionName string, filter bson.M) (int, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    count, err := database.MongoDB.Database("mongodb").Collection(collectionName).CountDocuments(ctx, filter)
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