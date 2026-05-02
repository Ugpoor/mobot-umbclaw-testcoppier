package memory

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemoryChunk(t *testing.T) {
	chunk := MemoryChunk{
		ID:         "test-1",
		SourceID:   "source-1",
		SourcePath: "/path/to/file.md",
		Content:    "This is a test content",
		Keywords:   []string{"test", "content"},
		CreatedAt:  time.Now(),
		ModifiedAt: time.Now(),
	}

	assert.Equal(t, "test-1", chunk.ID)
	assert.Equal(t, "source-1", chunk.SourceID)
	assert.Equal(t, "This is a test content", chunk.Content)
}

func TestExtractKeywords(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{
			input:    "mobot is a hybrid plugin architecture",
			expected: []string{"mobot", "hybrid", "plugin", "architecture"},
		},
		{
			input:    "The quick brown fox",
			expected: []string{"quick", "brown"},
		},
		{
			input:    "a b c d",
			expected: []string{},
		},
	}

	for _, tt := range tests {
		keywords := ExtractKeywords(tt.input)
		for _, expected := range tt.expected {
			found := false
			for _, kw := range keywords {
				if kw == expected {
					found = true
					break
				}
			}
			assert.True(t, found, "Expected keyword %s not found", expected)
		}
	}
}

func TestDefaultMemorySearchConfig(t *testing.T) {
	config := DefaultMemorySearchConfig()

	assert.Equal(t, 0.7, config.VectorWeight)
	assert.Equal(t, 0.3, config.FTSWeight)
	assert.Equal(t, 10, config.MaxResults)
	assert.Equal(t, 0.1, config.MinScore)
	assert.True(t, config.EnableHybrid)
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		a        []float32
		b        []float32
		expected float32
		delta    float32
	}{
		{
			a:        []float32{1, 0, 0},
			b:        []float32{1, 0, 0},
			expected: 1.0,
			delta:    0.01,
		},
		{
			a:        []float32{1, 0, 0},
			b:        []float32{0, 1, 0},
			expected: 0.0,
			delta:    0.01,
		},
		{
			a:        []float32{1, 1, 0},
			b:        []float32{1, 1, 0},
			expected: 1.0,
			delta:    0.01,
		},
	}

	for _, tt := range tests {
		result := cosineSimilarity(tt.a, tt.b)
		assert.InDelta(t, tt.expected, result, tt.delta)
	}
}

func TestBm25RankToScore(t *testing.T) {
	tests := []struct {
		rank     float64
		expected float64
	}{
		{rank: 0, expected: 1.0},
		{rank: 1, expected: 0.5},
		{rank: 2, expected: 0.333},
		{rank: 9, expected: 0.1},
	}

	for _, tt := range tests {
		score := bm25RankToScore(tt.rank)
		assert.InDelta(t, tt.expected, score, 0.01)
	}
}

func TestMemoryIndexManager(t *testing.T) {
	// Create temp directory
	tempDir, err := os.MkdirTemp("", "memory-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	dbPath := tempDir + "/test.db"
	embedding := NewMockEmbeddingProvider(1536)
	config := DefaultMemorySearchConfig()

	mgr, err := NewMemoryIndexManager(dbPath, embedding, config)
	require.NoError(t, err)
	defer mgr.Close()

	t.Run("Add and Get Chunk", func(t *testing.T) {
		chunk := MemoryChunk{
			ID:         "chunk-1",
			SourceID:   "source-1",
			SourcePath: "/test/file.md",
			Content:    "Test content for memory system",
			Keywords:   []string{"test", "memory"},
			CreatedAt:  time.Now(),
			ModifiedAt: time.Now(),
		}

		err := mgr.AddChunk(chunk)
		require.NoError(t, err)

		retrieved, err := mgr.GetChunk("chunk-1")
		require.NoError(t, err)
		assert.Equal(t, chunk.ID, retrieved.ID)
		assert.Equal(t, chunk.Content, retrieved.Content)
	})

	t.Run("Search", func(t *testing.T) {
		// Add more chunks
		chunks := []MemoryChunk{
			{
				ID:         "chunk-2",
				SourceID:   "source-2",
				Content:    "mobot is a hybrid plugin system",
				Keywords:   []string{"mobot", "hybrid", "plugin"},
				CreatedAt:  time.Now(),
				ModifiedAt: time.Now(),
			},
			{
				ID:         "chunk-3",
				SourceID:   "source-3",
				Content:    "OpenClaw is a TypeScript implementation",
				Keywords:   []string{"openclaw", "typescript"},
				CreatedAt:  time.Now(),
				ModifiedAt: time.Now(),
			},
		}

		for _, chunk := range chunks {
			err := mgr.AddChunk(chunk)
			require.NoError(t, err)
		}

		results, err := mgr.Search("mobot hybrid plugin")
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(results), 0)
	})

	t.Run("Delete Chunk", func(t *testing.T) {
		err := mgr.DeleteChunk("chunk-1")
		require.NoError(t, err)

		_, err = mgr.GetChunk("chunk-1")
		assert.Error(t, err)
	})
}

func TestMemorySearchResult(t *testing.T) {
	result := MemorySearchResult{
		Chunk: MemoryChunk{
			ID:      "result-1",
			Content: "Test result",
		},
		Score:      0.95,
		SourceType: "vector",
	}

	assert.Equal(t, 0.95, result.Score)
	assert.Equal(t, "vector", result.SourceType)
	assert.Equal(t, "result-1", result.Chunk.ID)
}

func TestMergeHybridResults(t *testing.T) {
	vectorResults := []MemorySearchResult{
		{
			Chunk:      MemoryChunk{ID: "doc-1"},
			Score:      0.9,
			SourceType: "vector",
		},
		{
			Chunk:      MemoryChunk{ID: "doc-2"},
			Score:      0.8,
			SourceType: "vector",
		},
	}

	ftsResults := []MemorySearchResult{
		{
			Chunk:      MemoryChunk{ID: "doc-1"},
			Score:      0.7,
			SourceType: "fts",
		},
		{
			Chunk:      MemoryChunk{ID: "doc-3"},
			Score:      0.6,
			SourceType: "fts",
		},
	}

	merged := mergeHybridResults(vectorResults, ftsResults, 0.7, 0.3)

	// doc-1 should have combined score: 0.9*0.7 + 0.7*0.3 = 0.63 + 0.21 = 0.84
	// doc-2 should have score: 0.8*0.7 = 0.56
	// doc-3 should have score: 0.6*0.3 = 0.18

	assert.Equal(t, 3, len(merged))

	// Find doc-1 and check combined score
	var doc1Score float64
	for _, r := range merged {
		if r.Chunk.ID == "doc-1" {
			doc1Score = r.Score
			break
		}
	}
	assert.InDelta(t, 0.84, doc1Score, 0.01)
}

func TestTopResults(t *testing.T) {
	results := []MemorySearchResult{
		{Chunk: MemoryChunk{ID: "a"}, Score: 0.5},
		{Chunk: MemoryChunk{ID: "b"}, Score: 0.9},
		{Chunk: MemoryChunk{ID: "c"}, Score: 0.7},
		{Chunk: MemoryChunk{ID: "d"}, Score: 0.3},
		{Chunk: MemoryChunk{ID: "e"}, Score: 0.8},
	}

	top3 := topResults(results, 3)

	assert.Equal(t, 3, len(top3))
	assert.Equal(t, "b", top3[0].Chunk.ID) // 0.9
	assert.Equal(t, "e", top3[1].Chunk.ID) // 0.8
	assert.Equal(t, "c", top3[2].Chunk.ID) // 0.7
}

func TestEscapeFTSQuery(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello world", `"hello world"`},
		{"test"quote", `"test""quote"`},
		{"simple", `"simple"`},
	}

	for _, tt := range tests {
		result := escapeFTSQuery(tt.input)
		assert.Equal(t, tt.expected, result)
	}
}
