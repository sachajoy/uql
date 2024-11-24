// internal/parser/parser.go
package parser

import (
	"fmt"
	"regexp"
	"strings"
)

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

// ParseUQL parses a UQL query string and returns a UQLQuery struct.
func ParseUQL(query string) (*UQLQuery, error) {
	query = strings.TrimSpace(query)
	queryUpper := strings.ToUpper(query)

	switch {
	case strings.HasPrefix(queryUpper, "CREATE TABLE"):
		return parseCreateTable(query)
	case strings.HasPrefix(queryUpper, "SELECT"):
		return parseSelect(query)
	case strings.HasPrefix(queryUpper, "INSERT INTO"):
		return parseInsert(query)
	case strings.HasPrefix(queryUpper, "CREATE DATABASE") || strings.HasPrefix(queryUpper, "CREATE COLLECTION"):
		return parseCreateDBOrCollection(query)
	default:
		return nil, fmt.Errorf("unsupported query type")
	}
}

// parseAttributes parses the attribute definitions inside parentheses.
func parseAttributes(attributeStr string) ([]Attribute, error) {
	attributes := []Attribute{}
	attributeParts := strings.Split(attributeStr, ",")

	for _, part := range attributeParts {
		part = strings.TrimSpace(part)
		// Match the attribute name, type, and optional constraints.
		regex := `(\w+)\s+(\w+)(.*)`
		re := regexp.MustCompile(regex)
		matches := re.FindStringSubmatch(part)

		if matches == nil || len(matches) < 3 {
			return nil, fmt.Errorf("invalid attribute definition: %s", part)
		}

		name := matches[1]
		attrType := matches[2]
		constraints := parseConstraints(matches[3])

		attributes = append(attributes, Attribute{
			Name:        name,
			Type:        attrType,
			Constraints: constraints,
		})
	}

	return attributes, nil
}

// parseConstraints parses constraints like "primaryKey" or "unique".
func parseConstraints(constraintStr string) []string {
	constraints := []string{}
	constraintStr = strings.TrimSpace(constraintStr)
	if constraintStr != "" {
		constraintParts := strings.Fields(constraintStr)
		constraints = append(constraints, constraintParts...)
	}
	return constraints
}

// parseCreateTable parses a CREATE TABLE query and returns a UQLQuery struct.
func parseCreateTable(query string) (*UQLQuery, error) {
	regex := `(?i)CREATE TABLE\s+(\w+)\s+@(\w+)\s*\(([^)]+)\)\s*(?:WITH\s*\((.+)\))?`
	re := regexp.MustCompile(regex)
	matches := re.FindStringSubmatch(query)

	if matches == nil || len(matches) < 3 {
		return nil, fmt.Errorf("invalid CREATE TABLE query syntax")
	}

	tablename := matches[1]
	dbType := matches[2]
	attributeStr := matches[3]

	// Handle optional WITH clause
	withClause := ""
	if len(matches) > 4 && matches[4] != "" {
		withClause = matches[4]
	}

	attributes, err := parseAttributes(attributeStr)
	if err != nil {
		return nil, fmt.Errorf("error parsing attributes: %v", err)
	}

	conditions := parseConditions(withClause)
	conditions["database"] = dbType

	return &UQLQuery{
		Action:     "create",
		Attributes: attributes,
		Tablename:  tablename,
		Conditions: conditions,
	}, nil
}

// parseCreateDBOrCollection parses a CREATE DATABASE or COLLECTION query.
func parseCreateDBOrCollection(query string) (*UQLQuery, error) {
	regex := `(?i)CREATE\s+(DATABASE|COLLECTION)\s+(\w+)\s*(?:WITH\s*\((.+)\))?`
	re := regexp.MustCompile(regex)
	matches := re.FindStringSubmatch(query)

	if matches == nil || len(matches) < 3 {
		return nil, fmt.Errorf("invalid CREATE DATABASE or COLLECTION query syntax")
	}

	dbOrCollection := matches[1]
	name := matches[2]
	withClause := ""
	if len(matches) > 3 && matches[3] != "" {
		withClause = matches[3]
	}

	conditions := parseConditions(withClause)
	conditions["type"] = dbOrCollection

	return &UQLQuery{
		Action:     "create-" + strings.ToLower(dbOrCollection),
		Tablename:  name,
		Conditions: conditions,
	}, nil
}

// parseSelect parses a SELECT query and returns a UQLQuery struct.
func parseSelect(query string) (*UQLQuery, error) {
	regex := `(?i)SELECT\s+(.+)\s+FROM\s+(\w+)\s*(?:WHERE\s+(.+))?`
	re := regexp.MustCompile(regex)
	matches := re.FindStringSubmatch(query)

	if matches == nil || len(matches) < 3 {
		return nil, fmt.Errorf("invalid SELECT query syntax")
	}

	columns := strings.Split(strings.TrimSpace(matches[1]), ",")
	tablename := matches[2]

	conditions := map[string]string{}
	if len(matches) > 3 && matches[3] != "" {
		conditions = parseConditions(matches[3])
	}

	attributes := []Attribute{}
	for _, col := range columns {
		attributes = append(attributes, Attribute{
			Name: strings.TrimSpace(col),
			Type: "unknown", // Placeholder, as type info isn't part of SELECT
		})
	}

	return &UQLQuery{
		Action:     "select",
		Attributes: attributes,
		Tablename:  tablename,
		Conditions: conditions,
	}, nil
}

// parseInsert parses an INSERT query and returns a UQLQuery struct.
func parseInsert(query string) (*UQLQuery, error) {
	regex := `(?i)INSERT INTO\s+(\w+)\s*\(([^)]+)\)\s+VALUES\s*\(([^)]+)\)`
	re := regexp.MustCompile(regex)
	matches := re.FindStringSubmatch(query)

	if matches == nil || len(matches) < 4 {
		return nil, fmt.Errorf("invalid INSERT query syntax")
	}

	tablename := matches[1]
	columns := strings.Split(strings.TrimSpace(matches[2]), ",")
	values := strings.Split(strings.TrimSpace(matches[3]), ",")

	if len(columns) != len(values) {
		return nil, fmt.Errorf("number of columns and values do not match")
	}

	attributes := []Attribute{}
	for _, col := range columns {
		attributes = append(attributes, Attribute{
			Name: strings.TrimSpace(col),
			Type: "unknown", // Placeholder, as type info isn't part of INSERT
		})
	}

	return &UQLQuery{
		Action:     "insert",
		Attributes: attributes,
		Tablename:  tablename,
		Values:     values,
	}, nil
}

// parseConditions parses WHERE or WITH clause conditions.
func parseConditions(clause string) map[string]string {
	conditions := map[string]string{}
	if clause == "" {
		return conditions
	}

	clause = strings.TrimSpace(clause)
	conditionParts := strings.Split(clause, "AND")

	for _, part := range conditionParts {
		keyValue := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(keyValue) == 2 {
			conditions[strings.TrimSpace(keyValue[0])] = strings.TrimSpace(keyValue[1])
		}
	}
	return conditions
}

// Example usage
func main() {
	createDBQuery := `CREATE DATABASE mydb WITH (encoding = "UTF8")`
	createDBQuery_2 := `CREATE DATABASE mydb`
	createDBQuery_3 := `CREATE COLLECTION accounts WITH (shardKey = "user_id", capped = "true", maxSize = "1048576")`
	createTableQuery := `CREATE TABLE users @postgres (id INT primaryKey, name STRING) WITH (schema = "public")`
	createTableQuery_2 :=

		`CREATE TABLE accounts @mongodb (
			id STRING indexBy,
			user_id INT UNIQUE,
			platform STRING,
			username STRING
		) WITH (
			collection = "users",
			shardKey = "id",
			capped = "true",
			maxSize = "1048576"
		)`

	selectQuery := `SELECT id, name FROM users WHERE id = 1 AND name = 'John Doe'`
	insertQuery := `INSERT INTO users (id, name) VALUES (1, 'John Doe')`

	queries := []string{createDBQuery, createDBQuery_2, createDBQuery_3, createTableQuery, createTableQuery_2, selectQuery, insertQuery}

	for _, query := range queries {
		parsedQuery, err := ParseUQL(query)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		fmt.Printf("Parsed Query: %+v\n\n", parsedQuery)

		// Print the parsed query explicitly
		printParsedQuery(parsedQuery)
	}
}

// Print the parsed query explicitly, including all fields
func printParsedQuery(parsedQuery *UQLQuery) {
	fmt.Printf("Action: %s\n", parsedQuery.Action)
	fmt.Printf("Table Name: %s\n", parsedQuery.Tablename)

	// Print Attributes
	if len(parsedQuery.Attributes) > 0 {
		fmt.Printf("Attributes:\n")
		for _, attr := range parsedQuery.Attributes {
			fmt.Printf("  - Name: %s, Type: %s, Constraints: %v\n", attr.Name, attr.Type, attr.Constraints)
		}
	} else {
		fmt.Printf("Attributes: None\n")
	}

	// Print Conditions
	if len(parsedQuery.Conditions) > 0 {
		fmt.Printf("Conditions:\n")
		for key, value := range parsedQuery.Conditions {
			fmt.Printf("  %s: %s\n", key, value)
		}
	} else {
		fmt.Printf("Conditions: None\n")
	}

	// Print Values (for INSERT queries)
	if len(parsedQuery.Values) > 0 {
		fmt.Printf("Values:\n")
		for i, value := range parsedQuery.Values {
			fmt.Printf("  - Value %d: %s\n", i+1, value)
		}
	} else {
		fmt.Printf("Values: None\n")
	}

	fmt.Println()
}
