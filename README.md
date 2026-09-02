# apple-container-mcp-harness

A minimal MCP server exposing 3 [Apple `container`](https://github.com/apple/container)
CLI operations as tools, plus a from-scratch Python eval harness that
measures LLM tool-calling accuracy against it — with a documented
before/after accuracy delta from iterating on tool descriptions.

**The eval harness and its methodology are the deliverable.** The MCP
server is a controlled testbed, not a competitor to existing full-featured
Apple-container MCP servers (Tidesman, AppleContainerMCP, ACMS) — see
[plan.md](plan.md) for the full rationale, non-goals, and phase breakdown.

## Why this exists

No existing accuracy baseline exists for Apple-container MCP tools
specifically. General MCP tool-use benchmarks (MCP-Atlas, MCPMark,
MCP-Bench) test breadth across many unrelated servers, not iterative
description-quality tuning on one fully-owned tool surface. This project
treats tool-description wording as a variable to measure and improve, on
a small tool surface the author controls end to end.

## The tools

| Tool | Read-only? | Description |
|---|---|---|
| `list_containers` | yes | List containers (running, or `--all` for stopped too) |
| `container_logs` | yes | Fetch a container's logs, optionally tailed or the boot log |
| `exec_into` | no | Run a command inside a running container |

`exec_into` is the only mutating tool. It's gated behind a server-level
`--auto-approve` flag (not full MCP `elicitation/create` — see
`internal/exec/exec.go`): without the flag, the server refuses the call
outright. Claude Desktop runs unset by default (interactive); the eval
harness sets `--auto-approve` so it can run unattended.

## Running the server

```sh
go build -o bin/apple-container-mcp-harness ./cmd/server
./bin/apple-container-mcp-harness            # interactive: exec_into refused
./bin/apple-container-mcp-harness --auto-approve   # exec_into allowed
```

Point Claude Desktop at it by adding to
`~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "apple-container-harness": {
      "command": "/absolute/path/to/bin/apple-container-mcp-harness"
    }
  }
}
```

## Running the eval

```sh
pip install -r eval/requirements.txt
export ANTHROPIC_API_KEY=...
python3 eval/run_eval.py --label baseline
```

This fetches the server's live tool schemas (`initialize` → `tools/list`
over stdio) and sends each prompt in `eval/test_cases.yaml` to the model
with those tools attached, scoring the first `tool_use` block against
ground truth. Results land in `eval/results/<timestamp>_baseline.json`.

**Every case that lands in the "no tool_use" bucket must be read and
hand-labeled before any accuracy number is treated as final** — the
rule-based split (does the response contain a `tool_use` block or not)
only pre-sorts candidates for that review; it does not itself decide
whether a response was a genuine clarification request or a silent
failure. See `summary.clarification_bucket_needs_manual_review` in the
results file.

After editing a tool description (`internal/tools/*.go`) and rebuilding,
re-run with a new `--label` and diff the two runs:

```sh
python3 eval/compare_results.py eval/results/<baseline>.json eval/results/<iter1>.json
```

## Results

Model: `claude-sonnet-5`. Single run per prompt per config, N=31 cases —
this is an illustrative delta, not a statistically robust benchmark (no
multi-run variance harness; see plan.md's non-goals). Every case that
landed in the no-tool-use bucket was hand-read before being counted; all
of them were genuine clarification (naming the missing capability), not
silent failures.

| Config | Pass-bucket accuracy | Change |
|---|---|---|
| Baseline | 15/19 (79%) | — |
| After iteration 1 | 17/19 (89%) | +2 cases, 0 regressions |

**Iteration 1 change:** `container_logs` and `exec_into` descriptions
were rewritten to say they should be called directly on a named
container without first calling `list_containers` to verify it exists;
`list_containers`'s description was rewritten to say it should not be
used as a fallback for requests with no matching tool (restart, build,
delete, create, copy). This fixed the two real Phase 4 findings:

- The model was defaulting to `list_containers` even when given an
  explicit container name and a clear action to take on it
  (`functional-role-01`, `functional-role-05`).
- The model was calling `list_containers` as a consolation action for
  requests this server has no tool for at all, instead of saying so
  (`nonexistent-01` restart, `nonexistent-03` stop-all,
  `nonexistent-06` stats) — all three now correctly decline and name
  the missing capability.

No regressions: every case correct at baseline stayed correct after the
edit.

## Security notes

All `container` CLI invocations route through the single `Executor` in
`internal/exec/exec.go`:

- Commands run via `exec.CommandContext` directly — never through a
  shell — so there's no shell-metacharacter injection surface.
- Container IDs are validated against `^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`
  before being passed to the CLI, which also blocks a value like `--rm`
  from being interpreted as a flag instead of a positional argument.
- The one mutating tool, `exec_into`, always calls `RequireApproval`
  first, which fails closed unless the server was started with
  `--auto-approve`.

## License

MIT — see [LICENSE](LICENSE).
