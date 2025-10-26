# Project variables
BINARY_NAME=stringagent
MAIN_FILE=main.go
BUILD_DIR=bin
COVERAGE_DIR=coverage
GO=go
GOFLAGS=-v
LDFLAGS=-ldflags "-s -w"

# Version information
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT?=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME?=$(shell date -u '+%Y-%m-%d_%H:%M:%S')

# Build flags with version info
VERSION_LDFLAGS=-X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.BuildTime=$(BUILD_TIME)

# Colors for output
COLOR_RESET=\033[0m
COLOR_BOLD=\033[1m
COLOR_GREEN=\033[32m
COLOR_YELLOW=\033[33m
COLOR_BLUE=\033[34m

.PHONY: all build clean test test-unit test-integration test-coverage \
        lint fmt vet install run help deps tidy check

# Default target
all: clean deps test build

## help: Display this help message
help:
	@echo "$(COLOR_BOLD)StringAgent Makefile$(COLOR_RESET)"
	@echo ""
	@echo "$(COLOR_BOLD)Usage:$(COLOR_RESET)"
	@echo "  make [target]"
	@echo ""
	@echo "$(COLOR_BOLD)Targets:$(COLOR_RESET)"
	@awk 'BEGIN {FS = ":.*##"; printf ""} /^[a-zA-Z_-]+:.*?##/ { printf "  $(COLOR_BLUE)%-20s$(COLOR_RESET) %s\n", $$1, $$2 } /^##@/ { printf "\n$(COLOR_BOLD)%s$(COLOR_RESET)\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Building

## build: Build the application
build:
	@echo "$(COLOR_GREEN)Building $(BINARY_NAME)...$(COLOR_RESET)"
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -ldflags "$(VERSION_LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_FILE)
	@echo "$(COLOR_GREEN)✓ Build complete: $(BUILD_DIR)/$(BINARY_NAME)$(COLOR_RESET)"

## build-all: Build for all platforms
build-all: clean
	@echo "$(COLOR_GREEN)Building for all platforms...$(COLOR_RESET)"
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GO) build $(LDFLAGS) -ldflags "$(VERSION_LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN_FILE)
	GOOS=linux GOARCH=arm64 $(GO) build $(LDFLAGS) -ldflags "$(VERSION_LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 $(MAIN_FILE)
	GOOS=darwin GOARCH=amd64 $(GO) build $(LDFLAGS) -ldflags "$(VERSION_LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(MAIN_FILE)
	GOOS=darwin GOARCH=arm64 $(GO) build $(LDFLAGS) -ldflags "$(VERSION_LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(MAIN_FILE)
	GOOS=windows GOARCH=amd64 $(GO) build $(LDFLAGS) -ldflags "$(VERSION_LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(MAIN_FILE)
	@echo "$(COLOR_GREEN)✓ Multi-platform build complete$(COLOR_RESET)"

## install: Install the binary to GOPATH/bin
install:
	@echo "$(COLOR_GREEN)Installing $(BINARY_NAME)...$(COLOR_RESET)"
	$(GO) install $(LDFLAGS) -ldflags "$(VERSION_LDFLAGS)" $(MAIN_FILE)
	@echo "$(COLOR_GREEN)✓ Installed to $(GOPATH)/bin/$(BINARY_NAME)$(COLOR_RESET)"

##@ Testing

## test: Run all tests
test: test-unit
	@echo "$(COLOR_GREEN)✓ All tests passed$(COLOR_RESET)"

## test-unit: Run unit tests
test-unit:
	@echo "$(COLOR_BLUE)Running unit tests...$(COLOR_RESET)"
	$(GO) test ./... -v -race -timeout 30s

## test-integration: Run integration tests (requires Ollama)
test-integration:
	@echo "$(COLOR_BLUE)Running integration tests...$(COLOR_RESET)"
	@echo "$(COLOR_YELLOW)Note: Requires Ollama server running with OLLAMA_TEST_MODEL set$(COLOR_RESET)"
	$(GO) test -tags=integration ./internal/provider/... -v -timeout 60s

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "$(COLOR_BLUE)Running tests with coverage...$(COLOR_RESET)"
	@mkdir -p $(COVERAGE_DIR)
	$(GO) test ./... -coverprofile=$(COVERAGE_DIR)/coverage.out -covermode=atomic
	$(GO) tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	$(GO) tool cover -func=$(COVERAGE_DIR)/coverage.out | grep total | awk '{print "$(COLOR_GREEN)Total Coverage: " $$3 "$(COLOR_RESET)"}'
	@echo "$(COLOR_GREEN)✓ Coverage report generated: $(COVERAGE_DIR)/coverage.html$(COLOR_RESET)"

## test-coverage-view: Run tests with coverage and open report in browser
test-coverage-view: test-coverage
	@echo "$(COLOR_BLUE)Opening coverage report...$(COLOR_RESET)"
	@which open > /dev/null && open $(COVERAGE_DIR)/coverage.html || \
	 which xdg-open > /dev/null && xdg-open $(COVERAGE_DIR)/coverage.html || \
	 echo "$(COLOR_YELLOW)Please open $(COVERAGE_DIR)/coverage.html manually$(COLOR_RESET)"

## test-short: Run short tests only
test-short:
	@echo "$(COLOR_BLUE)Running short tests...$(COLOR_RESET)"
	$(GO) test ./... -short -v

## bench: Run benchmarks
bench:
	@echo "$(COLOR_BLUE)Running benchmarks...$(COLOR_RESET)"
	$(GO) test ./... -bench=. -benchmem -run=^Bench

##@ Code Quality

## lint: Run linter (requires golangci-lint)
lint:
	@echo "$(COLOR_BLUE)Running linter...$(COLOR_RESET)"
	@which golangci-lint > /dev/null || (echo "$(COLOR_YELLOW)golangci-lint not found, installing...$(COLOR_RESET)" && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...
	@echo "$(COLOR_GREEN)✓ Linting complete$(COLOR_RESET)"

## fmt: Format code
fmt:
	@echo "$(COLOR_BLUE)Formatting code...$(COLOR_RESET)"
	$(GO) fmt ./...
	@echo "$(COLOR_GREEN)✓ Code formatted$(COLOR_RESET)"

## vet: Run go vet
vet:
	@echo "$(COLOR_BLUE)Running go vet...$(COLOR_RESET)"
	$(GO) vet ./...
	@echo "$(COLOR_GREEN)✓ Vet complete$(COLOR_RESET)"

## check: Run fmt, vet, and lint
check: fmt vet lint
	@echo "$(COLOR_GREEN)✓ All checks passed$(COLOR_RESET)"

##@ Dependencies

## deps: Download dependencies
deps:
	@echo "$(COLOR_BLUE)Downloading dependencies...$(COLOR_RESET)"
	$(GO) mod download
	@echo "$(COLOR_GREEN)✓ Dependencies downloaded$(COLOR_RESET)"

## tidy: Tidy dependencies
tidy:
	@echo "$(COLOR_BLUE)Tidying dependencies...$(COLOR_RESET)"
	$(GO) mod tidy
	@echo "$(COLOR_GREEN)✓ Dependencies tidied$(COLOR_RESET)"

## verify: Verify dependencies
verify:
	@echo "$(COLOR_BLUE)Verifying dependencies...$(COLOR_RESET)"
	$(GO) mod verify
	@echo "$(COLOR_GREEN)✓ Dependencies verified$(COLOR_RESET)"

##@ Running

## run: Run the application
run: build
	@echo "$(COLOR_BLUE)Running $(BINARY_NAME)...$(COLOR_RESET)"
	./$(BUILD_DIR)/$(BINARY_NAME)

## run-chat: Run interactive chat (requires model flag)
run-chat: build
	@echo "$(COLOR_BLUE)Starting chat interface...$(COLOR_RESET)"
	@if [ -z "$(MODEL)" ]; then \
		echo "$(COLOR_YELLOW)Usage: make run-chat MODEL=llama2$(COLOR_RESET)"; \
		exit 1; \
	fi
	./$(BUILD_DIR)/$(BINARY_NAME) chat --provider ollama --model $(MODEL)

## run-prompt: Run one-off prompt (requires model and prompt flags)
run-prompt: build
	@echo "$(COLOR_BLUE)Running prompt...$(COLOR_RESET)"
	@if [ -z "$(MODEL)" ] || [ -z "$(PROMPT)" ]; then \
		echo "$(COLOR_YELLOW)Usage: make run-prompt MODEL=llama2 PROMPT=\"Your question here\"$(COLOR_RESET)"; \
		exit 1; \
	fi
	./$(BUILD_DIR)/$(BINARY_NAME) prompt --provider ollama --model $(MODEL) --prompt "$(PROMPT)"

##@ Cleaning

## clean: Remove build artifacts
clean:
	@echo "$(COLOR_BLUE)Cleaning build artifacts...$(COLOR_RESET)"
	@rm -rf $(BUILD_DIR)
	@rm -rf $(COVERAGE_DIR)
	@rm -f $(BINARY_NAME)
	@rm -f *.exe
	@echo "$(COLOR_GREEN)✓ Clean complete$(COLOR_RESET)"

## clean-all: Remove build artifacts and cache
clean-all: clean
	@echo "$(COLOR_BLUE)Cleaning all caches...$(COLOR_RESET)"
	$(GO) clean -cache -testcache -modcache
	@echo "$(COLOR_GREEN)✓ All caches cleaned$(COLOR_RESET)"

##@ Development

## dev: Run in development mode with auto-rebuild (requires entr)
dev:
	@echo "$(COLOR_BLUE)Starting development mode...$(COLOR_RESET)"
	@which entr > /dev/null || (echo "$(COLOR_YELLOW)entr not found. Install with: brew install entr (macOS) or apt-get install entr (Linux)$(COLOR_RESET)" && exit 1)
	@find . -name '*.go' | entr -r make run

## watch-test: Watch for changes and run tests
watch-test:
	@echo "$(COLOR_BLUE)Watching for changes...$(COLOR_RESET)"
	@which entr > /dev/null || (echo "$(COLOR_YELLOW)entr not found. Install with: brew install entr (macOS) or apt-get install entr (Linux)$(COLOR_RESET)" && exit 1)
	@find . -name '*.go' | entr -c make test-unit

##@ Documentation

## docs: Generate documentation
docs:
	@echo "$(COLOR_BLUE)Generating documentation...$(COLOR_RESET)"
	$(GO) doc -all ./... > docs/API.md
	@echo "$(COLOR_GREEN)✓ Documentation generated$(COLOR_RESET)"

##@ CI/CD

## ci: Run CI pipeline (fmt, vet, lint, test, build)
ci: check test build
	@echo "$(COLOR_GREEN)✓ CI pipeline complete$(COLOR_RESET)"

## release: Create a release build
release: clean check test
	@echo "$(COLOR_GREEN)Creating release build...$(COLOR_RESET)"
	@$(MAKE) build-all
	@echo "$(COLOR_GREEN)✓ Release build complete$(COLOR_RESET)"
	@echo "$(COLOR_BOLD)Version: $(VERSION)$(COLOR_RESET)"
	@echo "$(COLOR_BOLD)Commit:  $(COMMIT)$(COLOR_RESET)"
	@echo "$(COLOR_BOLD)Built:   $(BUILD_TIME)$(COLOR_RESET)"

## version: Show version information
version:
	@echo "$(COLOR_BOLD)StringAgent$(COLOR_RESET)"
	@echo "Version:    $(VERSION)"
	@echo "Commit:     $(COMMIT)"
	@echo "Build Time: $(BUILD_TIME)"

# Declare targets that don't create files
.DEFAULT_GOAL := help