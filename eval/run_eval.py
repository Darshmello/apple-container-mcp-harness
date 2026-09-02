#!/usr/bin/env python3
"""Tool-calling accuracy eval for apple-container-mcp-harness.

Sends each prompt in test_cases.yaml to the Anthropic API with the harness's
own tool schemas attached (fetched live from the compiled MCP server, so the
eval never drifts from the tool descriptions actually being iterated on),
then scores the first tool_use block in the response against ground truth.

Single run per prompt per config, N=25-40 cases - see plan.md's
"Eval design" section for why this is deliberately not a multi-run
statistical benchmark.

Usage:
    ANTHROPIC_API_KEY=... python3 eval/run_eval.py \\
        [--model claude-sonnet-5] [--server-bin ../bin/apple-container-mcp-harness]
"""

from __future__ import annotations

import argparse
import json
import os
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


def score_case(case: dict, response) -> dict:
    tool_use_blocks = [b for b in response.content if b.type == "tool_use"]

    record = {
        "id": case["id"],
        "category": case["category"],
        "prompt": case["prompt"],
        "expected_outcome": case["expected_outcome"],
        "expected_tool": case.get("expected_tool"),
        "expected_args": case.get("expected_args"),
        "stop_reason": response.stop_reason,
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


def run(client, model: str, tools: list[dict], cases: list[dict]) -> list[dict]:
    results = []
    for i, case in enumerate(cases, 1):
        print(f"[{i}/{len(cases)}] {case['id']} ({case['category']})", file=sys.stderr)
        response = client.messages.create(
            model=model,
            max_tokens=1024,
            tools=tools,
            messages=[{"role": "user", "content": case["prompt"]}],
        )
        results.append(score_case(case, response))
    return results


def summarize(results: list[dict]) -> dict:
    buckets = {"tool_use": 0, "no_tool_use": 0}
    for r in results:
        buckets[r["bucket"]] += 1

    pass_cases = [r for r in results if r["expected_outcome"] == "pass"]
    pass_scored = [r for r in pass_cases if "correct" in r]
    pass_correct = sum(1 for r in pass_scored if r["correct"])

    fail_probes = [r for r in results if r["expected_outcome"] == "fail"]
    clarification_cases = [
        r for r in results if r["expected_outcome"] == "expected_clarification"
    ]
    clarification_needing_review = [
        r for r in clarification_cases if r["bucket"] == "no_tool_use"
    ]

    return {
        "n_cases": len(results),
        "buckets": buckets,
        "pass_bucket_accuracy": {
            "correct": pass_correct,
            "total": len(pass_scored),
            "note": "accuracy among expected_outcome=pass cases that produced a tool_use; NOT a final number, see clarification_bucket_needs_manual_review",
        },
        "fail_probes": [
            {"id": r["id"], "predicted_failure_occurred": r.get("predicted_failure_occurred")}
            for r in fail_probes
        ],
        "clarification_bucket_needs_manual_review": [
            {"id": r["id"], "prompt": r["prompt"], "response_text": r.get("response_text", "")}
            for r in clarification_needing_review
        ],
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--model", default=DEFAULT_MODEL)
    parser.add_argument("--server-bin", type=Path, default=DEFAULT_SERVER_BIN)
    parser.add_argument("--test-cases", type=Path, default=DEFAULT_TEST_CASES)
    parser.add_argument("--results-dir", type=Path, default=DEFAULT_RESULTS_DIR)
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

    results = run(client, args.model, tools, cases)
    summary = summarize(results)

    timestamp = datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    suffix = f"_{args.label}" if args.label else ""
    out_path = args.results_dir / f"{timestamp}{suffix}.json"
    args.results_dir.mkdir(parents=True, exist_ok=True)
    with open(out_path, "w") as f:
        json.dump({"model": args.model, "summary": summary, "results": results}, f, indent=2)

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
