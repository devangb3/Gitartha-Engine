-- +migrate Up
CREATE INDEX IF NOT EXISTS verses_english_fts_idx
ON verses USING GIN (to_tsvector('simple', COALESCE(english, '')));

CREATE INDEX IF NOT EXISTS verses_hindi_fts_idx
ON verses USING GIN (to_tsvector('simple', COALESCE(hindi, '')));

-- +migrate Down
DROP INDEX IF EXISTS verses_hindi_fts_idx;
DROP INDEX IF EXISTS verses_english_fts_idx;
