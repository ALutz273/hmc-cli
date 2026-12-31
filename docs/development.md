# Development

A guide for developers who want to work on or extend the HMC CLI Tool.

## Setting Up the Development Environment

### Prerequisites

- Go 1.27.5 or later
- Git
- Make (optional but recommended)
- golangci-lint (optional, for linting)

### Clone the Repository

```bash
git clone https://github.com/ALutz273/hmc-cli.git
cd hmc-cli
```

### Install Dependencies

```bash
go mod download
```

### Build

```bash
# Simple build
go build -o hmc-cli

# Using the Makefile
make build

# With version info
make build VERSION=v1.0.0
```

## Project Structure

```
hmc-cli/
├── main.go                 # Entry point
├── go.mod                  # Go module definition
├── go.sum                  # Dependency checksums
├── Makefile               # Build automation
├── README.md              # Project README
├── Parameter.md           # Short overview of all flags
├── CHANGELOG.md           # Version history
├── VERSION                # Version number used by the Makefile
├── .env.example           # Template for environment variables
├── hmc.example.json       # Template for --hmc-file
├── client/
│   ├── client.go          # HTTP client implementation
│   └── client_test.go     # Client unit tests
├── cmd/
│   ├── root.go            # Cobra root command
│   ├── hmcfile.go         # Multi-HMC support (--hmc-file)
│   ├── hmcfile_test.go    # Multi-HMC tests
│   ├── login.go           # Login command
│   ├── login_test.go      # Login tests
│   ├── sysinfo.go         # Sysinfo command
│   ├── sysinfo_test.go    # Sysinfo tests
│   ├── lpar.go            # LPAR command
│   ├── lpar_test.go       # LPAR tests
│   ├── lpar_profiles.go   # LPAR profiles command
│   ├── vio.go             # VIO command
│   └── vio_test.go        # VIO tests
└── docs/
    ├── README.md          # Documentation index
    ├── installation.md    # Installation guide
    ├── quickstart.md      # Quick start
    ├── commands.md        # Command reference
    ├── examples.md        # Examples
    ├── api-reference.md   # API reference
    ├── vio-examples.md    # VIO command examples
    └── development.md     # This file
```

## Code Conventions

### Go Standards

- Follow the [Effective Go](https://golang.org/doc/effective_go) guidelines
- Use `gofmt` for code formatting
- Use `go vet` for static analysis

### Naming Conventions

```go
// Packages: lowercase, single word
package client

// Exported types: PascalCase
type ManagedSystem struct {}

// Unexported types: camelCase
type internalHelper struct {}

// Functions: PascalCase (exported) or camelCase (unexported)
func NewClient() *Client {}
func parseResponse() error {}

// Constants: PascalCase or UPPER_CASE
const DefaultTimeout = 30
const MAX_RETRIES = 3
```

### Error Handling

```go
// Always wrap errors
if err != nil {
    return fmt.Errorf("failed to connect: %w", err)
}

// Never ignore errors
_, err := doSomething()
if err != nil {
    return err
}

// No panic() except in init() or main()
if critical {
    log.Fatal("critical error")  // Only in main()
}
```

### Comments

```go
// Package comment at the top of each file
// Package client provides HTTP client functionality for HMC REST API.
package client

// Exported functions need comments
// NewClient creates a new HMC REST API client with the given hostname.
func NewClient(hmc string) *Client {
    // ...
}

// Comment complex logic
// Extract base URL without /rest/api suffix for login endpoint
if strings.HasSuffix(baseURL, "/rest/api") {
    baseURL = baseURL[:len(baseURL)-9]
}
```

## Testing

### Running Unit Tests

```bash
# All tests
go test ./...

# With verbose output
go test -v ./...

# With coverage
go test -cover ./...

# Coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Using the Makefile
make test
```

### Test Structure

```go
func TestFunctionName(t *testing.T) {
    // Arrange
    input := "test"
    expected := "result"
    
    // Act
    result := FunctionName(input)
    
    // Assert
    if result != expected {
        t.Errorf("Expected %s, got %s", expected, result)
    }
}
```

### Table-Driven Tests

```go
func TestValidation(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    bool
        wantErr bool
    }{
        {"valid input", "test", true, false},
        {"empty input", "", false, true},
        {"invalid input", "bad", false, true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := Validate(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.want {
                t.Errorf("Validate() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Mock HTTP Server

```go
func TestAPICall(t *testing.T) {
    server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"status": "ok"}`))
    }))
    defer server.Close()
    
    client := &Client{
        BaseURL:    server.URL,
        HTTPClient: server.Client(),
    }
    
    // Test your code
}
```

## Code Quality

### Linting

```bash
# go vet
go vet ./...

# gofmt check
gofmt -l .

# golangci-lint (if installed)
golangci-lint run

# Using the Makefile
make lint
```

### Code Formatting

```bash
# Format code
go fmt ./...

# Using the Makefile
make fmt
```

### Static Analysis

```bash
# go vet
go vet ./...

# staticcheck (if installed)
staticcheck ./...
```

## Adding New Features

### 1. Add a New Command

**Step 1:** Create the command file

```go
// cmd/newcommand.go
package cmd

import (
    "github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
    Use:   "newcommand",
    Short: "Short description",
    Long:  `Long description`,
    RunE: func(cmd *cobra.Command, args []string) error {
        // Implementation
        return nil
    },
}

func init() {
    rootCmd.AddCommand(newCmd)
    
    // Flags
    newCmd.Flags().StringVarP(&someVar, "example", "e", "", "Description")
}
```

The short flags `-H`, `-t`, `-f`, `-d` and `-h` are already used globally.

**Step 2:** Add tests

```go
// cmd/newcommand_test.go
package cmd

import (
    "testing"
)

func TestNewCommand(t *testing.T) {
    // Test implementation
}
```

**Step 3:** Update the documentation

- `docs/commands.md` - Command reference
- `docs/examples.md` - Add examples
- `README.md` and `Parameter.md` - Update the overview

### 2. Extend the Client Functionality

```go
// client/client.go

// NewMethod adds new functionality to the client
func (c *Client) NewMethod(param string) (Result, error) {
    path := fmt.Sprintf("/api/path/%s", param)
    
    var result Result
    if err := c.GetJSON(path, &result); err != nil {
        return Result{}, fmt.Errorf("failed to get result: %w", err)
    }
    
    return result, nil
}
```

**Add tests:**

```go
// client/client_test.go

func TestNewMethod(t *testing.T) {
    server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Mock response
    }))
    defer server.Close()
    
    client := &Client{
        BaseURL:    server.URL,
        HTTPClient: server.Client(),
        Token:      "test-token",
    }
    
    result, err := client.NewMethod("test")
    // Assertions
}
```

## Debugging

### Local Debugging

```go
// Add temporary logging
import "log"

log.Printf("Debug: value = %+v", value)
```

### Using Delve

```bash
# Install Delve
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug
dlv debug . -- login -H hmc.example.com -u admin -p pass

# Set a breakpoint
(dlv) break main.main
(dlv) continue
```

### Inspecting HTTP Traffic

```go
// Add temporarily in client.go
import "net/http/httputil"

dump, _ := httputil.DumpRequestOut(req, true)
fmt.Printf("REQUEST:\n%s\n", dump)

dumpResp, _ := httputil.DumpResponse(resp, true)
fmt.Printf("RESPONSE:\n%s\n", dumpResp)
```

## Performance

### Profiling

```bash
# CPU profiling
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof

# Memory profiling
go test -memprofile=mem.prof -bench=.
go tool pprof mem.prof
```

### Benchmarks

```go
func BenchmarkFunction(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Function()
    }
}
```

## Release Process

The workflow `.github/workflows/release.yml` builds the binaries for all platforms and publishes them as a GitHub release.

### 1. Prepare the Version

Update the `VERSION` file and add a section for the new version to `CHANGELOG.md`. This section becomes the release notes. Then commit and push the changes.

### 2. Create the Tag

The tag must match the content of the `VERSION` file:

```bash
VERSION=$(cat VERSION)
git tag -a "$VERSION" -m "$VERSION"
git push origin "$VERSION"
```

The workflow starts automatically. It runs the tests, builds the binaries and publishes them together with a `SHA256SUMS` file.

To publish a release for an existing tag, start the workflow manually on GitHub: **Actions** → **Release** → **Run workflow**.

### Building Locally

```bash
# All platforms
make cross-compile

# Or individually
GOOS=linux GOARCH=ppc64le make build
```

## Continuous Integration

### GitHub Actions Example

```yaml
# .github/workflows/ci.yml
name: CI

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with:
          go-version: '1.27.5'
      
      - name: Test
        run: go test -v ./...
      
      - name: Lint
        run: |
          go vet ./...
          gofmt -l .
      
      - name: Build
        run: go build -o hmc-cli
```

## Troubleshooting

### Build Errors

```bash
# Update dependencies
go mod tidy

# Clear the cache
go clean -cache -modcache

# Rebuild
go build -v
```

### Test Errors

```bash
# Run a single test
go test -v -run TestName

# With more details
go test -v -race ./...
```

## Best Practices

1. **Small commits**: Each commit should contain one logical change
2. **Meaningful commit messages**: Describe what and why
3. **Write tests**: New features need tests
4. **Update the documentation**: Keep code and docs in sync
5. **Code review**: Have others review your code
6. **Error handling**: Always handle and wrap errors
7. **Logging**: Use structured logging
8. **Performance**: Profile when you encounter performance problems

## Resources

- [Go Documentation](https://golang.org/doc/)
- [Effective Go](https://golang.org/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Cobra Documentation](https://github.com/spf13/cobra)
- [IBM PowerVM REST API](https://www.ibm.com/docs/en/power-systems)


