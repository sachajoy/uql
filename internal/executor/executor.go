package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	// "log"
	"strings"
	"uql/internal/database"
	"uql/internal/types"

	"github.com/jackc/pgx/v4"
	"github.com/olekukonko/tablewriter"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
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
	case types.DBTypePostgres:
		return executeCreateTablePostgres(query)
	case types.DBTypeMongoDB:
		return executeCreateCollectionMongo(query)
	default:
		return fmt.Errorf("unsupported database type: %s", query.Conditions["database"])
	}
}

// executeInsert handles INSERT actions for both SQL and NoSQL databases.
func executeInsert(query *types.UQLQuery) error {
	switch query.Conditions["database"] {
	case types.DBTypePostgres:
		return executeInsertPostgres(query)
	case types.DBTypeMongoDB:
		return executeInsertMongo(query)
	default:
		return fmt.Errorf("unsupported database type: %s", query.Conditions["database"])
	}
}

// executeSelect handles SELECT actions for both SQL and NoSQL databases.
func executeSelect(query *types.UQLQuery) error {
	// fmt.Printf("%s", query)
	switch query.Conditions["database"] {
	case types.DBTypePostgres:
		return executeSelectPostgres(query)
	case types.DBTypeMongoDB:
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
//     fmt.Printf("Executing MongoDB Insert: %v\n", query)
    collection := database.MongoDB.Database("your_database").Collection(query.Tablename) // Placeholder for database name

    // Prepare the document to insert
    document := bson.M{}
    for i, attr := range query.Attributes {
        value := query.Values[i]

        // Try to parse JSON-like strings into BSON objects
        var jsonObj map[string]interface{}
        if err := json.Unmarshal([]byte(value), &jsonObj); err == nil {
            // If successful, store as a JSON object
            document[attr.Name] = jsonObj
        } else {
            // Otherwise, store the raw value
            document[attr.Name] = value
        }
    }

    // Insert the document into MongoDB
    _, err := collection.InsertOne(context.Background(), document)
    if err != nil {
        return fmt.Errorf("error executing insert in MongoDB: %v", err)
    }

    fmt.Printf("Inserted Document: %v\n", document)
    return nil
}


// PostgreSQL-specific select function

// PostgreSQL-specific select function

// PostgreSQL-specific select function
func executeSelectPostgres(query *types.UQLQuery) error {
	queryStr := fmt.Sprintf("SELECT %s FROM %s", strings.Join(getAttributeNames(query.Attributes), ", "), query.Tablename)

	if len(query.Conditions) > 0 {
		clauses := []string{}
		for k, v := range query.Conditions {
			if k != "database" && k != "connection" {
				clauses = append(clauses, fmt.Sprintf("%s = '%s'", k, v))
			}
		}
		if len(clauses) > 0 {
			queryStr += " WHERE " + strings.Join(clauses, " AND ")
		}
	}

	// Print the constructed query
	// fmt.Printf("Executing PostgreSQL Query: %s\n", queryStr)

	rows, err := database.PostgresDB.Query(context.Background(), queryStr)
	if err != nil {
		return fmt.Errorf("error executing select in PostgreSQL: %v", err)
	}
	defer rows.Close()

	err = printPostgresRows(rows)
	if err != nil {
		return fmt.Errorf("error printing PostgreSQL rows: %v", err)
	}

	return nil
}

// MongoDB-specific select function
func executeSelectMongo(query *types.UQLQuery) error {
    fmt.Printf("Executing MongoDB Select: %v\n", query)
    collection := database.MongoDB.Database("your_database").Collection(query.Tablename) // Placeholder for database name

    // Build the filter for the query
    filter := bson.M{}
    for k, v := range query.Conditions {
        if k != "database" && k != "connection" {
            filter[k] = v
        }
    }

    // Build the projection to include only specified attributes
    projection := bson.M{}
    if len(query.Attributes) > 0 {
        for _, attr := range query.Attributes {
            projection[attr.Name] = 1 // Include the attribute in the result
        }
    }

    // Print the filter and projection being used in the query
    fmt.Printf("Filter: %v\n", filter)
    fmt.Printf("Projection: %v\n", projection)

    // Execute the find query with the filter and projection
    findOptions := options.Find().SetProjection(projection)
    cur, err := collection.Find(context.Background(), filter, findOptions)
    if err != nil {
        return fmt.Errorf("error executing select in MongoDB: %v", err)
    }
    defer cur.Close(context.Background())

    // Print the results
    err = printMongoRows(cur)
    if err != nil {
        return fmt.Errorf("error printing MongoDB rows: %v", err)
    }

    return nil
}


// Function to print rows from PostgreSQL in SQL-like table format
func printPostgresRows(rows pgx.Rows) error {
	columns := rows.FieldDescriptions()
	headers := make([]string, len(columns))

	for i, col := range columns {
		headers[i] = string(col.Name)
	}

	// Create table writer
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader(headers)

	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		err := rows.Scan(valuePtrs...)
		if err != nil {
			return fmt.Errorf("error scanning row: %v", err)
		}

		rowData := make([]string, len(columns))
		for i, value := range values {
			if value != nil {
				rowData[i] = fmt.Sprintf("%v", value)
			} else {
				rowData[i] = "NULL"
			}
		}

		table.Append(rowData)
	}

	// Render the table
	table.Render()
	return nil
}

// Function to print rows from MongoDB in SQL-like table format
func printMongoRows(cur *mongo.Cursor) error {
	var results []bson.M

	for cur.Next(context.Background()) {
		var result bson.M
		err := cur.Decode(&result)
		if err != nil {
			return fmt.Errorf("error decoding MongoDB document: %v", err)
		}
		results = append(results, result)
	}

	// Handle empty results
	if len(results) == 0 {
		fmt.Println("No data found")
		return nil
	}

	// Get headers from the first document
	headers := []string{}
	for k := range results[0] {
		headers = append(headers, k)
	}

	// Create table writer
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader(headers)

	// Append rows
	for _, result := range results {
		rowData := make([]string, len(headers))
		for i, key := range headers {
			if val, ok := result[key]; ok {
				rowData[i] = fmt.Sprintf("%v", val)
			} else {
				rowData[i] = "NULL"
			}
		}
		table.Append(rowData)
	}

	// Render the table
	table.Render()
	return nil
}

func getAttributeNames(attributes []types.Attribute) []string {
	names := []string{}
	for _, attr := range attributes {
		names = append(names, attr.Name)
	}
	return names
}
