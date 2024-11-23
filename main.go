// main.go

package main

import (
    "fmt"
    "log"
    "uql/internal/schema_manager"
)

func main() {
    // Create PostgreSQL schema manager
    pgManager, err := schema_manager.NewManager(schema_manager.PostgreSQL)
    if err != nil {
        log.Fatalf("Failed to create PostgreSQL manager: %v", err)
    }

    // Test CREATE TABLE
    createTableQuery := schema_manager.UQLQuery{
        Action: schema_manager.CREATE_TABLE,
        Tablename: "users",
        Attributes: []schema_manager.Attribute{
            {
                Name: "id",
                Type: "INTEGER",
                Constraints: []string{"primaryKey"},
            },
            {
                Name: "name",
                Type: "STRING",
                Constraints: []string{"required"},
            },
        },
    }

    fmt.Println("Testing CREATE TABLE...")
    err = pgManager.ValidateOperation(createTableQuery)
    if err != nil {
        fmt.Printf("CREATE TABLE validation failed: %v\n", err)
    } else {
        fmt.Println("CREATE TABLE validation successful!")
    }

    // Test INSERT
    insertQuery := schema_manager.UQLQuery{
        Action: schema_manager.INSERT,
        Tablename: "users",
        Attributes: []schema_manager.Attribute{
            {Name: "id", Type: "INTEGER"},
            {Name: "name", Type: "STRING"},
        },
        Values: []string{"1", "'John Doe'"},
    }

    fmt.Println("\nTesting INSERT...")
    err = pgManager.ValidateOperation(insertQuery)
    if err != nil {
        fmt.Printf("INSERT validation failed: %v\n", err)
    } else {
        fmt.Println("INSERT validation successful!")
    }

    // Test SELECT
    selectQuery := schema_manager.UQLQuery{
        Action: schema_manager.SELECT,
        Tablename: "users",
        Attributes: []schema_manager.Attribute{
            {Name: "name", Type: "STRING"},
        },
    }

    fmt.Println("\nTesting SELECT...")
    err = pgManager.ValidateOperation(selectQuery)
    if err != nil {
        fmt.Printf("SELECT validation failed: %v\n", err)
    } else {
        fmt.Println("SELECT validation successful!")
    }
}

//sat 23 1:36pm
// package main

// import (
//     "fmt"
//     "log"
// )

// func main() {
//     sm, err := NewManager("postgres") // or "mongodb"
//     if err != nil {
//         log.Fatalf("Failed to create schema manager: %v", err)
//     }

//     // Test CREATE TABLE
//     createTableQuery := UQLQuery{
//         Action: CREATE_TABLE,
//         Tablename: "users",
//         Attributes: []Attribute{
//             {
//                 Name: "id",
//                 Type: "INTEGER",
//                 Constraints: []string{"primaryKey"},
//             },
//             {
//                 Name: "name",
//                 Type: "STRING",
//                 Constraints: []string{"required"},
//             },
//             {
//                 Name: "age",
//                 Type: "INTEGER",
//                 Constraints: []string{},
//             },
//         },
//         Conditions: map[string]string{
//             "database_type": "postgres",
//         },
//     }

//     fmt.Println("Testing CREATE TABLE operation...")
//     if err := sm.ValidateOperation(createTableQuery); err != nil {
//         log.Printf("CREATE TABLE validation failed: %v", err)
//     } else {
//         fmt.Println("CREATE TABLE validation successful!")
//     }

//     // Test INSERT
//     insertQuery := UQLQuery{
//         Action: INSERT,
//         Tablename: "users",
//         Attributes: []Attribute{
//             {Name: "id", Type: "INTEGER"},
//             {Name: "name", Type: "STRING"},
//             {Name: "age", Type: "INTEGER"},
//         },
//         Conditions: map[string]string{
//             "id": "1",
//             "name": "John Doe",
//             "age": "25",
//         },
//     }

//     fmt.Println("\nTesting INSERT operation...")
//     if err := sm.ValidateOperation(insertQuery); err != nil {
//         log.Printf("INSERT validation failed: %v", err)
//     } else {
//         fmt.Println("INSERT validation successful!")
//     }

//     // Test SELECT with modifiers
//     selectQuery := UQLQuery{
//         Action: SELECT,
//         Tablename: "users",
//         Attributes: []Attribute{
//             {Name: "name", Type: "STRING"},
//             {Name: "age", Type: "INTEGER"},
//         },
//         Modifiers: map[Operation]interface{}{
//             WHERE: "age > 20",
//             ORDER_BY: "age DESC",
//             LIMIT: 10,
//         },
//         Aggregates: []AggregateFunction{
//             {
//                 Type: COUNT,
//                 Field: "*",
//                 Alias: "total_users",
//             },
//         },
//     }

//     fmt.Println("\nTesting SELECT operation...")
//     if err := sm.ValidateOperation(selectQuery); err != nil {
//         log.Printf("SELECT validation failed: %v", err)
//     } else {
//         fmt.Println("SELECT validation successful!")
//     }
// }