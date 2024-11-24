#!/bin/sh

# Export environment variables from the .env file
export $(grep -v '^#' .env | xargs)

# Run tests
go test ./internal/database -v
