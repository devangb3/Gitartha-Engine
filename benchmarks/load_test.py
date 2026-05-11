#!/usr/bin/env python3
"""Small local load test for Gitartha API endpoints.

This intentionally uses only the Python standard library so the benchmark can
run on a fresh machine without paid APIs or extra tooling.
"""

from __future__ import annotations

import argparse
import json
import random
import statistics
import time
import urllib.error
import urllib.parse
import urllib.request
from concurrent.futures import ThreadPoolExecutor, as_completed
from pathlib import Path
from typing import Any


DEFAULT_QUERIES = [
    "perform duty without attachment",
    "mind is restless",
    "surrender unto me",
    "time destroyer of worlds",
    "success and failure",
]


def load_queries(path: Path | None) -> list[str]:
    if path is None:
        return DEFAULT_QUERIES
    queries = [line.strip() for line in path.read_text(encoding="utf-8").splitlines() if line.strip()]
    return queries or DEFAULT_QUERIES


def percentile(values: list[float], pct: float) -> float:
    if not values:
        return 0
    ordered = sorted(values)
    index = round((pct / 100) * (len(ordered) - 1))
    return ordered[index]


def request_once(base_url: str, endpoint: str, query: str, limit: int, timeout: float) -> dict[str, Any]:
    params = urllib.parse.urlencode({"query": query, "limit": limit, "lang": "en"})
    url = urllib.parse.urljoin(base_url.rstrip("/") + "/", endpoint.lstrip("/")) + f"?{params}"
    started = time.perf_counter()
    try:
        request = urllib.request.Request(url, headers={"Accept": "application/json"})
        with urllib.request.urlopen(request, timeout=timeout) as response:
            response.read()
            status = response.status
        return {"ok": 200 <= status < 300, "status": status, "latency_ms": (time.perf_counter() - started) * 1000}
    except (TimeoutError, urllib.error.URLError) as exc:
        return {"ok": False, "error": str(exc), "latency_ms": (time.perf_counter() - started) * 1000}


def main() -> int:
    parser = argparse.ArgumentParser(description="Run a local Gitartha endpoint load test.")
    parser.add_argument("--base-url", default="http://localhost:8186")
    parser.add_argument("--endpoint", default="/api/v1/hybrid-search")
    parser.add_argument("--queries", type=Path)
    parser.add_argument("--requests", type=int, default=100)
    parser.add_argument("--concurrency", type=int, default=8)
    parser.add_argument("--limit", type=int, default=5)
    parser.add_argument("--timeout", type=float, default=10)
    args = parser.parse_args()

    queries = load_queries(args.queries)
    endpoint = args.endpoint if args.endpoint.startswith("/") else f"/{args.endpoint}"
    planned_queries = [random.choice(queries) for _ in range(args.requests)]

    started = time.perf_counter()
    results: list[dict[str, Any]] = []
    with ThreadPoolExecutor(max_workers=args.concurrency) as pool:
        futures = [
            pool.submit(request_once, args.base_url, endpoint, query, args.limit, args.timeout)
            for query in planned_queries
        ]
        for future in as_completed(futures):
            results.append(future.result())

    elapsed = time.perf_counter() - started
    latencies = [result["latency_ms"] for result in results]
    ok_count = sum(1 for result in results if result["ok"])
    error_count = len(results) - ok_count

    report = {
        "endpoint": endpoint,
        "requests": len(results),
        "concurrency": args.concurrency,
        "success_rate": round(ok_count / len(results), 4) if results else 0,
        "errors": error_count,
        "throughput_rps": round(len(results) / elapsed, 2) if elapsed else 0,
        "latency_ms": {
            "mean": round(statistics.mean(latencies), 2) if latencies else 0,
            "p50": round(percentile(latencies, 50), 2),
            "p95": round(percentile(latencies, 95), 2),
            "p99": round(percentile(latencies, 99), 2),
            "max": round(max(latencies), 2) if latencies else 0,
        },
    }

    print(json.dumps(report, indent=2))
    return 0 if error_count == 0 else 2


if __name__ == "__main__":
    raise SystemExit(main())
