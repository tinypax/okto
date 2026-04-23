# Project metadata
PROJECT_NAME = okto
BINARY_NAME = okto
BINARY_PATH = ./bin/$(BINARY_NAME)
GO_FILES = $(shell find . -type f -name "*.go")
GO_MOD = go.mod
GO_SUM = go.sum

# Go version and build flags
GO_VERSION = 1.25
GO_BUILD_FLAGS = -trimpath -ldflags="-s -w"

# Default target
all: build

# Build the CLI binary
build: $(GO_FILES)
	@mkdir -p bin
	@echo "Building $(PROJECT_NAME)..."
	@go build $(GO_BUILD_FLAGS) -o $(BINARY_PATH) ./cmd/lsm-cli
	@echo "Built $(BINARY_PATH)"

# Run the CLI
run: build
	@echo "Running $(BINARY_NAME)..."
	@$(BINARY_PATH)

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BINARY_PATH)
	@rm -rf .cache

# Run all tests
test:
	@echo "Running tests..."
	@go test -race -coverprofile=coverage.out -covermode=atomic ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Tests passed. Coverage report: coverage.html"

# Run benchmarks and save results
bench:
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem -benchtime=1s ./... > bench_results.txt
	@echo "Benchmarks saved to bench_results.txt"

# Format all Go files
fmt:
	@echo "Formatting code..."
	@gofmt -s -w .
	@echo "Code formatted"

# Lint the code (requires staticcheck)
lint:
	@echo "Running staticcheck..."
	@staticcheck ./...
	@echo "No issues found"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod tidy
	@go mod download
	@echo "Dependencies installed"

# Help menu
help:
	@echo "Available targets:"
	@echo "  make build    - Build the CLI binary"
	@echo "  make run      - Run the CLI"
	@echo "  make test     - Run all tests"
	@echo "  make bench    - Run benchmarks"
	@echo "  make clean    - Clean build artifacts"
	@echo "  make fmt      - Format code"
	@echo "  make lint     - Lint the code (requires staticcheck)"
	@echo "  make deps     - Install dependencies"
	@echo "  make help     - Show this help message"

.PHONY: all build run clean test bench fmt lint deps help
