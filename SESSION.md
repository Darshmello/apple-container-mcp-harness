# Core-CLI Build Session

## Current Status
- **Phase:** v1 Complete (initial build)
- **Current Iteration:** All 5 modules built + integrated
- **Context Usage:** n/a (single continuous agent session)
- **Last Update:** 2026-08-13
- **Next Action:** Manual testing on a real Mac with `container` CLI installed; then /deployer polish pass

## V1 Scope (Locked)
✓ Confirmed via pre-flight answers in setup docs
- Supports 5 commands: run, exec, stop, logs, ls
- Deterministic FSM routing (no LLM)
- TDD methodology
- Target: Working + testable binary

## Completed Iterations
- [x] Iteration 0: Setup + Scaffold
- [x] Iteration 1: FSM Router (15 tests passing)
- [x] Iteration 2: Huh Forms (12 tests passing)
- [x] Iteration 3: Executor (14 tests passing)
- [x] Iteration 4: PTY Handler (1 test passing; real PTY behavior needs macOS to verify)
- [x] Iteration 5: Integration (main.go wires FSM → Forms → Executor/PTY)
- [ ] Iteration 6: /deployer final checks (manual macOS test, code signing/Gatekeeper notes)

## Latest Iteration Details
**Iteration:** Full v1 build
**Status:** Complete — all modules implemented and integrated
**Tests:** 39/39 passing (`go test ./...`)
**Code Lines:** ~750 across 6 non-test files
**Blockers:** None

### What Just Happened
Built all 5 modules in one continuous session (setup docs' pre-flight answers were
already locked, so grilling was skipped and the build proceeded straight through):

- `types.go` — shared structs (Command, State, *Params, WizardParams)
- `fsm.go` + `fsm_test.go` — word-level intent detection (prefix-tree-style keyword
  matching, not substring matching, to avoid false positives like "run" inside "running")
  and a strict FSM with rejected invalid transitions
- `executor.go` + `executor_test.go` — pure `BuildXArgs` functions (fully unit-testable,
  no subprocess needed) plus `ExecuteCommand` for non-interactive subprocess calls
- `pty_handler.go` + `pty_handler_test.go` — `RunInteractive` using `creack/pty` +
  `golang.org/x/term` raw mode + SIGWINCH resize forwarding
- `forms.go` + `forms_test.go` — `huh.Form` per command, with pure conversion functions
  (`ToRunParams` etc.) tested independently of the TUI rendering
- `main.go` — wires it all: prompt → `DetectIntent` → `FSM.SelectCommand` → form →
  `BuildXArgs` → `ExecuteCommand` or `RunInteractive` depending on `-i -t`

Verified: `go vet ./...` clean, `go test ./...` 39/39 pass, `go build -o bin/core-cli .`
succeeds, and both `GOOS=darwin GOARCH=arm64` and `GOOS=darwin GOARCH=amd64` cross-compile
cleanly from this Linux build environment (no cgo needed).

### Next Steps
1. Test the actual binary on a Mac with `apple/container` installed — this environment
   can't run `container` itself (Linux, no Virtualization.framework), so `run`/`exec`
   interactive flows are only verified by unit tests + cross-compilation, not live runs.
2. `lipo -create -output bin/core-cli bin/core-cli-arm64 bin/core-cli-amd64` for the
   universal binary.
3. Consider `/codex-reviewer` pass on `pty_handler.go` (hardest module to unit test).
4. `/deployer`: code signing / Gatekeeper quarantine instructions, Homebrew tap (v2).

---

## Key Decisions Made
- Language: Go (Bubble Tea + Huh framework)
- Routing: FSM + Prefix Trees, deterministic
- Subprocess: Shell out to `container` CLI (not Swift API)
- Distribution: Single universal binary, Homebrew tap
- macOS: Target macOS 15+ (Sequoia); defer macOS 26 features to v2
- Remote: Managed from phone via Claude.ai app + Mac Claude Code CLI

## Architecture Modules (From /deep-think)
1. FSM Router — State machine for wizard flow (`fsm.go`)
2. Huh Forms — Parameter collection UI (`forms.go`)
3. Executor — Subprocess orchestration (`executor.go`)
4. PTY Handler — Interactive shell support (`pty_handler.go`)
5. Main Loop — Entry point + bootstrap (`main.go`)

---

## Phone-Friendly Status Check

```
Core-CLI v1 Build Status
━━━━━━━━━━━━━━━━━━━━━━━━━━━
Phase:       v1 Complete (needs Mac testing)
Iteration:   5/6 (deployer polish pending)
Context:     n/a
Tests:       39/39 passing
Status:      On track

Latest:      All modules built + integrated, binary compiles for arm64+amd64
Next:        Test on real Mac with apple/container installed
━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

---

## Context Management Log

| Timestamp | Context % | Action Taken | Notes |
|-----------|-----------|--------------|-------|
| 2026-08-13 | — | Workflow started | Initial setup |
| 2026-08-13 | — | Full v1 built in one pass | No compaction needed |

---

## Important Links
- Repository: https://github.com/Darshmello/Core-CLI.git
- Apple Container Docs: https://github.com/apple/container
- Build Log: `BUILD_LOG.md`
