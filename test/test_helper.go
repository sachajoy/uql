package test

import (
	"testing"
	"uql/internal/executor"
	"uql/internal/parser"

	"github.com/stretchr/testify/assert"
)

// Helper function to check if a table exists in PostgreSQL.
// func TableExists(tablename string) (bool, error) {
// 	query := fmt.Sprintf("SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = '%s')", tablename)
// 	var exists bool
// 	err := database.PostgresDB.QueryRow(context.Background(), query).Scan(&exists)
// 	if err != nil {
// 		return false, err
// 	}
// 	return exists, nil
// }

// Helper function to drop a table if it exists.
// func DropTableIfExists(tablename string) error {
// 	exists, err := TableExists(tablename)
// 	if err != nil {
// 		return err
// 	}

// 	if exists {
// 		query := fmt.Sprintf("DROP TABLE %s", tablename)
// 		_, err := database.PostgresDB.Exec(context.Background(), query)
// 		if err != nil {
// 			return err
// 		}
// 		// fmt.Printf("Table '%s' dropped successfully.\n", tablename)
// 	}
// 	return nil
// }

// Helper function to create a table using the given query.
func CreateTable(t *testing.T, createTableQuery string) {
	parsedQuery, err := parser.ParseUQL(createTableQuery)
	assert.NoError(t, err, "Failed to parse CREATE TABLE query")

	// Execute the CREATE TABLE query
	err = executor.ExecuteQuery(parsedQuery)
	assert.NoError(t, err, "Failed to execute CREATE TABLE query")
}

// Helper function to insert data into a table using the given query.
func InsertData(t *testing.T, insertQuery string) {
	parsedQuery, err := parser.ParseUQL(insertQuery)
	assert.NoError(t, err, "Failed to parse INSERT query")

	// Execute the INSERT query
	err = executor.ExecuteQuery(parsedQuery)
	assert.NoError(t, err, "Failed to execute INSERT query")
}

// Helper function to query data from the table and return the count of rows matching the query.
// func QueryData(t *testing.T, selectQuery string) int {
// 	parsedQuery, err := parser.ParseUQL(selectQuery)
// 	assert.NoError(t, err, "Failed to parse SELECT query")

// 	// Execute the SELECT query and get the count of matching rows
// 	queryStr := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE id = 1", parsedQuery.Tablename)

// 	var count int
// 	err = database.PostgresDB.QueryRow(context.Background(), queryStr).Scan(&count)
// 	assert.NoError(t, err, "Failed to execute SELECT query")

// 	return count
// }

// func QueryDataInsert(t *testing.T, selectQuery string) int {
// 	parsedQuery, err := parser.ParseUQL(selectQuery)
// 	assert.NoError(t, err, "Failed to parse SELECT query")

// 	// Execute the SELECT query and get the count of matching rows
// 	queryStr := fmt.Sprintf("SELECT COUNT(*) FROM %s", parsedQuery.Tablename)

// 	var count int
// 	err = database.PostgresDB.QueryRow(context.Background(), queryStr).Scan(&count)
// 	assert.NoError(t, err, "Failed to execute SELECT query")

// 	return count
// }
