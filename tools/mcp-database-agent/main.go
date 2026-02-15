package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func main() {
	// Initialize database agent
	agent, err := NewDatabaseAgent()
	if err != nil {
		log.Fatalf("Failed to initialize database agent: %v", err)
	}
	defer agent.Close()

	log.Println("KoboTC Database Agent Started")
	log.Println("Connected to KoboTC database successfully")

	// Print available operations as JSON tools
	tools := []map[string]interface{}{
		{
			"name":        "execute_query",
			"description": "Execute a SELECT query and return results",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "SQL SELECT query to execute",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			"name":        "get_schema",
			"description": "Get database schema information (all tables or specific table)",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"table_name": map[string]interface{}{
						"type":        "string",
						"description": "Optional: specific table name to describe (leave empty for all tables)",
					},
				},
			},
		},
		{
			"name":        "list_tables",
			"description": "List all tables in the KoboTC database with column counts",
			"inputSchema": map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			"name":        "get_table_data",
			"description": "Retrieve all rows from a specific table (with limit)",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"table_name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the table to query",
					},
					"limit": map[string]interface{}{
						"type":        "integer",
						"description": "Maximum number of rows to return (default: 100)",
					},
				},
				"required": []string{"table_name"},
			},
		},
		{
			"name":        "execute_update",
			"description": "Execute an INSERT, UPDATE, or DELETE query",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "SQL INSERT/UPDATE/DELETE query to execute",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			"name":        "get_database_stats",
			"description": "Get row counts for all major tables (users, students, charges, payments, etc.)",
			"inputSchema": map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			"name":        "seed_test_data",
			"description": "Seed test data into the database (idempotent)",
			"inputSchema": map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
	}

	// Print tools as JSON for MCP protocol
	fmt.Println("\n=== KoboTC Database Agent Tools ===")
	for _, tool := range tools {
		data, _ := json.MarshalIndent(tool, "", "  ")
		fmt.Println(string(data))
	}

	// Run in interactive mode or handle stdin
	fmt.Println("\n=== Agent Ready for Commands ===")
	handleStdin(agent)
}

// handleStdin reads commands from stdin (for MCP integration)
func handleStdin(agent *DatabaseAgent) {
	decoder := json.NewDecoder(os.Stdin)
	for {
		var request map[string]interface{}
		if err := decoder.Decode(&request); err != nil {
			if err.Error() == "EOF" {
				break
			}
			log.Printf("Error decoding request: %v", err)
			continue
		}

		method, ok := request["method"].(string)
		if !ok {
			log.Println("Missing method in request")
			continue
		}

		params, ok := request["params"].(map[string]interface{})
		if !ok {
			params = make(map[string]interface{})
		}

		result, err := executeToolCall(agent, method, params)

		response := map[string]interface{}{
			"result": result,
		}
		if err != nil {
			response["error"] = err.Error()
		}

		data, _ := json.MarshalIndent(response, "", "  ")
		fmt.Println(string(data))
	}
}

// executeToolCall dispatches tool calls to appropriate agent methods
func executeToolCall(agent *DatabaseAgent, method string, params map[string]interface{}) (interface{}, error) {
	switch method {
	case "execute_query":
		query, ok := params["query"].(string)
		if !ok {
			return nil, fmt.Errorf("query parameter is required")
		}
		return agent.ExecuteQuery(query)

	case "get_schema":
		tableName, _ := params["table_name"].(string)
		return agent.GetSchema(tableName)

	case "list_tables":
		return agent.ListTables()

	case "get_table_data":
		tableName, ok := params["table_name"].(string)
		if !ok {
			return nil, fmt.Errorf("table_name parameter is required")
		}
		limit := 100
		if l, ok := params["limit"].(float64); ok {
			limit = int(l)
		}
		return agent.GetTableData(tableName, limit)

	case "execute_update":
		query, ok := params["query"].(string)
		if !ok {
			return nil, fmt.Errorf("query parameter is required")
		}
		return agent.ExecuteUpdate(query)

	case "get_database_stats":
		return agent.GetDatabaseStats()

	case "seed_test_data":
		return agent.SeedTestData()

	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}
