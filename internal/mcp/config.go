package mcp

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Config MCP 配置
type Config struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Endpoint    string            `json:"endpoint"`
	Transport   string            `json:"transport"`
	Timeout     int               `json:"timeout"`
	Headers     map[string]string `json:"headers"`
	Auth        *AuthConfig       `json:"auth,omitempty"`
	Enabled     bool              `json:"enabled"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	Type     string                 `json:"type"`
	Config   map[string]interface{} `json:"config"`
	Enabled  bool                   `json:"enabled"`
}

// TransportType 传输类型
type TransportType string

const (
	TransportTypeHTTP  TransportType = "http"
	TransportTypeHTTPS TransportType = "https"
	TransportTypeSTDIO TransportType = "stdio"
	TransportTypeWS    TransportType = "websocket"
)

// AuthType 认证类型
type AuthType string

const (
	AuthTypeNone      AuthType = "none"
	AuthTypeAPIKey    AuthType = "api_key"
	AuthTypeBearer    AuthType = "bearer"
	AuthTypeBasic     AuthType = "basic"
	AuthTypeOAuth2    AuthType = "oauth2"
)

// ConfigManager 配置管理器
type ConfigManager struct {
	configs map[string]*Config
	mu      sync.RWMutex
}

// NewConfigManager 创建配置管理器实例
func NewConfigManager() *ConfigManager {
	return &ConfigManager{
		configs: make(map[string]*Config),
	}
}

// CreateConfig 创建 MCP 配置
func (cm *ConfigManager) CreateConfig(config *Config) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if config.ID == "" {
		return fmt.Errorf("config ID is required")
	}

	if config.Name == "" {
		return fmt.Errorf("config name is required")
	}

	if config.Endpoint == "" {
		return fmt.Errorf("endpoint is required")
	}

	if config.Transport == "" {
		config.Transport = string(TransportTypeHTTP)
	}

	if config.Timeout <= 0 {
		config.Timeout = 30
	}

	if _, exists := cm.configs[config.ID]; exists {
		return fmt.Errorf("config with ID %s already exists", config.ID)
	}

	now := time.Now()
	config.CreatedAt = now
	config.UpdatedAt = now

	cm.configs[config.ID] = config
	return nil
}

// UpdateConfig 更新 MCP 配置
func (cm *ConfigManager) UpdateConfig(config *Config) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if config.ID == "" {
		return fmt.Errorf("config ID is required")
	}

	existing, exists := cm.configs[config.ID]
	if !exists {
		return fmt.Errorf("config with ID %s not found", config.ID)
	}

	config.CreatedAt = existing.CreatedAt
	config.UpdatedAt = time.Now()

	cm.configs[config.ID] = config
	return nil
}

// GetConfig 获取 MCP 配置
func (cm *ConfigManager) GetConfig(id string) (*Config, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	config, exists := cm.configs[id]
	if !exists {
		return nil, fmt.Errorf("config with ID %s not found", id)
	}

	return config, nil
}

// DeleteConfig 删除 MCP 配置
func (cm *ConfigManager) DeleteConfig(id string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if _, exists := cm.configs[id]; !exists {
		return fmt.Errorf("config with ID %s not found", id)
	}

	delete(cm.configs, id)
	return nil
}

// ListConfigs 列出所有 MCP 配置
func (cm *ConfigManager) ListConfigs() []*Config {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	configs := make([]*Config, 0, len(cm.configs))
	for _, config := range cm.configs {
		configs = append(configs, config)
	}

	return configs
}

// ListEnabledConfigs 列出启用的 MCP 配置
func (cm *ConfigManager) ListEnabledConfigs() []*Config {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var configs []*Config
	for _, config := range cm.configs {
		if config.Enabled {
			configs = append(configs, config)
		}
	}

	return configs
}

// EnableConfig 启用 MCP 配置
func (cm *ConfigManager) EnableConfig(id string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	config, exists := cm.configs[id]
	if !exists {
		return fmt.Errorf("config with ID %s not found", id)
	}

	config.Enabled = true
	config.UpdatedAt = time.Now()

	return nil
}

// DisableConfig 禁用 MCP 配置
func (cm *ConfigManager) DisableConfig(id string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	config, exists := cm.configs[id]
	if !exists {
		return fmt.Errorf("config with ID %s not found", id)
	}

	config.Enabled = false
	config.UpdatedAt = time.Now()

	return nil
}

// ValidateConfig 验证 MCP 配置
func (cm *ConfigManager) ValidateConfig(config *Config) error {
	if config.ID == "" {
		return fmt.Errorf("config ID is required")
	}

	if config.Name == "" {
		return fmt.Errorf("config name is required")
	}

	if config.Endpoint == "" {
		return fmt.Errorf("endpoint is required")
	}

	// 验证传输类型
	validTransports := map[string]bool{
		string(TransportTypeHTTP):  true,
		string(TransportTypeHTTPS): true,
		string(TransportTypeSTDIO): true,
		string(TransportTypeWS):    true,
	}

	if !validTransports[config.Transport] {
		return fmt.Errorf("invalid transport type: %s", config.Transport)
	}

	// 验证认证配置
	if config.Auth != nil {
		if err := cm.validateAuthConfig(config.Auth); err != nil {
			return err
		}
	}

	return nil
}

// validateAuthConfig 验证认证配置
func (cm *ConfigManager) validateAuthConfig(auth *AuthConfig) error {
	validAuthTypes := map[string]bool{
		string(AuthTypeNone):   true,
		string(AuthTypeAPIKey): true,
		string(AuthTypeBearer): true,
		string(AuthTypeBasic):  true,
		string(AuthTypeOAuth2): true,
	}

	if !validAuthTypes[auth.Type] {
		return fmt.Errorf("invalid auth type: %s", auth.Type)
	}

	// 验证认证配置
	switch auth.Type {
	case string(AuthTypeAPIKey):
		if _, ok := auth.Config["api_key"]; !ok {
			return fmt.Errorf("api_key is required for API key authentication")
		}
	case string(AuthTypeBearer):
		if _, ok := auth.Config["token"]; !ok {
			return fmt.Errorf("token is required for bearer authentication")
		}
	case string(AuthTypeBasic):
		if _, ok := auth.Config["username"]; !ok {
			return fmt.Errorf("username is required for basic authentication")
		}
		if _, ok := auth.Config["password"]; !ok {
			return fmt.Errorf("password is required for basic authentication")
		}
	case string(AuthTypeOAuth2):
		if _, ok := auth.Config["client_id"]; !ok {
			return fmt.Errorf("client_id is required for OAuth2 authentication")
		}
		if _, ok := auth.Config["client_secret"]; !ok {
			return fmt.Errorf("client_secret is required for OAuth2 authentication")
		}
		if _, ok := auth.Config["token_url"]; !ok {
			return fmt.Errorf("token_url is required for OAuth2 authentication")
		}
	}

	return nil
}

// ExportConfigs 导出 MCP 配置
func (cm *ConfigManager) ExportConfigs() (string, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	configs := make([]*Config, 0, len(cm.configs))
	for _, config := range cm.configs {
		configs = append(configs, config)
	}

	data, err := json.MarshalIndent(configs, "", "  ")
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// ImportConfigs 导入 MCP 配置
func (cm *ConfigManager) ImportConfigs(data string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	var configs []*Config
	if err := json.Unmarshal([]byte(data), &configs); err != nil {
		return err
	}

	for _, config := range configs {
		if err := cm.ValidateConfig(config); err != nil {
			return fmt.Errorf("invalid config %s: %w", config.ID, err)
		}

		cm.configs[config.ID] = config
	}

	return nil
}

// GetConfigByTransport 按传输类型获取 MCP 配置
func (cm *ConfigManager) GetConfigByTransport(transport string) []*Config {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var configs []*Config
	for _, config := range cm.configs {
		if config.Transport == transport {
			configs = append(configs, config)
		}
	}

	return configs
}

// CountConfigsByTransport 按传输类型统计 MCP 配置
func (cm *ConfigManager) CountConfigsByTransport() map[string]int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	counts := make(map[string]int)
	for _, config := range cm.configs {
		counts[config.Transport]++
	}

	return counts
}
