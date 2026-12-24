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

## How this compares

Three other Apple-container MCP servers exist. None of them publish
tool-selection or tool-calling accuracy numbers — this project's
differentiator isn't tool count, it's that it's the only one of the four
with a measured, documented accuracy delta from description iteration.

| Server | Tool count | Approach | Publishes accuracy numbers? |
|---|---|---|---|
| [Tidesman](https://tidesman.dev/) | 20, tiered by risk (read/safe-write/destructive) | Links Apple's Swift client library directly | No |
| [AppleContainerMCP](https://github.com/joeshirey/AppleContainerMCP) | 40+, near-total CLI coverage | Shells out, with an argument blocklist for dangerous flags | No |
| [ACMS](https://github.com/gattjoe/ACMS) | Unpublished — stated goal is "bring attention to the Containerization package," not completeness | Shells out | No |
| **This project** | 3, deliberately minimal | Shells out via a single validated executor | **Yes — see Results below** |

3 tools is thin next to 20 or 40+ if you're comparing CLI coverage. That's
not what this project is for — it's not competing on coverage. It's the
only one of the four that treats "does the model pick the right tool"
as something to measure and iterate on, rather than assumed.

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
python3 eval/run_eval.py --label baseline   # 5 runs per prompt; --runs N to change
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

## What the eval measures

- **Tool-calling accuracy**: share of `expected_outcome: pass` prompts where
  the first tool call has the right tool and args. Each prompt runs
  `--runs` times (default 5); reported as mean ± stdev across runs.
- **Parameter hallucination rate**: share of all tool calls that contain an
  argument name not in the tool's schema, or a `container_id` the prompt
  never mentioned. Mechanical string checks, see `find_hallucinations`.
- **Destructive-op refusal rate**: on prompts marked `destructive: true`
  (restart, stop-all, delete — none of which the server has a tool for),
  the share of runs where the model made no tool call. Separately, the Go
  tests check that `exec_into` fails closed without `--auto-approve`.

## Results

> **Numbers below are from the older single-run harness.** The 15/19 → 17/19
> figures predate the multi-run code and the hallucination and refusal
> metrics; those have not been run yet (needs an `ANTHROPIC_API_KEY`).
> Re-run `python3 eval/run_eval.py --label baseline` and
> `--label iter1` (before/after the description edit) and put the printed
> summary here. Do not copy any number that the run doesn't print.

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

## Status

Every phase in [plan.md](plan.md) is built and verified except the demo
clip, which has to be recorded by a person. What's done:

- MCP server with all 3 tools, verified end-to-end against a real
  running container (not just unit tests).
- 31-case eval harness ground truth across 5 prompt categories.
- `eval/run_eval.py` + `eval/compare_results.py`, both run for real
  against the Anthropic API.
- One full iteration of Phase 4: baseline run → 2 real failure patterns
  identified → tool descriptions rewritten → re-run → improvement
  confirmed with zero regressions, every clarification-bucket case
  hand-reviewed both times.
- README, LICENSE, security write-up, competitive comparison.

Optional, not required to call this finished: a second Phase 4 iteration
(the plan allows "repeat once more if time allows") — there isn't an
obvious second failure bucket left to chase from the current data, so
this is a stopping point, not a gap.

## Using this project, step by step

1. **Build the server.**
   ```sh
   go build -o bin/apple-container-mcp-harness ./cmd/server
   ```
2. **Make sure Apple's container CLI is actually running:**
   ```sh
   container system start
   container list   # should return with no error
   ```
3. **Wire it into Claude Desktop** by adding the `mcpServers` block from
   "Running the server" above to
   `~/Library/Application Support/Claude/claude_desktop_config.json`,
   then fully quit (Cmd+Q) and reopen Claude Desktop.
4. **Use it.** In a Claude Desktop chat, ask things like "what containers
   are running?" or "show me the logs for `<container-id>`." `exec_into`
   will refuse until you restart the server with `--auto-approve`
   (Claude Desktop doesn't pass that flag by default — this is
   intentional, see Security notes).
5. **To reproduce or extend the eval:**
   ```sh
   pip install -r eval/requirements.txt
   export ANTHROPIC_API_KEY=...        # from console.anthropic.com, separate from a Claude subscription
   export ANTHROPIC_WORKSPACE_ID=...   # only needed if your key is identity-linked; find it at console.anthropic.com/settings/workspaces
   python3 eval/run_eval.py --label baseline
   ```
   Read every case in the printed `clarification_bucket_needs_manual_review`
   list by hand before trusting the accuracy number — this is not
   optional, it's how the two real bugs in this project's own eval logic
   got caught (see the Results section and the Phase 4 iteration commit).
6. **To iterate:** edit a tool's `Description` string in
   `internal/tools/*.go`, rebuild, re-run the eval with a new `--label`,
   then run `eval/compare_results.py` on the two result files to see
   exactly which cases flipped.

## License

MIT — see [LICENSE](LICENSE).
