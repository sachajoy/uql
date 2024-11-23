// schema_manager/examples.go

package schema_manager

import (
    "fmt"
    "log"
)

func RunExamples() {
    // Initialize schema managers for both database types
    pgManager, _ := NewManager(PostgreSQL)
    mongoManager, _ := NewManager(MongoDB)

    // Example 1: Create Database
    fmt.Println("\n=== Example 1: Create Database ===")
    createDB := UQLQuery{
        Action: CREATE_DATABASE,
        Tablename: "ecommerce",
        Conditions: map[string]string{
            "encoding": "UTF8",
            "locale": "en_US",
        },
    }
    runExample(pgManager, "Create PostgreSQL Database", createDB)

    // Example 2: Create Tables/Collections
    fmt.Println("\n=== Example 2: Create Tables/Collections ===")
    
    // PostgreSQL Product Table
    productTable := UQLQuery{
        Action: CREATE_TABLE,
        Tablename: "products",
        Attributes: []Attribute{
            {Name: "id", Type: "INTEGER", Constraints: []string{"primaryKey"}},
            {Name: "name", Type: "STRING", Constraints: []string{"required"}},
            {Name: "price", Type: "FLOAT", Constraints: []string{"check:price>0"}},
            {Name: "category", Type: "STRING", Constraints: []string{"references:categories(id)"}},
            {Name: "metadata", Type: "OBJECT", Constraints: []string{}},
        },
        Conditions: map[string]string{
            "schema": "public",
            "tablespace": "pg_default",
        },
    }
    runExample(pgManager, "Create PostgreSQL Products Table", productTable)

    // MongoDB Orders Collection
    orderCollection := UQLQuery{
        Action: CREATE_TABLE,
        Tablename: "orders",
        Attributes: []Attribute{
            {Name: "_id", Type: "STRING", Constraints: []string{"required"}},
            {Name: "userId", Type: "STRING", Constraints: []string{"required", "index"}},
            {Name: "items", Type: "ARRAY", Constraints: []string{}},
            {Name: "status", Type: "STRING", Constraints: []string{"validator:in:pending,completed,cancelled"}},
            {Name: "total", Type: "FLOAT", Constraints: []string{"validator:>0"}},
        },
        Conditions: map[string]string{
            "capped": "false",
            "validator": "{ $jsonSchema: { ... } }",
        },
    }
    runExample(mongoManager, "Create MongoDB Orders Collection", orderCollection)

    // Example 3: Insert Operations
    fmt.Println("\n=== Example 3: Insert Operations ===")
    
    // Insert into PostgreSQL
    insertProduct := UQLQuery{
        Action: INSERT,
        Tablename: "products",
        Attributes: []Attribute{
            {Name: "name", Type: "STRING"},
            {Name: "price", Type: "FLOAT"},
            {Name: "category", Type: "STRING"},
        },
        Values: []string{"'Gaming Laptop'", "999.99", "'electronics'"},
    }
    runExample(pgManager, "Insert Product", insertProduct)

    // Insert into MongoDB
    insertOrder := UQLQuery{
        Action: INSERT,
        Tablename: "orders",
        Attributes: []Attribute{
            {Name: "userId", Type: "STRING"},
            {Name: "items", Type: "ARRAY"},
            {Name: "status", Type: "STRING"},
            {Name: "total", Type: "FLOAT"},
        },
        Values: []string{"'user123'", "[]", "'pending'", "299.99"},
    }
    runExample(mongoManager, "Insert Order", insertOrder)

    // Example 4: Select Operations
    fmt.Println("\n=== Example 4: Select Operations ===")

    // Simple Select
    simpleSelect := UQLQuery{
        Action: SELECT,
        Tablename: "products",
        Attributes: []Attribute{
            {Name: "name", Type: "STRING"},
            {Name: "price", Type: "FLOAT"},
        },
        Modifiers: map[Operation]interface{}{
            WHERE: "category = 'electronics'",
            ORDER_BY: "price DESC",
            LIMIT: 10,
        },
    }
    runExample(pgManager, "Simple Select", simpleSelect)

    // Join Operation
    joinSelect := UQLQuery{
        Action: SELECT,
        Tablename: "orders",
        Attributes: []Attribute{
            {Name: "orders.id", Type: "STRING"},
            {Name: "users.name", Type: "STRING"},
            {Name: "orders.total", Type: "FLOAT"},
        },
        Modifiers: map[Operation]interface{}{
            JOIN: "users ON orders.userId = users.id",
            WHERE: "orders.status = 'completed'",
        },
    }
    runExample(pgManager, "Join Select", joinSelect)

    // Aggregate Operations
    aggregateSelect := UQLQuery{
        Action: SELECT,
        Tablename: "orders",
        Attributes: []Attribute{
            {Name: "status", Type: "STRING"},
        },
        Modifiers: map[Operation]interface{}{
            GROUP_BY: "status",
        },
        Aggregates: []AggregateFunction{
            {Type: COUNT, Field: "*", Alias: "order_count"},
            {Type: SUM, Field: "total", Alias: "total_amount"},
            {Type: AVG, Field: "total", Alias: "average_order"},
            {Type: MAX, Field: "total", Alias: "largest_order"},
            {Type: MIN, Field: "total", Alias: "smallest_order"},
        },
    }
    runExample(pgManager, "Aggregate Select", aggregateSelect)

    // Example 5: Update Operations
    fmt.Println("\n=== Example 5: Update Operations ===")
    
    updateProduct := UQLQuery{
        Action: UPDATE,
        Tablename: "products",
        Attributes: []Attribute{
            {Name: "price", Type: "FLOAT"},
            {Name: "category", Type: "STRING"},
        },
        Conditions: map[string]string{
            "price": "1299.99",
            "category": "premium_electronics",
        },
        Modifiers: map[Operation]interface{}{
            WHERE: "id = 1",
        },
    }
    runExample(pgManager, "Update Product", updateProduct)

    // Example 6: Delete Operations
    fmt.Println("\n=== Example 6: Delete Operations ===")
    
    deleteOrder := UQLQuery{
        Action: DELETE,
        Tablename: "orders",
        Modifiers: map[Operation]interface{}{
            WHERE: "status = 'cancelled' AND created_at < NOW() - INTERVAL '30 days'",
        },
    }
    runExample(pgManager, "Delete Old Cancelled Orders", deleteOrder)
}

func runExample(manager *Manager, description string, query UQLQuery) {
    fmt.Printf("\n--- %s ---\n", description)
    err := manager.ValidateOperation(query)
    if err != nil {
        log.Printf("❌ Validation Failed: %v\n", err)
    } else {
        fmt.Println("✅ Validation Successful!")
    }
    fmt.Printf("Query: %+v\n", query)
}