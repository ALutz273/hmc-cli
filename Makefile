# Makefile for HMC REST CLI

.PHONY: all build test lint clean install help demo

# Build variables
BINARY_NAME=hmc-cli
BUILD_DIR=build
GO=go
GOFLAGS=-v

# Version info
VERSION?=$(shell cat VERSION 2>/dev/null || git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS=-ldflags "-X main.version=$(VERSION)"

all: test build

## build: Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BINARY_NAME) .

## test: Run all tests
test:
	@echo "Running tests..."
	$(GO) test ./... -v -cover

## test-short: Run tests without verbose output
test-short:
	@echo "Running tests..."
	$(GO) test ./... -cover

## lint: Run linters
lint:
	@echo "Running go vet..."
	$(GO) vet ./...
	@echo "Running gofmt check..."
	@test -z "$$(gofmt -l .)" || (echo "Code not formatted, run 'make fmt'" && exit 1)

## fmt: Format code
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	rm -rf $(BUILD_DIR)
	$(GO) clean

## install: Install the binary
install: build
	@echo "Installing $(BINARY_NAME)..."
	$(GO) install $(LDFLAGS)

## demo: Run multi-HMC smoke test using hmcs.json (sources .env for credentials)
demo: build
	@echo "--- sysinfo via --hmc-file ---"
	./$(BINARY_NAME) sysinfo -f hmcs.json
	@echo ""
	@echo "--- lpar via --hmc-file ---"
	./$(BINARY_NAME) lpar -f hmcs.json
	@echo ""
	@echo "--- vio via --hmc-file ---"
	./$(BINARY_NAME) vio -f hmcs.json

## cross-compile: Build for multiple platforms
cross-compile:
	@echo "Cross-compiling..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .
	GOOS=linux GOARCH=ppc64le $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-ppc64le .
	GOOS=linux GOARCH=arm64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 .
	GOOS=aix GOARCH=ppc64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-aix-ppc64 .
	GOOS=darwin GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 .
	GOOS=windows GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe .

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
