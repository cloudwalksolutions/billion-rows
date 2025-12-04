# Billion Rows Project - Haskell Implementation

A Haskell implementation for the Billion Rows Project that processes and analyzes large CSV datasets.

## Prerequisites

- [Stack](https://docs.haskellstack.org/en/stable/install_and_upgrade/) - The Haskell Tool Stack

## Getting Started

1. Install Stack if you don't already have it:
   ```
   # On macOS with Homebrew
   brew install haskell-stack

   # On Ubuntu/Debian
   curl -sSL https://get.haskellstack.org/ | sh

   # On Windows with Chocolatey
   choco install haskell-stack
   ```

2. Clone this repository and navigate to the directory

## Building

To build the application:

```bash
make build
```

Or using Stack directly:

```bash
stack build
```

## Running

Run the application with a specific dataset:

```bash
make run INPUT=ten-thousand
```

Or using Stack directly:

```bash
stack exec process -- --input=ten-thousand
```

Possible INPUT values:
- hundred
- thousand
- ten-thousand
- hundred-thousand
- million
- ten-million
- hundred-million
- billion

## Implementation Details

This implementation:
1. Uses the `cassava` library for efficient CSV parsing
2. Aggregates revenue by region using a Map
3. Displays results sorted by region

## Performance Notes

This Haskell implementation uses lazy evaluation where beneficial and strict evaluation where necessary for performance. For large datasets, it may benefit from:

- Parallel processing (already enabled with `-threaded` and `-N` RTS options)
- Memory usage optimization through strict evaluation in key areas
- Stream processing for very large files

To profile performance:
```
stack build --profile
stack exec -- process --input=million +RTS -p
```
