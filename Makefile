# gacli - Modern TOTP Authenticator
# Build targets for Go project (outputs organized for local and CI)

PROJECT := gacli
BUILD_DIR := build
HOST_OS := $(shell go env GOOS)
HOST_ARCH := $(shell go env GOARCH)
DETECTED_OS := $(shell uname -s)
GOPATH_BIN := $(shell go env GOPATH)/bin

ifeq ($(HOST_OS),windows)
  EXE := .exe
else
  EXE :=
endif

BIN := $(PROJECT)$(EXE)
VERSION=$(shell grep 'const version' main.go | cut -d\" -f2)
LDFLAGS := -s -w -X main.version=$(VERSION)

ARCHS_ALL := \
	linux/amd64 \
	linux/arm64 \
	linux/mips \
	linux/mipsle \
	freebsd/amd64 \
	freebsd/arm64 \
	openbsd/amd64 \
	openbsd/arm64 \
	darwin/amd64 \
	darwin/arm64 \
	windows/amd64 \
	windows/arm64

.PHONY: default all build cross dev build-local clean help test test-race test-coverage \
        benchmark lint security deps check pre-commit ci-local validate tidy size-analysis

default: build-local

# ------------------ CI-matching targets ------------------

ci-local: clean validate test lint security build
	@echo "✅ Full CI validation complete!"

pre-commit: tidy test-race lint
	@echo "✅ Pre-commit validation complete!"

validate: tidy test-coverage lint security
	@echo "✅ All validations passed!"

# Check that go.mod/go.sum are tidy
tidy:
	@echo "🔍 Checking if go.mod and go.sum are tidy..."
	@go mod tidy
	@if ! git diff --quiet go.mod go.sum 2>/dev/null; then \
		echo "❌ go.mod or go.sum not tidy. Run 'go mod tidy' and commit changes."; \
		git diff go.mod go.sum 2>/dev/null || true; \
		exit 1; \
	fi
	@echo "✅ go.mod and go.sum are tidy"

# ------------------ Testing targets ------------------

test:
	@echo "🧪 Running tests..."
	@go mod tidy
	@go test -v ./...

# Test with race detection
test-race:
	@echo "🧪 Running tests with race detection..."
	@go mod tidy
	@go test -v -race ./...

# Test with coverage report
test-coverage:
	@echo "🧪 Running tests with coverage..."
	@go mod tidy
	@mkdir -p $(BUILD_DIR)
	@go test -v -race -coverprofile=$(BUILD_DIR)/coverage.txt -covermode=atomic ./...
	@go tool cover -html=$(BUILD_DIR)/coverage.txt -o $(BUILD_DIR)/coverage.html
	@echo "📊 Coverage report: $(BUILD_DIR)/coverage.html"
	@go tool cover -func=$(BUILD_DIR)/coverage.txt | tail -1

benchmark:
	@echo "🚀 Running benchmarks..."
	@go mod tidy
	@go test -bench=. -benchmem ./...

# ------------------ Code quality targets ------------------

# Linting
lint:
	@echo "🔍 Running linter..."
	@go mod tidy
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run --timeout=5m; \
	elif command -v ~/go/bin/golangci-lint >/dev/null 2>&1; then \
		~/go/bin/golangci-lint run --timeout=5m; \
	else \
		echo "❌ golangci-lint not found. Install with:"; \
		echo "   go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
		echo "   or visit: https://golangci-lint.run/usage/install/"; \
		exit 1; \
	fi

# Security scanning
security:
	@echo "🔒 Running security scan..."
	@go mod tidy
	@mkdir -p $(BUILD_DIR)
	@if command -v gosec >/dev/null 2>&1; then \
		gosec -fmt sarif -out $(BUILD_DIR)/gosec.sarif ./...; \
		gosec -fmt text ./...; \
	elif command -v ~/go/bin/gosec >/dev/null 2>&1; then \
		~/go/bin/gosec -fmt sarif -out $(BUILD_DIR)/gosec.sarif ./...; \
		~/go/bin/gosec -fmt text ./...; \
	else \
		echo "❌ gosec not found. Install with:"; \
		echo "   go install github.com/securego/gosec/v2/cmd/gosec@latest"; \
		echo "⚠️  Continuing without security scan..."; \
	fi

# Format check (stricter than just gofmt)
format-check:
	@echo "📋 Checking code formatting..."
	@go mod tidy
	@if command -v gofumpt >/dev/null 2>&1; then \
		if [ -n "$$(gofumpt -l .)" ]; then \
			echo "❌ Code is not properly formatted. Run 'make format' to fix."; \
			gofumpt -l .; \
			exit 1; \
		fi; \
	else \
		if [ -n "$$(gofmt -l .)" ]; then \
			echo "❌ Code is not properly formatted. Run 'make format' to fix."; \
			gofmt -l .; \
			exit 1; \
		fi; \
	fi
	@echo "✅ Code formatting is correct"

# Auto-format code
format:
	@echo "📋 Formatting code..."
	@if command -v gofumpt >/dev/null 2>&1; then \
		gofumpt -w .; \
	else \
		gofmt -w .; \
	fi
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	fi

# Comprehensive check (format + lint + security)
check: format-check lint security
	@echo "✅ All code quality checks passed!"

# ------------------ Local builds ------------------

dev:
	@echo "🔨 Building development version -> ./$(BIN)"
	@go mod tidy
	go build -o $(BIN)

build-local:
	@echo "🔨 Building version $(VERSION) -> ./$(PROJECT)"
	@go mod tidy
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(PROJECT)

all: validate build
	$(MAKE) benchmark

# ------------------ Release builds ------------------

RELEASE_DIR := $(BUILD_DIR)/$(HOST_OS)-$(HOST_ARCH)

build:
	@mkdir -p $(RELEASE_DIR)
	@echo "🔨 Building for $(HOST_OS)/$(HOST_ARCH)"
	@go mod tidy
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(RELEASE_DIR)/$(PROJECT)

# Cross-compile for all platforms
cross: validate
	@set -e; \
	echo "🌍 Cross-compiling for multiple platforms..."; \
	ARCHS="$(ARCHS_ALL)"; \
	if [ ! -z "$(ARCHS)" ]; then ARCHS="$(ARCHS)"; fi; \
	for p in $$ARCHS; do \
		os=$$(echo $$p | cut -d'/' -f1); \
		arch=$$(echo $$p | cut -d'/' -f2); \
		outdir="$(BUILD_DIR)/$$os-$$arch"; \
		mkdir -p "$$outdir"; \
		binname="$(PROJECT)"; \
		if [ "$$os" = "windows" ]; then binname="$(PROJECT).exe"; fi; \
		echo "  🔨 Building $$os/$$arch"; \
		if [ "$$arch" = "armv7" ]; then \
			CGO_ENABLED=0 GOOS=$$os GOARCH=arm GOARM=7 go build -trimpath -ldflags="$(LDFLAGS)" -o "$$outdir/$$binname"; \
		elif [ "$$arch" = "armv8" ]; then \
			CGO_ENABLED=0 GOOS=$$os GOARCH=arm GOARM=8 go build -trimpath -ldflags="$(LDFLAGS)" -o "$$outdir/$$binname"; \
		else \
			CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags="$(LDFLAGS)" -o "$$outdir/$$binname"; \
		fi; \
		if [ "$$os" = "windows" ]; then \
			pkg="$(CURDIR)/$(BUILD_DIR)/$(PROJECT)-$$os-$$arch-$(VERSION).zip"; \
			(cd "$$outdir" && zip -r -j "$$pkg" "$$binname" >/dev/null); \
		else \
			pkg="$(CURDIR)/$(BUILD_DIR)/$(PROJECT)-$$os-$$arch-$(VERSION).tar.gz"; \
			tar -C "$$outdir" -czf "$$pkg" "$$binname"; \
		fi; \
		echo "    📦 Packaged -> $${pkg#$(CURDIR)/}"; \
	done; \
	echo "✅ Cross-compile complete. Packages are in $(BUILD_DIR)/";

# ------------------ Utility targets ------------------

size-analysis: build
	@echo "📏 Binary Size Analysis (current host arch)"
	@ls -lh "$(RELEASE_DIR)/$(PROJECT)" 2>/dev/null || echo "  ❌ Not built"

deps:
	@echo "📦 Installing/updating dependencies..."
	@go mod download
	@go mod tidy
	@echo "🔧 Installing development tools..."
	@curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $(GOPATH_BIN) latest
	@go install mvdan.cc/gofumpt@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "✅ All dependencies and tools installed"

# Check if all required tools are installed
check-tools:
	@echo "🔧 Checking required tools..."
	@echo -n "  golangci-lint: "; \
	if command -v golangci-lint >/dev/null 2>&1; then echo "✅"; else echo "❌ (run 'make deps')"; fi
	@echo -n "  gosec: "; \
	if command -v gosec >/dev/null 2>&1; then echo "✅"; else echo "❌ (run 'make deps')"; fi
	@echo -n "  gofumpt: "; \
	if command -v gofumpt >/dev/null 2>&1; then echo "✅"; else echo "⚠️  (recommended - run 'make deps')"; fi
	@echo -n "  goimports: "; \
	if command -v goimports >/dev/null 2>&1; then echo "✅"; else echo "⚠️  (recommended - run 'make deps')"; fi

clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -f $(PROJECT) $(PROJECT).exe
	rm -rf $(BUILD_DIR)/
	go clean

# Show current status
status:
	@echo "📊 Project Status"
	@echo "  Version: $(VERSION)"
	@echo "  Host: $(HOST_OS)/$(HOST_ARCH)"
	@echo "  Go version: $$(go version | cut -d' ' -f3)"
	@echo ""
	@$(MAKE) check-tools

help:
	@echo "🚀 gacli - Available targets:"
	@echo ""
	@echo "📋 Development:"
	@echo "  dev             - Fast development build (./$(BIN))"
	@echo "  build-local     - Optimized build (./$(PROJECT))"
	@echo "  build           - Build for current host -> $(BUILD_DIR)/<os-arch>/$(PROJECT)"
	@echo "  cross           - Build for all platforms (after validation)"
	@echo ""
	@echo "🧪 Testing & Quality:"
	@echo "  test            - Run tests"
	@echo "  test-race       - Run tests with race detection"
	@echo "  test-coverage   - Run tests with coverage report"
	@echo "  benchmark       - Run benchmarks"
	@echo "  lint            - Run linter (golangci-lint)"
	@echo "  security        - Run security scan (gosec)"
	@echo "  format          - Auto-format code"
	@echo "  format-check    - Check code formatting"
	@echo ""
	@echo "🎯 Combined workflows:"
	@echo "  ci-local        - Full CI validation (clean + validate + test + lint + security + build)"
	@echo "  pre-commit      - Quick pre-commit check (tidy + test-race + lint)"
	@echo "  validate        - Comprehensive validation (tidy + test-coverage + lint + security)"
	@echo "  check           - Code quality checks (format-check + lint + security)"
	@echo ""
	@echo "🔧 Utilities:"
	@echo "  deps            - Install/update dependencies and tools"
	@echo "  check-tools     - Check if required tools are installed"
	@echo "  tidy            - Verify go.mod/go.sum are tidy"
	@echo "  size-analysis   - Show binary size"
	@echo "  status          - Show project status"
	@echo "  clean           - Clean build artifacts"
	@echo "  help            - Show this help"
	@echo ""
	@echo "💡 Quick start: 'make pre-commit' before committing code"
