package types

// Attribute struct represents a column or field with constraints.
type Attribute struct {
	Name        string   // The name of the attribute
	Type        string   // The data type of the attribute
	Constraints []string // A list of constraints (e.g., ["primaryKey", "unique"])
}

// UQLQuery struct represents the parsed query structure.
type UQLQuery struct {
	Action     string            // The type of operation: "create", "insert", "update", "select"
	Attributes []Attribute       // The attributes involved in the operation
	Tablename  string            // The table or collection targeted by the query
	Conditions map[string]string // Additional metadata or "WITH" conditions
	Values     []string          // Values for INSERT queries
}
