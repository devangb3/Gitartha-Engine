#!/usr/bin/env python3
"""
Generate a queries.txt file by sampling short phrases from bg.csv English text.

Usage:
  python benchmarks/make_queries.py --csv ./bg.csv --out benchmarks/queries.txt --n 120
"""
import argparse
import csv
import random
from pathlib import Path


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--csv", type=str, default="./bg.csv")
    parser.add_argument("--out", type=str, default="benchmarks/queries.txt")
    parser.add_argument("--n", type=int, default=120)
    args = parser.parse_args()

    csv_path = Path(args.csv)
    out_path = Path(args.out)

    rows = []
    with open(csv_path, "r", encoding="utf-8") as f:
        reader = csv.DictReader(f)
        for row in reader:
            text = (row.get("english") or "").strip()
            if text:
                rows.append(text)

    random.seed(42)
    random.shuffle(rows)

    queries = []
    for t in rows:
        words = t.split()
        if len(words) < 4:
            continue
        start = random.randint(0, max(0, len(words) - 8))
        span = words[start:start + random.randint(4, 10)]
        q = " ".join(span)
        q = q.strip().strip(".,;:!?\"'()")
        if len(q) >= 12 and len(q) <= 100:
            queries.append(q)
        if len(queries) >= args.n:
            break

    out_path.parent.mkdir(parents=True, exist_ok=True)
    with open(out_path, "w", encoding="utf-8") as f:
        for q in queries:
            f.write(q + "\n")

    print(f"Wrote {len(queries)} queries to {out_path}")


if __name__ == "__main__":
    main()



