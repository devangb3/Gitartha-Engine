#!/usr/bin/env python3
"""
Latency benchmark for Go API vs Python baseline semantic search.

Usage:
  python benchmarks/bench.py --queries benchmarks/queries.txt \
    --go-url http://localhost:8186/api/v1/semantic-search \
    --py-url http://localhost:5009/semantic-search --limit 5 --warmups 3
"""
import argparse
import json
import platform
import statistics as stats
import subprocess
import time
from pathlib import Path

import httpx


def percentile(values, p):
    if not values:
        return 0.0
    values_sorted = sorted(values)
    k = (len(values_sorted) - 1) * (p / 100.0)
    f = int(k)
    c = min(f + 1, len(values_sorted) - 1)
    if f == c:
        return values_sorted[int(k)]
    d0 = values_sorted[f] * (c - k)
    d1 = values_sorted[c] * (k - f)
    return d0 + d1


def time_endpoint(url, queries, limit, warmups=0):
    latencies_ms = []
    with httpx.Client(timeout=10.0) as client:
        # warmups
        for i in range(warmups):
            try:
                client.get(url, params={"query": queries[i % len(queries)], "limit": limit})
            except Exception:
                pass
        # measured runs
        for q in queries:
            t0 = time.perf_counter()
            r = client.get(url, params={"query": q, "limit": limit})
            r.raise_for_status()
            _ = r.json()
            lat_ms = (time.perf_counter() - t0) * 1000.0
            latencies_ms.append(lat_ms)
    return {
        "avg_ms": sum(latencies_ms) / len(latencies_ms),
        "p50_ms": stats.median(latencies_ms),
        "p95_ms": percentile(latencies_ms, 95),
        "p99_ms": percentile(latencies_ms, 99),
        "min_ms": min(latencies_ms),
        "max_ms": max(latencies_ms),
        "n": len(latencies_ms),
        "series_ms": latencies_ms,
    }


def get_versions():
    env = {
        "os": platform.platform(),
        "python": platform.python_version(),
        "processor": platform.processor(),
    }
    # Try to get Go version
    try:
        out = subprocess.check_output(["go", "version"], text=True).strip()
        env["go_version"] = out
    except Exception:
        env["go_version"] = "unknown"
    return env


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--queries", default="benchmarks/queries.txt")
    parser.add_argument("--go-url", default="http://localhost:8186/api/v1/semantic-search")
    parser.add_argument("--py-url", default="http://localhost:5009/semantic-search")
    parser.add_argument("--limit", type=int, default=5)
    parser.add_argument("--warmups", type=int, default=3)
    parser.add_argument("--out", default="benchmarks/results.json")
    args = parser.parse_args()

    q_path = Path(args.queries)
    queries = [q.strip() for q in q_path.read_text(encoding="utf-8").splitlines() if q.strip()]
    if len(queries) < 50:
        raise SystemExit("Need at least 50 queries; populate benchmarks/queries.txt")

    print(f"Benchmarking with {len(queries)} queries, limit={args.limit}, warmups={args.warmups}")

    print("Timing Go API ...")
    res_go = time_endpoint(args.go_url, queries, args.limit, warmups=args.warmups)
    print(f"Go API avg {res_go['avg_ms']:.1f} ms | p95 {res_go['p95_ms']:.1f} ms")

    print("Timing Python baseline ...")
    res_py = time_endpoint(args.py_url, queries, args.limit, warmups=args.warmups)
    print(f"Python baseline avg {res_py['avg_ms']:.1f} ms | p95 {res_py['p95_ms']:.1f} ms")

    improvement = (res_py["avg_ms"] / res_go["avg_ms"]) if res_go["avg_ms"] > 0 else 0.0
    env = get_versions()

    out_data = {
        "env": env,
        "go": res_go,
        "python": res_py,
        "improvement_x": improvement,
    }
    out_path = Path(args.out)
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(out_data, indent=2), encoding="utf-8")
    print(f"Wrote results to {out_path}")

    print("\nSummary")
    print(f"Go avg: {res_go['avg_ms']:.1f} ms (p95 {res_go['p95_ms']:.1f})")
    print(f"Py avg: {res_py['avg_ms']:.1f} ms (p95 {res_py['p95_ms']:.1f})")
    print(f"Improvement: {improvement:.2f}x")


if __name__ == "__main__":
    main()



