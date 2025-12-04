
outputDir ?= ../input
numKeys ?= 10
numRows ?= 10000

all: build run

build:
	@go build -o bin/generator

run:
	@./bin/generator --output=$(outputDir) --numKeys=$(numKeys)

clean:
	@rm -rf bin/generator &> /dev/null || true
