package memory

import (
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
)

// ChromemMemoryManager 使用 chromem 的 Memory Manager
type ChromemMemoryManager struct {
	store     *ChromemStore
	embedding EmbeddingProvider
	config    MemorySearchConfig
}

// NewChromemMemoryManager 创建 chromem 版本的 Memory Manager
func NewChromemMemoryManager(dbPath string, collection string, embedding EmbeddingProvider, config MemorySearchConfig) (*ChromemMemoryManager, error) {
	store, err := NewChromemStore(dbPath, collection, embedding)
	if err != nil {
		return nil, fmt.Errorf("failed to create chromem store: %w", err)
	}

	return &ChromemMemoryManager{
		store:     store,
		embedding: embedding,
		config:    config,
	}, nil
}

// AddChunk 添加文档块
func (m *ChromemMemoryManager) AddChunk(chunk MemoryChunk) error {
	// 生成 embedding（如果还没有）
	if chunk.Vector == nil || len(chunk.Vector) == 0 {
		vector, err := m.embedding.Embed(chunk.Content)
		if err != nil {
			return fmt.Errorf("failed to embed chunk: %w", err)
		}
		chunk.Vector = vector
	}

	// 提取关键词（如果还没有）
	if len(chunk.Keywords) == 0 {
		chunk.Keywords = ExtractKeywords(chunk.Content)
	}

	// 设置时间
	if chunk.CreatedAt.IsZero() {
		chunk.CreatedAt = time.Now()
	}
	if chunk.ModifiedAt.IsZero() {
		chunk.ModifiedAt = time.Now()
	}

	return m.store.AddChunk(chunk)
}

// Search 搜索文档
func (m *ChromemMemoryManager) Search(query string, config ...MemorySearchConfig) ([]MemorySearchResult, error) {
	cfg := m.config
	if len(config) > 0 {
		cfg = config[0]
	}

	results, err := m.store.Search(query, cfg)
	if err != nil {
		return nil, err
	}

	// 过滤低于最小分数的结果
	var filtered []MemorySearchResult
	for _, r := range results {
		if r.Score >= cfg.MinScore {
			filtered = append(filtered, r)
		}
	}

	return filtered, nil
}

// DeleteChunk 删除文档
func (m *ChromemMemoryManager) DeleteChunk(id string) error {
	return m.store.DeleteChunk(id)
}

// GetChunk 获取文档
func (m *ChromemMemoryManager) GetChunk(id string) (*MemoryChunk, error) {
	return m.store.GetChunk(id)
}

// Close 关闭
func (m *ChromemMemoryManager) Close() error {
	return m.store.Close()
}

// Sync 同步（chromem 是实时的，不需要额外同步）
func (m *ChromemMemoryManager) Sync(progress func(update MemorySyncProgressUpdate)) error {
	log.Info().Int("count", m.store.Count()).Msg("Memory sync complete (chromem is real-time)")
	if progress != nil {
		progress(MemorySyncProgressUpdate{
			Total:   1,
			Current: 1,
			Action:  "sync_complete",
		})
	}
	return nil
}

// GetEmbeddingProvider 返回 embedding 提供商
func (m *ChromemMemoryManager) GetEmbeddingProvider() EmbeddingProvider {
	return m.embedding
}

// GetConfig 返回配置
func (m *ChromemMemoryManager) GetConfig() MemorySearchConfig {
	return m.config
}

// Count 返回文档数量
func (m *ChromemMemoryManager) Count() int {
	return m.store.Count()
}

// CreateMemoryManager 工厂函数，创建默认的 chromem Memory Manager
func CreateMemoryManager(dbPath string, collection string, embedding EmbeddingProvider) (*ChromemMemoryManager, error) {
	return NewChromemMemoryManager(dbPath, collection, embedding, DefaultMemorySearchConfig())
}
