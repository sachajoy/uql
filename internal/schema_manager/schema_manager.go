package schema_manager

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"uql/internal/types"
)

// Manager holds the schema and provides functions to manage schema metadata
type Manager struct {
	dbType  string
	mu      sync.RWMutex
	schemas map[string][]types.Attribute
}

// NewManager creates a new schema manager instance
func NewManager(dbType string) (*Manager, error) {
	// TODO: Make it independent of the database type
	// Currently, the schema manager is tightly coupled with the database type
	// and only supports the ones defined with one of the constants in types package.
	if dbType != types.DBTypePostgres && dbType != types.DBTypeMongoDB {
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}

	mgr := &Manager{
		dbType:  dbType,
		schemas: make(map[string][]types.Attribute),
	}

	// Load schemas from metadata.json on initialization
	if err := mgr.loadMetadata(); err != nil {
		return nil, err
	}

	return mgr, nil
}

// ValidateAndUpdateSchema validates a UQL query and updates the schema if needed.
// It also transforms the query into an executable form and returns it.
func (m *Manager) ValidateAndUpdateSchema(query *types.UQLQuery) (*types.UQLQuery, error) {
	validatedQuery, err := m.ValidateOperation(query)
	if err != nil {
		return validatedQuery, fmt.Errorf("query validation failed: %v", err)
	}

	if validatedQuery.Action == types.ActionCreate {
		// Update schema for CREATE TABLE queries
		m.mu.Lock()
		m.schemas[validatedQuery.Tablename] = validatedQuery.Attributes
		m.mu.Unlock()

		if err := m.saveMetadata(); err != nil {
			return validatedQuery, fmt.Errorf("error saving metadata: %v", err)
		}
	}

	// Transform the query into its executable equivalent
	transformedQuery, err := m.transformQuery(validatedQuery)
	if err != nil {
		return nil, fmt.Errorf("error transforming query: %v", err)
	}

	return transformedQuery, nil
}

// ValidateOperation validates a UQL query and returns it if valid.
func (m *Manager) ValidateOperation(query *types.UQLQuery) (*types.UQLQuery, error) {
	var err error
	switch query.Action {
	case types.ActionCreate:
		err = m.validateCreate(query)
	case types.ActionCreateDatabase, types.ActionCreateCollection:
		err = m.validateCreate(query)
	case types.ActionInsert:
		err = m.validateInsert(query)
	case types.ActionSelect:
		err = m.validateSelect(query)
	default:
		return query, fmt.Errorf("unsupported operation: %s", query.Action)
	}

	if err != nil {
		return query, err
	}

	// Transform the query and return it with proper connection info
	transformedQuery, err := m.transformQuery(query)
	if err != nil {
		return nil, fmt.Errorf("error transforming query: %v", err)
	}

	return transformedQuery, nil
}

// transformQuery transforms a validated UQL query to an executable equivalent,
// fetching details from metadata.json as necessary.
func (m *Manager) transformQuery(query *types.UQLQuery) (*types.UQLQuery, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

    if query.Conditions == nil {
		query.Conditions = make(map[string]string)
	}

	// Fetch database type and attribute details from metadata if not present in the query
	if query.Conditions["database"] == "" {
		if schemaAttributes, exists := m.schemas[query.Tablename]; exists {
			query.Conditions["database"] = m.dbType
			if len(query.Attributes) == 0 {
				// Populate the attributes from metadata if not provided
				query.Attributes = schemaAttributes
			}
		} else {
			return nil, fmt.Errorf("metadata not found for table: %s", query.Tablename)
		}
	}

	dbType := query.Conditions["database"]

	// Transform constraints to match the database requirements for CREATE TABLE
	if query.Action == types.ActionCreate {
		for i, attr := range query.Attributes {
			transformedConstraints := []string{}
			for _, constraint := range attr.Constraints {
				switch dbType {
				case types.DBTypePostgres:
					// Convert constraints to Postgres compatible format
					switch constraint {
					case types.ConstraintPrimaryKey:
						transformedConstraints = append(transformedConstraints, "PRIMARY KEY")
					case types.ConstraintUnique:
						transformedConstraints = append(transformedConstraints, "UNIQUE")
					case types.ConstraintRequired:
						transformedConstraints = append(transformedConstraints, "NOT NULL")
					default:
						transformedConstraints = append(transformedConstraints, strings.ToUpper(constraint))
					}
				case types.DBTypeMongoDB:
					// MongoDB constraints remain mostly as they are, but handle mappings if required
					transformedConstraints = append(transformedConstraints, constraint)
				}
			}
			query.Attributes[i].Constraints = transformedConstraints
		}
	}

	// Transform values for INSERT queries
	if query.Action == types.ActionInsert {
		if len(query.Values) != len(query.Attributes) {
			return nil, fmt.Errorf("value count mismatch: expected %d, got %d", len(query.Attributes), len(query.Values))
		}

		for i, attr := range query.Attributes {
			// Ensure we have a valid value at index i
			if i >= len(query.Values) {
				return nil, fmt.Errorf("index out of range for values: expected at least %d values, but got %d", i+1, len(query.Values))
			}

			if attr.Type == types.DataTypeString {
				value := query.Values[i]
				if !(strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) &&
					!(strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) {
					// Wrap value in single quotes to make it a string literal
					query.Values[i] = fmt.Sprintf("'%s'", value)
				}
			}
		}
	}

	// Add connection and additional metadata details to the query
	query.Conditions["connection"] = fmt.Sprintf("connected to %s", dbType)
	query.Conditions["database"] = dbType
	fmt.Println("Transformed Query: ", query.Conditions)

	return query, nil
}

// validateCreate validates CREATE TABLE queries
func (m *Manager) validateCreate(query *types.UQLQuery) error {
	if query.Tablename == "" {
		return fmt.Errorf("table name is required")
	}

	if len(query.Attributes) == 0 {
		return fmt.Errorf("at least one attribute is required")
	}

	// Validate data types and constraints based on database type
	dbType := query.Conditions["database"]
	for _, attr := range query.Attributes {
		// Validate data type
		if !types.ValidDataTypes[attr.Type] {
			return fmt.Errorf("invalid data type %s for attribute %s", attr.Type, attr.Name)
		}

		// Validate constraints
		for _, constraint := range attr.Constraints {
			if !types.ValidConstraints[dbType][constraint] {
				return fmt.Errorf("constraint %s not supported for %s", constraint, dbType)
			}
		}
	}

	return nil
}

// validateInsert validates INSERT queries and makes sure they match the table's schema
func (m *Manager) validateInsert(query *types.UQLQuery) error {
	if query.Tablename == "" {
		return fmt.Errorf("table name is required")
	}

	m.mu.RLock()
	schema, exists := m.schemas[query.Tablename]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("table %s does not exist", query.Tablename)
	}

	if len(query.Attributes) == 0 {
		// If attributes are not provided, populate them from the schema
		query.Attributes = schema
	}

	if len(query.Values) != len(query.Attributes) {
		return fmt.Errorf("value count mismatch: expected %d, got %d", len(query.Attributes), len(query.Values))
	}

	// Validate each attribute's type matches the schema
	for i, attr := range query.Attributes {
		schemaAttr := findAttribute(schema, attr.Name)
		if schemaAttr == nil {
			return fmt.Errorf("attribute %s not found in schema", attr.Name)
		}

        fmt.Printf("Value fond: %s", query.Values[i])

		if err := validateValueType(query.Values[i], schemaAttr.Type); err != nil {
			return fmt.Errorf("invalid value for %s: %v", attr.Name, err)
		}
	}

	return nil
}

// validateSelect validates SELECT queries
func (m *Manager) validateSelect(query *types.UQLQuery) error {
	if query.Tablename == "" {
		return fmt.Errorf("table name is required")
	}

	m.mu.RLock()
	schema, exists := m.schemas[query.Tablename]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("table %s does not exist", query.Tablename)
	}

	// If attributes are not specified, select all attributes from the schema
	if len(query.Attributes) == 0 {
		for _, attr := range schema {
			query.Attributes = append(query.Attributes, types.Attribute{
				Name: attr.Name,
				Type: attr.Type,
			})
		}
	}

	// Validate that all requested attributes exist in the schema
	for _, attr := range query.Attributes {
		if !attributeExists(schema, attr.Name) {
			return fmt.Errorf("attribute %s does not exist in table %s", attr.Name, query.Tablename)
		}
	}

	return nil
}

// loadMetadata loads metadata from the metadata.json file
func (m *Manager) loadMetadata() error {
	file, err := os.Open("metadata.json")
	if err != nil {
		if os.IsNotExist(err) {
			// File does not exist, initialize empty schema map
			return nil
		}
		return fmt.Errorf("error opening metadata.json: %v", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&m.schemas)
	if err != nil {
		return fmt.Errorf("error decoding metadata.json: %v", err)
	}

	return nil
}

// saveMetadata saves metadata to the metadata.json file
func (m *Manager) saveMetadata() error {
	file, err := os.Create("metadata.json")
	if err != nil {
		return fmt.Errorf("error creating metadata.json: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(m.schemas)
	if err != nil {
		return fmt.Errorf("error encoding metadata to metadata.json: %v", err)
	}

	return nil
}

// Helper Functions

func findAttribute(schema []types.Attribute, name string) *types.Attribute {
	for _, attr := range schema {
		if attr.Name == name {
			return &attr
		}
	}
	return nil
}

func attributeExists(schema []types.Attribute, name string) bool {
	return findAttribute(schema, name) != nil
}

func validateValueType(value string, expectedType string) error {
	// Basic type validation - can be expanded based on needs
	switch expectedType {
	case types.DataTypeInteger:
		if _, err := fmt.Sscanf(value, "%d", new(int)); err == nil {
			return nil
		}
		return fmt.Errorf("expected integer, got non-integer value")
	case types.DataTypeString:
		if (strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) ||
			(strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) {
			return nil
		}
        // TODO: Add more validation for string values
		return nil
	}
	return nil
}
