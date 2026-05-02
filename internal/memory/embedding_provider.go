package memory

import (
	"context"
	"fmt"

	"github.com/sashabaranov/go-openai"
)

type OpenAIEmbeddingProvider struct {
	client     *openai.Client
	model      string
	dimensions int
}

func NewOpenAIEmbeddingProvider(apiKey string, model string) *OpenAIEmbeddingProvider {
	client := openai.NewClient(apiKey)
	
	dimensions := 1536
	if model == "text-embedding-3-large" {
		dimensions = 3072
	}

	return &OpenAIEmbeddingProvider{
		client:     client,
		model:      model,
		dimensions: dimensions,
	}
}

func (p *OpenAIEmbeddingProvider) Embed(text string) ([]float32, error) {
	ctx := context.Background()
	
	resp, err := p.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Model: openai.EmbeddingModel(p.model),
		Input: []string{text},
	})
	if err != nil {
		return nil, fmt.Errorf("embedding request failed: %w", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no embedding data returned")
	}

	return resp.Data[0].Embedding, nil
}

func (p *OpenAIEmbeddingProvider) EmbedBatch(texts []string) ([][]float32, error) {
	ctx := context.Background()
	
	resp, err := p.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Model: openai.EmbeddingModel(p.model),
		Input: texts,
	})
	if err != nil {
		return nil, fmt.Errorf("batch embedding request failed: %w", err)
	}

	embeddings := make([][]float32, len(resp.Data))
	for i, data := range resp.Data {
		embeddings[i] = data.Embedding
	}

	return embeddings, nil
}

func (p *OpenAIEmbeddingProvider) GetDimensions() int {
	return p.dimensions
}

type MockEmbeddingProvider struct {
	dimensions int
}

func NewMockEmbeddingProvider(dimensions int) *MockEmbeddingProvider {
	return &MockEmbeddingProvider{dimensions: dimensions}
}

func (p *MockEmbeddingProvider) Embed(text string) ([]float32, error) {
	embedding := make([]float32, p.dimensions)
	for i := range embedding {
		embedding[i] = 0.5
	}
	return embedding, nil
}

func (p *MockEmbeddingProvider) EmbedBatch(texts []string) ([][]float32, error) {
	embeddings := make([][]float32, len(texts))
	for i := range texts {
		embedding, _ := p.Embed(texts[i])
		embeddings[i] = embedding
	}
	return embeddings, nil
}

func (p *MockEmbeddingProvider) GetDimensions() int {
	return p.dimensions
}

type EmbeddingProviderFactory struct {
	providers map[EmbeddingProviderID]EmbeddingProvider
}

func NewEmbeddingProviderFactory() *EmbeddingProviderFactory {
	return &EmbeddingProviderFactory{
		providers: make(map[EmbeddingProviderID]EmbeddingProvider),
	}
}

func (f *EmbeddingProviderFactory) RegisterProvider(id EmbeddingProviderID, provider EmbeddingProvider) {
	f.providers[id] = provider
}

func (f *EmbeddingProviderFactory) GetProvider(id EmbeddingProviderID) (EmbeddingProvider, error) {
	provider, ok := f.providers[id]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", id)
	}
	return provider, nil
}

func (f *EmbeddingProviderFactory) GetDefaultProvider() EmbeddingProvider {
	if provider, ok := f.providers[EmbeddingProviderOpenAI]; ok {
		return provider
	}
	for _, p := range f.providers {
		return p
	}
	return NewMockEmbeddingProvider(1536)
}
