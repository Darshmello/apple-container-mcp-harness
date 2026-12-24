#!/usr/bin/env python3
"""Diff two eval/results/*.json runs (e.g. baseline vs. after a tool
description edit) for the Phase 4 iteration loop.

Usage:
    python3 eval/compare_results.py results/<baseline>.json results/<iter1>.json
"""

from __future__ import annotations

import argparse
import json
from collections import defaultdict
from pathlib import Path


def load(path: Path) -> dict:
    with open(path) as f:
        return json.load(f)


def by_id(run: dict) -> dict:
    """Group records by case id. Multi-run files have several records per id;
    single-run files (older results) have exactly one."""
    grouped = defaultdict(list)
    for r in run["results"]:
        grouped[r["id"]].append(r)
    return grouped


def outcome_label(r: dict) -> str:
    if r["bucket"] == "no_tool_use":
        return "no_tool_use (needs manual review)"
    if "correct" in r:
        return "correct" if r["correct"] else f"wrong ({r.get('actual_tool')})"
    if "predicted_failure_occurred" in r:
        return "predicted-failure-occurred" if r["predicted_failure_occurred"] else "predicted-failure-avoided"
    return r["bucket"]


def rate(records: list[dict]) -> float:
    graded = [r for r in records if "correct" in r]
    return sum(r["correct"] for r in graded) / len(graded) if graded else 0.0


def label_for_case(records: list[dict]) -> str:
    """Single record: its outcome. Several: the fraction of runs correct."""
    if len(records) == 1:
        return outcome_label(records[0])
    graded = [r for r in records if "correct" in r]
    if not graded:
        return outcome_label(records[0])
    return f"correct {sum(r['correct'] for r in graded)}/{len(records)} runs"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("before", type=Path)
    parser.add_argument("after", type=Path)
    args = parser.parse_args()

    before, after = load(args.before), load(args.after)
    before_by_id, after_by_id = by_id(before), by_id(after)

    ids = set(before_by_id) | set(after_by_id)
    changed = []
    by_category_delta = defaultdict(lambda: {"improved": 0, "regressed": 0})

    for case_id in sorted(ids):
        b, a = before_by_id.get(case_id), after_by_id.get(case_id)
        if b is None or a is None:
            continue
        b_label, a_label = label_for_case(b), label_for_case(a)
        if b_label == a_label:
            continue
        changed.append((case_id, a[0]["category"], b_label, a_label))
        if rate(a) > rate(b):
            by_category_delta[a[0]["category"]]["improved"] += 1
        elif rate(a) < rate(b):
            by_category_delta[a[0]["category"]]["regressed"] += 1

    print(f"before: {args.before.name} ({before.get('model')})")
    print(f"after:  {args.after.name} ({after.get('model')})\n")

    if not changed:
        print("No case changed outcome.")
        return

    print(f"{len(changed)} case(s) changed outcome:\n")
    for case_id, category, b_label, a_label in changed:
        print(f"  [{category}] {case_id}: {b_label} -> {a_label}")

    print("\nPer-category delta (net correct/incorrect flips only):")
    for category, delta in sorted(by_category_delta.items()):
        print(f"  {category}: +{delta['improved']} improved, -{delta['regressed']} regressed")

    print(
        "\nReminder: any case now showing no_tool_use must be hand-read before "
        "this delta is reported as real - see plan.md's eval design section."
    )


if __name__ == "__main__":
    main()
