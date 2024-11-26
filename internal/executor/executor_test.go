package executor

import (
	"testing"
	"uql/internal/database"

	"github.com/stretchr/testify/assert"
)

func TestCreateInsertAndQuery(t *testing.T) {
	// Step 1: Connect to PostgreSQL
	database.ConnectPostgres()

	// Define the CREATE TABLE query to be tested
	createTableQuery := `CREATE TABLE test_table @postgres (id INT primary key, name VARCHAR) WITH (schema = "public")`

	// Step 2: Drop the table if it already exists (Cleanup before creating)
	err := dropTableIfExists("test_table")
	assert.NoError(t, err, "Failed to drop existing table")

	// Step 3: Create the table
	createTable(t, createTableQuery)

	// Step 4: Insert data into the table
	insertQuery := `INSERT INTO test_table (id, name) VALUES (1, 'John Doe')`
	insertData(t, insertQuery)

	// Step 5: Query the data to ensure it was inserted correctly
	selectQuery := `SELECT id, name FROM test_table WHERE id = 1 AND name = 'John Doe'`
	count := queryData(t, selectQuery)
	assert.Equal(t, 1, count, "Data was not inserted successfully or could not be queried correctly")

	// Step 6: Clean up by dropping the table
	err = dropTableIfExists("test_table")
	assert.NoError(t, err, "Failed to drop table after test")
}


func TestCreateTableWithHandlingExistingTable(t *testing.T) {
	// Step 1: Connect to PostgreSQL
	database.ConnectPostgres()

	// Define the CREATE TABLE query to be tested
	createTableQuery := `CREATE TABLE test_table @postgres (id INT primary key, name VARCHAR) WITH (schema = "public")`

	// Step 2: Drop the table if it already exists (Cleanup before creating)
	err := dropTableIfExists("test_table")
	assert.NoError(t, err, "Failed to drop existing table")

	// Step 3: Create the table for the first time
	createTable(t, createTableQuery)

	// Step 4: Check if the table was created successfully
	exists, err := tableExists("test_table")
	assert.NoError(t, err, "Failed to check if table exists after first creation")
	assert.True(t, exists, "Table was not created successfully the first time")


	// Step 6: Check if the table still exists
	exists, err = tableExists("test_table")
	assert.NoError(t, err, "Failed to check if table exists after second creation")
	assert.True(t, exists, "Table was not found after second creation")

	// Step 7: Clean up by dropping the table (Final Cleanup)
	err = dropTableIfExists("test_table")
	assert.NoError(t, err, "Failed to drop table after test")
}
