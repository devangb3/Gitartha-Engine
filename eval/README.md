# Retrieval Eval

This folder contains a small, hand-labeled retrieval eval for the Bhagavad Gita search API. It is designed to run against a local API and does not call paid model APIs.

```bash
python3 eval/run_retrieval_eval.py --base-url http://localhost:8186 --endpoint /api/v1/hybrid-search --k 5 --out eval/results.json
```

The report includes recall@k, MRR@k, request latency percentiles, and per-query returned chapter/verse pairs.
