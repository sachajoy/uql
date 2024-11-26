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

// ValidateAndUpdateSchema validates a UQL query, enriches it, and updates metadata if needed
func (m *Manager) ValidateAndUpdateSchema(query *types.UQLQuery) (*types.UQLQuery, error) {
	updatedQuery := *query // Create a copy of the query to enrich and return

	// Set dbType in the query
	updatedQuery.Conditions["database"] = m.dbType

	validatedQuery, err := m.ValidateOperation(&updatedQuery)
	if err != nil {
		return validatedQuery, fmt.Errorf("query validation failed: %v", err)
	}

	// If it's a CREATE operation, update the schema and metadata
	if validatedQuery.Action == types.ActionCreate {
		m.mu.Lock()
		m.schemas[validatedQuery.Tablename] = validatedQuery.Attributes
		m.mu.Unlock()

		if err := m.saveMetadata(); err != nil {
			return validatedQuery, fmt.Errorf("error saving metadata: %v", err)
		}
	}

	return validatedQuery, nil
}

// ValidateOperation validates a UQL query and returns the enriched version
func (m *Manager) ValidateOperation(query *types.UQLQuery) (*types.UQLQuery, error) {
	switch query.Action {
	case types.ActionCreate:
		return m.validateCreate(query)
	case types.ActionCreateDatabase:
		return m.validateCreateDatabase(query)
	case types.ActionCreateCollection:
		return m.validateCreateCollection(query)
	case types.ActionInsert:
		return m.validateInsert(query)
	case types.ActionSelect:
		return m.validateSelect(query)
	default:
		return query, fmt.Errorf("unsupported operation: %s", query.Action)
	}
}

// validateCreate validates and enriches CREATE TABLE queries
func (m *Manager) validateCreate(query *types.UQLQuery) (*types.UQLQuery, error) {
	if query.Tablename == "" {
		return query, fmt.Errorf("table name is required")
	}

	if len(query.Attributes) == 0 {
		return query, fmt.Errorf("at least one attribute is required")
	}

	dbType := query.Conditions["database"]
	primaryKeys := []string{}

	for i, attr := range query.Attributes {
		// Validate and transform data type
		if !types.ValidDataTypes[attr.Type] {
			return query, fmt.Errorf("invalid data type %s for attribute %s", attr.Type, attr.Name)
		}
		query.Attributes[i].Type = types.TypeMappings[dbType][attr.Type]

		// Validate and transform constraints
		for j, constraint := range attr.Constraints {
			normalizedConstraint := normalizeConstraint(constraint)
			if transformed, ok := types.ConstraintMappings[dbType][normalizedConstraint]; ok {
				query.Attributes[i].Constraints[j] = transformed
				if transformed == "PRIMARY KEY" {
					primaryKeys = append(primaryKeys, attr.Name)
				}
			} else {
				return query, fmt.Errorf("unsupported constraint %s for database %s", constraint, dbType)
			}
		}
	}

	// Add primary keys to the query's table-level constraints if applicable
	if len(primaryKeys) > 0 {
		query.TableConstraints = append(query.TableConstraints, types.TableConstraint{
			Type:    "PRIMARY KEY",
			Columns: primaryKeys,
		})
	}

	return query, nil
}

// validateCreateDatabase validates and enriches CREATE DATABASE queries
func (m *Manager) validateCreateDatabase(query *types.UQLQuery) (*types.UQLQuery, error) {
	if query.Tablename == "" {
		return query, fmt.Errorf("database name is required")
	}
	return query, nil
}

// validateCreateCollection validates and enriches CREATE COLLECTION queries
func (m *Manager) validateCreateCollection(query *types.UQLQuery) (*types.UQLQuery, error) {
	if query.Tablename == "" {
		return query, fmt.Errorf("collection name is required")
	}
	return query, nil
}

// validateInsert validates and enriches INSERT queries
func (m *Manager) validateInsert(query *types.UQLQuery) (*types.UQLQuery, error) {
	if query.Tablename == "" {
		return query, fmt.Errorf("table name is required")
	}

	m.mu.RLock()
	schema, exists := m.schemas[query.Tablename]
	m.mu.RUnlock()

	if !exists {
		return query, fmt.Errorf("table %s does not exist", query.Tablename)
	}

	if len(query.Attributes) != len(schema) {
		return query, fmt.Errorf("attribute count mismatch: expected %d, got %d", len(schema), len(query.Attributes))
	}

	if len(query.Values) != len(query.Attributes) {
		return query, fmt.Errorf("value count mismatch: expected %d, got %d", len(query.Attributes), len(query.Values))
	}

	// Enrich the query with full attribute metadata
	for i, attr := range schema {
		query.Attributes[i].Type = attr.Type
		query.Attributes[i].Constraints = attr.Constraints
	}

	return query, nil
}

// validateSelect validates and enriches SELECT queries
func (m *Manager) validateSelect(query *types.UQLQuery) (*types.UQLQuery, error) {
	if query.Tablename == "" {
		return query, fmt.Errorf("table name is required")
	}

	m.mu.RLock()
	schema, exists := m.schemas[query.Tablename]
	m.mu.RUnlock()

	if !exists {
		return query, fmt.Errorf("table %s does not exist", query.Tablename)
	}

	// Validate requested attributes
	for _, attr := range query.Attributes {
		if !attributeExists(schema, attr.Name) {
			return query, fmt.Errorf("attribute %s does not exist in table %s", attr.Name, query.Tablename)
		}
	}

	return query, nil
}

// normalizeConstraint converts constraints to a consistent format
func normalizeConstraint(constraint string) string {
	return strings.TrimSpace(strings.ToLower(constraint))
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

// loadMetadata loads metadata from the metadata.json file
func (m *Manager) loadMetadata() error {
	file, err := os.Open("metadata.json")
	if err != nil {
		if os.IsNotExist(err) {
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
