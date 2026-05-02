package image_generation

import (
	"fmt"
	"sync"
)

// ImageFormat 图像格式
type ImageFormat string

const (
	ImageFormatPNG  ImageFormat = "png"
	ImageFormatJPEG ImageFormat = "jpeg"
	ImageFormatWebP ImageFormat = "webp"
	ImageFormatSVG  ImageFormat = "svg"
)

// ImageSize 图像尺寸
type ImageSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// GenerationRequest 图像生成请求
type GenerationRequest struct {
	Prompt     string            `json:"prompt"`
	NegativePrompt string         `json:"negative_prompt"`
	Size       ImageSize         `json:"size"`
	Format     ImageFormat       `json:"format"`
	Steps      int               `json:"steps"`
	Seed       int               `json:"seed"`
	CFGScale   float64           `json:"cfg_scale"`
	Options    map[string]string `json:"options"`
}

// GenerationResponse 图像生成响应
type GenerationResponse struct {
	Images    [][]byte          `json:"images"`
	Format    ImageFormat       `json:"format"`
	Size      ImageSize         `json:"size"`
	Seed      int               `json:"seed"`
	Metadata  map[string]string `json:"metadata"`
}

// GenerationProvider 图像生成提供商接口
type GenerationProvider interface {
	Name() string
	Generate(request GenerationRequest) (*GenerationResponse, error)
	Close() error
}

// Manager 图像生成管理器
type Manager struct {
	providers map[string]GenerationProvider
	mu        sync.RWMutex
}

// NewManager 创建图像生成管理器
func NewManager() *Manager {
	return &Manager{
		providers: make(map[string]GenerationProvider),
	}
}

// RegisterProvider 注册图像生成提供商
func (m *Manager) RegisterProvider(name string, provider GenerationProvider) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.providers[name] = provider
}

// UnregisterProvider 注销图像生成提供商
func (m *Manager) UnregisterProvider(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if provider, ok := m.providers[name]; ok {
		provider.Close()
		delete(m.providers, name)
	}
}

// ListProviders 列出所有图像生成提供商
func (m *Manager) ListProviders() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	providers := make([]string, 0, len(m.providers))
	for name := range m.providers {
		providers = append(providers, name)
	}
	return providers
}

// GetProvider 获取图像生成提供商
func (m *Manager) GetProvider(name string) (GenerationProvider, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	provider, ok := m.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", name)
	}
	return provider, nil
}

// Generate 生成图像
func (m *Manager) Generate(providerName string, request GenerationRequest) (*GenerationResponse, error) {
	m.mu.RLock()
	provider, ok := m.providers[providerName]
	m.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("provider not found: %s", providerName)
	}

	return provider.Generate(request)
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
