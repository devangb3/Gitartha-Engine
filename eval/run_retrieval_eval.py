#!/usr/bin/env python3
"""Offline retrieval evaluation for Gitartha search endpoints.

The script calls a local API and scores whether any expected chapter/verse pair
appears in the top-k results. It uses only the Python standard library.
"""

from __future__ import annotations

import argparse
import json
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path
from typing import Any


def load_queries(path: Path) -> list[dict[str, Any]]:
    queries: list[dict[str, Any]] = []
    with path.open("r", encoding="utf-8") as handle:
        for line_number, line in enumerate(handle, start=1):
            line = line.strip()
            if not line:
                continue
            try:
                queries.append(json.loads(line))
            except json.JSONDecodeError as exc:
                raise ValueError(f"{path}:{line_number}: invalid JSON: {exc}") from exc
    return queries


def fetch_json(url: str, timeout: float) -> dict[str, Any]:
    request = urllib.request.Request(url, headers={"Accept": "application/json"})
    with urllib.request.urlopen(request, timeout=timeout) as response:
        return json.loads(response.read().decode("utf-8"))


def result_verses(payload: dict[str, Any], endpoint: str) -> list[dict[str, Any]]:
    if endpoint.endswith("/ask"):
        hits = payload.get("citations", [])
    else:
        hits = payload.get("results", [])

    verses: list[dict[str, Any]] = []
    for hit in hits:
        verse = hit.get("verse", hit)
        if isinstance(verse, dict):
            verses.append(verse)
    return verses


def expected_pairs(item: dict[str, Any]) -> set[tuple[int, int]]:
    pairs: set[tuple[int, int]] = set()
    for expected in item.get("expected", []):
        pairs.add((int(expected["chapter"]), int(expected["verse"])))
    return pairs


def score_item(verses: list[dict[str, Any]], expected: set[tuple[int, int]], k: int) -> dict[str, Any]:
    ranked_pairs = [
        (int(verse.get("chapter_id", -1)), int(verse.get("verse_number", -1)))
        for verse in verses[:k]
    ]
    first_hit_rank = next((idx + 1 for idx, pair in enumerate(ranked_pairs) if pair in expected), None)

    return {
        "hit": first_hit_rank is not None,
        "rank": first_hit_rank,
        "reciprocal_rank": 0 if first_hit_rank is None else 1 / first_hit_rank,
        "returned": [{"chapter": chapter, "verse": verse} for chapter, verse in ranked_pairs],
    }


def percentile(values: list[float], pct: float) -> float:
    if not values:
        return 0
    ordered = sorted(values)
    index = round((pct / 100) * (len(ordered) - 1))
    return ordered[index]


def main() -> int:
    parser = argparse.ArgumentParser(description="Evaluate local Gitartha retrieval quality.")
    parser.add_argument("--base-url", default="http://localhost:8186", help="API base URL")
    parser.add_argument("--endpoint", default="/api/v1/hybrid-search", help="Search endpoint path")
    parser.add_argument("--queries", type=Path, default=Path("eval/queries.jsonl"), help="JSONL eval set")
    parser.add_argument("--k", type=int, default=5, help="Top-k cutoff")
    parser.add_argument("--lang", default="en", choices=["en", "hi"], help="Search language")
    parser.add_argument("--timeout", type=float, default=10, help="Request timeout in seconds")
    parser.add_argument("--out", type=Path, help="Optional JSON output path")
    args = parser.parse_args()

    items = load_queries(args.queries)
    if not items:
        print("No eval queries found.", file=sys.stderr)
        return 1

    details: list[dict[str, Any]] = []
    latencies_ms: list[float] = []
    errors = 0

    endpoint = args.endpoint if args.endpoint.startswith("/") else f"/{args.endpoint}"
    for item in items:
        params = urllib.parse.urlencode({"query": item["query"], "limit": args.k, "lang": args.lang})
        url = urllib.parse.urljoin(args.base_url.rstrip("/") + "/", endpoint.lstrip("/")) + f"?{params}"
        started = time.perf_counter()
        try:
            payload = fetch_json(url, args.timeout)
            elapsed_ms = (time.perf_counter() - started) * 1000
            latencies_ms.append(elapsed_ms)
            verses = result_verses(payload, endpoint)
            scored = score_item(verses, expected_pairs(item), args.k)
            details.append(
                {
                    "id": item["id"],
                    "query": item["query"],
                    "category": item.get("category", "uncategorized"),
                    "latency_ms": round(elapsed_ms, 2),
                    **scored,
                }
            )
        except (urllib.error.URLError, TimeoutError, json.JSONDecodeError) as exc:
            errors += 1
            details.append({"id": item["id"], "query": item["query"], "error": str(exc)})

    scored_items = [item for item in details if "hit" in item]
    total = len(scored_items)
    hits = sum(1 for item in scored_items if item["hit"])
    mrr = sum(item["reciprocal_rank"] for item in scored_items) / total if total else 0

    report = {
        "endpoint": endpoint,
        "k": args.k,
        "query_count": len(items),
        "scored_count": total,
        "errors": errors,
        "recall_at_k": round(hits / total, 4) if total else 0,
        "mrr_at_k": round(mrr, 4),
        "latency_ms": {
            "p50": round(percentile(latencies_ms, 50), 2),
            "p95": round(percentile(latencies_ms, 95), 2),
            "p99": round(percentile(latencies_ms, 99), 2),
        },
        "details": details,
    }

    rendered = json.dumps(report, indent=2)
    print(rendered)
    if args.out:
        args.out.write_text(rendered + "\n", encoding="utf-8")

    return 0 if errors == 0 else 2


if __name__ == "__main__":
    raise SystemExit(main())
