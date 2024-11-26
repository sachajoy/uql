package main

import (
	"fmt"
	"log"
	"uql/internal/database"
	"uql/internal/executor"
	"uql/internal/parser"
)

func main() {
	// Step 1: Initialize Database Connections
	fmt.Println("Initializing database connections...")

	// Connect to PostgreSQL
	database.ConnectPostgres()

	// Connect to MongoDB
	// database.ConnectMongoDB()

	fmt.Println("Database connections initialized successfully.")

	// Step 2: Define Example Queries to Execute
	// createDatabase := `CREATE DATABASE mydb`
	createTableQuery := `CREATE TABLE test @postgres (id INT primary key, name VARCHAR) WITH (schema = "public")`
	insertQuery := `INSERT INTO users (id, name) VALUES (1, 'John Doe')`
	selectQuery := `SELECT id, name FROM users WHERE id = 1`

	queries := []string{createTableQuery, insertQuery, selectQuery}

	// Step 3: Parse and Execute Queries
	for _, query := range queries {
		// Parse the query using the parser package
		parsedQuery, err := parser.ParseUQL(query)
		if err != nil {
			log.Printf("Error parsing query: %v\n", err)
			continue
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
