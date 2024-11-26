// internal/types/types.go

package types

// Attribute represents a column/field definition with constraints
type Attribute struct {
    Name        string   `json:"name"`
    Type        string   `json:"type"`
    Constraints []string `json:"constraints"`
}

// UQLQuery represents the parsed query structure used across all components
type UQLQuery struct {
    Action     string            `json:"action"`      // create, create-database, create-collection, insert, select
    Attributes []Attribute       `json:"attributes"`
    Tablename  string           `json:"tablename"`
    Conditions map[string]string `json:"conditions"`  // Includes database type, WHERE conditions, etc.
    Values     []string         `json:"values"`
}

// Common operation constants used across components
const (
    // Action types
    ActionCreate          = "create"
    ActionCreateDatabase  = "create-database"
    ActionCreateCollection = "create-collection"
    ActionInsert          = "insert"
    ActionSelect          = "select"
    ActionUpdate          = "update"
    ActionDelete          = "delete"

    // Database types
    DBTypePostgres = "postgres"
    DBTypeMongoDB  = "mongodb"

    // Data types
    DataTypeString  = "STRING"
    DataTypeInteger = "INTEGER"
    DataTypeFloat   = "FLOAT"
    DataTypeBoolean = "BOOLEAN"
    DataTypeObject  = "OBJECT"
    DataTypeArray   = "ARRAY"

    // Common constraints
    ConstraintPrimaryKey = "primaryKey"
    ConstraintUnique     = "unique"
    ConstraintRequired   = "required"
    ConstraintIndex      = "index"
)

// ValidDataTypes contains all supported data types
var ValidDataTypes = map[string]bool{
    DataTypeString:  true,
    DataTypeInteger: true,
    DataTypeFloat:   true,
    DataTypeBoolean: true,
    DataTypeObject:  true,
    DataTypeArray:   true,
}

// Database type mappings
var TypeMappings = map[string]map[string]string{
    DBTypePostgres: {
        DataTypeString:  "VARCHAR",
        DataTypeInteger: "INTEGER",
        DataTypeFloat:   "NUMERIC",
        DataTypeBoolean: "BOOLEAN",
        DataTypeObject:  "JSONB",
        DataTypeArray:   "ARRAY",
    },
    DBTypeMongoDB: {
        DataTypeString:  "String",
        DataTypeInteger: "Number",
        DataTypeFloat:   "Number",
        DataTypeBoolean: "Boolean",
        DataTypeObject:  "Object",
        DataTypeArray:   "Array",
    },
}

// ValidConstraints maps database types to their supported constraints
var ValidConstraints = map[string]map[string]bool{
    DBTypePostgres: {
        ConstraintPrimaryKey: true,
        ConstraintUnique:     true,
        ConstraintRequired:   true,
        "check":             true,
        "references":        true,
    },
    DBTypeMongoDB: {
        ConstraintRequired: true,
        ConstraintUnique:   true,
        ConstraintIndex:    true,
        "validator":       true,
    },
}