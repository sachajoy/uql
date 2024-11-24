// test/integration_test.go
package test

import (
    "testing"
    "reflect"
    "fmt"
    "uql/internal/parser"
)

func TestQueryParsing(t *testing.T) {
    tests := []struct {
        name        string
        query       string
        expected    *parser.UQLQuery
        expectError bool
    }{
        // Test 1: Create Database with encoding
        {
            name:  "Create Database with encoding",
            query: `CREATE DATABASE mydb WITH (encoding = "UTF8")`,
            expected: &parser.UQLQuery{
                Action:    "create-database",
                Tablename: "mydb",
                Conditions: map[string]string{
                    "encoding": "UTF8",
                    "type":     "DATABASE",
                },
            },
            expectError: false,
        },

        // Test 2: Create Database without encoding
        {
            name:  "Create Database without encoding",
            query: `CREATE DATABASE mydb`,
            expected: &parser.UQLQuery{
                Action:    "create-database",
                Tablename: "mydb",
                Conditions: map[string]string{
                    "type": "DATABASE",
                },
            },
            expectError: false,
        },

        // Test 3: Create Collection
        {
            name:  "Create Collection",
            query: `CREATE COLLECTION accounts WITH (shardKey = "user_id", capped = "true", maxSize = "1048576")`,
            expected: &parser.UQLQuery{
                Action:    "create-collection",
                Tablename: "accounts",
                Conditions: map[string]string{
                    "shardKey": "user_id",
                    "capped":   "true",
                    "maxSize":  "1048576",
                    "type":     "COLLECTION",
                },
            },
            expectError: false,
        },

        // Test 4: Create PostgreSQL Table
        {
            name:  "Create PostgreSQL Table",
            query: `CREATE TABLE users @postgres (id INT primaryKey, name STRING) WITH (schema = "public")`,
            expected: &parser.UQLQuery{
                Action:    "create",
                Tablename: "users",
                Attributes: []parser.Attribute{
                    {Name: "id", Type: "INT", Constraints: []string{"primaryKey"}},
                    {Name: "name", Type: "STRING", Constraints: []string{}},
                },
                Conditions: map[string]string{
                    "schema":   "public",
                    "database": "postgres",
                },
            },
            expectError: false,
        },

        // Test 5: Create MongoDB Table
        {
            name: "Create MongoDB Table",
            query: `CREATE TABLE accounts @mongodb (
                id STRING indexBy,
                user_id INT UNIQUE,
                platform STRING,
                username STRING
            ) WITH (
                collection = "users",
                shardKey = "id",
                capped = "true",
                maxSize = "1048576"
            )`,
            expected: &parser.UQLQuery{
                Action:    "create",
                Tablename: "accounts",
                Attributes: []parser.Attribute{
                    {Name: "id", Type: "STRING", Constraints: []string{"indexBy"}},
                    {Name: "user_id", Type: "INT", Constraints: []string{"UNIQUE"}},
                    {Name: "platform", Type: "STRING", Constraints: []string{}},
                    {Name: "username", Type: "STRING", Constraints: []string{}},
                },
                Conditions: map[string]string{
                    "collection": "users",
                    "shardKey":  "id",
                    "capped":    "true",
                    "maxSize":   "1048576",
                    "database":  "mongodb",
                },
            },
            expectError: false,
        },

        // Test 6: Select Query
        {
            name:  "Select Query",
            query: `SELECT id, name FROM users WHERE id = 1 AND name = 'John Doe'`,
            expected: &parser.UQLQuery{
                Action:    "select",
                Tablename: "users",
                Attributes: []parser.Attribute{
                    {Name: "id", Type: "unknown"},
                    {Name: "name", Type: "unknown"},
                },
                Conditions: map[string]string{
                    "id":   "1",
                    "name": "'John Doe'",
                },
            },
            expectError: false,
        },

        // Test 7: Insert Query
        {
            name:  "Insert Query",
            query: `INSERT INTO users (id, name) VALUES (1, 'John Doe')`,
            expected: &parser.UQLQuery{
                Action:    "insert",
                Tablename: "users",
                Attributes: []parser.Attribute{
                    {Name: "id", Type: "unknown"},
                    {Name: "name", Type: "unknown"},
                },
                Values: []string{"1", "'John Doe'"},
            },
            expectError: false,
        },

        // Error Cases
        {
            name:        "Invalid Query",
            query:       "INVALID QUERY",
            expected:    nil,
            expectError: true,
        },
        {
            name:        "Empty Query",
            query:       "",
            expected:    nil,
            expectError: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := parser.ParseUQL(tt.query)

            // Add debug output
            t.Logf("\nTest: %s\nQuery: %s", tt.name, tt.query)
            if err != nil {
                t.Logf("Got error: %v", err)
            } else {
                t.Logf("Result: %s", prettyPrintQuery(result))
                if tt.expected != nil {
                    t.Logf("Expected: %s", prettyPrintQuery(tt.expected))
                }
            }

            if (err != nil) != tt.expectError {
                t.Errorf("ParseUQL() error = %v, expectError %v", err, tt.expectError)
                return
            }

            if tt.expectError {
                return
            }

            if !reflect.DeepEqual(result, tt.expected) {
                t.Errorf("\nTest: %s\nGot:  %+v\nWant: %+v", tt.name, result, tt.expected)
                compareQueries(t, result, tt.expected)
            }
        })
    }
}

func compareQueries(t *testing.T, got, want *parser.UQLQuery) {
    if got.Action != want.Action {
        t.Errorf("Action mismatch: got %s, want %s", got.Action, want.Action)
    }

    if got.Tablename != want.Tablename {
        t.Errorf("Tablename mismatch: got %s, want %s", got.Tablename, want.Tablename)
    }

    if len(got.Attributes) != len(want.Attributes) {
        t.Errorf("Attributes length mismatch: got %d, want %d", 
            len(got.Attributes), len(want.Attributes))
    } else {
        for i, gotAttr := range got.Attributes {
            wantAttr := want.Attributes[i]
            if !reflect.DeepEqual(gotAttr, wantAttr) {
                t.Errorf("Attribute %d mismatch:\nGot:  %+v\nWant: %+v", i, gotAttr, wantAttr)
            }
        }
    }

    if !reflect.DeepEqual(got.Conditions, want.Conditions) {
        t.Errorf("Conditions mismatch:\nGot:  %+v\nWant: %+v", got.Conditions, want.Conditions)
    }

    if !reflect.DeepEqual(got.Values, want.Values) {
        t.Errorf("Values mismatch:\nGot:  %+v\nWant: %+v", got.Values, want.Values)
    }
}

// Helper function to pretty print query for debugging
func prettyPrintQuery(q *parser.UQLQuery) string {
    if q == nil {
        return "nil"
    }
    return fmt.Sprintf(
        "Query{\n  Action: %s\n  Table: %s\n  Attrs: %v\n  Cond: %v\n  Vals: %v\n}",
        q.Action, q.Tablename, q.Attributes, q.Conditions, q.Values,
    )
}