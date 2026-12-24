# apple-container-mcp-harness

## Project overview

A minimal MCP server exposing 3 Apple `container` CLI operations as tools,
plus a from-scratch Python eval harness measuring LLM tool-calling
accuracy against that server, with a documented before/after accuracy
delta from iterating on tool descriptions.

The eval harness and its methodology are the deliverable. The MCP server
is a controlled testbed, not a competitor to existing full-featured
Apple-container MCP servers.

Full plan, phases, and settled design decisions: see `plan.md`.

**Repo:** github.com/Darshmello/apple-container-mcp-harness
**Language:** Go (server) + Python (eval harness)
**License:** MIT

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
```

## Key decisions

- Three tools only: `list_containers`, `container_logs` (read-only,
  never gated), `exec_into` (gated).
- Confirm-gate on `exec_into` is a simple server-level
  `--interactive`/`--auto-approve` flag, not full MCP
  `elicitation/create`. Lives in `/internal/exec/` next to input
  validation. Claude Desktop leaves it unset by default; the eval
  harness sets `--auto-approve` to run unattended.
- Eval harness is built from scratch against the `anthropic` Python SDK
  directly — no existing eval framework adopted.
- Eval runs each prompt `--runs` times (default 5), N=31 cases, and
  reports mean ± stdev plus hallucination and destructive-refusal rates.
  Still a small illustrative eval, not a statistically robust benchmark.
- Third eval bucket ("clarification") is mechanically pre-sorted by
  whether the API response contains a `tool_use` block, then every case
  in that bucket is manually read and hand-labeled before any accuracy
  number is reported — at baseline and after each iteration — to catch
  silent failures masquerading as clarification requests.

## Testing strategy

- Go: standard `testing` package, one `*_test.go` per package, test
  names `TestFunctionName_CaseDescription`, run with `go test ./...`.
- Eval harness correctness is verified by inspection of
  `eval/results/` output, not unit tests — it is a measurement script,
  not production code.

## References

- Apple Container docs: https://github.com/apple/container
- MCP Go SDK: https://github.com/modelcontextprotocol/go-sdk
