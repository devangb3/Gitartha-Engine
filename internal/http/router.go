package http

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/devang/Gitartha-Engine/internal/data"
	"github.com/devang/Gitartha-Engine/internal/search"
)

func NewRouter(store *data.Store, mlClient *search.MLClient) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	h := &handler{store: store, mlClient: mlClient}

	r.GET("/healthz", h.health)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/chapters", h.listChapters)
		v1.GET("/chapters/:chapter", h.getChapter)
		v1.GET("/chapters/:chapter/verses", h.listChapterVerses)
		v1.GET("/chapters/:chapter/verses/:verse", h.getVerse)
		v1.GET("/search", h.searchVerses)
		v1.GET("/semantic-search", h.semanticSearch)
		v1.GET("/hybrid-search", h.hybridSearch)
		v1.GET("/ask", h.ask)
		v1.GET("/random", h.randomVerse)
	}

	// Swagger documentation routes (static spec)
	r.StaticFile("/openapi/swagger.json", "./docs/swagger.json")
	r.StaticFile("/openapi/swagger.yaml", "./docs/swagger.yaml")
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/openapi/swagger.json")))

	return r
}

type handler struct {
	store    *data.Store
	mlClient *search.MLClient
}

func (h *handler) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.store.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unhealthy",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().UTC(),
	})
}

func (h *handler) listChapters(c *gin.Context) {
	chapters, err := h.store.ListChapters(c.Request.Context())
	if err != nil {
		h.internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"chapters": chapters})
}

func (h *handler) getChapter(c *gin.Context) {
	chapterNumber, err := parsePositiveInt(c.Param("chapter"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chapter number"})
		return
	}

	chapter, verses, err := h.store.GetChapterWithVerses(c.Request.Context(), chapterNumber)
	if err != nil {
		h.handleDataError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"chapter": chapter,
		"verses":  verses,
	})
}

func (h *handler) listChapterVerses(c *gin.Context) {
	chapterNumber, err := parsePositiveInt(c.Param("chapter"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chapter number"})
		return
	}

	_, verses, err := h.store.GetChapterWithVerses(c.Request.Context(), chapterNumber)
	if err != nil {
		h.handleDataError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"chapter": chapterNumber, "verses": verses})
}

func (h *handler) getVerse(c *gin.Context) {
	chapterNumber, err := parsePositiveInt(c.Param("chapter"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chapter number"})
		return
	}

	verseNumber, err := parsePositiveInt(c.Param("verse"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid verse number"})
		return
	}

	verse, err := h.store.GetVerse(c.Request.Context(), chapterNumber, verseNumber)
	if err != nil {
		h.handleDataError(c, err)
		return
	}

	c.JSON(http.StatusOK, verse)
}

func (h *handler) searchVerses(c *gin.Context) {
	query := c.Query("query")
	if len(query) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query must be at least 2 characters"})
		return
	}

	lang := c.DefaultQuery("lang", "en")
	if lang != "en" && lang != "hi" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "lang must be 'en' or 'hi'"})
		return
	}

	limitParam := c.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be an integer"})
		return
	}

	verses, err := h.store.SearchVerses(c.Request.Context(), query, lang, limit)
	if err != nil {
		h.internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"results": verses})
}

func (h *handler) randomVerse(c *gin.Context) {
	verse, err := h.store.RandomVerse(c.Request.Context())
	if err != nil {
		h.handleDataError(c, err)
		return
	}

	c.JSON(http.StatusOK, verse)
}

func (h *handler) handleDataError(c *gin.Context, err error) {
	if errors.Is(err, data.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	h.internalError(c, err)
}

func (h *handler) internalError(c *gin.Context, err error) {
	log.Printf("internal error: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}

func (h *handler) semanticSearch(c *gin.Context) {
	query := strings.TrimSpace(c.Query("query"))
	if len(query) < 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query must be at least 3 characters"})
		return
	}

	limit, err := parseBoundedInt(c.DefaultQuery("limit", "5"), 1, 20)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be between 1 and 20"})
		return
	}

	started := time.Now()
	embedding, err := h.mlClient.GenerateEmbedding(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "embedding generation failed"})
		return
	}

	results, err := h.store.SemanticSearch(c.Request.Context(), embedding, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "semantic search failed"})
		return
	}

	enrichedResults := make([]map[string]interface{}, len(results))
	for i, result := range results {
		enrichedResults[i] = map[string]interface{}{
			"verse":            result.Verse,
			"similarity_score": result.Score,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"query":      query,
		"mode":       "semantic",
		"limit":      limit,
		"latency_ms": elapsedMilliseconds(started),
		"results":    enrichedResults,
	})
}

func (h *handler) hybridSearch(c *gin.Context) {
	query := strings.TrimSpace(c.Query("query"))
	if len(query) < 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query must be at least 3 characters"})
		return
	}

	lang := c.DefaultQuery("lang", "en")
	if lang != "en" && lang != "hi" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "lang must be 'en' or 'hi'"})
		return
	}

	limit, err := parseBoundedInt(c.DefaultQuery("limit", "10"), 1, 50)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be between 1 and 50"})
		return
	}

	keywordWeight, semanticWeight, err := parseSearchWeights(
		c.DefaultQuery("keyword_weight", "0.35"),
		c.DefaultQuery("semantic_weight", "0.65"),
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "weights must be numbers between 0 and 1"})
		return
	}

	started := time.Now()
	results, err := h.runHybridSearch(c, query, lang, limit, keywordWeight, semanticWeight)
	if err != nil {
		h.internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"query":      query,
		"mode":       "hybrid",
		"lang":       lang,
		"limit":      limit,
		"latency_ms": elapsedMilliseconds(started),
		"weights": gin.H{
			"keyword":  keywordWeight,
			"semantic": semanticWeight,
		},
		"results": results,
	})
}

func (h *handler) ask(c *gin.Context) {
	query := strings.TrimSpace(c.Query("query"))
	if len(query) < 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query must be at least 3 characters"})
		return
	}

	limit, err := parseBoundedInt(c.DefaultQuery("limit", "5"), 1, 10)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be between 1 and 10"})
		return
	}

	lang := c.DefaultQuery("lang", "en")
	if lang != "en" && lang != "hi" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "lang must be 'en' or 'hi'"})
		return
	}

	started := time.Now()
	results, err := h.runHybridSearch(c, query, lang, limit, 0.3, 0.7)
	if err != nil {
		h.internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"query":      query,
		"mode":       "extractive",
		"answer":     buildExtractiveAnswer(results),
		"latency_ms": elapsedMilliseconds(started),
		"citations":  results,
	})
}

func (h *handler) runHybridSearch(c *gin.Context, query, lang string, limit int, keywordWeight, semanticWeight float64) ([]data.SearchHit, error) {
	embedding, err := h.mlClient.GenerateEmbedding(c.Request.Context(), query)
	if err != nil {
		return nil, fmt.Errorf("generate embedding: %w", err)
	}

	results, err := h.store.HybridSearch(c.Request.Context(), query, lang, embedding, limit, keywordWeight, semanticWeight)
	if err != nil {
		return nil, fmt.Errorf("hybrid search: %w", err)
	}

	return results, nil
}

func parsePositiveInt(value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	if n <= 0 {
		return 0, fmt.Errorf("value must be positive")
	}
	return n, nil
}

func parseBoundedInt(value string, minValue, maxValue int) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	if n < minValue || n > maxValue {
		return 0, fmt.Errorf("value must be between %d and %d", minValue, maxValue)
	}
	return n, nil
}

func parseSearchWeights(keywordValue, semanticValue string) (float64, float64, error) {
	keywordWeight, err := strconv.ParseFloat(keywordValue, 64)
	if err != nil {
		return 0, 0, err
	}
	semanticWeight, err := strconv.ParseFloat(semanticValue, 64)
	if err != nil {
		return 0, 0, err
	}
	if keywordWeight < 0 || keywordWeight > 1 || semanticWeight < 0 || semanticWeight > 1 {
		return 0, 0, fmt.Errorf("weights out of range")
	}

	total := keywordWeight + semanticWeight
	if total == 0 {
		return 0, 0, fmt.Errorf("weights must be positive")
	}

	return keywordWeight / total, semanticWeight / total, nil
}

func buildExtractiveAnswer(results []data.SearchHit) string {
	if len(results) == 0 {
		return "No matching passages were found for this query."
	}

	top := results[0].Verse
	text := top.English
	if text == "" {
		text = top.Hindi
	}
	if text == "" {
		return fmt.Sprintf("The strongest matching passage is Bhagavad Gita %d.%d.", top.ChapterID, top.VerseNumber)
	}

	return fmt.Sprintf("The strongest matching passage is Bhagavad Gita %d.%d: %s", top.ChapterID, top.VerseNumber, text)
}

func elapsedMilliseconds(started time.Time) float64 {
	return float64(time.Since(started).Microseconds()) / 1000
}
