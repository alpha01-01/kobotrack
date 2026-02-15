package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"time"
)

type BackendAgent struct {
	RootDir string
}

func NewBackendAgent(root string) *BackendAgent {
	return &BackendAgent{RootDir: root}
}

func (a *BackendAgent) runCommand(ctx context.Context, cmdName string, args []string, workDir string, timeout time.Duration) (string, error) {
	if workDir == "" {
		workDir = a.RootDir
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, cmdName, args...)
	cmd.Dir = workDir
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		return out.String() + "\n" + stderr.String(), errors.New(err.Error() + ": " + stderr.String())
	}
	return out.String(), nil
}

func (a *BackendAgent) RunBuild() (string, error) {
	// build kobotrack main
	mainPath := filepath.Join(a.RootDir, "kobotrack")
	return a.runCommand(context.Background(), "go", []string{"build", "-o", "server.exe", "main.go"}, mainPath, 2*time.Minute)
}

func (a *BackendAgent) RunTests() (string, error) {
	mainPath := filepath.Join(a.RootDir, "kobotrack")
	return a.runCommand(context.Background(), "go", []string{"test", "./...", "-v"}, mainPath, 5*time.Minute)
}

func (a *BackendAgent) RunLint() (string, error) {
	// Attempt golangci-lint if available, otherwise fall back to 'go vet'
	if _, err := exec.LookPath("golangci-lint"); err == nil {
		mainPath := filepath.Join(a.RootDir, "kobotrack")
		return a.runCommand(context.Background(), "golangci-lint", []string{"run"}, mainPath, 3*time.Minute)
	}
	mainPath := filepath.Join(a.RootDir, "kobotrack")
	return a.runCommand(context.Background(), "go", []string{"vet", "./..."}, mainPath, 2*time.Minute)
}

func (a *BackendAgent) ListRoutes() (map[string][]string, error) {
	// Best-effort: search for HandleFunc occurrences
	mainPath := filepath.Join(a.RootDir, "kobotrack")
	out, err := a.runCommand(context.Background(), "powershell", []string{"-Command", "Get-ChildItem -Recurse -Filter *.go | Select-String -Pattern 'HandleFunc' | ForEach-Object { $_.Line }"}, mainPath, 30*time.Second)
	if err != nil {
		return nil, err
	}
	routes := make(map[string][]string)
	routes["matches"] = []string{out}
	return routes, nil
}

// ToolResult is generic result wrapper
type ToolResult struct {
	Result interface{} `json:"result"`
	Error  string      `json:"error,omitempty"`
}

func respond(v interface{}) string {
	b, _ := json.MarshalIndent(ToolResult{Result: v}, "", "  ")
	return string(b)
}
