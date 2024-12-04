package main

import (
	"fmt"
	"log"
	"uql/internal/database"
	"uql/internal/executor"
	"uql/internal/schema_manager"
	"uql/internal/parser"
	"uql/internal/types"
)

func main() {
	// Step 1: Initialize Database Connections
	fmt.Println("Initializing database connections...")

	// Connect to PostgreSQL
	database.ConnectPostgres()

	// Connect to MongoDB
	// database.ConnectMongoDB()

	fmt.Println("Database connections initialized successfully.")

	// Step 2: Initialize Schema Manager
	dbType := types.DBTypePostgres // Or whichever type you want to use
	manager, err := schema_manager.NewManager(dbType)
	if err != nil {
		log.Fatalf("Error initializing schema manager: %v", err)
	}

	// Step 3: Define Example Queries to Execute
	createTableQuery := `CREATE TABLE test @postgres (id INT primary key, name VARCHAR) WITH (schema = "public")`
	insertQuery := `INSERT INTO users (id, name) VALUES (1, 'John Doe')`
	selectQuery := `SELECT id, name FROM users WHERE id = 1`

	queries := []string{createTableQuery, insertQuery, selectQuery}

	// Step 4: Parse and Execute Queries
	for _, query := range queries {
		// Parse the query using the parser package
		parsedQuery, err := parser.ParseUQL(query)
		if err != nil {
			log.Printf("Error parsing query: %v\n", err)
			continue
		}

		// Validate query using schema manager instance
		if err := manager.ValidateOperation(parsedQuery); err != nil {
			log.Fatal(err)
		}

		// Execute the parsed query using the executor package
		err = executor.ExecuteQuery(parsedQuery)
		if err != nil {
			log.Printf("Error executing query: %v\n", err)
			continue
		}
	}

	fmt.Println("Execution complete.")
}
