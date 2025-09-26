# Building from Source

## Prerequisites

Before you begin, ensure you have the following software installed on your system:

- **Git**: For cloning the repository.
- **Make**: For running build and test commands.
- **Go**: Version 1.24 or later.
- **golangci-lint** - Code linting and style checking
- **gosec** - Security vulnerability scanning
- **gofumpt** - Enhanced code formatting
- **goimports** - Import organization

## Quick Start Sequence

For new developers, follow this exact sequence:

```shell
# 0. Install Go requirements
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/securego/gosec/v2/cmd/gosec@latest
go install mvdan.cc/gofumpt@latest
go install golang.org/x/tools/cmd/goimports@latest

# 1. Clone the repository
git clone https://github.com/f4llc0nn/gacli.git
cd gacli

# 2. Install development tools (required for validation)
make deps

# 3. Run full validation (includes tests, linting, security, and build)
make ci-local

# 4. Optional: Cross-compile for all platforms
make cross
```
#### Individual Validation Commands
- **`make test`**: Run unit tests
- **`make test-race`**: Run tests with race condition detection
- **`make test-coverage`**: Run tests with coverage analysis and HTML report
- **`make lint`**: Run code linting and style checks
- **`make security`**: Run security vulnerability scanning
- **`make pre-commit`**: Quick validation for commits (tidy + test-race + lint)

#### Code Quality Commands
- **`make format`**: Auto-format code according to project standards
- **`make format-check`**: Check code formatting without making changes
- **`make tidy`**: Verify `go.mod` and `go.sum` are tidy

### Building the Executable

#### Standard Build Commands
- **`make build-local`**: Optimized build in project root (recommended for local use)
- **`make dev`**: Fast development build (unoptimized)
- **`make build`**: Optimized build in `build/` directory structure

#### Cross-Platform Compilation
- **`make cross`**: Build for all supported platforms and architectures
- **`make cross ARCHS="linux/arm64 windows/amd64"`**: Build for specific platforms

### Build Targets

| Target | Description | Output |
| --- | --- | --- |
| `dev` | Development build | ./gacli |
| `build-local` | Optimized local build | ./gacli |
| `build` | Standard build | build/{os-arch}/gacli |
| `cross` | Builds for multiple architectures | build/archives (*.tar.gz / *.zip) |

### Ongoing Development Workflow

For regular development work, use this workflow:

```shell
# Before making changes
make pre-commit  # Quick validation

# After making changes
make pre-commit  # Validate your changes

# Before submitting a pull request
make ci-local    # Full validation matching GitHub Actions
```

## Utility Commands

- **`make clean`**: Remove build artifacts and temporary files
- **`make status`**: Show project status and tool availability
- **`make check-tools`**: Verify all required development tools are installed
- **`make help`**: Display all available make targets with descriptions
- **`make size-analysis`**: Show binary size information
- **`make benchmark`**: Run performance benchmarks
