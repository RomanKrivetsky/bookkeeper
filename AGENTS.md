# Agent Instructions for Bookkeeper

## Project Overview

**Bookkeeper** is a personal finance apps synchronizer written in Go. It's a CLI application that integrates with various financial services to synchronize transaction data.

- **Language**: Go 1.27.5
- **Main Entry Point**: `cmd/bookkeeper/main.go`
- **Package**: `github.com/RomanKrivetsky/bookkeeper`
- **Status**: Under active development

## Build & Run Commands

### Build the binary
```bash
go build -o ./bookkeeper ./cmd/bookkeeper
```

### Build with version information (for releases)
```bash
LDFLAGS="-s -w"
LDFLAGS="$LDFLAGS -X main.Version=$VERSION"
LDFLAGS="$LDFLAGS -X main.GitCommit=$(git rev-parse HEAD)"
LDFLAGS="$LDFLAGS -X main.BuildDate=$(date -u +'%Y-%m-%dT%H:%M:%SZ')"

go build \
  -ldflags "$LDFLAGS" \
  -o "./bookkeeper" \
  "./cmd/bookkeeper"
```

### Run the application
```bash
go run ./cmd/bookkeeper [args]
```

### Check version
```bash
go run ./cmd/bookkeeper -version
```

### Debug configuration
- Use VSCode's "Launch Bookkeeper" debug configuration (F5)
- Requires `.env` file with secrets managed via `op inject` (1Password)
- Pre-launch task sets up environment; post-debug task cleans it up

## Testing & Linting

Currently, the project has no test files or linting configuration. If adding tests:
- Create `*_test.go` files alongside production code
- Run with `go test ./...` for all packages or `go test ./cmd/bookkeeper` for specific packages

## Project Structure

```
bookkeeper/
├── cmd/
│   └── bookkeeper/      # Main CLI application
│       └── main.go      # Entry point with version flags and CLI logic
├── .github/
│   └── workflows/       # GitHub Actions
│       └── release.yml  # Automated release on tag push
├── .vscode/            # VSCode configuration
├── .env.example        # Template for environment variables (1Password managed)
└── go.mod             # Go module definition (no external dependencies yet)
```

## Key Conventions

### Version Management
- Application version is injected at build time via `-ldflags` and `-X main.Version`
- Three version variables in `cmd/bookkeeper/main.go`:
  - `Version`: Release version (e.g., "1.0.0")
  - `GitCommit`: Git commit SHA
  - `BuildDate`: ISO 8601 build timestamp
- All three default to "unknown" if not set during build
- Version flag: `go run ./cmd/bookkeeper -version`

### Environment & Secrets
- Environment variables are defined in `.env.example`
- Actual `.env` is generated locally using 1Password's `op inject` command
- `.env` is git-ignored and must never be committed

### Release Process
- Releases are automated via GitHub Actions
- Trigger: Push a tag (e.g., `git tag v1.0.0 && git push --tags`)
- Workflow:
  1. Builds binary with injected version info
  2. Creates GitHub Release with the binary
  3. Triggers homebrew-bookkeeper repo update via GitHub dispatch event

### Development Environment Setup
- Use VSCode tasks to manage environment setup:
  - "Setup Environment for Local Launch": Runs `op inject` to populate `.env`
  - "Cleanup Local Launch Environment": Removes `.env` after debugging

## Dependencies & External Tools

- **1Password CLI (`op`)**: Required for local development to inject secrets into `.env`
- **GitHub CLI (`gh`)**: Used by release workflow via `softprops/action-gh-release`
- **Homebrew Tap**: Formula updates triggered in `RomanKrivetsky/homebrew-bookkeeper`

## Notes for Agents

- This is an early-stage project with minimal code
- Focus on clean, idiomatic Go patterns
- When adding features, ensure version injection logic remains intact
- Release automation is configured; don't modify release workflow without careful consideration
- Always ensure `.env` is never committed (it's in `.gitignore`)
