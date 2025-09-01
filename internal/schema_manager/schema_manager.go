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
	mu      sync.RWMutex
	schemas map[string]map[string]types.TableMetadata // Map[database][tableName]TableMetadata
}

// NewManager creates a new universal schema manager instance
func NewManager() (*Manager, error) {
	mgr := &Manager{
		schemas: make(map[string]map[string]types.TableMetadata),
	}

	// Load schemas from metadata.json on initialization
	if err := mgr.loadMetadata(); err != nil {
		return nil, err
	}

	return mgr, nil
}

func (m *Manager) resolveDatabaseForTable(tableName string) (string, error) {
	foundDatabases := []string{}

	m.mu.RLock()
	for dbType, tables := range m.schemas {
		if _, exists := tables[tableName]; exists {
			foundDatabases = append(foundDatabases, dbType)
		}
	}
	m.mu.RUnlock()

	if len(foundDatabases) == 0 {
		return "", fmt.Errorf("table '%s' not found in any database", tableName)
	}

	if len(foundDatabases) > 1 {
		return "", fmt.Errorf("table '%s' exists in multiple databases: %v. Please specify the database.", tableName, foundDatabases)
	}

	return foundDatabases[0], nil // Return the resolved database
}

// ValidateAndUpdateSchema validates a UQL query and updates the schema if needed.
// It also transforms the query into an executable form and returns it.
func (m *Manager) ValidateAndUpdateSchema(query *types.UQLQuery) (*types.UQLQuery, error) {
	validatedQuery, err := m.ValidateOperation(query)
	if err != nil {
		return validatedQuery, fmt.Errorf("query validation failed: %v", err)
	}

	if validatedQuery.Action == types.ActionCreate {
		m.mu.Lock()
		defer m.mu.Unlock()

		dbType := validatedQuery.Conditions["database"]
		if dbType == "" {
			return nil, fmt.Errorf("database type is required")
		}

		if m.schemas[dbType] == nil {
			m.schemas[dbType] = make(map[string]types.TableMetadata)
		}

		tableMetadata := types.TableMetadata{
			Name:       validatedQuery.Tablename,
			Attributes: validatedQuery.Attributes,
			Metadata:   query.Conditions,
		}
		m.schemas[dbType][validatedQuery.Tablename] = tableMetadata

		if err := m.saveMetadata(); err != nil {
			return nil, fmt.Errorf("error saving metadata: %v", err)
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
	if query.Conditions == nil {
		query.Conditions = make(map[string]string)
	}
	var err error
	switch query.Action {
	case types.ActionCreate:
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

	// Transform the query and return it with proper metadata
	transformedQuery, err := m.transformQuery(query)
	if err != nil {
		return nil, fmt.Errorf("error transforming query: %v", err)
	}

	return transformedQuery, nil
}

// transformQuery transforms a validated UQL query to an executable equivalent.
// transformQuery transforms a validated UQL query to an executable equivalent.
func (m *Manager) transformQuery(query *types.UQLQuery) (*types.UQLQuery, error) {
	// Initialize Conditions map if it's nil
	if query.Conditions == nil {
		query.Conditions = make(map[string]string)
	}

	// Handle CREATE TABLE logic
	if query.Action == types.ActionCreate {
		dbType := query.Conditions["database"]
		if dbType == "" {
			return nil, fmt.Errorf("missing 'database' information for CREATE operation")
		}

		// Transform constraints to match the database requirements for CREATE TABLE
		for i, attr := range query.Attributes {
			transformedConstraints := []string{}
			for _, constraint := range attr.Constraints {
				// fmt.Printf("Constraint: %s\n", constraint)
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
						// Use default constraint transformation to uppercase
						transformedConstraints = append(transformedConstraints, strings.ToUpper(constraint))
					}
				case types.DBTypeMongoDB:
					// MongoDB constraints can be different; add specific handling if needed
					transformedConstraints = append(transformedConstraints, constraint)
				default:
					// Handle other databases generically or add support for more
					return nil, fmt.Errorf("unsupported database type: %s", dbType)
				}
			}
			// Update the attribute constraints in the query
			query.Attributes[i].Constraints = transformedConstraints
		}

		// For CREATE TABLE, return the transformed query as it is
		return query, nil
	}

	if query.Conditions["database"] == "" {
		resolvedDatabase, err := m.resolveDatabaseForTable(query.Tablename)
		if err != nil {
			return nil, err
		}
		query.Conditions["database"] = resolvedDatabase
	}

	// Fetch table metadata for INSERT and SELECT queries
	m.mu.RLock()
	tableMetadata, exists := m.schemas[query.Conditions["database"]][query.Tablename]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("metadata not found for table: %s in database: %s", query.Tablename, query.Conditions["database"])
	}

	// Fetch database type and attribute details from metadata if not present in the query
	if query.Conditions["database"] == "" {
		query.Conditions["database"] = tableMetadata.Metadata["database"]
	}

	dbType := query.Conditions["database"]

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
				// Wrap value in single quotes to make it a string literal, if not already quoted
				if !(strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) &&
					!(strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) {
					query.Values[i] = fmt.Sprintf("'%s'", value)
				}
			}
		}
	}

	// Add connection and additional metadata details to the query
	query.Conditions["connection"] = fmt.Sprintf("connected to %s", dbType)
	query.Conditions["database"] = dbType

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

	if query.Conditions == nil {
		return fmt.Errorf("'database' condition is required for CREATE operation")
	}

	// Ensure the database type is provided and is valid
	dbType := query.Conditions["database"]
	if dbType == "" {
		return fmt.Errorf("'database' information is required for CREATE operation")
	}

	// if !types.IsValidDatabaseType(dbType) {
	// 	return fmt.Errorf("unsupported database type: %s", dbType)
	// }

	return nil
}

// validateInsert validates INSERT queries and makes sure they match the table's schema
func (m *Manager) validateInsert(query *types.UQLQuery) error {
	if query.Tablename == "" {
		return fmt.Errorf("table name is required")
	}

	if query.Conditions["database"] == "" {
		resolvedDatabase, err := m.resolveDatabaseForTable(query.Tablename)
		fmt.Println(resolvedDatabase)
		if err != nil {
			return err
		}
		query.Conditions["database"] = resolvedDatabase
	}

	m.mu.RLock()
	tableMetadata, exists := m.schemas[query.Conditions["database"]][query.Tablename]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("table %s does not exist in database %s", query.Tablename, query.Conditions["database"])
	}

	if len(query.Attributes) == 0 {
		// If attributes are not provided, populate them from the schema
		query.Attributes = tableMetadata.Attributes
	}

	if len(query.Values) != len(query.Attributes) {
		return fmt.Errorf("value count mismatch: expected %d, got %d", len(query.Attributes), len(query.Values))
	}

	// Validate each attribute's type matches the schema
	for _, attr := range query.Attributes {
		schemaAttr := findAttribute(tableMetadata.Attributes, attr.Name)
		if schemaAttr == nil {
			return fmt.Errorf("attribute %s not found in schema", attr.Name)
		}

		// if err := validateValueType(query.Values[i], schemaAttr.Type); err != nil {
		// 	fmt.Printf("invalid value for %s: %v", attr.Name, err)
		// }
	}

	return nil
}

// validateSelect validates SELECT queries
func (m *Manager) validateSelect(query *types.UQLQuery) error {
	if query.Tablename == "" {
		return fmt.Errorf("table name is required")
	}
	if query.Conditions["database"] == "" {
		resolvedDatabase, err := m.resolveDatabaseForTable(query.Tablename)
		if err != nil {
			return err
		}
		query.Conditions["database"] = resolvedDatabase
	}

	m.mu.RLock()
	tableMetadata, exists := m.schemas[query.Conditions["database"]][query.Tablename]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("table %s does not exist in database %s", query.Tablename, query.Conditions["database"])
	}

    // Handle SELECT *
    if len(query.Attributes) == 1 && query.Attributes[0].Name == "*" {
        query.Attributes = tableMetadata.Attributes
        return nil
    }

    // Validate individual columns
    for _, attr := range query.Attributes {
        if !attributeExists(tableMetadata.Attributes, attr.Name) {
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
	schemas := make(map[string]map[string]types.TableMetadata)
	err = decoder.Decode(&schemas)
	if err != nil {
		return fmt.Errorf("error decoding metadata.json: %v", err)
	}
	m.schemas = schemas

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
		return fmt.Errorf("expected string literal")
	}
	return nil
}

func (m *Manager) InitializeSchemas() {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    // Initialize both database types
    m.schemas = map[string]map[string]types.TableMetadata{
        "postgres": make(map[string]types.TableMetadata),
        "mongodb":  make(map[string]types.TableMetadata),
    }
}
