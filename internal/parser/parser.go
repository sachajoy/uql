// internal/parser/parser.go
package parser

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"uql/internal/types"
)

// ParseUQL parses a UQL query string and returns a UQLQuery struct.
func ParseUQL(query string) (*types.UQLQuery, error) {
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
// parseAttributes parses the attribute definitions inside parentheses.
func parseAttributes(attributeStr string) ([]types.Attribute, error) {
	attributes := []types.Attribute{}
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

		attributes = append(attributes, types.Attribute{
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
func parseCreateTable(query string) (*types.UQLQuery, error) {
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

	return &types.UQLQuery{
		Action:     "create",
		Attributes: attributes,
		Tablename:  tablename,
		Conditions: conditions,
	}, nil
}

// parseCreateDBOrCollection parses a CREATE DATABASE or COLLECTION query.
func parseCreateDBOrCollection(query string) (*types.UQLQuery, error) {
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

	return &types.UQLQuery{
		Action:     "create-" + strings.ToLower(dbOrCollection),
		Tablename:  name,
		Conditions: conditions,
	}, nil
}

// parseSelect parses a SELECT query and returns a UQLQuery struct.
func parseSelect(query string) (*types.UQLQuery, error) {
    regex := `(?i)SELECT\s+(.+)\s+FROM\s+(\w+)\s*(?:@(\w+))?\s*(?:WHERE\s+(.+))?`
    re := regexp.MustCompile(regex)
    matches := re.FindStringSubmatch(query)

    if matches == nil || len(matches) < 3 {
        return nil, fmt.Errorf("invalid SELECT query syntax")
    }

    columns := strings.TrimSpace(matches[1])
    tablename := matches[2]
    
    var attributes []types.Attribute
    if columns == "*" {
        // Special case for SELECT *
        attributes = []types.Attribute{{
            Name: "*",
            Type: "all",
        }}
    } else {
        // Parse individual column names
        columnList := strings.Split(columns, ",")
        for _, col := range columnList {
            attributes = append(attributes, types.Attribute{
                Name: strings.TrimSpace(col),
                Type: "unknown",
            })
        }
    }

    conditions := map[string]string{}
    if len(matches) > 4 && matches[4] != "" {
        conditions = parseConditions(matches[4])
    }

    // Add database type if specified
    if len(matches) > 3 && matches[3] != "" {
        conditions["database"] = matches[3]
    }

    return &types.UQLQuery{
        Action:     "select",
        Attributes: attributes,
        Tablename:  tablename,
        Conditions: conditions,
    }, nil
}

func parseValues(valuesStr string) ([]string, error) {
    // Replace single quotes with double quotes for JSON compatibility
    normalizedValuesStr := normalizeSingleQuotes(valuesStr)

    // Parse values as a JSON-like array
    var values []interface{}
    err := json.Unmarshal([]byte(fmt.Sprintf("[%s]", normalizedValuesStr)), &values)
    if err != nil {
        return nil, fmt.Errorf("invalid values format: %v", err)
    }

    // Convert parsed values back to strings
    result := []string{}
    for _, val := range values {
        switch v := val.(type) {
        case string:
            result = append(result, v)
        case float64, int:
            result = append(result, fmt.Sprintf("%v", v))
        case map[string]interface{}:
            // Convert map to JSON string
            jsonStr, err := json.Marshal(v)
            if err != nil {
                return nil, fmt.Errorf("error converting map to JSON string: %v", err)
            }
            result = append(result, string(jsonStr))
        default:
            return nil, fmt.Errorf("unsupported value type: %T", v)
        }
    }

    return result, nil
}

func normalizeSingleQuotes(valuesStr string) string {
	return strings.ReplaceAll(valuesStr, "'", "\"")
}



// parseInsert parses an INSERT query and returns a UQLQuery struct.
func parseInsert(query string) (*types.UQLQuery, error) {
	// Updated regex to capture optional @db and handle values more robustly
	regex := `(?i)INSERT INTO\s+(\w+)\s*(?:@(\w+))?\s*\(([^)]+)\)\s+VALUES\s*\((.*)\)`
	re := regexp.MustCompile(regex)
	matches := re.FindStringSubmatch(query)

	if matches == nil || len(matches) < 5 {
		return nil, fmt.Errorf("invalid INSERT query syntax")
	}

	tablename := matches[1]
	dbType := matches[2] // Optional @db field
	columns := strings.Split(strings.TrimSpace(matches[3]), ",")

	// Parse values as a single string
	valuesStr := matches[4]
	values, err := parseValues(valuesStr)
	if err != nil {
		return nil, fmt.Errorf("error parsing values: %v", err)
	}

	// Ensure the number of columns matches the number of values
	if len(columns) != len(values) {
		return nil, fmt.Errorf("number of columns (%d) and values (%d) do not match", len(columns), len(values))
	}

	// Trim spaces from column names and build attributes
	attributes := []types.Attribute{}
	for _, col := range columns {
		attributes = append(attributes, types.Attribute{
			Name: strings.TrimSpace(col),
			Type: "unknown", // Placeholder, as type info isn't part of INSERT
		})
	}

	// Create conditions map to include database type if provided
	conditions := map[string]string{}
	if dbType != "" {
		conditions["database"] = dbType
	}

	return &types.UQLQuery{
		Action:     "insert",
		Attributes: attributes,
		Tablename:  tablename,
		Conditions: conditions,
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
// func main() {
// 	createDBQuery := `CREATE DATABASE mydb WITH (encoding = "UTF8")`
// 	createDBQuery_2 := `CREATE DATABASE mydb`
// 	createDBQuery_3 := `CREATE COLLECTION accounts WITH (shardKey = "user_id", capped = "true", maxSize = "1048576")`
// 	createTableQuery := `CREATE TABLE users @postgres (id INT primaryKey, name STRING) WITH (schema = "public")`
// 	createTableQuery_2 :=

// 		`CREATE TABLE accounts @mongodb (
// 			id STRING indexBy,
// 			user_id INT UNIQUE,
// 			platform STRING,
// 			username STRING
// 		) WITH (
// 			collection = "users",
// 			shardKey = "id",
// 			capped = "true",
// 			maxSize = "1048576"
// 		)`

// 	selectQuery := `SELECT id, name FROM users WHERE id = 1 AND name = 'John Doe'`
// 	insertQuery := `INSERT INTO users (id, name) VALUES (1, 'John Doe')`

// 	queries := []string{createDBQuery, createDBQuery_2, createDBQuery_3, createTableQuery, createTableQuery_2, selectQuery, insertQuery}

// 	for _, query := range queries {
// 		parsedQuery, err := ParseUQL(query)
// 		if err != nil {
// 			fmt.Printf("Error: %v\n", err)
// 			continue
// 		}

// 		fmt.Printf("Parsed Query: %+v\n\n", parsedQuery)

// 		// Print the parsed query explicitly
// 		printParsedQuery(parsedQuery)
// 	}
// }

// Print the parsed query explicitly, including all fields
func PrintParsedQuery(parsedQuery *types.UQLQuery) {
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
