# gacli - Modern TOTP Authenticator
# Build targets for Go project (outputs organized for local and CI)

PROJECT := gacli
BUILD_DIR := build
HOST_OS := $(shell go env GOOS)
HOST_ARCH := $(shell go env GOARCH)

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
	freebsd/amd64 \
	openbsd/amd64 \
	openbsd/amd64 \
	darwin/amd64 \
	darwin/arm64 \
	windows/amd64 \
	windows/arm64

.PHONY: default all build cross dev build-local clean help test benchmark lint size-analysis deps

default: build-local

# ------------------ Local builds ------------------
dev:
	@echo "Building development version -> ./$(BIN)"
	go build -o $(BIN)

build-local:
	@echo "Building version -> ./$(PROJECT)"
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS) -X main.version=$(VERSION)" -o $(PROJECT)

all: build
	$(MAKE) benchmark

# ------------------ Build for current arch ------------------
RELEASE_DIR := $(BUILD_DIR)/$(HOST_OS)-$(HOST_ARCH)

build:
	@mkdir -p $(RELEASE_DIR)
	@echo "Building for $(HOST_OS)/$(HOST_ARCH)"
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS) -X main.version=$(VERSION)" -o $(RELEASE_DIR)/$(PROJECT)

# ------------------ Cross-compile ------------------
cross:
	@set -e; \
	ARCHS="$(ARCHS_ALL)"; \
	if [ ! -z "$(ARCHS)" ]; then ARCHS="$(ARCHS)"; fi; \
	for p in $$ARCHS; do \
		os=$$(echo $$p | cut -d'/' -f1); \
		arch=$$(echo $$p | cut -d'/' -f2); \
		outdir="$(BUILD_DIR)/$$os-$$arch"; \
		mkdir -p "$$outdir"; \
		binname="$(PROJECT)"; \
		if [ "$$os" = "windows" ]; then binname="$(PROJECT).exe"; fi; \
		echo "==> Building $$os/$$arch"; \
		if [ "$$arch" = "armv7" ]; then \
			CGO_ENABLED=0 GOOS=$$os GOARCH=arm GOARM=7 go build -trimpath -ldflags="$(LDFLAGS) -X main.version=$(VERSION)" -o "$$outdir/$$binname"; \
		elif [ "$$arch" = "armv8" ]; then \
			CGO_ENABLED=0 GOOS=$$os GOARCH=arm GOARM=8 go build -trimpath -ldflags="$(LDFLAGS) -X main.version=$(VERSION)"  -o "$$outdir/$$binname"; \
		else \
			CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags="$(LDFLAGS) -X main.version=$(VERSION)" -o "$$outdir/$$binname"; \
		fi; \
		if [ "$$os" = "windows" ]; then \
			pkg="$(CURDIR)/$(BUILD_DIR)/$(PROJECT)-$$os-$$arch-$(VERSION).zip"; \
			(cd "$$outdir" && zip -r -j "$$pkg" "$$binname" >/dev/null); \
		else \
			pkg="$(CURDIR)/$(BUILD_DIR)/$(PROJECT)-$$os-$$arch-$(VERSION).tar.gz"; \
			tar -C "$$outdir" -czf "$$pkg" "$$binname"; \
		fi; \
		echo "  packaged -> $${pkg#$(CURDIR)/}"; \
	done; \
	echo "✅ Cross-compile complete. Packages are in $(BUILD_DIR)/";

benchmark:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./...

lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	elif command -v ~/go/bin/golangci-lint >/dev/null 2>&1; then \
		~/go/bin/golangci-lint run; \
	else \
		echo "❌ golangci-lint not found. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
		exit 1; \
	fi

test:
	@echo "Running tests..."
	go test -v ./...

size-analysis: build
	@echo "=== Binary Size Analysis (current host arch) ==="
	ls -lh "$(RELEASE_DIR)/$(PROJECT)" 2>/dev/null || echo "  Not built"

deps:
	@echo "Installing dependencies..."
	go mod tidy
	go mod download

clean:
	@echo "Cleaning build artifacts..."
	rm -f $(PROJECT) $(PROJECT).exe
	rm -rf $(BUILD_DIR)/
	go clean

help:
	@echo "Available targets:"
	@echo "  (default)       - Build in root dir -> ./$(BIN)"
	@echo "  dev             - Fast development build (./$(BIN))"
	@echo "  build           - Build for current host -> $(BUILD_DIR)/<os-arch>/gacli"
	@echo "  cross           - Build for all or selected platforms"
	@echo "                    use ARCHS=\"os/arch os/arch\" to limit"
	@echo "  test, benchmark, lint, deps, size-analysis, clean, help"
