.PHONY: test test-verbose server-test cover lint build clean

# Run all tests
test:
	go test ./... -race -count=1

# Run tests with verbose output
test-verbose:
	go test -v ./... -race -count=1

# Run only the server end-to-end tests
server-test:
	go test -v -race -count=1 -run "Test.*"

# Generate test coverage report
cover:
	go test ./... -coverprofile=coverage.out -covermode=atomic
	go tool cover -func=coverage.out
	rm -f coverage.out

# Run linting
lint:
	go vet ./...

# Build all binaries
build:
	go build -o TCPChat .
	go build -o tcpchat-tui ./cmd/tcpchat-tui

# Clean build artifacts
clean:
	rm -f net-cat tcpchat-tui coverage.out
