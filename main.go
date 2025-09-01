package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"uql/internal/database"
	"uql/internal/executor"
	"uql/internal/parser"
	"uql/internal/schema_manager"
)

func main() {

	database.ConnectPostgres()
	database.ConnectMongoDB()


	fmt.Println("Welcome to the UQL Command-Line Tool!")
	fmt.Println("Enter your UQL query or type 'exit' to quit.")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ") // Prompt for input
		scanner.Scan()
		query := scanner.Text()

		// Exit the loop if the user types 'exit'
		if strings.ToLower(query) == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		// Parse the query
		parsedQuery, err := parser.ParseUQL(query)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		// // TODO: Change this to use the DB type from the parsed query

		// Initialize Schema Manager for DBType
		schemaMgr, err := schema_manager.NewManager()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		//	Validate and update schema using the schema manager
		parsedQuery, err = schemaMgr.ValidateAndUpdateSchema(parsedQuery)
		// fmt.Printf("%s", parsedQuery)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		exec_err := executor.ExecuteQuery(parsedQuery)
		if exec_err != nil {
			fmt.Printf("Error executing query: %v\n", exec_err)
			continue
		}

		// Print the parsed query
		fmt.Printf("Execution completed successfully\n")
	}
}
