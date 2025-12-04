
INPUT ?= ten-thousand

.PHONY: all clean build run setup

# Default target
all: build

# Setup the project
setup:
	@echo "Setting up project..."
	@stack setup

# Build the application
build: setup
	@echo "Building sales-processor..."
	@stack build

# Run the application with sample data
run: build
	@echo "Running sales-processor..."
	@stack exec process -- --input=$(INPUT)

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@stack clean
