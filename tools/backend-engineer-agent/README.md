# Backend Engineer Agent

A simple MCP-style command-line agent to perform common backend engineering tasks for the KoboTC project.

## Available tools

- `run_build` — builds the backend `kobotrack` project
- `run_tests` — runs `go test ./...` for the backend
- `run_lint` — runs `golangci-lint run` if available, otherwise `go vet ./...`
- `list_routes` — best-effort search for `HandleFunc` usages to list HTTP routes

## Build

```powershell
cd tools/backend-engineer-agent
go mod download
go build -o backend-agent.exe main.go agent.go
```

## Use

Send JSON requests via stdin. Example:

```powershell
# Run build
echo '{"method":"run_build","params":{}}' | .\backend-agent.exe

# Run tests
echo '{"method":"run_tests","params":{}}' | .\backend-agent.exe

# List routes
echo '{"method":"list_routes","params":{}}' | .\backend-agent.exe
```

## Notes

- The agent runs commands inside `c:/Final/kobotrack` by default. Adjust `root` in `main.go` if your repository is elsewhere.
- Linting requires `golangci-lint` to be installed; otherwise the agent falls back to `go vet`.
- `list_routes` uses a simple text search and may not return fully parsed routes; it's a convenience tool.


**Last updated: 2026-02-07**
