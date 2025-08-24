BINARY_NAME=signature-service

CMD_PATH=./cmd

.PHONY: all run build test clean help

all: build

run:
	@echo "Running the application..."
	@go run $(CMD_PATH)


build:
	@echo "Building the binary..."
	@go build -o ./bin/$(BINARY_NAME) $(CMD_PATH)


test:
	@echo "Running tests..."
	@go test -v -cover ./...


clean:
	@echo "Cleaning up..."
	@rm -f ./bin/$(BINARY_NAME)
	@go clean -testcache


help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  run           Runs the application for local development."
	@echo "  build         Compiles the application into a single binary."
	@echo "  test          Runs all tests with race condition detection."
	@echo "  clean         Removes the built binary and test cache."
	@echo "  help          Displays this help message."

.DEFAULT_GOAL := help