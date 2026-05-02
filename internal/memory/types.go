package memory

import (
	"time"
)

type MemoryChunk struct {
	ID          string
	SourceID    string
	SourcePath  string
	Content     string
	Keywords    []string
	Vector      []float32
	CreatedAt   time.Time
	ModifiedAt  time.Time
}

type MemorySearchResult struct {
	Chunk      MemoryChunk
	Score      float64
	SourceType string
}

type MemorySource struct {
	ID         string
	Path       string
	Type       string
	ModifiedAt time.Time
}

type MemorySyncProgressUpdate struct {
	Total    int
	Current  int
	Action   string
	SourceID string
}

type EmbeddingProvider interface {
	Embed(text string) ([]float32, error)
	EmbedBatch(texts []string) ([][]float32, error)
	GetDimensions() int
}

type EmbeddingProviderID string

const (
	EmbeddingProviderOpenAI   EmbeddingProviderID = "openai"
	EmbeddingProviderMistral  EmbeddingProviderID = "mistral"
	EmbeddingProviderAnthropic EmbeddingProviderID = "anthropic"
)

type MemorySearchConfig struct {
	VectorWeight     float64
	FTSWeight        float64
	MaxResults       int
	MinScore         float64
	EnableHybrid     bool
}
