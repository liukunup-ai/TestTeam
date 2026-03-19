# Makefile for Test Agent Backend

# Build variables
BINARY_NAME=test-agent
BUILD_DIR=bin
GO=go
GOFLAGS=-v
LDFLAGS=-s -w

# Test coverage
COVERAGE_DIR=coverage
COVERAGE_OUT=$(COVERAGE_DIR)/coverage.out
COVERAGE_HTML=$(COVERAGE_DIR)/coverage.html

# Default target
.PHONY: all
all: build

# Build the application
.PHONY: build
build:
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/main.go

# Build gateway
.PHONY: build-gateway
build-gateway:
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/gateway ./cmd/gateway/main.go

# Build all binaries
.PHONY: build-all
build-all: build build-gateway

# Run the application
.PHONY: run
run:
	$(GO) run ./cmd/main.go

# Run tests
.PHONY: test
test:
	$(GO) test ./...

# Run tests with verbose output
.PHONY: test-verbose
test-verbose:
	$(GO) test -v ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	$(GO) test -coverprofile=$(COVERAGE_OUT) ./...
	$(GO) tool cover -html=$(COVERAGE_OUT) -o $(COVERAGE_HTML)

# Run tests with coverage and display summary
.PHONY: test-coverage-report
test-coverage-report:
	$(GO) test -coverprofile=$(COVERAGE_OUT) ./...
	$(GO) tool cover -func=$(COVERAGE_OUT)

# Run unit tests only (exclude integration tests)
.PHONY: test-unit
test-unit:
	$(GO) test -v -short ./...

# Run integration tests
.PHONY: test-integration
test-integration:
	$(GO) test -v -short=false ./...

# Clean build artifacts
.PHONY: clean
clean:
	rm -rf $(BUILD_DIR)
	rm -rf $(COVERAGE_DIR)

# Run linter
.PHONY: lint
lint:
	golangci-lint run ./...

# Format code
.PHONY: fmt
fmt:
	$(GO) fmt ./...

# Run vet
.PHONY: vet
vet:
	$(GO) vet ./...

# Tidy dependencies
.PHONY: tidy
tidy:
	$(GO) mod tidy

# Install dependencies
.PHONY: deps
deps:
	$(GO) mod download

# Full check: lint, vet, test
.PHONY: check
check: lint vet test

# Full check with coverage
.PHONY: check-coverage
check-coverage: lint vet test-coverage-report

# Show coverage summary
.PHONY: coverage-summary
coverage-summary:
	@if [ -f $(COVERAGE_OUT) ]; then \
		$(GO) tool cover -func=$(COVERAGE_OUT) | tail -1; \
	else \
		echo "Run 'make test-coverage' first"; \
	fi

# Open coverage report in browser (macOS)
.PHONY: coverage-open
coverage-open:
	@if [ -f $(COVERAGE_HTML) ]; then \
		open $(COVERAGE_HTML); \
	else \
		echo "Run 'make test-coverage' first"; \
	fi

# CI target: runs all checks and exits with appropriate code
.PHONY: ci
ci: tidy lint vet test-coverage-report
