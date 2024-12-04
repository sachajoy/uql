// internal/types/types.go

package types

import "strings"

func NormalizeConstraint(constraint string) string {
    return strings.TrimSpace(strings.ToLower(constraint))
}

// Attribute represents a column/field definition with constraints
type Attribute struct {
    Name        string   `json:"name"`
    Type        string   `json:"type"`
    Constraints []string `json:"constraints"`
}

type TableMetadata struct {
    Name string `json:"name"`
    Attributes []Attribute `json:"attributes"`
    Metadata map[string]string `json:"metadata"`
}

// TableConstraint represents table-level constraints like PRIMARY KEY
type TableConstraint struct {
    Type    string   `json:"type"`    // Constraint type (e.g., PRIMARY KEY, FOREIGN KEY)
    Columns []string `json:"columns"` // Columns involved in the constraint
}

// UQLQuery represents the parsed query structure used across all components
type UQLQuery struct {
    Action          string            `json:"action"`          // create, create-database, create-collection, insert, select
    Attributes      []Attribute       `json:"attributes"`      // Column-level attributes
    Tablename       string            `json:"tablename"`       // Table or collection name
    Conditions      map[string]string `json:"conditions"`      // Additional conditions (e.g., WHERE, schema)
    Values          []string          `json:"values"`          // Values for INSERT operations
    TableConstraints []TableConstraint `json:"tableConstraints"` // Table-level constraints like PRIMARY KEY
}

// Common operation constants used across components
const (
    // Action types
    ActionCreate           = "create"
    ActionCreateDatabase   = "create-database"
    ActionCreateCollection = "create-collection"
    ActionInsert           = "insert"
    ActionSelect           = "select"
    ActionUpdate           = "update"
    ActionDelete           = "delete"

    // Database types
    DBTypePostgres = "postgres"
    DBTypeMongoDB  = "mongodb"

    // Data types
    DataTypeString  = "VARCHAR"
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
    DataTypeInteger: true, // INTEGER
    "INT":           true, // Alias for INTEGER
    DataTypeFloat:   true,
    DataTypeBoolean: true,
    DataTypeObject:  true,
    DataTypeArray:   true,
}

// Database type mappings
var TypeMappings = map[string]map[string]string{
    DBTypePostgres: {
        DataTypeString:  "VARCHAR",
        DataTypeInteger: "INT",
        "INT":           "INTEGER", // Alias for INT in PostgreSQL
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
        "check":              true,
        "references":         true,
    },
    DBTypeMongoDB: {
        ConstraintRequired: true,
        ConstraintUnique:   true,
        ConstraintIndex:    true,
        "validator":        true,
    },
}

// ConstraintMappings provides the proper constraint format for each database type
var ConstraintMappings = map[string]map[string]string{
    DBTypePostgres: {
        "primaryKey": "PRIMARY KEY", // Normalize to PostgreSQL format
        "unique":      "UNIQUE",
        "notNull":    "NOT NULL",
        "check":       "CHECK",
        "references":  "REFERENCES",
    },
    DBTypeMongoDB: {
        "required": "required",
        "unique":   "unique",
        "index":    "index",
        "validator": "validator",
    },
}

// normalizeConstraint normalizes a constraint for consistent validation and mapping
func normalizeConstraint(constraint string) string {
    return strings.TrimSpace(strings.ToLower(constraint))
}