
INPUT ?= ten-million
THREADS ?= 4

all: build run

build:
	@cargo build --release

run:
	@./target/release/billion-rows --input=$(INPUT) --threads=$(THREADS)

test:
	@cargo test

benchmark:
	@cargo build --release
	@echo "Running benchmark with $(THREADS) threads"
	@./target/release/billion-rows --input=$(INPUT) --threads=$(THREADS)

clean:
	@cargo clean
