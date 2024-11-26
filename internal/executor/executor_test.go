package executor

import (
	"context"
	"fmt"
	"testing"
	"uql/internal/database"
	"uql/internal/parser"

	"github.com/stretchr/testify/assert"
)

// Helper function to check if a table exists
func tableExists(tablename string) (bool, error) {
	query := fmt.Sprintf("SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = '%s')", tablename)
	var exists bool
	err := database.PostgresDB.QueryRow(context.Background(), query).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// Helper function to drop a table if it exists
func dropTableIfExists(tablename string) error {
	exists, err := tableExists(tablename)
	if err != nil {
		return err
	}

	if exists {
		query := fmt.Sprintf("DROP TABLE %s", tablename)
		_, err := database.PostgresDB.Exec(context.Background(), query)
		if err != nil {
			return err
		}
		fmt.Printf("Table '%s' dropped successfully.\n", tablename)
	}
	return nil
}

func TestCreateTable(t *testing.T) {
	// Step 1: Connect to PostgreSQL
	database.ConnectPostgres()

	// Define the CREATE TABLE query to be tested
	createTableQuery := `CREATE TABLE test_table @postgres (id INT primaryKey, name STRING) WITH (schema = "public")`

	// Parse the query
	parsedQuery, err := parser.ParseUQL(createTableQuery)
	assert.NoError(t, err, "Failed to parse CREATE TABLE query")

	// Step 2: Drop the table if it already exists
	err = dropTableIfExists(parsedQuery.Tablename)
	assert.NoError(t, err, "Failed to drop existing table")

	// Step 3: Execute the CREATE TABLE query
	err = ExecuteQuery(parsedQuery)
	assert.NoError(t, err, "Failed to execute CREATE TABLE query")

	// Step 4: Check if the table was created successfully
	exists, err := tableExists(parsedQuery.Tablename)
	assert.NoError(t, err, "Failed to check if table exists")
	assert.True(t, exists, "Table was not created successfully")

	// Step 5: Clean up by dropping the table
	err = dropTableIfExists(parsedQuery.Tablename)
	assert.NoError(t, err, "Failed to drop table after test")
}

func TestTableCreationWithExistingTable(t *testing.T) {
	// Step 1: Connect to PostgreSQL
	database.ConnectPostgres()

	// Define the CREATE TABLE query to be tested
	createTableQuery := `CREATE TABLE test_table @postgres (id INT primaryKey, name STRING) WITH (schema = "public")`

	// Parse the query
	parsedQuery, err := parser.ParseUQL(createTableQuery)
	assert.NoError(t, err, "Failed to parse CREATE TABLE query")

	// Step 2: Ensure the table is dropped if it already exists
	err = dropTableIfExists(parsedQuery.Tablename)
	assert.NoError(t, err, "Failed to drop existing table")

	// Step 3: Create the table for the first time
	err = ExecuteQuery(parsedQuery)
	assert.NoError(t, err, "Failed to execute CREATE TABLE query the first time")

	// Step 4: Check if the table was created successfully
	exists, err := tableExists(parsedQuery.Tablename)
	assert.NoError(t, err, "Failed to check if table exists after first creation")
	assert.True(t, exists, "Table was not created successfully the first time")

	// Step 5: Attempt to create the table again (should still work without error)
	err = ExecuteQuery(parsedQuery)
	assert.NoError(t, err, "Failed to execute CREATE TABLE query the second time")

	// Step 6: Check if the table still exists
	exists, err = tableExists(parsedQuery.Tablename)
	assert.NoError(t, err, "Failed to check if table exists after second creation")
	assert.True(t, exists, "Table was not found after second creation")

	// Step 7: Clean up by dropping the table
	err = dropTableIfExists(parsedQuery.Tablename)
	assert.NoError(t, err, "Failed to drop table after test")
}
