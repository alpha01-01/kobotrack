package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
)

type Request struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

func main() {
	root := "c:/Final"
	agent := NewBackendAgent(root)

	log.Println("Backend Engineer Agent Started")

	// Print available tools
	tools := []map[string]interface{}{
		{"name": "run_build", "description": "Build the backend (kobotrack)"},
		{"name": "run_tests", "description": "Run Go tests for backend"},
		{"name": "run_lint", "description": "Run linters (golangci-lint or go vet)"},
		{"name": "list_routes", "description": "Search for router.HandleFunc occurrences"},
	}

	for _, t := range tools {
		b, _ := json.MarshalIndent(t, "", "  ")
		fmt.Println(string(b))
	}

	fmt.Println("=== Agent Ready for Commands ===")

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req Request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			fmt.Println(respond(map[string]string{"error": "invalid request"}))
			continue
		}
		switch req.Method {
		case "run_build":
			out, err := agent.RunBuild()
			if err != nil {
				fmt.Println(respond(map[string]string{"output": out, "error": err.Error()}))
			} else {
				fmt.Println(respond(map[string]string{"output": out}))
			}
		case "run_tests":
			out, err := agent.RunTests()
			if err != nil {
				fmt.Println(respond(map[string]string{"output": out, "error": err.Error()}))
			} else {
				fmt.Println(respond(map[string]string{"output": out}))
			}
		case "run_lint":
			out, err := agent.RunLint()
			if err != nil {
				fmt.Println(respond(map[string]string{"output": out, "error": err.Error()}))
			} else {
				fmt.Println(respond(map[string]string{"output": out}))
			}
		case "list_routes":
			out, err := agent.ListRoutes()
			if err != nil {
				fmt.Println(respond(map[string]string{"error": err.Error()}))
			} else {
				fmt.Println(respond(out))
			}
		default:
			fmt.Println(respond(map[string]string{"error": "unknown method"}))
		}
	}
}
