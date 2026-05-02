package memory

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/zerolog/log"
)

const (
	vectorTable    = "chunks_vec"
	ftsTable       = "chunks_fts"
	cacheTable     = "embedding_cache"
	snippetMaxChars = 700
)

type MemoryIndexManager struct {
	db           *sql.DB
	embedding    EmbeddingProvider
	config       MemorySearchConfig
	mu           sync.RWMutex
	vectorDims   int
}

func NewMemoryIndexManager(dbPath string, embedding EmbeddingProvider, config MemorySearchConfig) (*MemoryIndexManager, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	mgr := &MemoryIndexManager{
		db:         db,
		embedding:  embedding,
		config:     config,
		vectorDims: embedding.GetDimensions(),
	}

	if err := mgr.ensureSchema(); err != nil {
		return nil, err
	}

	return mgr, nil
}

func (m *MemoryIndexManager) ensureSchema() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	schema := []string{
		`CREATE TABLE IF NOT EXISTS chunks_vec (
			id TEXT PRIMARY KEY,
			source_id TEXT,
			source_path TEXT,
			content TEXT,
			keywords TEXT,
			vector BLOB,
			created_at DATETIME,
			modified_at DATETIME
		)`,
		`CREATE VIRTUAL TABLE IF NOT EXISTS chunks_fts USING fts5(
			content, keywords, content=chunks_vec, content_rowid=rowid
		)`,
		`CREATE TABLE IF NOT EXISTS embedding_cache (
			text_hash TEXT PRIMARY KEY,
			embedding BLOB,
			created_at DATETIME
		)`,
		`CREATE INDEX IF NOT EXISTS idx_chunks_source ON chunks_vec(source_id)`,
	}

	for _, stmt := range schema {
		if _, err := m.db.Exec(stmt); err != nil {
			return fmt.Errorf("failed to execute schema: %w", err)
		}
	}

	return nil
}

func (m *MemoryIndexManager) AddChunk(chunk MemoryChunk) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	vectorBlob, err := json.Marshal(chunk.Vector)
	if err != nil {
		return err
	}

	keywordsJSON, _ := json.Marshal(chunk.Keywords)

	_, err = tx.Exec(`
		INSERT OR REPLACE INTO chunks_vec 
		(id, source_id, source_path, content, keywords, vector, created_at, modified_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, chunk.ID, chunk.SourceID, chunk.SourcePath, chunk.Content, keywordsJSON, vectorBlob,
		chunk.CreatedAt, chunk.ModifiedAt)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		INSERT OR REPLACE INTO chunks_fts (rowid, content, keywords)
		VALUES ((SELECT rowid FROM chunks_vec WHERE id = ?), ?, ?)
	`, chunk.ID, chunk.Content, keywordsJSON)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (m *MemoryIndexManager) Search(query string, config ...MemorySearchConfig) ([]MemorySearchResult, error) {
	cfg := m.config
	if len(config) > 0 {
		cfg = config[0]
	}

	if cfg.EnableHybrid {
		return m.hybridSearch(query, cfg)
	}
	return m.vectorSearch(query, cfg)
}

func (m *MemoryIndexManager) vectorSearch(query string, config MemorySearchConfig) ([]MemorySearchResult, error) {
	queryVector, err := m.getEmbedding(query)
	if err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	rows, err := m.db.Query(`
		SELECT id, source_id, source_path, content, keywords, vector, created_at, modified_at
		FROM chunks_vec
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []MemorySearchResult
	for rows.Next() {
		var chunk MemoryChunk
		var vectorBlob, keywordsJSON []byte
		if err := rows.Scan(&chunk.ID, &chunk.SourceID, &chunk.SourcePath,
			&chunk.Content, &keywordsJSON, &vectorBlob,
			&chunk.CreatedAt, &chunk.ModifiedAt); err != nil {
			continue
		}

		json.Unmarshal(vectorBlob, &chunk.Vector)
		json.Unmarshal(keywordsJSON, &chunk.Keywords)

		score := cosineSimilarity(queryVector, chunk.Vector)
		if float64(score) >= config.MinScore {
			results = append(results, MemorySearchResult{
				Chunk:      chunk,
				Score:      float64(score),
				SourceType: "vector",
			})
		}
	}

	results = topResults(results, config.MaxResults)
	return results, nil
}

func (m *MemoryIndexManager) ftsSearch(query string, config MemorySearchConfig) ([]MemorySearchResult, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	rows, err := m.db.Query(`
		SELECT c.id, c.source_id, c.source_path, c.content, c.keywords, c.vector, 
		       c.created_at, c.modified_at, rank
		FROM chunks_fts f
		JOIN chunks_vec c ON f.rowid = c.rowid
		WHERE chunks_fts MATCH ?
		ORDER BY rank
		LIMIT ?
	`, escapeFTSQuery(query), config.MaxResults)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []MemorySearchResult
	for rows.Next() {
		var chunk MemoryChunk
		var vectorBlob, keywordsJSON []byte
		var rank float64
		if err := rows.Scan(&chunk.ID, &chunk.SourceID, &chunk.SourcePath,
			&chunk.Content, &keywordsJSON, &vectorBlob,
			&chunk.CreatedAt, &chunk.ModifiedAt, &rank); err != nil {
			continue
		}

		json.Unmarshal(vectorBlob, &chunk.Vector)
		json.Unmarshal(keywordsJSON, &chunk.Keywords)

		score := bm25RankToScore(rank)
		results = append(results, MemorySearchResult{
			Chunk:      chunk,
			Score:      score,
			SourceType: "fts",
		})
	}

	return results, nil
}

func (m *MemoryIndexManager) hybridSearch(query string, config MemorySearchConfig) ([]MemorySearchResult, error) {
	vectorResults, _ := m.vectorSearch(query, config)
	ftsResults, _ := m.ftsSearch(query, config)

	merged := mergeHybridResults(vectorResults, ftsResults, config.VectorWeight, config.FTSWeight)
	return topResults(merged, config.MaxResults), nil
}

func (m *MemoryIndexManager) getEmbedding(text string) ([]float32, error) {
	cached, err := m.getCachedEmbedding(text)
	if err == nil {
		return cached, nil
	}

	embedding, err := m.embedding.Embed(text)
	if err != nil {
		return nil, err
	}

	m.cacheEmbedding(text, embedding)
	return embedding, nil
}

func (m *MemoryIndexManager) getCachedEmbedding(text string) ([]float32, error) {
	var embeddingBlob []byte
	hash := textHash(text)
	
	m.mu.RLock()
	defer m.mu.RUnlock()

	err := m.db.QueryRow(`
		SELECT embedding FROM embedding_cache WHERE text_hash = ?
	`, hash).Scan(&embeddingBlob)
	
	if err != nil {
		return nil, err
	}

	var embedding []float32
	json.Unmarshal(embeddingBlob, &embedding)
	return embedding, nil
}

func (m *MemoryIndexManager) cacheEmbedding(text string, embedding []float32) {
	hash := textHash(text)
	embeddingBlob, _ := json.Marshal(embedding)

	m.mu.Lock()
	defer m.mu.Unlock()

	m.db.Exec(`
		INSERT OR REPLACE INTO embedding_cache (text_hash, embedding, created_at)
		VALUES (?, ?, ?)
	`, hash, embeddingBlob, time.Now())
}

func (m *MemoryIndexManager) Close() error {
	return m.db.Close()
}

func cosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}

	var dot, normA, normB float32
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dot / (float32(math.Sqrt(float64(normA))) * float32(math.Sqrt(float64(normB))))
}

func bm25RankToScore(rank float64) float64 {
	return 1.0 / (1.0 + rank)
}

func escapeFTSQuery(query string) string {
	query = strings.ReplaceAll(query, `"`, `""`)
	return `"` + query + `"`
}

func textHash(text string) string {
	return fmt.Sprintf("%x", text)
}

func mergeHybridResults(vector, fts []MemorySearchResult, vectorWeight, ftsWeight float64) []MemorySearchResult {
	scores := make(map[string]MemorySearchResult)
	
	for _, r := range vector {
		scores[r.Chunk.ID] = MemorySearchResult{
			Chunk:      r.Chunk,
			Score:      r.Score * vectorWeight,
			SourceType: "hybrid",
		}
	}
	
	for _, r := range fts {
		if existing, ok := scores[r.Chunk.ID]; ok {
			existing.Score += r.Score * ftsWeight
			scores[r.Chunk.ID] = existing
		} else {
			scores[r.Chunk.ID] = MemorySearchResult{
				Chunk:      r.Chunk,
				Score:      r.Score * ftsWeight,
				SourceType: "hybrid",
			}
		}
	}
	
	var results []MemorySearchResult
	for _, r := range scores {
		results = append(results, r)
	}
	
	return results
}

func topResults(results []MemorySearchResult, limit int) []MemorySearchResult {
	for i := range results {
		for j := i + 1; j < len(results); j++ {
			if results[j].Score > results[i].Score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}
	
	if len(results) > limit {
		return results[:limit]
	}
	return results
}

func DefaultMemorySearchConfig() MemorySearchConfig {
	return MemorySearchConfig{
		VectorWeight: 0.7,
		FTSWeight:    0.3,
		MaxResults:   10,
		MinScore:     0.1,
		EnableHybrid: true,
	}
}

func ExtractKeywords(text string) []string {
	words := strings.Fields(text)
	keywords := make(map[string]bool)
	for _, word := range words {
		word = strings.ToLower(strings.Trim(word, `.,;!?'"`))
		if len(word) > 3 {
			keywords[word] = true
		}
	}
	
	var result []string
	for k := range keywords {
		result = append(result, k)
	}
	return result
}

func (m *MemoryIndexManager) DeleteChunk(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`DELETE FROM chunks_vec WHERE id = ?`, id)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`DELETE FROM chunks_fts WHERE rowid IN (SELECT rowid FROM chunks_vec WHERE id = ?)`, id)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (m *MemoryIndexManager) GetChunk(id string) (*MemoryChunk, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var chunk MemoryChunk
	var vectorBlob, keywordsJSON []byte
	
	err := m.db.QueryRow(`
		SELECT id, source_id, source_path, content, keywords, vector, created_at, modified_at
		FROM chunks_vec WHERE id = ?
	`, id).Scan(&chunk.ID, &chunk.SourceID, &chunk.SourcePath,
		&chunk.Content, &keywordsJSON, &vectorBlob,
		&chunk.CreatedAt, &chunk.ModifiedAt)
	
	if err != nil {
		return nil, err
	}

	json.Unmarshal(vectorBlob, &chunk.Vector)
	json.Unmarshal(keywordsJSON, &chunk.Keywords)
	
	return &chunk, nil
}

func (m *MemoryIndexManager) Sync(progress func(update MemorySyncProgressUpdate)) error {
	log.Info().Msg("Starting memory sync")
	if progress != nil {
		progress(MemorySyncProgressUpdate{Total: 1, Current: 1, Action: "sync_complete"})
	}
	return nil
}
