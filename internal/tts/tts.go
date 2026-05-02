package tts

import (
	"fmt"
	"sync"
)

// Voice 语音结构
type Voice struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Language   string `json:"language"`
	Gender     string `json:"gender"`
	Provider   string `json:"provider"`
	SampleRate int    `json:"sample_rate"`
}

// SynthesisRequest 语音合成请求
type SynthesisRequest struct {
	Text       string            `json:"text"`
	VoiceID    string            `json:"voice_id"`
	Language   string            `json:"language"`
	Speed      float64           `json:"speed"`
	Pitch      float64           `json:"pitch"`
	Volume     float64           `json:"volume"`
	Format     string            `json:"format"`
	Options    map[string]string `json:"options"`
}

// SynthesisResponse 语音合成响应
type SynthesisResponse struct {
	Audio     []byte            `json:"audio"`
	Format    string            `json:"format"`
	Duration  float64           `json:"duration"`
	Metadata  map[string]string `json:"metadata"`
}

// Provider TTS提供商接口
type Provider interface {
	Name() string
	ListVoices() ([]Voice, error)
	Synthesize(request SynthesisRequest) (*SynthesisResponse, error)
	Close() error
}

// Manager TTS管理器
type Manager struct {
	providers map[string]Provider
	mu        sync.RWMutex
}

// NewManager 创建TTS管理器
func NewManager() *Manager {
	return &Manager{
		providers: make(map[string]Provider),
	}
}

// RegisterProvider 注册TTS提供商
func (m *Manager) RegisterProvider(name string, provider Provider) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.providers[name] = provider
}

// UnregisterProvider 注销TTS提供商
func (m *Manager) UnregisterProvider(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if provider, ok := m.providers[name]; ok {
		provider.Close()
		delete(m.providers, name)
	}
}

// ListProviders 列出所有TTS提供商
func (m *Manager) ListProviders() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	providers := make([]string, 0, len(m.providers))
	for name := range m.providers {
		providers = append(providers, name)
	}
	return providers
}

// GetProvider 获取TTS提供商
func (m *Manager) GetProvider(name string) (Provider, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	provider, ok := m.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", name)
	}
	return provider, nil
}

// ListVoices 列出所有语音
func (m *Manager) ListVoices() ([]Voice, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	voices := []Voice{}
	for _, provider := range m.providers {
		providerVoices, err := provider.ListVoices()
		if err != nil {
			continue
		}
		voices = append(voices, providerVoices...)
	}
	return voices, nil
}

// Synthesize 合成语音
func (m *Manager) Synthesize(providerName string, request SynthesisRequest) (*SynthesisResponse, error) {
	m.mu.RLock()
	provider, ok := m.providers[providerName]
	m.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("provider not found: %s", providerName)
	}

	return provider.Synthesize(request)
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
