package media_understanding

import (
	"fmt"
	"sync"
)

// UnderstandingType 理解类型
type UnderstandingType string

const (
	UnderstandingTypeImage      UnderstandingType = "image"
	UnderstandingTypeAudio      UnderstandingType = "audio"
	UnderstandingTypeVideo      UnderstandingType = "video"
	UnderstandingTypeText       UnderstandingType = "text"
)

// UnderstandingResult 理解结果
type UnderstandingResult struct {
	Type        UnderstandingType   `json:"type"`
	MediaID     string              `json:"media_id"`
	Labels      []string            `json:"labels"`
	Description string              `json:"description"`
	Entities    []Entity            `json:"entities"`
	Metadata    map[string]string   `json:"metadata"`
	Confidence  float64             `json:"confidence"`
}

// Entity 实体
type Entity struct {
	Type        string  `json:"type"`
	Name        string  `json:"name"`
	Confidence  float64 `json:"confidence"`
	Position    *Position `json:"position,omitempty"`
}

// Position 位置
type Position struct {
	X          int `json:"x"`
	Y          int `json:"y"`
	Width      int `json:"width"`
	Height     int `json:"height"`
}

// UnderstandRequest 理解请求
type UnderstandRequest struct {
	MediaID     string            `json:"media_id"`
	Type        UnderstandingType `json:"type"`
	Options     map[string]string `json:"options"`
}

// UnderstandingProvider 理解提供商接口
type UnderstandingProvider interface {
	Name() string
	SupportsType(understandType UnderstandingType) bool
	Understand(request UnderstandRequest) (*UnderstandingResult, error)
	Close() error
}

// Manager 媒体理解管理器
type Manager struct {
	providers map[string]UnderstandingProvider
	mu        sync.RWMutex
}

// NewManager 创建媒体理解管理器
func NewManager() *Manager {
	return &Manager{
		providers: make(map[string]UnderstandingProvider),
	}
}

// RegisterProvider 注册理解提供商
func (m *Manager) RegisterProvider(name string, provider UnderstandingProvider) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.providers[name] = provider
}

// UnregisterProvider 注销理解提供商
func (m *Manager) UnregisterProvider(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if provider, ok := m.providers[name]; ok {
		provider.Close()
		delete(m.providers, name)
	}
}

// ListProviders 列出所有理解提供商
func (m *Manager) ListProviders() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	providers := make([]string, 0, len(m.providers))
	for name := range m.providers {
		providers = append(providers, name)
	}
	return providers
}

// GetProvider 获取理解提供商
func (m *Manager) GetProvider(name string) (UnderstandingProvider, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	provider, ok := m.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", name)
	}
	return provider, nil
}

// Understand 理解媒体
func (m *Manager) Understand(providerName string, request UnderstandRequest) (*UnderstandingResult, error) {
	m.mu.RLock()
	provider, ok := m.providers[providerName]
	m.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("provider not found: %s", providerName)
	}

	if !provider.SupportsType(request.Type) {
		return nil, fmt.Errorf("provider does not support type: %s", request.Type)
	}

	return provider.Understand(request)
}

// Close 关闭所有提供商
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, provider := range m.providers {
		provider.Close()
		delete(m.providers, name)
	}
}
