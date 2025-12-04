# Billion Rows Runner

A high-performance benchmark runner for the Billion Rows Challenge that automatically discovers, executes, validates, and analyzes language implementations.

## Features

- 🔍 **Auto-Discovery**: Automatically finds language implementations with Makefiles
- 🏃‍♂️ **Parallel Execution**: Runs benchmarks across multiple implementations
- ✅ **Output Validation**: Validates implementation output format and content
- 📊 **Deviation Detection**: Identifies performance outliers with colored alerts
- 📈 **Historical Analysis**: Tracks performance trends over time
- 🎨 **Rich Output**: Beautiful colored terminal output with medals and icons
- 💾 **JSON Export**: Save results for further analysis
- 🧪 **100% Test Coverage**: Comprehensive test suite with Ginkgo/Gomega

## Installation

```bash
# Clone the repository
git clone https://github.com/your-org/billion-rows-runner.git
cd billion-rows-runner

# Install dependencies
make deps

# Build the binary
make build
