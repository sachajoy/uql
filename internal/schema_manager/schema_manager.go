// internal/schema_manager/schema_manager.go
//working code initial starts
package schema_manager

import (
    "fmt"
    "sync"
)

type DatabaseType string
type Operation string

// Supported database types
const (
    PostgreSQL DatabaseType = "postgres"
    MongoDB   DatabaseType = "mongodb"
)

// All supported operations
const (
    // Database Level Operations
    CREATE_DATABASE Operation = "CREATE_DATABASE"
    DROP_DATABASE   Operation = "DROP_DATABASE"
    USE_DATABASE    Operation = "USE_DATABASE"

    // Table/Collection Operations
    CREATE_TABLE    Operation = "CREATE_TABLE"
    DROP_TABLE      Operation = "DROP_TABLE"
    ALTER_TABLE     Operation = "ALTER_TABLE"
    
    // DML Operations
    INSERT    Operation = "INSERT"
    SELECT    Operation = "SELECT"
    UPDATE    Operation = "UPDATE"
    DELETE    Operation = "DELETE"

    // Query Modifiers
    WHERE     Operation = "WHERE"
    JOIN      Operation = "JOIN"
    GROUP_BY  Operation = "GROUP_BY"
    ORDER_BY  Operation = "ORDER_BY"
    LIMIT     Operation = "LIMIT"

    // Aggregate Operations
    COUNT     Operation = "COUNT"
    SUM       Operation = "SUM"
    AVG       Operation = "AVG"
    MIN       Operation = "MIN"
    MAX       Operation = "MAX"
)

// Attribute represents a column/field definition
type Attribute struct {
    Name        string   `json:"name"`
    Type        string   `json:"type"`
    Constraints []string `json:"constraints"`
}

// AggregateFunction represents an aggregate operation
type AggregateFunction struct {
    Type  Operation `json:"type"`
    Field string    `json:"field"`
    Alias string    `json:"alias"`
}

// UQLQuery represents a parsed query structure
type UQLQuery struct {
    Action     Operation                  `json:"action"`
    Attributes []Attribute               `json:"attributes"`
    Tablename  string                    `json:"tablename"`
    Conditions map[string]string         `json:"conditions"`
    Values     []string                  `json:"values,omitempty"`
    Modifiers  map[Operation]interface{} `json:"modifiers,omitempty"`
    Aggregates []AggregateFunction      `json:"aggregates,omitempty"`
}

// Manager handles schema validation and management
type Manager struct {
    dbType  DatabaseType
    mu      sync.RWMutex
    schemas map[string][]Attribute
}

// NewManager creates a new schema manager instance
func NewManager(dbType DatabaseType) (*Manager, error) {
    if dbType != PostgreSQL && dbType != MongoDB {
        return nil, fmt.Errorf("unsupported database type: %s", dbType)
    }

    return &Manager{
        dbType:  dbType,
        schemas: make(map[string][]Attribute),
    }, nil
}

// ValidateOperation validates a UQL query
func (m *Manager) ValidateOperation(query UQLQuery) error {
    switch query.Action {
    case CREATE_DATABASE:
        return nil // Basic validation for now
    case CREATE_TABLE:
        return m.validateCreateTable(query)
    case INSERT:
        return m.validateInsert(query)
    case SELECT:
        return m.validateSelect(query)
    case UPDATE:
        return m.validateUpdate(query)
    case DELETE:
        return m.validateDelete(query)
    default:
        return fmt.Errorf("unsupported operation: %s", query.Action)
    }
}

// validateCreateTable validates a CREATE TABLE operation
func (m *Manager) validateCreateTable(query UQLQuery) error {
    if query.Tablename == "" {
        return fmt.Errorf("table name is required")
    }

    if len(query.Attributes) == 0 {
        return fmt.Errorf("at least one attribute is required")
    }

    // Store schema
    m.mu.Lock()
    m.schemas[query.Tablename] = query.Attributes
    m.mu.Unlock()

    return nil
}

// validateInsert validates an INSERT operation
func (m *Manager) validateInsert(query UQLQuery) error {
    if query.Tablename == "" {
        return fmt.Errorf("table name is required")
    }

    m.mu.RLock()
    schema, exists := m.schemas[query.Tablename]
    m.mu.RUnlock()

    if !exists {
        return fmt.Errorf("table %s does not exist", query.Tablename)
    }

    if len(query.Attributes) != len(schema) {
        return fmt.Errorf("attribute count mismatch")
    }

    return nil
}

// validateSelect validates a SELECT operation
func (m *Manager) validateSelect(query UQLQuery) error {
    if query.Tablename == "" {
        return fmt.Errorf("table name is required")
    }

    m.mu.RLock()
    _, exists := m.schemas[query.Tablename]
    m.mu.RUnlock()

    if !exists {
        return fmt.Errorf("table %s does not exist", query.Tablename)
    }

    return nil
}

// validateUpdate validates an UPDATE operation
func (m *Manager) validateUpdate(query UQLQuery) error {
    if query.Tablename == "" {
        return fmt.Errorf("table name is required")
    }

    m.mu.RLock()
    _, exists := m.schemas[query.Tablename]
    m.mu.RUnlock()

    if !exists {
        return fmt.Errorf("table %s does not exist", query.Tablename)
    }

    return nil
}

// validateDelete validates a DELETE operation
func (m *Manager) validateDelete(query UQLQuery) error {
    if query.Tablename == "" {
        return fmt.Errorf("table name is required")
    }

    m.mu.RLock()
    _, exists := m.schemas[query.Tablename]
    m.mu.RUnlock()

    if !exists {
        return fmt.Errorf("table %s does not exist", query.Tablename)
    }

    return nil
}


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
//working code initial ends

//prev code starts
// package schema_manager

// import (
//     "fmt"
//     "sync"
// )

// //Supported database type
// type DatabaseType string
// type Operation string
// type OperationCategory string

// const (
//     PostgreSQL DatabaseType = "postgres"
//     MongoDB   DatabaseType = "mongodb"
// )

// type Attribute struct {
//     Name        string   `json:"name"`
//     Type        string   `json:"type"`
//     Constraints []string `json:"constraints"`
// }

// const (
//     // Database Level Operations - we are using a single db for now
//     CREATE_DATABASE Operation = "CREATE_DATABASE"  
//     DROP_DATABASE   Operation = "DROP_DATABASE"    
//     USE_DATABASE    Operation = "USE_DATABASE" 

//     // Schema/Table Level Operations
//     CREATE_TABLE    Operation = "CREATE_TABLE"     
//     DROP_TABLE      Operation = "DROP_TABLE"       
//     ALTER_TABLE     Operation = "ALTER_TABLE"      
//     DESCRIBE_TABLE  Operation = "DESCRIBE_TABLE"  
//     SHOW_TABLES     Operation = "SHOW_TABLES"      

//     // DML Operations
//     INSERT    Operation = "INSERT"   
//     SELECT    Operation = "SELECT"   
//     UPDATE    Operation = "UPDATE"   
//     DELETE    Operation = "DELETE"    

//     JOIN      Operation = "JOIN"           
//     WHERE     Operation = "WHERE"          
//     GROUP_BY  Operation = "GROUP_BY"       
//     ORDER_BY  Operation = "ORDER_BY"       
//     LIMIT     Operation = "LIMIT"          
//     COUNT     Operation = "COUNT"     
//     SUM       Operation = "SUM"       
//     AVG       Operation = "AVG"       
//     MIN       Operation = "MIN"       
//     MAX       Operation = "MAX"       
// )

// type OperationInfo struct {
//     RequiredFields    []string          // Required fields in query
//     OptionalFields    []string          // Optional fields
//     AllowedModifiers  []Operation       // Which modifiers can be used with an operation
//     RequiresWhere     bool             // Is WHERE clause is mandatory
//     // AllowedAggregates []Operation      // Aggregate functions can be used
//     ValidTypes        []string         
// }

// var operationMetadata = map[Operation]OperationInfo{
//     CREATE_TABLE: {
//         RequiredFields: []string{"tablename", "attributes"},
//         ValidTypes: []string{"STRING", "INTEGER", "FLOAT", "OBJECT", "ARRAY"},
//     },
//     SELECT: {
//         RequiredFields: []string{"tablename", "attributes"},
//         AllowedModifiers: []Operation{WHERE, JOIN, GROUP_BY, ORDER_BY, LIMIT},
//         AllowedAggregates: []Operation{COUNT, SUM, AVG, MIN, MAX},
//         ValidTypes: []string{"STRING", "INTEGER", "FLOAT", "OBJECT", "ARRAY"},
//     },
//     INSERT: {
//         RequiredFields: []string{"tablename", "attributes", "values"},
//         ValidTypes: []string{"STRING", "INTEGER", "FLOAT", "OBJECT", "ARRAY"},
//     },
//     UPDATE: {
//         RequiredFields: []string{"tablename", "set_values"},
//         AllowedModifiers: []Operation{WHERE},
//         RequiresWhere: true,
//         ValidTypes: []string{"STRING", "INTEGER", "FLOAT", "OBJECT", "ARRAY"},
//     },
//     DELETE: {
//         RequiredFields: []string{"tablename"},
//         AllowedModifiers: []Operation{WHERE},
//         RequiresWhere: true,
//     },
// 	//TODO - add for other operations as well
// }

// type UQLQuery struct {
//     Action     Operation            `json:"action"`
//     Attributes []Attribute       `json:"attributes"`
//     Tablename  string           `json:"tablename"`
//     Conditions map[string]string `json:"conditions"`
// 	Modifiers       map[Operation]interface{}    `json:"modifiers,omitempty"` 
//     Aggregates      []AggregateFunction         `json:"aggregates,omitempty"`
// }


// type AggregateFunction struct {
//     Type      Operation `json:"type"`      
//     Field     string    `json:"field"`      
//     Alias     string    `json:"alias"`      
// }


// func (m *Manager) ValidateOperation(query UQLQuery) error {
//     // Get operation metadata
//     opInfo, exists := operationMetadata[query.Action]
//     if !exists {
//         return fmt.Errorf("unsupported operation: %s", query.Action)
//     }

//     // Validate required fields
//     if err := m.validateRequiredFields(query, opInfo); err != nil {
//         return err
//     }

//     // Validate modifiers
//     if err := m.validateModifiers(query, opInfo); err != nil {
//         return err
//     }

//     // Validate aggregates if present
//     if err := m.validateAggregates(query, opInfo); err != nil {
//         return err
//     }

//     // Operation-specific validation
//     return m.validateSpecificOperation(query, opInfo)
// }


// func (m *Manager) validateModifiers(query UQLQuery, opInfo OperationInfo) error {
//     for mod := range query.Modifiers {
//         isAllowed := false
//         for _, allowedMod := range opInfo.AllowedModifiers {
//             if mod == allowedMod {
//                 isAllowed = true
//                 break
//             }
//         }
//         if !isAllowed {
//             return fmt.Errorf("modifier %s not allowed for operation %s", mod, query.Action)
//         }
//     }

//     // Check if WHERE is required but missing
//     if opInfo.RequiresWhere {
//         if _, hasWhere := query.Modifiers[WHERE]; !hasWhere {
//             return fmt.Errorf("operation %s requires WHERE clause", query.Action)
//         }
//     }

//     return nil
// }

// func (m *Manager) validateAggregates(query UQLQuery, opInfo OperationInfo) error {
//     if len(query.Aggregates) == 0 {
//         return nil
//     }

//     for _, agg := range query.Aggregates {
//         isAllowed := false
//         for _, allowedAgg := range opInfo.AllowedAggregates {
//             if agg.Type == allowedAgg {
//                 isAllowed = true
//                 break
//             }
//         }
//         if !isAllowed {
//             return fmt.Errorf("aggregate function %s not allowed for operation %s", agg.Type, query.Action)
//         }
//     }

//     return nil
// }
// schema_manager/schema_manager.go

// package schema_manager

// import (
//     "fmt"
//     "sync"
// )

// // DatabaseType represents supported database types
// type DatabaseType string

// const (
//     PostgreSQL DatabaseType = "postgres"
//     MongoDB   DatabaseType = "mongodb"
// )

// // Operation represents the type of database operation
// type Operation string

// const (
//     CREATE_TABLE Operation = "CREATE_TABLE"
//     INSERT       Operation = "INSERT"
//     SELECT       Operation = "SELECT"
//     UPDATE       Operation = "UPDATE"
//     DELETE       Operation = "DELETE"
// )

// // Attribute represents a column/field definition
// type Attribute struct {
//     Name        string   `json:"name"`
//     Type        string   `json:"type"`
//     Constraints []string `json:"constraints"`
// }

// // UQLQuery represents a parsed query structure
// type UQLQuery struct {
//     Action     Operation          `json:"action"`
//     Attributes []Attribute        `json:"attributes"`
//     Tablename  string            `json:"tablename"`
//     Conditions map[string]string  `json:"conditions"`
//     Values     []string          `json:"values,omitempty"`
// }

// // Manager handles schema validation and management
// type Manager struct {
//     dbType  DatabaseType
//     mu      sync.RWMutex
//     schemas map[string][]Attribute
// }

// // NewManager creates a new schema manager instance
// func NewManager(dbType DatabaseType) (*Manager, error) {
//     if dbType != PostgreSQL && dbType != MongoDB {
//         return nil, fmt.Errorf("unsupported database type: %s", dbType)
//     }

//     return &Manager{
//         dbType:  dbType,
//         schemas: make(map[string][]Attribute),
//     }, nil
// }

// // ValidateOperation validates a UQL query
// func (m *Manager) ValidateOperation(query UQLQuery) error {
//     switch query.Action {
//     case CREATE_TABLE:
//         return m.validateCreateTable(query)
//     case INSERT:
//         return m.validateInsert(query)
//     case SELECT:
//         return m.validateSelect(query)
//     default:
//         return fmt.Errorf("unsupported operation: %s", query.Action)
//     }
// }

// // validateCreateTable validates a CREATE TABLE operation
// func (m *Manager) validateCreateTable(query UQLQuery) error {
//     if query.Tablename == "" {
//         return fmt.Errorf("table name is required")
//     }

//     if len(query.Attributes) == 0 {
//         return fmt.Errorf("at least one attribute is required")
//     }

//     // Store schema
//     m.mu.Lock()
//     m.schemas[query.Tablename] = query.Attributes
//     m.mu.Unlock()

//     return nil
// }

// // validateInsert validates an INSERT operation
// func (m *Manager) validateInsert(query UQLQuery) error {
//     if query.Tablename == "" {
//         return fmt.Errorf("table name is required")
//     }

//     m.mu.RLock()
//     schema, exists := m.schemas[query.Tablename]
//     m.mu.RUnlock()

//     if !exists {
//         return fmt.Errorf("table %s does not exist", query.Tablename)
//     }

//     if len(query.Attributes) != len(schema) {
//         return fmt.Errorf("attribute count mismatch")
//     }

//     return nil
// }

// // validateSelect validates a SELECT operation
// func (m *Manager) validateSelect(query UQLQuery) error {
//     if query.Tablename == "" {
//         return fmt.Errorf("table name is required")
//     }

//     m.mu.RLock()
//     _, exists := m.schemas[query.Tablename]
//     m.mu.RUnlock()

//     if !exists {
//         return fmt.Errorf("table %s does not exist", query.Tablename)
//     }

//     return nil
// }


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
