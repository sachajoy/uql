package main

import (
	"uql/internal/database"
)

func main() {
	// Connect to PostgreSQL
	database.ConnectPostgres()

	// Connect to MongoDB
	database.ConnectMongoDB()
}
