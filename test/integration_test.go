package test

import (
	"testing"
	"uql/internal/database"
	"uql/internal/parser"
    "uql/internal/executor"
	"uql/internal/schema_manager"
	"github.com/stretchr/testify/assert"
)

func TestCreateTableWithSchemaManager(t *testing.T) {
	// Step 1: Connect to PostgreSQL
	database.ConnectPostgres()

	// Step 2: Initialize Schema Manager for PostgreSQL
	schemaMgr, err := schema_manager.NewManager()
	assert.NoError(t, err, "Failed to initialize schema manager")

	// Step 3: Define and parse the CREATE TABLE query
	createTableQuery := `CREATE TABLE test_table @postgres (id INT primaryKey, name VARCHAR) WITH (schema = "public")`
	parsedCreateQuery, err := parser.ParseUQL(createTableQuery)
	assert.NoError(t, err, "Failed to parse CREATE TABLE query")

	// Step 4: Validate and update schema using the schema manager
	parsedCreateQuery, err = schemaMgr.ValidateAndUpdateSchema(parsedCreateQuery)
	assert.NoError(t, err, "Failed to validate and update schema for CREATE TABLE query")

	// Step 5: Drop the table if it already exists (Cleanup before creating)
	err = DropTableIfExists(parsedCreateQuery.Tablename)
	assert.NoError(t, err, "Failed to drop existing table")

	// Step 6: Execute the CREATE TABLE query
	err = executor.ExecuteQuery(parsedCreateQuery)
	assert.NoError(t, err, "Failed to execute CREATE TABLE query")
}

func TestInsertMultipleDataWithSchemaManager(t *testing.T) {
	// Step 1: Connect to PostgreSQL
	database.ConnectPostgres()

	// Step 2: Initialize Schema Manager for PostgreSQL
	schemaMgr, err := schema_manager.NewManager()
	assert.NoError(t, err, "Failed to initialize schema manager")

	// Step 3: Define multiple INSERT queries
	insertQueries := []string{
		`INSERT INTO test_table (id, name) VALUES (1, 'Arihant')`,
		`INSERT INTO test_table (id, name) VALUES (2, 'John Doe')`,
		`INSERT INTO test_table (id, name) VALUES (3, 'Jane Smith')`,
		`INSERT INTO test_table (id, name) VALUES (4, 'Emily Davis')`,
	}

	// Step 4: Loop through each insert query and execute it
	for _, insertQuery := range insertQueries {
		parsedInsertQuery, err := parser.ParseUQL(insertQuery)
		assert.NoError(t, err, "Failed to parse INSERT query")

		// Validate the insert operation using the schema manager
		_, err = schemaMgr.ValidateOperation(parsedInsertQuery)
		assert.NoError(t, err, "Failed to validate INSERT query")

		// Execute the INSERT query
		err = executor.ExecuteQuery(parsedInsertQuery)
		assert.NoError(t, err, "Failed to execute INSERT query")
	}

	// Step 5: Verify that all records were inserted
	count := queryDataInsert(t, `SELECT id, name FROM test_table`)
	assert.Equal(t, len(insertQueries), count, "Not all data was inserted successfully")
}


func TestSelectDataWithSchemaManager(t *testing.T) {
	// Step 1: Connect to PostgreSQL
	database.ConnectPostgres()

	// Step 2: Define and parse the SELECT query
	selectQuery := `SELECT id, name FROM test_table WHERE id = 1`
	parsedSelectQuery, err := parser.ParseUQL(selectQuery)
	assert.NoError(t, err, "Failed to parse SELECT query")

	// Step 3: Initialize Schema Manager for PostgreSQL
	schemaMgr, err := schema_manager.NewManager()
	assert.NoError(t, err, "Failed to initialize schema manager")

	// Step 4: Validate the select operation using the schema manager
	parsedSelectQuery, err = schemaMgr.ValidateOperation(parsedSelectQuery)
	assert.NoError(t, err, "Failed to validate SELECT query")

	// Step 5: Execute the SELECT query and verify the data
	count := queryData(t, selectQuery)
	assert.Equal(t, 1, count, "Data was not inserted successfully or could not be queried correctly")
}

func TestCleanupTable(t *testing.T) {
	// Step 1: Connect to PostgreSQL
	database.ConnectPostgres()

	// Step 2: Drop the table after the tests are complete
	err := DropTableIfExists("test_table")
	assert.NoError(t, err, "Failed to drop table after tests")
}
