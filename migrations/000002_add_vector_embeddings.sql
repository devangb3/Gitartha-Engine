CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS verse_embeddings (
    verse_id UUID PRIMARY KEY REFERENCES verses(id) ON DELETE CASCADE,
    embedding VECTOR(384),  -- 384 dimensions for all-MiniLM-L6-v2 model
    model_name TEXT NOT NULL DEFAULT 'all-MiniLM-L6-v2',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create index for efficient vector similarity search
CREATE INDEX IF NOT EXISTS verse_embeddings_embedding_idx 
ON verse_embeddings USING ivfflat (embedding vector_cosine_ops) 
WITH (lists = 100);

-- Create index for model filtering
CREATE INDEX IF NOT EXISTS verse_embeddings_model_idx ON verse_embeddings(model_name);