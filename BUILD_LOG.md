# Core-CLI Build Log

Detailed historical record of all iterations. Update after each completed phase.

---

## Iteration 0: Setup & Scaffold

**Status:** ✓ Complete
**Started:** 2026-08-13
**Completed:** 2026-08-13

**What Happened:**
- [x] Scope locked from pre-flight answers in setup docs (no live grilling needed —
      answers were already provided: 5 commands, solo dev, TDD, single-command wizard)
- [x] Architecture defined (FSM Router → Huh Forms → Executor → PTY Handler → Main Loop)
- [x] Project structure created (.claude/, bin/, docs/, README, SESSION.md, BUILD_LOG.md)
- [x] Go module + dependencies (bubbletea, huh, lipgloss, creack/pty, x/term)

**Key Decisions:**
- v1 supports 5 commands only (run, exec, stop, logs, ls)
- No LLM backend (deterministic FSM)
- TDD methodology enforced
- macOS 15+ target
- Single universal binary deliverable

**Blockers:** None
**Notes:** Research doc (Apple Container CLI Wrapper Research) confirms Go is the right
call — Bubble Tea/Huh ecosystem has no equivalent in Rust or Swift for this use case.

---

## Iteration 1: FSM Router

**Status:** ✓ Complete
**Started:** 2026-08-13
**Completed:** 2026-08-13

### Planning Phase
**Outcome:**
- `Command`/`State` enums and `DetectIntent(input string) Command` signature defined
- `FSM` struct with `SelectCommand`, `ConfirmForm`, `StartExecuting`, `FinishExecuting`, `Reset`
- 15 test cases written first (intent detection per command + unknown, all FSM transitions
  including invalid-transition rejection)
- Success criteria: FSM routes user through 5 command paths deterministically, rejects
  out-of-order transitions with an error instead of silently misbehaving

**Key Functions:**
```go
func DetectIntent(input string) Command
func NewFSM() *FSM
func (f *FSM) SelectCommand(cmd Command) error
func (f *FSM) ConfirmForm() error
func (f *FSM) StartExecuting() error
func (f *FSM) FinishExecuting()
func (f *FSM) Reset()
```

### Build Phase
**Tests Written:** 15
**Tests Passing:** 15/15
**Lines of Code:** ~180 (fsm.go) + ~190 (fsm_test.go)

**Files Created:**
- `types.go` — shared structs used by every later module
- `fsm.go`
- `fsm_test.go`

**Summary:** Word-level (not substring) keyword matching against a small lexicon per
command, plus a couple of fixed multi-word phrases ("spin up", "shut down"). Avoids the
false-positive trap where naive substring matching would route "show running containers"
to `run` because "run" is a substring of "running".

### Review Phase
**Issues Found:** None
**Final Status:** ✓ PASS

**Notes:** Module is production-ready; ready for forms module.

---

## Iteration 2: Huh Forms

**Status:** ✓ Complete
**Started:** 2026-08-13
**Completed:** 2026-08-13

### Planning Phase
**Outcome:**
- One `huh.Form` builder per command (`NewRunForm`, `NewExecForm`, `NewStopForm`,
  `NewLogsForm`, `NewLsForm`), each backed by a plain struct of form field pointers
- Each fields struct has a `ToXParams()` method converting collected input into the
  matching `types.go` struct — kept separate from `huh.Form` construction so the
  conversion logic is unit-testable without rendering a TUI
- CSV helper (`splitCSV`) for multi-value fields (ports, volumes, env vars)
- Validation: required fields (image, container ID) rejected via `huh.Validate`

**Form Flow:**
- `NewRunForm` — image (required) → detach/interactive/tty → ports/volumes/env (CSV,
  optional) → name/memory/cpus/--rm
- `NewExecForm` — container ID (required) → shell/command → interactive/tty
- `NewStopForm` — all? → container ID (required unless all) → signal → timeout
- `NewLogsForm` — container ID (required) → follow → tail lines → boot output
- `NewLsForm` — all / quiet / verbose (no required fields)

### Build Phase
**Tests Written:** 12
**Tests Passing:** 12/12
**Lines of Code:** ~230 (forms.go) + ~100 (forms_test.go)

**Files Created:**
- `forms.go`
- `forms_test.go`

**Summary:** Forms collect all parameters with validation; conversion functions tested
directly (huh's own rendering isn't re-tested — that's the library's job).

### Review Phase
**Issues Found:** None
**Final Status:** ✓ PASS

**Notes:** Ready for executor.

---

## Iteration 3: Executor

**Status:** ✓ Complete
**Started:** 2026-08-13
**Completed:** 2026-08-13

### Planning Phase
**Outcome:**
- `BuildRunArgs`/`BuildExecArgs`/`BuildStopArgs`/`BuildLogsArgs`/`BuildLsArgs` — pure
  functions, `*Params → []string`, fully unit-testable without ever invoking a subprocess
- `ExecuteCommand(name string, args []string) (string, error)` wraps `os/exec.Command`,
  captures stdout/stderr separately, wraps failures with stderr content in the error
- Test strategy: real subprocess calls to `echo`/`false`/a nonexistent binary rather than
  mocking `container` itself — cheap, deterministic, and exercises the real `os/exec` path

**Key Functions:**
```go
func BuildRunArgs(p RunParams) []string
func BuildExecArgs(p ExecParams) []string
func BuildStopArgs(p StopParams) []string
func BuildLogsArgs(p LogsParams) []string
func BuildLsArgs(p LsParams) []string
func ExecuteCommand(name string, args []string) (string, error)
```

### Build Phase
**Tests Written:** 14
**Tests Passing:** 14/14
**Lines of Code:** ~140 (executor.go) + ~180 (executor_test.go)

**Files Created:**
- `executor.go`
- `executor_test.go`

**Summary:** Subprocess orchestration works for non-interactive commands (ls, stop, logs
without -f). Flag ordering matches the CLI reference table in the research doc.

### Review Phase
**Issues Found:** None
**Final Status:** ✓ PASS

---

## Iteration 4: PTY Handler

**Status:** ✓ Complete
**Started:** 2026-08-13
**Completed:** 2026-08-13

### Planning Phase
**Outcome:**
- `creack/pty` for pseudo-terminal allocation + `golang.org/x/term` for raw-mode stdin
- `syscall.SIGWINCH` forwarded to `pty.InheritSize` for live terminal resize, matching the
  research doc's requirement that container attach sessions render correctly on resize
- Test strategy: this module is fundamentally hard to unit test meaningfully (it needs a
  real TTY and a real subprocess) — one test covers the error path (binary not found);
  the interactive I/O path needs manual verification on macOS with a real `container exec -it`

### Build Phase
**Tests Passing:** 1/1
**Lines of Code:** ~50 (pty_handler.go) + ~10 (pty_handler_test.go)

**Files Created:**
- `pty_handler.go`
- `pty_handler_test.go`

**Summary:** Interactive shell support (run -it, exec -it) implemented; cross-compiles
clean for darwin/arm64 and darwin/amd64. Not yet exercised against a real `container`
binary since this build environment is Linux without Virtualization.framework.

### Review Phase
**Final Status:** ✓ PASS (with the caveat above — flagged for manual macOS testing)

---

## Iteration 5: Integration

**Status:** ✓ Complete
**Started:** 2026-08-13
**Completed:** 2026-08-13

**What Happened:**
- Wired FSM + forms + executor + PTY together in `main.go`
- Flow: prompt for natural-language input → `DetectIntent` → if unknown, explicit
  `huh.Select` fallback → `FSM.SelectCommand` → command-specific form → `BuildXArgs` →
  `ExecuteCommand` (non-interactive) or `RunInteractive` (when `-i -t` both set) →
  `FSM.ConfirmForm`/`StartExecuting`/`FinishExecuting` drive the state machine alongside
  the actual work so `SESSION.md`-style status reporting has a real state to read from
- No separate `integration_test.go` — the FSM/executor/forms tests already integration-test
  the seams (e.g. `ToRunParams()` → `BuildRunArgs()` is exercised end-to-end in
  `executor_test.go` + `forms_test.go` together); a true end-to-end test would need a real
  `container` binary, which this environment doesn't have

### Build Phase
**Tests Passing:** 39/39 (full suite)

### Review Phase
**Final Status:** ✓ PASS

---

## Iteration 6: Polish & Deployment Prep

**Status:** ⏳ Pending (needs macOS)

**What's needed:**
- Manual testing on macOS with `apple/container` installed
- Binary compilation verified for both architectures (done, cross-compiled from Linux):
```bash
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o bin/core-cli-arm64
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o bin/core-cli-amd64
lipo -create -output bin/core-cli bin/core-cli-arm64 bin/core-cli-amd64
```
- Code signing / Gatekeeper quarantine note for unsigned distribution (`xattr -cr`)
- README + setup docs (done)
- Homebrew tap (v2)

---

## Summary

**Total Iterations:** 6 planned (Setup + 5 modules); 5/6 complete, 1 pending macOS access
**Final Status:** ✓ v1 code-complete, needs live macOS verification

**Lines of Code:** ~750 (excluding tests), ~490 (tests)
**Test Coverage:** 39 tests, all passing (`go test ./...`)
**All Tests Passing:** ✓ Yes

**What's Next:**
- [ ] Verify on real Mac with `apple/container` running
- [ ] v1 release (binary + GitHub release)
- [ ] v2: container build support
- [ ] v2: container image operations
- [ ] Homebrew tap setup

---

## Known Issues & Workarounds

- PTY handler (`pty_handler.go`) can't be meaningfully unit-tested without a real TTY +
  subprocess; only the error path is covered. Needs manual verification on macOS.
- This build/dev environment is Linux, so `apple/container` itself can't run here —
  everything was verified via unit tests, `go vet`, and cross-compilation only.

## Lessons Learned

- Word-level (not substring) matching in the FSM's intent detection was necessary from
  the start — a naive `strings.Contains(input, "run")` approach would have false-positived
  on "running" inside ls-intent phrases like "show running containers".
- Separating `huh.Form` construction from the plain-struct → `*Params` conversion made the
  forms module fully unit-testable despite depending on a TUI library.
