package memory

import (
	"context"
	"fmt"
	"time"

	"github.com/philippgille/chromem-go"
)

// ChromemStore 使用 chromem-go 实现 LanceDB 风格的向量存储
type ChromemStore struct {
	collection *chromem.Collection
	embedding  EmbeddingProvider
}

// NewChromemStore 创建 chromem 存储
func NewChromemStore(dbPath string, name string, embedding EmbeddingProvider) (*ChromemStore, error) {
	// 创建或加载 chromem 数据库
	db, err := chromem.NewPersistentDB(dbPath, false)
	if err != nil {
		return nil, fmt.Errorf("failed to create chromem db: %w", err)
	}

	// 创建 collection
	collection, err := db.GetOrCreateCollection(name, nil, embeddingFunc(embedding))
	if err != nil {
		return nil, fmt.Errorf("failed to create collection: %w", err)
	}

	return &ChromemStore{
		collection: collection,
		embedding:  embedding,
	}, nil
}

// embeddingFunc 将我们的 EmbeddingProvider 适配到 chromem 的函数签名
func embeddingFunc(provider EmbeddingProvider) chromem.EmbeddingFunc {
	return func(ctx context.Context, text string) ([]float32, error) {
		return provider.Embed(text)
	}
}

// AddChunk 添加文档块
func (s *ChromemStore) AddChunk(chunk MemoryChunk) error {
	// 生成 embedding（如果还没有）
	if chunk.Vector == nil {
		vector, err := s.embedding.Embed(chunk.Content)
		if err != nil {
			return fmt.Errorf("failed to embed chunk: %w", err)
		}
		chunk.Vector = vector
	}

	// 创建 metadata
	metadata := map[string]string{
		"source_id":    chunk.SourceID,
		"source_path":  chunk.SourcePath,
		"keywords":     joinKeywords(chunk.Keywords),
		"created_at":   chunk.CreatedAt.Format(time.RFC3339),
		"modified_at":  chunk.ModifiedAt.Format(time.RFC3339),
	}

	// 添加文档到 collection
	ctx := context.Background()
	err := s.collection.AddDocument(ctx, chromem.Document{
		ID:        chunk.ID,
		Content:   chunk.Content,
		Metadata:  metadata,
		Embedding: chunk.Vector,
	})

	return err
}

// Search 搜索文档
func (s *ChromemStore) Search(query string, config MemorySearchConfig) ([]MemorySearchResult, error) {
	ctx := context.Background()

	// 使用 chromem 进行向量搜索
	results, err := s.collection.Query(ctx, query, config.MaxResults, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	// 转换为我们的结果格式
	var searchResults []MemorySearchResult
	for _, result := range results {
		chunk := MemoryChunk{
			ID:         result.ID,
			Content:    result.Content,
			SourceID:   result.Metadata["source_id"],
			SourcePath: result.Metadata["source_path"],
			Vector:     result.Embedding,
		}

		// 解析时间
		if createdAt, ok := result.Metadata["created_at"]; ok {
			chunk.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		}
		if modifiedAt, ok := result.Metadata["modified_at"]; ok {
			chunk.ModifiedAt, _ = time.Parse(time.RFC3339, modifiedAt)
		}

		searchResults = append(searchResults, MemorySearchResult{
			Chunk:      chunk,
			Score:      float64(result.Similarity),
			SourceType: "vector",
		})
	}

	return searchResults, nil
}

// DeleteChunk 删除文档
func (s *ChromemStore) DeleteChunk(id string) error {
	ctx := context.Background()
	return s.collection.Delete(ctx, nil, nil, id)
}

// GetChunk 获取文档
func (s *ChromemStore) GetChunk(id string) (*MemoryChunk, error) {
	return nil, fmt.Errorf("GetChunk not implemented for ChromemStore")
}

// Count 返回文档数量
func (s *ChromemStore) Count() int {
	return s.collection.Count()
}

// Close 关闭存储
func (s *ChromemStore) Close() error {
	// chromem 是持久化的，不需要显式关闭
	return nil
}

// joinKeywords 将关键词数组连接成字符串
func joinKeywords(keywords []string) string {
	result := ""
	for i, kw := range keywords {
		if i > 0 {
			result += ","
		}
		result += kw
	}
	return result
}
