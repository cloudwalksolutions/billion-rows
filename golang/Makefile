
INPUT ?= ten-million

all: build run

build:
	@go build -o bin/process

run:
	@./bin/process --input=$(INPUT)

clean:
	@rm -rf bin/process
