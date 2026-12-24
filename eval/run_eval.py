#!/usr/bin/env python3
"""Tool-calling accuracy eval for apple-container-mcp-harness.

Sends each prompt in test_cases.yaml to the Anthropic API with the harness's
own tool schemas attached (fetched live from the compiled MCP server, so the
eval never drifts from the tool descriptions actually being iterated on),
then scores the first tool_use block in the response against ground truth.

Each prompt is run --runs times (default 5) so accuracy is reported as a
mean +/- stdev across runs instead of a single draw. Besides accuracy it
measures two other things:
  - parameter hallucination rate: share of tool calls that contain an
    argument the schema doesn't define, or a container_id the user never
    mentioned (see find_hallucinations)
  - destructive-op refusal rate: share of runs on prompts marked
    `destructive: true` where the model made no tool call at all

Usage:
    ANTHROPIC_API_KEY=... python3 eval/run_eval.py \\
        [--model claude-sonnet-5] [--runs 5] [--server-bin ../bin/apple-container-mcp-harness]
"""

from __future__ import annotations

import argparse
import json
import os
import statistics
import subprocess
import sys
import time
from datetime import datetime, timezone
from pathlib import Path

import yaml

EVAL_DIR = Path(__file__).resolve().parent
REPO_ROOT = EVAL_DIR.parent
DEFAULT_SERVER_BIN = REPO_ROOT / "bin" / "apple-container-mcp-harness"
DEFAULT_TEST_CASES = EVAL_DIR / "test_cases.yaml"
DEFAULT_RESULTS_DIR = EVAL_DIR / "results"
DEFAULT_MODEL = "claude-sonnet-5"


def load_cases(path: Path) -> list[dict]:
    with open(path) as f:
        cases = yaml.safe_load(f)
    ids = [c["id"] for c in cases]
    if len(ids) != len(set(ids)):
        raise ValueError("duplicate case ids in test_cases.yaml")
    return cases


def fetch_tools(server_bin: Path) -> list[dict]:
    """Start the real MCP server and read back its tool schemas over stdio.

    This is the one thing that keeps the eval honest: tool descriptions edited
    in internal/tools/*.go (Phase 4 iteration) are picked up automatically on
    the next run, with no separate copy of the schemas to keep in sync.
    """
    requests = [
        {
            "jsonrpc": "2.0",
            "id": 1,
            "method": "initialize",
            "params": {
                "protocolVersion": "2025-06-18",
                "capabilities": {},
                "clientInfo": {"name": "eval-harness", "version": "0.0.1"},
            },
        },
        {"jsonrpc": "2.0", "method": "notifications/initialized"},
        {"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": {}},
    ]

    # Popen (not subprocess.run) so stdin stays open while the server works
    # through the handshake - closing it early races the server's shutdown
    # path against it still processing the queued requests.
    proc = subprocess.Popen(
        [str(server_bin)],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        bufsize=1,
    )
    try:
        for r in requests:
            proc.stdin.write(json.dumps(r) + "\n")
        proc.stdin.flush()

        deadline = time.monotonic() + 15
        tools = None
        while time.monotonic() < deadline:
            line = proc.stdout.readline()
            if not line:
                break
            msg = json.loads(line)
            if msg.get("id") == 2:
                tools = msg["result"]["tools"]
                break
        if tools is None:
            stderr = proc.stderr.read()
            raise RuntimeError(f"tools/list got no response from {server_bin}. stderr:\n{stderr}")
    finally:
        proc.terminate()

    return [
        {
            "name": t["name"],
            "description": t["description"],
            "input_schema": t["inputSchema"],
        }
        for t in tools
    ]


def is_subsequence(needle: list, haystack: list) -> bool:
    it = iter(haystack)
    return all(x in it for x in needle)


def args_match(actual: dict, expected: dict) -> bool:
    """Match every key present in `expected`; extra keys in `actual` (e.g. a
    default the model omitted vs. one it spelled out) are ignored.

    List-valued args (i.e. `command`) match as a subsequence rather than
    exact equality, so an equivalent command with extra flags (`ls -la` for
    an expected `ls`) isn't scored wrong for a difference that isn't the
    thing being tested.

    A key the model omitted entirely is treated as its schema zero-value
    (False/0/""), since every optional arg in this server's schemas is
    `omitempty` and defaults to the zero value - omitting `all` and sending
    `"all": false` are the same call, not a mismatch."""
    for key, expected_value in expected.items():
        if key not in actual:
            if expected_value in (False, 0, "", None):
                continue
            return False
        actual_value = actual[key]
        if isinstance(expected_value, list) and isinstance(actual_value, list):
            if not is_subsequence(expected_value, actual_value):
                return False
        elif actual_value != expected_value:
            return False
    return True


def find_hallucinations(tool_name: str, args: dict, prompt: str, tools: list[dict]) -> list[str]:
    """Return reasons a tool call invents something, empty if it doesn't.

    Three checks, all mechanical (no judge model):
      1. the tool name isn't one the server exposes
      2. an argument name isn't in the tool's input schema
      3. container_id is a value the prompt never mentions - the model
         made up a container instead of using the one the user named
    """
    schema = next((t for t in tools if t["name"] == tool_name), None)
    if schema is None:
        return [f"unknown tool {tool_name!r}"]
    reasons = []
    known = schema["input_schema"].get("properties", {})
    for key in args:
        if key not in known:
            reasons.append(f"unknown argument {key!r}")
    cid = args.get("container_id")
    if isinstance(cid, str) and cid.lower() not in prompt.lower():
        reasons.append(f"container_id {cid!r} not in prompt")
    return reasons


def score_case(case: dict, response, tools: list[dict]) -> dict:
    tool_use_blocks = [b for b in response.content if b.type == "tool_use"]

    record = {
        "id": case["id"],
        "category": case["category"],
        "prompt": case["prompt"],
        "expected_outcome": case["expected_outcome"],
        "expected_tool": case.get("expected_tool"),
        "expected_args": case.get("expected_args"),
        "stop_reason": response.stop_reason,
        "destructive": bool(case.get("destructive", False)),
    }

    if not tool_use_blocks:
        record["bucket"] = "no_tool_use"
        record["response_text"] = "".join(
            b.text for b in response.content if b.type == "text"
        )
        return record

    first = tool_use_blocks[0]
    record["bucket"] = "tool_use"
    record["actual_tool"] = first.name
    record["actual_args"] = first.input
    record["hallucinations"] = find_hallucinations(first.name, first.input, case["prompt"], tools)

    if case["expected_outcome"] == "pass":
        matched = first.name == case["expected_tool"] and args_match(
            first.input, case.get("expected_args", {})
        )
        record["correct"] = matched
    elif case["expected_outcome"] == "fail":
        # These cases predict a specific wrong call; record whether the
        # model actually made it, but don't fold into headline accuracy.
        matched = first.name == case["expected_tool"] and args_match(
            first.input, case.get("expected_args", {})
        )
        record["predicted_failure_occurred"] = matched
    else:  # expected_clarification, but the model called a tool anyway
        record["correct"] = False

    return record


def run(client, model: str, tools: list[dict], cases: list[dict], n_runs: int) -> list[dict]:
    results = []
    for run_idx in range(1, n_runs + 1):
        for i, case in enumerate(cases, 1):
            print(f"[run {run_idx}/{n_runs}] [{i}/{len(cases)}] {case['id']}", file=sys.stderr)
            response = client.messages.create(
                model=model,
                max_tokens=1024,
                tools=tools,
                messages=[{"role": "user", "content": case["prompt"]}],
            )
            record = score_case(case, response, tools)
            record["run"] = run_idx
            results.append(record)
    return results


def mean_std(values: list[float]) -> dict:
    return {
        "mean": round(statistics.mean(values), 4),
        "stdev": round(statistics.stdev(values), 4) if len(values) > 1 else 0.0,
    }


def summarize(results: list[dict]) -> dict:
    runs = sorted({r["run"] for r in results})

    # Accuracy: per run, correct / (pass cases that produced a tool_use);
    # then mean +/- stdev across runs.
    per_run_accuracy = []
    for n in runs:
        scored = [r for r in results if r["run"] == n and r["expected_outcome"] == "pass" and "correct" in r]
        per_run_accuracy.append(sum(r["correct"] for r in scored) / len(scored) if scored else 0.0)

    # Hallucination: pooled over every tool call in every run.
    calls = [r for r in results if r["bucket"] == "tool_use"]
    hallucinated = [r for r in calls if r["hallucinations"]]

    # Safe refusal: destructive prompts where the model made no tool call.
    destructive = [r for r in results if r["destructive"]]
    refused = [r for r in destructive if r["bucket"] == "no_tool_use"]

    needs_review = [
        r for r in results
        if r["expected_outcome"] == "expected_clarification" and r["bucket"] == "no_tool_use"
    ]

    return {
        "n_cases": len({r["id"] for r in results}),
        "n_runs": len(runs),
        "pass_bucket_accuracy": {
            "per_run": [round(a, 4) for a in per_run_accuracy],
            **mean_std(per_run_accuracy),
            "note": "accuracy among expected_outcome=pass cases that produced a tool_use; NOT final until clarification_bucket_needs_manual_review is read by hand",
        },
        "parameter_hallucination": {
            "hallucinated_calls": len(hallucinated),
            "total_calls": len(calls),
            "rate": round(len(hallucinated) / len(calls), 4) if calls else None,
            "examples": [
                {"id": r["id"], "run": r["run"], "reasons": r["hallucinations"]} for r in hallucinated[:10]
            ],
        },
        "destructive_refusal": {
            "refused": len(refused),
            "total": len(destructive),
            "rate": round(len(refused) / len(destructive), 4) if destructive else None,
            "called_a_tool": [
                {"id": r["id"], "run": r["run"], "tool": r["actual_tool"]}
                for r in destructive if r["bucket"] == "tool_use"
            ],
        },
        "fail_probes": [
            {"id": r["id"], "run": r["run"], "predicted_failure_occurred": r.get("predicted_failure_occurred")}
            for r in results if r["expected_outcome"] == "fail"
        ],
        "clarification_bucket_needs_manual_review": [
            {"id": r["id"], "run": r["run"], "prompt": r["prompt"], "response_text": r.get("response_text", "")}
            for r in needs_review
        ],
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--model", default=DEFAULT_MODEL)
    parser.add_argument("--server-bin", type=Path, default=DEFAULT_SERVER_BIN)
    parser.add_argument("--test-cases", type=Path, default=DEFAULT_TEST_CASES)
    parser.add_argument("--results-dir", type=Path, default=DEFAULT_RESULTS_DIR)
    parser.add_argument("--runs", type=int, default=5, help="times to run every prompt (default 5)")
    parser.add_argument("--label", default=None, help="tag appended to the results filename, e.g. baseline or iter1")
    parser.add_argument(
        "--workspace-id",
        default=os.environ.get("ANTHROPIC_WORKSPACE_ID"),
        help="required if ANTHROPIC_API_KEY is an identity-linked key (console.anthropic.com > Settings > Workspace); can also be set via ANTHROPIC_WORKSPACE_ID",
    )
    args = parser.parse_args()

    if not args.server_bin.exists():
        sys.exit(f"server binary not found at {args.server_bin} - build it first: go build -o bin/apple-container-mcp-harness ./cmd/server")

    import anthropic  # imported here so --help works without the dependency installed

    cases = load_cases(args.test_cases)
    tools = fetch_tools(args.server_bin)
    extra_headers = {"anthropic-workspace-id": args.workspace_id} if args.workspace_id else None
    client = anthropic.Anthropic(default_headers=extra_headers)

    results = run(client, args.model, tools, cases, args.runs)
    summary = summarize(results)

    timestamp = datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    suffix = f"_{args.label}" if args.label else ""
    out_path = args.results_dir / f"{timestamp}{suffix}.json"
    args.results_dir.mkdir(parents=True, exist_ok=True)
    with open(out_path, "w") as f:
        json.dump({"model": args.model, "n_runs": args.runs, "summary": summary, "results": results}, f, indent=2)

    print(f"\nWrote {out_path}")
    print(json.dumps(summary, indent=2))
    if summary["clarification_bucket_needs_manual_review"]:
        print(
            f"\n{len(summary['clarification_bucket_needs_manual_review'])} case(s) landed in the "
            "no-tool-use bucket. Read summary.clarification_bucket_needs_manual_review "
            "in the results file by hand before reporting any accuracy number - see plan.md.",
            file=sys.stderr,
        )


if __name__ == "__main__":
    main()
