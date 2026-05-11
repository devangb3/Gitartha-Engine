# Gitartha Engine

Public REST API for serving Bhagavad Gita chapters and verses with English/Hindi translations, pgvector semantic search, hybrid keyword/vector retrieval, and a local retrieval evaluation harness.

## Architecture

- **Go Monolith**: Handles all API logic and business operations
- **PostgreSQL + pgvector**: Stores verses and vector embeddings for semantic search
- **Python ML Service**: Minimal service for real-time embedding generation
- **Hybrid Retrieval**: Reciprocal-rank fusion over full-text keyword search and pgvector semantic search
- **Extractive Ask API**: Citation-first answers from retrieved verses without paid LLM calls
- **Offline Evaluation**: Local recall@k, MRR@k, and latency reporting for retrieval quality

---

## 1. Prerequisites
- Go 1.22+
- PostgreSQL 14+ with pgvector extension
- Python 3.8+ (for ML service)
- `golang-migrate` CLI (for database migrations)

## 2. Repository Setup
```bash
git clone git@github.com:devangb3/Gitartha-Engine.git
cd Gitartha-Engine
go mod tidy
```

## 3. Environment Configuration
Create a `.env` file in the project root:
```bash
cp .env.example .env
```
- The database name (`gitartha` in the example) is defined inside the `DATABASE_URL`.
- Ensure the referenced database already exists in PostgreSQL (`createdb gitartha`).
- `ML_SERVICE_URL` points to the Python ML service for embedding generation.

## 4. Database Setup

### Install pgvector Extension
First, install the pgvector extension in PostgreSQL:
```bash
# Ubuntu/Debian
sudo apt install postgresql-14-pgvector

# Or compile from source: https://github.com/pgvector/pgvector
```

### Run Migrations
Apply the database schema including vector embeddings:
```bash
make migrate-up
```
This creates the `verse_embeddings` table with pgvector support. Use `make migrate-down` to roll back.

## 5. Data Ingestion

### Load Verses
Run the Go ingestion CLI to load verses:
```bash
go run ./cmd/ingest --csv bg.csv
```
This reads `bg.csv`, upserts chapters/verses, and updates `verse_count` totals.

### Generate Vector Embeddings
Generate embeddings for semantic search:
```bash
cd scripts
python generate_embeddings_pgvector.py
```
This creates vector embeddings for all verses using the `all-MiniLM-L6-v2` model and stores them in PostgreSQL.


## 6. Running the Services

### Docker Compose
For a local Postgres + pgvector, ML service, API, and frontend stack:
```bash
docker compose up --build
```
Then run migrations and ingestion from the host or an API container:
```bash
DATABASE_URL=postgres://gitartha:gitartha@localhost:5432/gitartha?sslmode=disable make migrate-up
go run ./cmd/ingest --csv bg.csv
python3 scripts/generate_embeddings_pgvector.py
```

### Start Python ML Service
The ML service provides embedding generation for semantic search:
```bash
cd internal/ml-service
source .venv/bin/activate
pip install -r requirements.txt
uvicorn app_pgvector:app --host 0.0.0.0 --port 5001
```
The service runs on `http://localhost:5001` and provides:
- `POST /embed` - Generate embeddings for text queries
- `GET /health` - Health check

### Start Go API Server
```bash
make run
```
Output example:
```
[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.
[GIN-debug] GET    /healthz                  --> ... (*handler*).health
[GIN-debug] GET    /api/v1/chapters          --> ...
[GIN-debug] GET    /api/v1/semantic-search   --> ... (*handler*).semanticSearch
[GIN-debug] GET    /api/v1/hybrid-search     --> ... (*handler*).hybridSearch
[GIN-debug] GET    /api/v1/ask               --> ... (*handler*).ask
...
```
Visit `http://localhost:8186/healthz` to confirm the service is healthy.

## 7. API Overview

### Core Endpoints
- `GET /api/v1/chapters` — List all chapters.
- `GET /api/v1/chapters/{chapter}` — Chapter metadata + verses.
- `GET /api/v1/chapters/{chapter}/verses/{verse}` — Specific verse with translations.
- `GET /api/v1/search?query=term&lang=en|hi` — Keyword search (English/Hindi).
- `GET /api/v1/random` — Random verse.

### Semantic Search
- `GET /api/v1/semantic-search?query=text&limit=5` — AI-powered semantic search using vector similarity.

### Hybrid Search
- `GET /api/v1/hybrid-search?query=text&limit=10&keyword_weight=0.35&semantic_weight=0.65` — Combines Postgres full-text ranking with pgvector ranking using reciprocal-rank fusion.
- `GET /api/v1/ask?query=text&limit=5` — Returns an extractive answer and cited verses from hybrid retrieval. This endpoint does not call an external LLM.

### Interactive API Documentation
The API includes interactive Swagger/OpenAPI documentation:
- **Swagger UI**: Visit `http://localhost:8186/swagger/index.html` for interactive API documentation
- **OpenAPI Spec**: `http://localhost:8186/openapi/swagger.json` (JSON format)
- **OpenAPI YAML**: `http://localhost:8186/openapi/swagger.yaml` (YAML format)

Use tools like `curl`, Postman, or `httpie` to exercise the endpoints:
```bash
curl http://localhost:8186/api/v1/chapters/1/verses/1
```

## 8. Testing
Run unit tests (includes database layer tests with `sqlmock`):
```bash
make test
```
Or directly:
```bash
go test ./...
```

### Retrieval Evaluation
Run the local retrieval eval after the API and ML service are available:
```bash
python3 eval/run_retrieval_eval.py --base-url http://localhost:8186 --endpoint /api/v1/hybrid-search --k 5 --out eval/results.json
```
The report includes recall@k, MRR@k, latency percentiles, and per-query returned chapter/verse pairs.

### Load Test
Run a small local endpoint load test:
```bash
python3 benchmarks/load_test.py --base-url http://localhost:8186 --endpoint /api/v1/hybrid-search --requests 100 --concurrency 8
```

## 9. Project Layout (high level)
```
cmd/api              # HTTP server entrypoint
cmd/ingest           # Data ingestion CLI
internal/config      # Configuration loading (Viper)
internal/db          # PostgreSQL connection helper
internal/data        # DB store for chapters/verses + semantic search
internal/http        # Gin router & handlers
internal/search      # ML client for embedding generation
internal/ml-service  # Python ML service (embedding generation)
migrations           # Database schema migrations (includes pgvector)
scripts              # Embedding generation scripts
eval                 # Retrieval eval set and scoring script
benchmarks           # Local latency/load benchmarking scripts
```

## 10. Performance & Architecture

### Hybrid Search Flow
1. **User Query** → Go API receives text query
2. **Embedding Generation** → Python ML service converts text to vector
3. **Keyword Search** → PostgreSQL full-text search ranks exact lexical matches
4. **Vector Search** → PostgreSQL pgvector ranks semantically similar verses
5. **Rank Fusion** → Go merges both ranked lists with reciprocal-rank fusion
6. **Result Enrichment** → API returns verses, ranks, scores, latency, and citations

### Performance Benefits
- **Direct SQL queries** using pgvector's optimized IVFFlat indexing
- **Measured retrieval quality** using a checked-in recall@k/MRR eval harness
- **Measured latency** using local p50/p95/p99 load testing
- **Minimal Python footprint** - only used for local embedding generation
- **No paid API dependency** for search, extraction, evaluation, or load testing

## 11. Next Steps
- Add query caching for frequently searched terms
- Consider pure Go implementation with ONNX runtime
---

### Acknowledgements

Special thanks to [JDhruv14](https://huggingface.co/JDhruv14) for providing the [JDhruv14/Bhagavad-Gita_Dataset](https://huggingface.co/datasets/JDhruv14/Bhagavad-Gita_Dataset), which serves as the foundational dataset for this project.

Questions or issues? Open an issue in the GitHub repository or add to the docs.
