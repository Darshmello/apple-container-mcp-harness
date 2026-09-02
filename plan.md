# Plan: Apple Container MCP Harness

## What this is

A minimal MCP server exposing 3 `container` CLI operations as tools
(`list_containers`, `container_logs`, `exec_into`), plus a from-scratch
Python eval harness that measures LLM tool-calling accuracy against that
server and documents a before/after accuracy delta from iterating on tool
descriptions.

The eval harness and its methodology are the deliverable. The MCP server
is a controlled testbed, not a competitor to existing Apple-container MCP
servers (Tidesman, AppleContainerMCP, ACMS).

## Why build this

No existing accuracy baseline exists for Apple-container MCP tools
specifically. General MCP tool-use benchmarks (MCP-Atlas, MCPMark,
MCP-Bench) test breadth across many unrelated servers, not iterative
description-quality tuning on one fully-owned tool surface. This project
fills that gap: it treats tool-description wording as a variable to be
measured and improved, on hardware/software the author controls end to
end.

## Non-goals

- Not a competitor to full-featured Apple-container MCP servers — only 3
  tools, chosen for eval clarity, not coverage.
- Not a statistically robust benchmark. Single run per prompt per config,
  N=25-40 cases. The reported before/after delta is illustrative, not a
  claim of statistical significance — there is no multi-run variance /
  consistency harness (deliberately not rebuilding that kind of
  framework).
- Not adopting an existing eval framework/library. `eval/run_eval.py` is
  built from scratch against the Anthropic API directly.

## Repository layout

```
/cmd/server/          Go MCP server entrypoint
/internal/tools/       list_containers.go, logs.go, exec.go
/internal/exec/        shared validated command-execution wrapper
                        (input validation + --interactive/--auto-approve gate)
/eval/
  test_cases.yaml       prompt + expected tool/args ground truth
  run_eval.py           sends prompts through the model, scores, buckets
  results/              dated output of each eval run
/plan.md
/.claude/CLAUDE.md
```

## Tools

- `list_containers` — read-only, never gated.
- `container_logs` — read-only, never gated.
- `exec_into` — runs a command inside a running container. Gated by a
  server-level `--interactive`/`--auto-approve` flag, not full MCP
  `elicitation/create`. Gate logic lives in `/internal/exec/` alongside
  input validation. Claude Desktop runs with the gate unset (interactive,
  confirms before executing); the eval harness runs with
  `--auto-approve` set so it can run unattended.

## Eval design

- Three outcome buckets, mechanically pre-sorted by a rule (does the
  model's API response contain a `tool_use` block, or not —
  `stop_reason`/response-shape check, no ML/training, no per-user
  tuning):
  1. **pass** — tool_use present, tool + args match ground truth.
  2. **fail** — tool_use present, tool or args wrong.
  3. **clarification** — no tool_use in the response.
- Every case landing in bucket 3 must be manually read and hand-labeled
  by the author before any accuracy number is reported — at baseline and
  after each Phase 4 iteration — to confirm it's genuine
  clarification-seeking and not a silent failure (a vague non-answer)
  wearing a clarification costume. The rule-based split only pre-sorts
  candidates for that review; it is never the final source of truth for
  bucket 3.
- Test cases span five categories: exact, vague, functional-role,
  nonexistent-tool, multi-step. Each case has an explicit expected
  outcome: pass, fail, or expected-clarification.
- Before/after Phase 4 deltas must be traceable to a specific documented
  tool-description or schema change — never reported as an unexplained
  score shift.

## Phases

0. **Scaffolding** — confirm `container` CLI works manually; add
   `github.com/modelcontextprotocol/go-sdk`, verified past CVEs
   GO-2026-4569/4770/4773; hello-world tool round-trip with Claude
   Desktop.
1. **3-tool server** — implement the three tools on the validated
   executor, including the confirm-gate on `exec_into` only. Manual test
   from Claude Desktop.
2. **Test-case design** — `eval/test_cases.yaml`, 25-40 cases.
3. **Eval harness** — `eval/run_eval.py` against the Anthropic API
   directly, three tools attached, scores tool_use-present cases,
   surfaces tool_use-absent cases for manual review before computing
   final bucketed accuracy.
4. **Iteration loop** — pick the worst hand-reviewed failure bucket,
   rewrite the tool description/schema responsible, re-run, re-review
   the clarification bucket by hand again, record the delta. Repeat once
   more if time allows.
5. **Packaging** — README with methodology, accuracy table, explicit
   single-run/illustrative caveat, demo clip, and a security-handling
   paragraph covering `/internal/exec/` validation + the confirm-gate
   design.

## Verification

- `go build ./cmd/server` succeeds after cleanup and after Phase 1.
- `go test ./...` passes for the tool/exec packages.
- Manual round-trip: Claude Desktop calls each of the 3 tools against a
  real running container and gets correct structured output.
- `exec_into` refuses/gates without `--auto-approve`; the eval harness
  runs unattended with the flag set.
- `python eval/run_eval.py` produces a results file in `eval/results/`
  with per-bucket counts; tool_use-absent cases are surfaced separately
  for manual review before any accuracy number is treated as final.
