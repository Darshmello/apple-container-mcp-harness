# Core-CLI: apple/container Natural Language Wizard

A deterministic TUI wrapper for Apple's `apple/container` CLI that guides users through container operations via natural language prompts.

## Quick Start

```bash
# Clone and navigate
git clone https://github.com/Darshmello/Core-CLI.git
cd Core-CLI

# Build
go build -o bin/core-cli .

# Run
./bin/core-cli
```

## Project Status

See `SESSION.md` for current build status and next steps.

## Build Log

See `BUILD_LOG.md` for detailed iteration history.

## Architecture

See `.claude/CLAUDE.md` for architecture overview and key decisions.

## v1 Scope

Supports:
- `container run` — start containers
- `container exec` — attach to containers
- `container stop` — stop containers
- `container logs` — tail logs
- `container ls` — list running containers

## Requirements

- macOS 15+ (Sequoia)
- Go 1.21+
- `apple/container` CLI installed and working

## License

MIT
