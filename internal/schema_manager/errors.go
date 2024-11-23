// schema_manager/errors.go

package schema_manager

import (
    "fmt"
)

// Custom error types for specific validation failures
type (
    ValidationError struct {
        Operation Operation
        Message   string
    }

    SchemaError struct {
        TableName string
        Message   string
    }

    TypeMismatchError struct {
        Field    string
        Expected string
        Got      string
    }

    ConstraintError struct {
        Field      string
        Constraint string
        Message    string
    }

    DatabaseSpecificError struct {
        DBType   DatabaseType
        Message  string
    }
)

// Error interface implementations
func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation error for %s: %s", e.Operation, e.Message)
}

func (e *SchemaError) Error() string {
    return fmt.Sprintf("schema error for table %s: %s", e.TableName, e.Message)
}

func (e *TypeMismatchError) Error() string {
    return fmt.Sprintf("type mismatch for field %s: expected %s, got %s", e.Field, e.Expected, e.Got)
}

func (e *ConstraintError) Error() string {
    return fmt.Sprintf("constraint violation on field %s (%s): %s", e.Field, e.Constraint, e.Message)
}

func (e *DatabaseSpecificError) Error() string {
    return fmt.Sprintf("%s specific error: %s", e.DBType, e.Message)
}

// Database specific validation rules
var (
    postgresTypeMap = map[string]string{
        "STRING":  "VARCHAR",
        "INTEGER": "INTEGER",
        "FLOAT":   "NUMERIC",
        "BOOLEAN": "BOOLEAN",
        "OBJECT":  "JSONB",
        "ARRAY":   "ARRAY",
    }

    mongoDBTypeMap = map[string]string{
        "STRING":  "String",
        "INTEGER": "Number",
        "FLOAT":   "Number",
        "BOOLEAN": "Boolean",
        "OBJECT":  "Object",
        "ARRAY":   "Array",
    }

    postgresConstraints = map[string]bool{
        "primaryKey": true,
        "unique":     true,
        "required":   true,
        "default":    true,
        "check":      true,
        "references": true,
    }

    mongoDBConstraints = map[string]bool{
        "required":   true,
        "unique":     true,
        "index":      true,
        "sparse":     true,
        "validator":  true,
    }
)