package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/pgvector/pgvector-go"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

var ErrNotFound = errors.New("not found")

// Chapter represents chapter metadata.
type Chapter struct {
	ID         int    `json:"id"`
	NameEN     string `json:"name_en"`
	NameHI     string `json:"name_hi,omitempty"`
	SummaryEN  string `json:"summary_en,omitempty"`
	SummaryHI  string `json:"summary_hi,omitempty"`
	VerseCount int    `json:"verse_count"`
}

// Verse represents a Bhagavad Gita verse and translations.
type Verse struct {
	ID              string `json:"id"`
	ChapterID       int    `json:"chapter_id"`
	VerseNumber     int    `json:"verse_number"`
	Sanskrit        string `json:"sanskrit"`
	Transliteration string `json:"transliteration"`
	English         string `json:"english"`
	Hindi           string `json:"hindi"`
}

type VerseWithScore struct {
	Verse Verse
	Score float64
}

type SearchHit struct {
	Verse         Verse    `json:"verse"`
	Source        string   `json:"source"`
	HybridScore   float64  `json:"hybrid_score"`
	KeywordRank   *int     `json:"keyword_rank,omitempty"`
	SemanticRank  *int     `json:"semantic_rank,omitempty"`
	KeywordScore  *float64 `json:"keyword_score,omitempty"`
	SemanticScore *float64 `json:"semantic_score,omitempty"`
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *Store) ListChapters(ctx context.Context) ([]Chapter, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, name_en, COALESCE(name_hi, ''), COALESCE(summary_en, ''), COALESCE(summary_hi, ''), verse_count
            FROM chapters
            ORDER BY id`,
	)
	if err != nil {
		return nil, fmt.Errorf("list chapters: %w", err)
	}
	defer rows.Close()

	var chapters []Chapter
	for rows.Next() {
		var ch Chapter
		if err := rows.Scan(&ch.ID, &ch.NameEN, &ch.NameHI, &ch.SummaryEN, &ch.SummaryHI, &ch.VerseCount); err != nil {
			return nil, fmt.Errorf("scan chapter: %w", err)
		}
		chapters = append(chapters, ch)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chapters: %w", err)
	}

	return chapters, nil
}

func (s *Store) GetChapterWithVerses(ctx context.Context, chapterID int) (Chapter, []Verse, error) {
	var ch Chapter
	row := s.db.QueryRowContext(
		ctx,
		`SELECT id, name_en, COALESCE(name_hi, ''), COALESCE(summary_en, ''), COALESCE(summary_hi, ''), verse_count
			FROM chapters
			WHERE id = $1`,
		chapterID,
	)

	if err := row.Scan(&ch.ID, &ch.NameEN, &ch.NameHI, &ch.SummaryEN, &ch.SummaryHI, &ch.VerseCount); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Chapter{}, nil, ErrNotFound
		}
		return Chapter{}, nil, fmt.Errorf("get chapter: %w", err)
	}

	verses, err := s.listVersesByChapter(ctx, chapterID)
	if err != nil {
		return Chapter{}, nil, err
	}

	return ch, verses, nil
}

func (s *Store) GetVerse(ctx context.Context, chapterID, verseNumber int) (Verse, error) {
	row := s.db.QueryRowContext(
		ctx,
		`SELECT id, chapter_id, verse_number, COALESCE(sanskrit, ''), COALESCE(transliteration, ''), COALESCE(english, ''), COALESCE(hindi, '')
			FROM verses
			WHERE chapter_id = $1 AND verse_number = $2`,
		chapterID,
		verseNumber,
	)

	var verse Verse
	if err := row.Scan(&verse.ID, &verse.ChapterID, &verse.VerseNumber, &verse.Sanskrit, &verse.Transliteration, &verse.English, &verse.Hindi); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Verse{}, ErrNotFound
		}
		return Verse{}, fmt.Errorf("get verse: %w", err)
	}

	return verse, nil
}

// SearchVerses performs a simple keyword search on selected language columns.
func (s *Store) SearchVerses(ctx context.Context, query, lang string, limit int) ([]Verse, error) {
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	column := "english"
	if lang == "hi" {
		column = "hindi"
	}

	pattern := fmt.Sprintf("%%%s%%", query)

	stmt := fmt.Sprintf(`SELECT id, chapter_id, verse_number, COALESCE(sanskrit, ''), COALESCE(transliteration, ''), COALESCE(english, ''), COALESCE(hindi, '')
		FROM verses
		WHERE %s ILIKE $1
		ORDER BY chapter_id, verse_number
		LIMIT $2`, column)

	rows, err := s.db.QueryContext(ctx, stmt, pattern, limit)
	if err != nil {
		return nil, fmt.Errorf("search verses: %w", err)
	}
	defer rows.Close()

	var verses []Verse
	for rows.Next() {
		var verse Verse
		if err := rows.Scan(&verse.ID, &verse.ChapterID, &verse.VerseNumber, &verse.Sanskrit, &verse.Transliteration, &verse.English, &verse.Hindi); err != nil {
			return nil, fmt.Errorf("scan verse: %w", err)
		}
		verses = append(verses, verse)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search results: %w", err)
	}

	return verses, nil
}

func (s *Store) RandomVerse(ctx context.Context) (Verse, error) {
	row := s.db.QueryRowContext(
		ctx,
		`SELECT id, chapter_id, verse_number, COALESCE(sanskrit, ''), COALESCE(transliteration, ''), COALESCE(english, ''), COALESCE(hindi, '')
			FROM verses
			ORDER BY random()
			LIMIT 1`,
	)

	var verse Verse
	if err := row.Scan(&verse.ID, &verse.ChapterID, &verse.VerseNumber, &verse.Sanskrit, &verse.Transliteration, &verse.English, &verse.Hindi); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Verse{}, ErrNotFound
		}
		return Verse{}, fmt.Errorf("random verse: %w", err)
	}

	return verse, nil
}

func (s *Store) listVersesByChapter(ctx context.Context, chapterID int) ([]Verse, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, chapter_id, verse_number, COALESCE(sanskrit, ''), COALESCE(transliteration, ''), COALESCE(english, ''), COALESCE(hindi, '')
			FROM verses
			WHERE chapter_id = $1
			ORDER BY verse_number`,
		chapterID,
	)
	if err != nil {
		return nil, fmt.Errorf("list verses: %w", err)
	}
	defer rows.Close()

	var verses []Verse
	for rows.Next() {
		var verse Verse
		if err := rows.Scan(&verse.ID, &verse.ChapterID, &verse.VerseNumber, &verse.Sanskrit, &verse.Transliteration, &verse.English, &verse.Hindi); err != nil {
			return nil, fmt.Errorf("scan verse: %w", err)
		}
		verses = append(verses, verse)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate verses: %w", err)
	}

	return verses, nil
}

func (s *Store) GetVersesByIDs(ctx context.Context, ids []string) ([]Verse, error) {
	if len(ids) == 0 {
		return []Verse{}, nil
	}

	query := `SELECT id, chapter_id, verse_number, COALESCE(sanskrit, ''), COALESCE(transliteration, ''), COALESCE(english, ''), COALESCE(hindi, '')
		FROM verses
		WHERE id = ANY($1)
		ORDER BY chapter_id, verse_number`

	rows, err := s.db.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("query verses by ids: %w", err)
	}
	defer rows.Close()

	var verses []Verse
	for rows.Next() {
		var verse Verse
		if err := rows.Scan(&verse.ID, &verse.ChapterID, &verse.VerseNumber, &verse.Sanskrit, &verse.Transliteration, &verse.English, &verse.Hindi); err != nil {
			return nil, fmt.Errorf("scan verse: %w", err)
		}
		verses = append(verses, verse)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate verses: %w", err)
	}

	return verses, nil
}

func (s *Store) SemanticSearch(ctx context.Context, embedding []float32, limit int) ([]VerseWithScore, error) {
	if limit <= 0 {
		limit = 5
	} else if limit > 20 {
		limit = 20
	}

	vec := pgvector.NewVector(embedding)

	query := `
		SELECT 
			v.id, v.chapter_id, v.verse_number,
			COALESCE(v.sanskrit, ''), COALESCE(v.transliteration, ''),
			COALESCE(v.english, ''), COALESCE(v.hindi, ''),
			1 - (ve.embedding <=> $1) as similarity_score
		FROM verse_embeddings ve
		JOIN verses v ON ve.verse_id = v.id
		ORDER BY ve.embedding <=> $1
		LIMIT $2`

	rows, err := s.db.QueryContext(ctx, query, vec, limit)
	if err != nil {
		return nil, fmt.Errorf("semantic search query: %w", err)
	}
	defer rows.Close()

	var results []VerseWithScore
	for rows.Next() {
		var result VerseWithScore
		if err := rows.Scan(
			&result.Verse.ID,
			&result.Verse.ChapterID,
			&result.Verse.VerseNumber,
			&result.Verse.Sanskrit,
			&result.Verse.Transliteration,
			&result.Verse.English,
			&result.Verse.Hindi,
			&result.Score,
		); err != nil {
			return nil, fmt.Errorf("scan search result: %w", err)
		}
		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search results: %w", err)
	}

	return results, nil
}

func (s *Store) HybridSearch(ctx context.Context, queryText, lang string, embedding []float32, limit int, keywordWeight, semanticWeight float64) ([]SearchHit, error) {
	if limit <= 0 {
		limit = 10
	} else if limit > 50 {
		limit = 50
	}

	column := "english"
	if lang == "hi" {
		column = "hindi"
	}

	candidateLimit := limit * 4
	if candidateLimit < 20 {
		candidateLimit = 20
	} else if candidateLimit > 200 {
		candidateLimit = 200
	}

	vec := pgvector.NewVector(embedding)
	tsVector := fmt.Sprintf("to_tsvector('simple', COALESCE(v.%s, ''))", column)
	tsQuery := "plainto_tsquery('simple', $1)"

	stmt := fmt.Sprintf(`
		WITH keyword AS (
			SELECT
				v.id,
				row_number() OVER (
					ORDER BY %s DESC, v.chapter_id, v.verse_number
				) AS keyword_rank,
				ts_rank_cd(%s, %s) AS keyword_score
			FROM verses v
			WHERE %s @@ %s
				OR v.%s ILIKE ('%%' || $1 || '%%')
			ORDER BY keyword_score DESC, v.chapter_id, v.verse_number
			LIMIT $2
		),
		semantic AS (
			SELECT
				v.id,
				row_number() OVER (ORDER BY ve.embedding <=> $4) AS semantic_rank,
				1 - (ve.embedding <=> $4) AS semantic_score
			FROM verse_embeddings ve
			JOIN verses v ON ve.verse_id = v.id
			ORDER BY ve.embedding <=> $4
			LIMIT $2
		),
		merged AS (
			SELECT
				COALESCE(k.id, s.id) AS id,
				k.keyword_rank,
				s.semantic_rank,
				k.keyword_score,
				s.semantic_score,
				COALESCE($5::float8 / (60 + k.keyword_rank)::float8, 0)
					+ COALESCE($6::float8 / (60 + s.semantic_rank)::float8, 0) AS hybrid_score
			FROM keyword k
			FULL OUTER JOIN semantic s USING (id)
		)
		SELECT
			v.id, v.chapter_id, v.verse_number,
			COALESCE(v.sanskrit, ''), COALESCE(v.transliteration, ''),
			COALESCE(v.english, ''), COALESCE(v.hindi, ''),
			CASE
				WHEN m.keyword_rank IS NOT NULL AND m.semantic_rank IS NOT NULL THEN 'hybrid'
				WHEN m.keyword_rank IS NOT NULL THEN 'keyword'
				ELSE 'semantic'
			END AS source,
			m.hybrid_score,
			m.keyword_rank,
			m.semantic_rank,
			m.keyword_score,
			m.semantic_score
		FROM merged m
		JOIN verses v ON v.id = m.id
		ORDER BY m.hybrid_score DESC, v.chapter_id, v.verse_number
		LIMIT $3`,
		fmt.Sprintf("ts_rank_cd(%s, %s)", tsVector, tsQuery),
		tsVector,
		tsQuery,
		tsVector,
		tsQuery,
		column,
	)

	rows, err := s.db.QueryContext(ctx, stmt, queryText, candidateLimit, limit, vec, keywordWeight, semanticWeight)
	if err != nil {
		return nil, fmt.Errorf("hybrid search query: %w", err)
	}
	defer rows.Close()

	var results []SearchHit
	for rows.Next() {
		var hit SearchHit
		var keywordRank sql.NullInt64
		var semanticRank sql.NullInt64
		var keywordScore sql.NullFloat64
		var semanticScore sql.NullFloat64

		if err := rows.Scan(
			&hit.Verse.ID,
			&hit.Verse.ChapterID,
			&hit.Verse.VerseNumber,
			&hit.Verse.Sanskrit,
			&hit.Verse.Transliteration,
			&hit.Verse.English,
			&hit.Verse.Hindi,
			&hit.Source,
			&hit.HybridScore,
			&keywordRank,
			&semanticRank,
			&keywordScore,
			&semanticScore,
		); err != nil {
			return nil, fmt.Errorf("scan hybrid result: %w", err)
		}

		if keywordRank.Valid {
			rank := int(keywordRank.Int64)
			hit.KeywordRank = &rank
		}
		if semanticRank.Valid {
			rank := int(semanticRank.Int64)
			hit.SemanticRank = &rank
		}
		if keywordScore.Valid {
			score := keywordScore.Float64
			hit.KeywordScore = &score
		}
		if semanticScore.Valid {
			score := semanticScore.Float64
			hit.SemanticScore = &score
		}

		results = append(results, hit)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate hybrid results: %w", err)
	}

	return results, nil
}
