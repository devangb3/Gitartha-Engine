# Gitartha Engine

Gitartha Engine is a public Go REST API for serving Bhagavad Gita chapters and
verses with English and Hindi translations, full-text search, and semantic
retrieval through PostgreSQL and pgvector.

The API keeps its HTTP surface in Go, delegates query embedding generation to a
small Python service, and publishes an OpenAPI contract for interactive use.

## Architecture

- **Go Monolith**: Handles all API logic and business operations
- **PostgreSQL + pgvector**: Stores verses and vector embeddings for semantic search
- **Python ML Service**: Minimal service for real-time embedding generation
- **Semantic Search**: AI-powered verse search using vector similarity

---

## Quickstart

The shortest local path assumes PostgreSQL with pgvector, Go 1.22 or newer, and
Python 3.8 or newer are already installed.

```bash
git clone git@github.com:devangb3/Gitartha-Engine.git
cd Gitartha-Engine
go mod tidy
```

Create the `.env` file shown in [Environment Configuration](#3-environment-configuration),
then initialize the database:

```bash
make migrate-up
go run ./cmd/ingest --csv bg.csv
```

Create a local environment for the embedding service:

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install -r internal/ml-service/requirements.txt
cd scripts
python generate_embeddings_pgvector.py
cd ..
python internal/ml-service/app_pgvector.py
```

In another terminal:

```bash
make run
curl http://localhost:8186/healthz
curl http://localhost:8186/api/v1/chapters/1/verses/1
```

Swagger UI is available at `http://localhost:8186/swagger/index.html`.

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
cat <<'ENV' > .env
DATABASE_URL=postgres://<user>:<password>@localhost:5432/gitartha?sslmode=disable
PORT=8186
ENV=development
LOG_LEVEL=info
ML_SERVICE_URL=http://localhost:5961
ENV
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

### Start Python ML Service
The ML service provides embedding generation for semantic search. From the
repository root, reuse the virtual environment created in the quickstart:
```bash
source .venv/bin/activate
python internal/ml-service/app_pgvector.py
```
The service runs on `http://localhost:5961` and provides:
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

### Interactive API Documentation
The API includes interactive Swagger/OpenAPI documentation:
- **Swagger UI**: Visit `http://localhost:8186/swagger/index.html` for interactive API documentation
- **OpenAPI JSON**: `http://localhost:8186/openapi/swagger.json`
- **OpenAPI YAML**: `http://localhost:8186/openapi/swagger.yaml`

Use tools like `curl`, Postman, or `httpie` to exercise the endpoints:
```bash
curl http://localhost:8186/api/v1/chapters/1/verses/1
```

Responses use the verse schema published in `docs/swagger.yaml`:

```json
{
  "id": "<verse-id>",
  "chapter_id": 1,
  "verse_number": 1,
  "sanskrit": "...",
  "transliteration": "...",
  "english": "...",
  "hindi": "..."
}
```

Errors use one stable top-level field:

```json
{
  "error": "not found"
}
```

Invalid path/query values return `400`, missing verses return `404`, dependency
failures return `500`, and an unhealthy database connection makes `/healthz`
return `503`. Semantic search validates `limit` between 1 and 20.

## 8. Testing
Run unit tests (includes database layer tests with `sqlmock`):
```bash
make test
```
Or directly:
```bash
go test ./...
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
```

## 10. Performance & Architecture

### Semantic Search Flow
1. **User Query** → Go API receives text query
2. **Embedding Generation** → Python ML service converts text to vector
3. **Vector Search** → Go queries PostgreSQL pgvector for similar verses
4. **Result Enrichment** → Go fetches full verse data and combines with similarity scores

### Performance Benefits
- **Direct SQL queries** using pgvector's optimized IVFFlat indexing
- **Scalable architecture** with PostgreSQL handling vector operations
- **Minimal Python footprint** - only used for embedding generation

## 11. Next Steps
- Containerize (Docker Compose for API + Postgres + ML service)
- Add query caching for frequently searched terms
- Consider pure Go implementation with ONNX runtime
---

### Acknowledgements

Special thanks to [JDhruv14](https://huggingface.co/JDhruv14) for providing the [JDhruv14/Bhagavad-Gita_Dataset](https://huggingface.co/datasets/JDhruv14/Bhagavad-Gita_Dataset), which serves as the foundational dataset for this project.

Questions or issues? Open an issue in the GitHub repository or add to the docs.
