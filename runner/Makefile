# Billion Rows Challenge Runner

INPUT ?= million

BINARY_NAME = runner
SOURCE_DIR = cmd
BUILD_DIR = build
CMD_PATH = ./cmd

# Go parameters
GOCMD = go
GOBUILD = $(GOCMD) build
GOCLEAN = $(GOCMD) clean
GOTEST = $(GOCMD) test
GOGET = $(GOCMD) get
GOMOD = $(GOCMD) mod

# Build flags
LDFLAGS = -ldflags="-s -w"

.PHONY: all build test clean deps coverage run install

# Default target
all: build

# Install dependencies
deps:
	$(GOMOD) download
	$(GOMOD) verify

# Build the binary
build: deps
	mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_PATH)

# Run tests
test:
	$(GOTEST) -v -race ./...

# Run tests with coverage
coverage:
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Test coverage with threshold checking
test-coverage: deps
	@which go-test-coverage > /dev/null || $(GOCMD) install github.com/vladopajic/go-test-coverage/v2@latest
	go-test-coverage --config=.coverage.yaml

# Run with specific input
run: build
	$(BUILD_DIR)/$(BINARY_NAME) input $(INPUT)

# Run all benchmarks
run-all: build
	$(BUILD_DIR)/$(BINARY_NAME) all

# Install the binary
install: build
	cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Run benchmarks
bench:
	$(GOTEST) -bench=. -benchmem ./...

# Run specific test
test-package:
	$(GOTEST) -v ./$(PACKAGE)

# Format code
fmt:
	$(GOCMD) fmt ./...

# Lint code
lint:
	@which golangci-lint > /dev/null || $(GOCMD) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run

# Generate mocks (if needed)
generate:
	$(GOCMD) generate ./...

# Help
help:
	@echo "Available commands:"
	@echo "  make build          - Build the binary"
	@echo "  make test           - Run all tests"
	@echo "  make coverage       - Run tests with coverage report"
	@echo "  make test-coverage  - Run tests with coverage threshold checking"
	@echo "  make run            - Run the application"
	@echo "  make run-input INPUT=size - Run with specific input size"
	@echo "  make run-all        - Run all benchmarks"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make deps           - Install dependencies"
	@echo "  make install        - Install binary to /usr/local/bin"
	@echo "  make lint           - Run linter"
	@echo "  make fmt            - Format code"
	@echo "  make help           - Show this help"
