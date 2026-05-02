package media

import (
	"fmt"
	"sync"
)

// MediaType 媒体类型
type MediaType string

const (
	MediaTypeImage      MediaType = "image"
	MediaTypeAudio      MediaType = "audio"
	MediaTypeVideo      MediaType = "video"
	MediaTypeDocument   MediaType = "document"
	MediaTypeUnknown    MediaType = "unknown"
)

// MediaInfo 媒体信息
type MediaInfo struct {
	ID          string            `json:"id"`
	Type        MediaType         `json:"type"`
	Format      string            `json:"format"`
	Size        int64             `json:"size"`
	Duration    float64           `json:"duration,omitempty"`
	Width       int               `json:"width,omitempty"`
	Height      int               `json:"height,omitempty"`
	Metadata    map[string]string `json:"metadata"`
	URL         string            `json:"url,omitempty"`
	LocalPath   string            `json:"local_path,omitempty"`
}

// ProcessRequest 媒体处理请求
type ProcessRequest struct {
	MediaID     string            `json:"media_id"`
	Operation   string            `json:"operation"`
	Parameters  map[string]string `json:"parameters"`
	OutputFormat string           `json:"output_format"`
}

// ProcessResponse 媒体处理响应
type ProcessResponse struct {
	ProcessedMediaID string            `json:"processed_media_id"`
	URL             string            `json:"url"`
	LocalPath       string            `json:"local_path"`
	Metadata        map[string]string `json:"metadata"`
}

// Processor 媒体处理器接口
type Processor interface {
	Name() string
	SupportsType(mediaType MediaType) bool
	GetMediaInfo(mediaID string) (*MediaInfo, error)
	Process(request ProcessRequest) (*ProcessResponse, error)
	Close() error
}

// Manager 媒体管理器
type Manager struct {
	processors map[string]Processor
	mu         sync.RWMutex
}

// NewManager 创建媒体管理器
func NewManager() *Manager {
	return &Manager{
		processors: make(map[string]Processor),
	}
}

// RegisterProcessor 注册媒体处理器
func (m *Manager) RegisterProcessor(name string, processor Processor) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.processors[name] = processor
}

// UnregisterProcessor 注销媒体处理器
func (m *Manager) UnregisterProcessor(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if processor, ok := m.processors[name]; ok {
		processor.Close()
		delete(m.processors, name)
	}
}

// ListProcessors 列出所有媒体处理器
func (m *Manager) ListProcessors() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	processors := make([]string, 0, len(m.processors))
	for name := range m.processors {
		processors = append(processors, name)
	}
	return processors
}

// GetProcessor 获取媒体处理器
func (m *Manager) GetProcessor(name string) (Processor, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	processor, ok := m.processors[name]
	if !ok {
		return nil, fmt.Errorf("processor not found: %s", name)
	}
	return processor, nil
}

// GetMediaInfo 获取媒体信息
func (m *Manager) GetMediaInfo(mediaID string) (*MediaInfo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, processor := range m.processors {
		info, err := processor.GetMediaInfo(mediaID)
		if err == nil {
			return info, nil
		}
	}

	return nil, fmt.Errorf("media not found: %s", mediaID)
}

// Process 处理媒体
func (m *Manager) Process(processorName string, request ProcessRequest) (*ProcessResponse, error) {
	m.mu.RLock()
	processor, ok := m.processors[processorName]
	m.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("processor not found: %s", processorName)
	}

	return processor.Process(request)
}

// Close 关闭所有处理器
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, processor := range m.processors {
		processor.Close()
		delete(m.processors, name)
	}
}
