.PHONY: build test clean install help lint cover run

# Build information
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE    := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -ldflags="-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)"

BINARY  := lintdiff
BUILD_DIR := build

# Go setup
GO      := go
GOFLAGS := -trimpath
CGO_ENABLED := 0

# Test configuration
TEST_FLAGS := -v -race -count=1 -coverprofile=coverage.out

# Detect OS for binary naming
ifeq ($(OS),Windows_NT)
    BINARY := lintdiff.exe
endif

all: build

## build: Build the binary
build:
	@echo "Building $(BINARY)..."
	@CGO_ENABLED=$(CGO_ENABLED) $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BINARY) .
	@echo "Built: $(BINARY)"
	@ls -lh $(BINARY)

## test: Run the test suite
test:
	@echo "Running tests..."
	@$(GO) test $(GOFLAGS) $(TEST_FLAGS) ./...
	@echo "All tests passed."

## cover: Run tests with coverage report
cover: test
	@$(GO) tool cover -func=coverage.out
	@$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BINARY) $(BINARY).exe $(BUILD_DIR) coverage.out coverage.html
	@echo "Clean."

## install: Build and install to GOPATH/bin
install: build
	@mkdir -p $(BUILD_DIR)
	@cp $(BINARY) $(BUILD_DIR)/
	@echo "Binary copied to $(BUILD_DIR)/$(BINARY)"
	@echo "Run: cp $(BUILD_DIR)/$(BINARY) /usr/local/bin/ to install system-wide"

## lint: Run go vet and static analysis
lint:
	@echo "Running go vet..."
	@$(GO) vet ./...
	@echo "Vet passed."

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  build    Build the binary (default)"
	@echo "  test     Run tests"
	@echo "  cover    Run tests with coverage"
	@echo "  clean    Remove build artifacts"
	@echo "  install  Build and copy to build/"
	@echo "  lint     Run go vet"
	@echo "  help     Show this message"
	@echo ""
	@echo "Version: $(VERSION)"
	@echo "Build:   $(DATE)"

## run: Build and run with default flags (for testing)
run: build
	@echo "Running lintdiff..."
	@./$(BINARY)
