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
// It always returns the query object, even in case of an error, for further processing.
func (m *Manager) ValidateAndUpdateSchema(query *types.UQLQuery) (*types.UQLQuery, error) {
	validatedQuery, err := m.ValidateOperation(query)
	if err != nil {
		// Return the query object alongside the error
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

	return validatedQuery, nil
}

// ValidateOperation validates a UQL query and returns it if valid.
func (m *Manager) ValidateOperation(query *types.UQLQuery) (*types.UQLQuery, error) {
	switch query.Action {
	case types.ActionCreate:
		return query, m.validateCreate(query)
	case types.ActionCreateDatabase:
		return query, m.validateCreateDatabase(query)
	case types.ActionCreateCollection:
		return query, m.validateCreateCollection(query)
	case types.ActionInsert:
		return query, m.validateInsert(query)
	case types.ActionSelect:
		return query, m.validateSelect(query)
	default:
		return query, fmt.Errorf("unsupported operation: %s", query.Action)
	}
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

// validateCreateDatabase validates CREATE DATABASE queries
func (m *Manager) validateCreateDatabase(query *types.UQLQuery) error {
	if query.Tablename == "" {
		return fmt.Errorf("database name is required")
	}
	return nil
}

// validateCreateCollection validates CREATE COLLECTION queries
func (m *Manager) validateCreateCollection(query *types.UQLQuery) error {
	if query.Tablename == "" {
		return fmt.Errorf("collection name is required")
	}
	return nil
}

// validateInsert validates INSERT queries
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

	if len(query.Attributes) != len(schema) {
		return fmt.Errorf("attribute count mismatch: expected %d, got %d", len(schema), len(query.Attributes))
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
		if !strings.Contains(value, "'") && !strings.Contains(value, "\"") {
			return nil
		}
		return fmt.Errorf("expected integer, got string")
	case types.DataTypeString:
		if (strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) ||
			(strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) {
			return nil
		}
		return fmt.Errorf("expected string literal")
	}
	return nil
}
