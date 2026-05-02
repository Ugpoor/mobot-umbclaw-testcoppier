package memory

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockEmbeddingProvider(t *testing.T) {
	provider := NewMockEmbeddingProvider(1536)

	t.Run("GetDimensions", func(t *testing.T) {
		dims := provider.GetDimensions()
		assert.Equal(t, 1536, dims)
	})

	t.Run("Embed", func(t *testing.T) {
		embedding, err := provider.Embed("test text")
		require.NoError(t, err)
		assert.Equal(t, 1536, len(embedding))

		// All values should be 0.5
		for _, v := range embedding {
			assert.Equal(t, float32(0.5), v)
		}
	})

	t.Run("EmbedBatch", func(t *testing.T) {
		texts := []string{"text1", "text2", "text3"}
		embeddings, err := provider.EmbedBatch(texts)
		require.NoError(t, err)
		assert.Equal(t, 3, len(embeddings))

		for _, emb := range embeddings {
			assert.Equal(t, 1536, len(emb))
		}
	})
}

func TestEmbeddingProviderFactory(t *testing.T) {
	factory := NewEmbeddingProviderFactory()

	t.Run("Register and Get Provider", func(t *testing.T) {
		mockProvider := NewMockEmbeddingProvider(1536)
		factory.RegisterProvider(EmbeddingProviderOpenAI, mockProvider)

		provider, err := factory.GetProvider(EmbeddingProviderOpenAI)
		require.NoError(t, err)
		assert.Equal(t, mockProvider, provider)
	})

	t.Run("Get Non-existent Provider", func(t *testing.T) {
		_, err := factory.GetProvider(EmbeddingProviderID("non-existent"))
		assert.Error(t, err)
	})

	t.Run("Get Default Provider", func(t *testing.T) {
		// Register OpenAI provider
		mockProvider := NewMockEmbeddingProvider(1536)
		factory.RegisterProvider(EmbeddingProviderOpenAI, mockProvider)

		defaultProvider := factory.GetDefaultProvider()
		assert.Equal(t, mockProvider, defaultProvider)
	})

	t.Run("Get Default Provider When Empty", func(t *testing.T) {
		emptyFactory := NewEmbeddingProviderFactory()
		defaultProvider := emptyFactory.GetDefaultProvider()
		assert.NotNil(t, defaultProvider)
		assert.Equal(t, 1536, defaultProvider.GetDimensions())
	})
}

func TestOpenAIEmbeddingProvider(t *testing.T) {
	t.Run("NewOpenAIEmbeddingProvider with text-embedding-3-small", func(t *testing.T) {
		provider := NewOpenAIEmbeddingProvider("test-api-key", "text-embedding-3-small")
		assert.Equal(t, 1536, provider.GetDimensions())
	})

	t.Run("NewOpenAIEmbeddingProvider with text-embedding-3-large", func(t *testing.T) {
		provider := NewOpenAIEmbeddingProvider("test-api-key", "text-embedding-3-large")
		assert.Equal(t, 3072, provider.GetDimensions())
	})
}

func TestEmbeddingProviderIDs(t *testing.T) {
	assert.Equal(t, EmbeddingProviderID("openai"), EmbeddingProviderOpenAI)
	assert.Equal(t, EmbeddingProviderID("mistral"), EmbeddingProviderMistral)
	assert.Equal(t, EmbeddingProviderID("anthropic"), EmbeddingProviderAnthropic)
}
