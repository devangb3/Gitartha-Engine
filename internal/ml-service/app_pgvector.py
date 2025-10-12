#!/usr/bin/env python3
"""
Lightweight FastAPI service for semantic search using PostgreSQL pgvector.
No JSON files, no fallbacks - pure PostgreSQL vector storage.
"""

import os
from typing import List
import psycopg2
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from sentence_transformers import SentenceTransformer
from dotenv import load_dotenv


app = FastAPI(title="Gitartha ML Service (pgvector)", version="2.0.0")

print("Loading sentence transformer model...")
model = SentenceTransformer('all-MiniLM-L6-v2')
print(f"Model loaded. Embedding dimension: {model.get_sentence_embedding_dimension()}")

load_dotenv()
db_url = os.getenv("DATABASE_URL")

def get_db_connection():
    """Get database connection."""
    return psycopg2.connect(db_url)

class EmbedRequest(BaseModel):
    text: str

class EmbedResponse(BaseModel):
    embedding: List[float]

class SearchRequest(BaseModel):
    query: str
    limit: int = 5

class SearchResult(BaseModel):
    verse_id: str
    score: float

class SearchResponse(BaseModel):
    results: List[SearchResult]


@app.get("/health")
def health():
    """Health check endpoint."""
    try:
        conn = get_db_connection()
        cursor = conn.cursor()
        cursor.execute("SELECT COUNT(*) FROM verse_embeddings")
        count = cursor.fetchone()[0]
        cursor.close()
        conn.close()
        return {"status": "healthy", "verses_loaded": count}
    except Exception as e:
        return {"status": "unhealthy", "error": str(e)}


@app.post("/embed", response_model=EmbedResponse)
def embed(request: EmbedRequest):
    """Generate embedding for input text."""
    try:
        embedding = model.encode([request.text])[0]
        return EmbedResponse(embedding=embedding.tolist())
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Embedding generation failed: {str(e)}")

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=5961)

