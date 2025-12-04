
INPUT ?= ten-million

.PHONY: help build test test-verbose coverage benchmark clean format

# Build configuration
TARGET = process
BUILD_DIR = zig-out
SOURCE = src/main.zig

# Compiler flags
ZIG_FLAGS = -O ReleaseFast
DEBUG_FLAGS = -O Debug

# Default target
all: build run

help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Build the optimized binary
	@echo "Building optimized binary..."
	@mkdir -p $(BUILD_DIR)
	zig build-exe $(SOURCE) $(ZIG_FLAGS) -femit-bin=$(BUILD_DIR)/$(TARGET)

build-ultra: ## Build with maximum optimization and specific tuning
	@echo "Building ultra-optimized binary..."
	@mkdir -p $(BUILD_DIR)
	zig build-exe $(SOURCE) -O ReleaseFast -fstrip -mcpu=native -femit-bin=$(BUILD_DIR)/$(TARGET)-ultra

build-manual: ## Build the manual parsing version
	@echo "Building manual parsing version..."
	@mkdir -p $(BUILD_DIR)
	zig build-exe ultra_fast_main.zig -O ReleaseFast -fstrip -mcpu=native -femit-bin=$(BUILD_DIR)/$(TARGET)-manual

build-max-speed: ## Build the maximum speed version (Zig 0.14.0 compatible)
	@echo "Building maximum speed version..."
	@mkdir -p $(BUILD_DIR)
	zig build-exe zig_014_compatible.zig -O ReleaseFast -fstrip -mcpu=native -femit-bin=$(BUILD_DIR)/$(TARGET)-max

# Override the main source for the optimized version
build-optimized: ## Build with the optimized source file
	@echo "Building optimized version..."
	@mkdir -p $(BUILD_DIR)
	zig build-exe zig_014_compatible.zig -O ReleaseFast -femit-bin=$(BUILD_DIR)/$(TARGET)-opt

build-debug: ## Build debug binary
	@echo "Building debug binary..."
	@mkdir -p $(BUILD_DIR)
	zig build-exe $(SOURCE) $(DEBUG_FLAGS) -femit-bin=$(BUILD_DIR)/$(TARGET)-debug

test: ## Run all unit tests
	@echo "Running unit tests..."
	zig test $(SOURCE)

test-verbose: ## Run tests with verbose output
	@echo "Running tests with verbose output..."
	zig test $(SOURCE) --verbose

coverage: ## Generate test coverage report (Zig 0.14.0)
	@echo "Generating test coverage report..."
	@mkdir -p $(BUILD_DIR)/coverage
	@echo "Note: Zig 0.14.0 coverage may not be available. Use alternative methods."
	@echo "Running tests with detailed output..."
	zig test $(SOURCE) --verbose > $(BUILD_DIR)/coverage/test_output.txt 2>&1 || true
	@echo "Test output saved to $(BUILD_DIR)/coverage/test_output.txt"

# Alternative coverage with kcov (Linux only)
coverage-kcov: ## Generate coverage with kcov (requires kcov installation)
	@echo "Generating coverage report with kcov..."
	@command -v kcov > /dev/null || (echo "kcov not found. Install with: sudo apt install kcov" && exit 1)
	@mkdir -p $(BUILD_DIR)/coverage-kcov
	zig test $(SOURCE) -femit-bin=$(BUILD_DIR)/test-runner
	kcov --clean --include-path=src $(BUILD_DIR)/coverage-kcov $(BUILD_DIR)/test-runner

# Alternative: Manual coverage tracking
coverage-manual: ## Generate manual coverage report by running tests with debug info
	@echo "Running tests with debug info for manual coverage analysis..."
	@mkdir -p $(BUILD_DIR)/coverage
	zig test $(SOURCE) --verbose > $(BUILD_DIR)/coverage/test-output.txt 2>&1
	@echo "Test output saved to $(BUILD_DIR)/coverage/test-output.txt"
	@echo "Coverage information available in debug output"

# Test with memory checking
test-memcheck: ## Run tests with memory checking
	@echo "Running tests with Valgrind memory checking..."
	@command -v valgrind > /dev/null || (echo "Valgrind not found. Install with: sudo apt install valgrind" && exit 1)
	zig test $(SOURCE) -femit-bin=$(BUILD_DIR)/test-memcheck
	valgrind --leak-check=full --error-exitcode=1 $(BUILD_DIR)/test-memcheck

benchmark: build ## Run performance benchmarks
	@echo "Running performance benchmarks..."
	zig test $(SOURCE) --test-filter "benchmark"

# Test categories
test-unit: ## Run only unit tests
	@echo "Running unit tests..."
	zig test $(SOURCE) --test-filter "test"

test-integration: ## Run integration tests (if any)
	@echo "Running integration tests..."
	zig test $(SOURCE) --test-filter "integration"

# Run with different optimization levels for comparison
test-all-opts: ## Test with all optimization levels
	@echo "Testing with Debug..."
	zig test $(SOURCE) -O Debug
	@echo "Testing with ReleaseSafe..."
	zig test $(SOURCE) -O ReleaseSafe
	@echo "Testing with ReleaseFast..."
	zig test $(SOURCE) -O ReleaseFast
	@echo "Testing with ReleaseSmall..."
	zig test $(SOURCE) -O ReleaseSmall

format: ## Format source code
	@echo "Formatting source code..."
	zig fmt $(SOURCE)

check-format: ## Check if code is properly formatted
	@echo "Checking code format..."
	zig fmt --check $(SOURCE)

# Static analysis
analyze: ## Run static analysis
	@echo "Running static analysis..."
	zig fmt --check $(SOURCE)
	@echo "Format check passed ✓"

# Clean build artifacts
clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)

# Run with input file (maintains compatibility with your existing command)
run: build ## Run with INPUT variable (make INPUT=million)
	@if [ -z "$(INPUT)" ]; then \
		echo "Usage: make run INPUT=<filename>"; \
		echo "Example: make run INPUT=million"; \
		exit 1; \
	fi
	@if [ ! -f "../input/$(INPUT).csv" ]; then \
		echo "Input file ../input/$(INPUT).csv not found"; \
		exit 1; \
	fi
	./$(BUILD_DIR)/$(TARGET) --input=$(INPUT)

# Maintain compatibility with the original interface
$(INPUT): run

# Development workflow
dev: ## Development workflow: format, test, build
	@echo "Running development workflow..."
	make format
	make test
	make build
	@echo "Development workflow complete ✓"

# Continuous integration
ci: ## Run full CI pipeline
	@echo "Running CI pipeline..."
	make check-format
	make test-all-opts
	make test-memcheck
	make benchmark
	make build
	@echo "CI pipeline complete ✓"

# Install locally
install: build ## Install binary to /usr/local/bin
	@echo "Installing $(TARGET) to /usr/local/bin..."
	sudo cp $(BUILD_DIR)/$(TARGET) /usr/local/bin/$(TARGET)

# Documentation
docs: ## Generate documentation comments
	@echo "Extracting documentation..."
	@mkdir -p docs
	@grep -n "///" $(SOURCE) > docs/api-docs.txt || true
	@echo "Documentation extracted to docs/api-docs.txt"

# Performance testing with profiling
profile: build-debug ## Run with profiling
	@echo "Running with profiling..."
	@if [ -z "$(INPUT)" ]; then \
		echo "Usage: make profile INPUT=<filename>"; \
		echo "Example: make profile INPUT=million"; \
		exit 1; \
	fi
	perf record -g ./$(BUILD_DIR)/$(TARGET)-debug --input=$(INPUT)
	perf report

# Quick test everything
check: ## Quick check: format, test, build
	@echo "Quick check..."
	make check-format
	make test
	make build
	@echo "All checks passed ✓"
