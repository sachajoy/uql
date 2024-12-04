package executor

import (
	// "fmt"
	"fmt"
	"testing"
	"uql/internal/database"
	"uql/internal/parser"
	"uql/internal/schema_manager"
	"uql/internal/types"

	"github.com/stretchr/testify/assert"
)

func TestCreateInsertAndQueryWithSchemaManager(t *testing.T) {
	// Step 1: Connect to PostgreSQL
	database.ConnectPostgres()

	// Step 2: Initialize Schema Manager for PostgreSQL
	schemaMgr, err := schema_manager.NewManager(types.DBTypePostgres)
	assert.NoError(t, err, "Failed to initialize schema manager")

	// Step 3: Define and parse the CREATE TABLE query
	createTableQuery := `CREATE TABLE test_table @postgres (id INT primaryKey, name VARCHAR) WITH (schema = "public")`
	parsedCreateQuery, err := parser.ParseUQL(createTableQuery)
	assert.NoError(t, err, "Failed to parse CREATE TABLE query")

	// Step 4: Validate and update schema using the schema manager
	parsedCreateQuery, err = schemaMgr.ValidateAndUpdateSchema(parsedCreateQuery)
	assert.NoError(t, err, "Failed to validate and update schema for CREATE TABLE query")

	// Step 5: Drop the table if it already exists (Cleanup before creating)
	err = dropTableIfExists(parsedCreateQuery.Tablename)
	assert.NoError(t, err, "Failed to drop existing table")

	// Step 6: Execute the CREATE TABLE query
	err = ExecuteQuery(parsedCreateQuery)
	assert.NoError(t, err, "Failed to execute CREATE TABLE query")

	// Step 7: Define and parse the INSERT query
	insertQuery := `INSERT INTO test_table (id, name) VALUES (1, 'John Doe')`
	parsedInsertQuery, err := parser.ParseUQL(insertQuery)
	assert.NoError(t, err, "Failed to parse INSERT query")
	
	fmt.Printf("Parsed Insert Query: %+v\n", parsedInsertQuery)
	// Step 8: Validate the insert operation using the schema manager
	_, err = schemaMgr.ValidateOperation(parsedInsertQuery)
	assert.NoError(t, err, "Failed to validate INSERT query")


	// Step 9: Execute the INSERT query
	err = ExecuteQuery(parsedInsertQuery)
	assert.NoError(t, err, "Failed to execute INSERT query")

	// Step 10: Define and parse the SELECT query
	// selectQuery := `SELECT id, name FROM test_table WHERE id = 1 AND name = 'John Doe'`
	// parsedSelectQuery, err := parser.ParseUQL(selectQuery)
	// assert.NoError(t, err, "Failed to parse SELECT query")

	// // Step 11: Validate the select operation using the schema manager
	// parsedSelectQuery, err = schemaMgr.ValidateOperation(parsedSelectQuery)
	// assert.NoError(t, err, "Failed to validate SELECT query")

	// // Step 12: Execute the SELECT query and verify the data
	// count := queryData(t, selectQuery)
	// assert.Equal(t, 1, count, "Data was not inserted successfully or could not be queried correctly")

	// // Step 13: Clean up by dropping the table
	// err = dropTableIfExists("test_table")
	// assert.NoError(t, err, "Failed to drop table after test")
}




