package executor

import (
	"context"
	"fmt"
	"log"
	"strings"
	"uql/internal/database"
	"uql/internal/types"

	"go.mongodb.org/mongo-driver/bson"
)

// ExecuteQuery executes a UQLQuery using the appropriate database client.
func ExecuteQuery(query *types.UQLQuery) error {
	switch strings.ToLower(query.Action) {
	case "create":
		return executeCreate(query)
	case "create-database":
		return executeCreateDatabase(query)
	case "create-collection":
		return executeCreateCollection(query)
	case "insert":
		return executeInsert(query)
	case "select":
		return executeSelect(query)
	default:
		return fmt.Errorf("unsupported action type: %s", query.Action)
	}
}

// executeCreateDatabase handles CREATE DATABASE action.
func executeCreateDatabase(query *types.UQLQuery) error {
	if strings.ToLower(query.Conditions["type"]) == "database" {
		fmt.Printf("Executing: Creating database '%s'\n", query.Tablename)
		// Currently a placeholder. In a real scenario, database creation logic would be implemented here.
		fmt.Println("Database created successfully (placeholder).")
		return nil
	}
	return fmt.Errorf("invalid create database query")
}

// executeCreateCollection handles CREATE COLLECTION action.
func executeCreateCollection(query *types.UQLQuery) error {
	if strings.ToLower(query.Conditions["type"]) == "collection" {
		return executeCreateCollectionMongo(query)
	}
	return fmt.Errorf("invalid create collection query")
}

// executeCreate handles CREATE TABLE action.
func executeCreate(query *types.UQLQuery) error {
	switch query.Conditions["database"] {
	case "postgres":
		return executeCreateTablePostgres(query)
	case "mongodb":
		return executeCreateCollectionMongo(query)
	default:
		return fmt.Errorf("unsupported database type: %s", query.Conditions["database"])
	}
}

// executeInsert handles INSERT actions for both SQL and NoSQL databases.
func executeInsert(query *types.UQLQuery) error {
	switch query.Conditions["database"] {
	case "postgres":
		return executeInsertPostgres(query)
	case "mongodb":
		return executeInsertMongo(query)
	default:
		return fmt.Errorf("unsupported database type: %s", query.Conditions["database"])
	}
}

// executeSelect handles SELECT actions for both SQL and NoSQL databases.
func executeSelect(query *types.UQLQuery) error {
	switch query.Conditions["database"] {
	case "postgres":
		return executeSelectPostgres(query)
	case "mongodb":
		return executeSelectMongo(query)
	default:
		return fmt.Errorf("unsupported database type: %s", query.Conditions["database"])
	}
}

// PostgreSQL-specific create table function
func executeCreateTablePostgres(query *types.UQLQuery) error {
	queryStr := fmt.Sprintf("CREATE TABLE %s (", query.Tablename)

	attrs := []string{}

	for _, attr := range query.Attributes {
		attrStr := fmt.Sprintf("%s %s", attr.Name, attr.Type)
		if len(attr.Constraints) > 0 {
			attrStr += " " + strings.Join(attr.Constraints, " ")
		}
		attrs = append(attrs, attrStr)
	}

	queryStr += strings.Join(attrs, ", ") + ");"

	// Print the constructed query
	// fmt.Printf("Executing PostgreSQL Query: %s\n", queryStr)

	_, err := database.PostgresDB.Exec(context.Background(), queryStr)
	if err != nil {
		return fmt.Errorf("error creating table in PostgreSQL: %v", err)
	}

	// fmt.Println("Table created successfully in PostgreSQL.")
	return nil
}

// MongoDB-specific create collection function
func executeCreateCollectionMongo(query *types.UQLQuery) error {
	collection := query.Tablename

	fmt.Printf("Executing MongoDB: Creating collection '%s'\n", collection)

	err := database.MongoDB.Database("your_database").CreateCollection(context.Background(), collection) // Placeholder for database name
	if err != nil {
		return fmt.Errorf("error creating collection in MongoDB: %v", err)
	}

	fmt.Println("Collection created successfully in MongoDB.")
	return nil
}

// PostgreSQL-specific insert function
func executeInsertPostgres(query *types.UQLQuery) error {
	// fmt.Printf("Inserting data into table '%s'\n", query.Tablename);
	queryStr := fmt.Sprintf("INSERT INTO %s (", query.Tablename)
	columns := []string{}
	values := []interface{}{}

	for i, attr := range query.Attributes {
		columns = append(columns, attr.Name)
		values = append(values, query.Values[i])
	}

	queryStr += strings.Join(columns, ", ") + ") VALUES ("

	for i := range values {
		if i > 0 {
			queryStr += ", "
		}
		queryStr += fmt.Sprintf("$%d", i+1)
	}

	queryStr += ");"

	// Print the constructed query
	// fmt.Printf("Executing PostgreSQL Query: %s\n", queryStr)

	_, err := database.PostgresDB.Exec(context.Background(), queryStr, values...)
	if err != nil {
		return fmt.Errorf("error inserting data into PostgreSQL: %v", err)
	}

	// fmt.Println("Data inserted successfully into PostgreSQL.")
	return nil
}

// MongoDB-specific insert function
func executeInsertMongo(query *types.UQLQuery) error {
	collection := database.MongoDB.Database("your_database").Collection(query.Tablename) // Placeholder for database name

	doc := bson.M{}
	for i, attr := range query.Attributes {
		doc[attr.Name] = query.Values[i]
	}

	// Print the document being inserted
	fmt.Printf("Executing MongoDB Insert: %v into collection '%s'\n", doc, query.Tablename)

	_, err := collection.InsertOne(context.Background(), doc)
	if err != nil {
		return fmt.Errorf("error inserting document into MongoDB: %v", err)
	}

	fmt.Println("Document inserted successfully into MongoDB.")
	return nil
}

// PostgreSQL-specific select function
func executeSelectPostgres(query *types.UQLQuery) error {
	queryStr := fmt.Sprintf("SELECT %s FROM %s", strings.Join(getAttributeNames(query.Attributes), ", "), query.Tablename)

	if len(query.Conditions) > 0 {
		clauses := []string{}
		for k, v := range query.Conditions {
			clauses = append(clauses, fmt.Sprintf("%s = '%s'", k, v))
		}
		queryStr += " WHERE " + strings.Join(clauses, " AND ")
	}

	// Print the constructed query
	// fmt.Printf("Executing PostgreSQL Query: %s\n", queryStr)

	rows, err := database.PostgresDB.Query(context.Background(), queryStr)
	if err != nil {
		return fmt.Errorf("error executing select in PostgreSQL: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		// Print retrieved data or handle it as needed
		log.Println("Data retrieved from PostgreSQL")
	}

	return nil
}

// MongoDB-specific select function
func executeSelectMongo(query *types.UQLQuery) error {
	collection := database.MongoDB.Database("your_database").Collection(query.Tablename) // Placeholder for database name

	filter := bson.M{}
	for k, v := range query.Conditions {
		filter[k] = v
	}

	// Print the filter being used in the query
	fmt.Printf("Executing MongoDB Select: filter %v on collection '%s'\n", filter, query.Tablename)

	cur, err := collection.Find(context.Background(), filter)
	if err != nil {
		return fmt.Errorf("error executing select in MongoDB: %v", err)
	}
	defer cur.Close(context.Background())

	for cur.Next(context.Background()) {
		// Print retrieved data or handle it as needed
		log.Println("Data retrieved from MongoDB")
	}

	return nil
}

func getAttributeNames(attributes []types.Attribute) []string {
	names := []string{}
	for _, attr := range attributes {
		names = append(names, attr.Name)
	}
	return names
}
