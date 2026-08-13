# Core-CLI: apple/container Natural Language Wizard

## Project Overview

Building a deterministic TUI wrapper for Apple's `apple/container` CLI that allows users to manage containers via natural language prompts instead of memorizing CLI flags.

**Repo:** https://github.com/Darshmello/Core-CLI.git
**Language:** Go
**Framework:** Bubble Tea + Huh
**Distribution:** Homebrew tap (v2)
**License:** MIT

## V1 Scope (Locked)

Supports exactly these commands:
- `container run` — start containers (interactive or detached)
- `container exec` — attach to running containers
- `container stop` — stop containers
- `container logs` — tail container logs
- `container ls` — list running containers

**NOT in v1:**
- `container build` (defer to v2, BuildKit complexity)
- `container image *` (defer to v2, registry edge cases)
- `container network create` (defer to v2, macOS 26+ only)

## Architecture (From /deep-think)

Modules (in build order):
1. **FSM Router** — Finite State Machine for multi-step wizard flow
2. **Huh Forms** — Interactive form collection (ports, volumes, env vars, etc.)
3. **Executor** — Subprocess orchestration (os/exec wrapper)
4. **PTY Handler** — Interactive shell support (creack/pty wrapper)
5. **Main Loop** — Entry point and TUI bootstrap

## Key Decisions

- **Routing:** Deterministic FSM + Prefix Trees, no LLM
- **Subprocess:** Shell out to `container` binary only (no Swift API) — apple/container's
  higher-level logic (image resolution, BuildKit orchestration, config.toml parsing) is
  coupled to the CLI client + container-apiserver daemon; bypassing it means reimplementing
  daemon lifecycle/XPC/network allocation from scratch.
- **Distribution:** Single universal binary (arm64 + amd64) via `lipo`
- **macOS version:** Assume macOS 15+ (Sequoia); v1 skips macOS 26-only features
  (container-to-container networking is broken on macOS 15's vmnet, so v1 avoids
  `container network create` entirely)

## Why Go (not Rust/Swift)

- `charmbracelet/bubbletea` (Elm-architecture TUI) + `charmbracelet/huh` (multi-step forms
  with conditional branching) have no equivalent maturity in Rust (ratatui is low-level) or
  Swift (no real TUI ecosystem).
- `creack/pty` gives clean bidirectional PTY I/O + `pty.Setsize()` resize forwarding — needed
  for `container run -it` / `container exec -it`.
- Trivial universal binary: `GOOS=darwin GOARCH=arm64/amd64 go build` + `lipo -create`.

## apple/container Technical Notes (affects wrapper design)

- Client-server model over XPC to `container-apiserver`; CLI is the only stable integration
  surface (do not attempt to link the `Containerization` Swift package).
- Every container is its own micro-VM (`Virtualization.framework`), not a shared kernel —
  no cross-container memory access, but memory ballooning is incomplete (freed guest memory
  isn't always returned to the host; long-running containers may need restarts).
- Each container gets its own IP via `vmnet`; `-p`/`--publish` still supported for Docker
  compatibility.
- Volumes use `virtiofs`; supports `--read-only-path` / `--masked-path`.
- CLI syntax is stable post-1.0.0 — safe to hardcode flag names.

## Full Command Surface (for FSM routing reference)

See research doc for exhaustive tables. v1-relevant flags:

- `run`: `<image>`, `-d/--detach`, `-i/--interactive`, `-t/--tty`, `-p/--publish`,
  `-v/--volume`, `-e/--env`, `--name`, `-m/--memory`, `-c/--cpus`, `--rm`, `--entrypoint`,
  `-w/--workdir`, `--network`
- `exec`: `<container-id>`, `<arguments>`, `-i/--interactive`, `-t/--tty`, `-e/--env`,
  `-w/--workdir`
- `stop`: `<container-id>`, `-a/--all`, `-s/--signal`, `-t/--time`
- `logs`: `<container-id>`, `-f/--follow`, `-n` (tail lines), `--boot`
- `ls`: `--format`, `-q/--quiet`, `-v/--verbose`, `--all`

## Remote Orchestration

This project is managed remotely from phone + Mac:
- **Phone:** Answer questions, make decisions, review code (via Claude.ai app)
- **Mac:** Actually compile, test, build (via Claude Code CLI)

All progress tracked in SESSION.md for phone visibility.

## Important Files

- `SESSION.md` — Current status + next steps (phone-readable)
- `BUILD_LOG.md` — Historical log of completed iterations
- `.claude/workflows/` — Full workflow documentation
- `.claude/instructions/` — Context management + build guidelines

## Context Management

- Check status line before each plan phase
- If context 0–75%: proceed normally
- If context 76–80%: proceed, ready to compact
- If context 81%+: `/compact` or spawn new agent NOW

## Testing Strategy

All code uses standard Go `testing` package:
- One `*_test.go` file per module
- Test names: `TestFunctionName_CaseDescription`
- Each test tests ONE thing
- Run with: `go test ./...`

## Success Criteria for V1

- [ ] FSM router handles 5 commands without crashes
- [ ] Huh forms collect all parameters correctly
- [ ] Executor invokes real `container` CLI commands
- [ ] PTY handler supports interactive shells (run -it, exec -it)
- [ ] All tests passing (0 failures)
- [ ] Binary compiles: `go build -o bin/core-cli main.go`
- [ ] Actual usage test: `./bin/core-cli` → run container via wizard

## References

- Apple Container docs: https://github.com/apple/container
- Bubble Tea: https://github.com/charmbracelet/bubbletea
- Huh: https://github.com/charmbracelet/huh
- creack/pty: https://github.com/creack/pty
