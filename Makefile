
INPUT ?= million

.PHONY: all run lua generate

all: run

run:
	@echo "🚀 Running all..."
	@./bin/run_all.sh $(INPUT)

lua:
	@echo "🚀 Running all with Lua..."
	@lua bin/run.lua $(INPUT)

generate:
	@echo "⚡️ Generating data..."
	@time go run generate/main.go --output ./input
