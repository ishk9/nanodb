# NanoDB Makefile

.PHONY: build run test clean deps fmt lint docker

# Build the application
build:
	go build -o bin/nanodb cmd/server/main.go

# Run the application
run: build
	./bin/nanodb

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out

# Install dependencies
deps:
	go mod tidy
	go mod download

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Build Docker image
docker:
	docker build -t nanodb .

# Run with Docker Compose
docker-compose:
	docker-compose up --build

# Generate documentation
docs:
	godoc -http=:6060

# Install development tools
install-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/godoc@latest

# Database operations
init-db:
	./scripts/init-db.sh

# Performance testing
benchmark:
	go test -bench=. -benchmem ./...

# Security scan
security:
	gosec ./...

# Help
help:
	@echo "Available targets:"
	@echo "  build        - Build the application"
	@echo "  run          - Run the application"
	@echo "  test         - Run tests"
	@echo "  test-coverage- Run tests with coverage"
	@echo "  clean        - Clean build artifacts"
	@echo "  deps         - Install dependencies"
	@echo "  fmt          - Format code"
	@echo "  lint         - Run linter"
	@echo "  docker       - Build Docker image"
	@echo "  docs         - Generate documentation"
	@echo "  benchmark    - Run performance benchmarks"
	@echo "  security     - Run security scan"
