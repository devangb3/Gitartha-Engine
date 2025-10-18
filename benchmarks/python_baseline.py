#!/usr/bin/env python3
"""
FastAPI baseline semantic search without Go/pgvector, for benchmarking.

Behavior:
- Loads bg.csv, builds an English corpus
- Computes embeddings with sentence-transformers all-MiniLM-L6-v2
- Serves GET /semantic-search?query=...&limit=5 returning top-K by cosine similarity

Dependencies:
  pip install fastapi uvicorn sentence-transformers numpy pydantic

Run:
  python benchmarks/python_baseline.py
  (serves on http://0.0.0.0:5009)
"""
import csv
import os
import sys
from pathlib import Path
from typing import List, Tuple

import numpy as np
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

try:
    from sentence_transformers import SentenceTransformer
except Exception as e:
    print("Missing dependency sentence-transformers. Install with: pip install sentence-transformers")
    raise


CSV_PATH = Path(__file__).resolve().parents[1] / "bg.csv"
HOST = "0.0.0.0"
PORT = int(os.getenv("BASELINE_PORT", "5009"))
MODEL_NAME = os.getenv("BASELINE_MODEL", "all-MiniLM-L6-v2")


def l2_normalize(matrix: np.ndarray) -> np.ndarray:
    norms = np.linalg.norm(matrix, axis=1, keepdims=True)
    norms[norms == 0] = 1.0
    return matrix / norms


def load_corpus(csv_path: Path) -> Tuple[List[str], List[dict]]:
    if not csv_path.exists():
        print(f"Error: CSV not found at {csv_path}. Run from project root.")
        sys.exit(1)
    texts: List[str] = []
    meta: List[dict] = []
    with open(csv_path, "r", encoding="utf-8") as f:
        reader = csv.DictReader(f)
        for row in reader:
            english = (row.get("english") or "").strip()
            if not english:
                continue
            texts.append(english)
            meta.append({
                "chapter": int(row.get("chapter") or 0),
                "verse": int(row.get("verse") or 0),
                "english": english,
            })
    if not texts:
        print("Error: No English texts found in CSV")
        sys.exit(1)
    return texts, meta


app = FastAPI(title="Python Baseline Semantic Search")


class SearchResponse(BaseModel):
    results: list


print("Loading model...", flush=True)
model = SentenceTransformer(MODEL_NAME)
print(f"Model loaded: {MODEL_NAME}")

print(f"Loading corpus from {CSV_PATH} ...", flush=True)
corpus_texts, corpus_meta = load_corpus(CSV_PATH)

print("Encoding corpus embeddings...", flush=True)
corpus_embeddings = model.encode(
    corpus_texts,
    batch_size=64,
    convert_to_numpy=True,
    show_progress_bar=True,
)
corpus_embeddings = l2_normalize(corpus_embeddings.astype(np.float32))
print(f"Corpus size: {len(corpus_texts)}, dim: {corpus_embeddings.shape[1]}")

# Warmups to stabilize runtime
_ = model.encode(["warmup one", "warmup two", "warmup three"], convert_to_numpy=True)


@app.get("/semantic-search", response_model=SearchResponse)
def semantic_search(query: str, limit: int = 5):
    if not query or len(query.strip()) < 3:
        raise HTTPException(status_code=400, detail="query must be at least 3 characters")
    if limit < 1 or limit > 20:
        raise HTTPException(status_code=400, detail="limit must be between 1 and 20")

    q_emb = model.encode([query], convert_to_numpy=True)
    q_emb = l2_normalize(q_emb.astype(np.float32))[0]

    scores = corpus_embeddings @ q_emb  # cosine similarity for normalized vectors
    k = min(limit, scores.shape[0])
    if k == 0:
        return {"results": []}

    # Partial argpartition for top-k, then sort descending
    topk_idx = np.argpartition(scores, -k)[-k:]
    topk_sorted = topk_idx[np.argsort(scores[topk_idx])[::-1]]

    results = []
    for idx in topk_sorted.tolist():
        m = corpus_meta[idx]
        results.append({
            "verse": {
                "chapter_id": m["chapter"],
                "verse_number": m["verse"],
                "english": m["english"],
            },
            "similarity_score": float(scores[idx]),
        })
    return {"results": results}


if __name__ == "__main__":
    try:
        import uvicorn
    except Exception:
        print("Missing uvicorn. Install with: pip install uvicorn")
        raise
    uvicorn.run(app, host=HOST, port=PORT)



