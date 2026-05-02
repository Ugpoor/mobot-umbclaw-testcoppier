package plugins

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/openclaw/mobot/internal/infrastructure"
)

// Plugin 插件结构
type Plugin struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Version     string                 `json:"version"`
	Author      string                 `json:"author"`
	Path        string                 `json:"path"`
	Config      map[string]interface{} `json:"config"`
	Enabled     bool                   `json:"enabled"`
	Status      string                 `json:"status"` // inactive, active, error
	LastStartedAt int64                `json:"last_started_at"`
	Error       string                 `json:"error,omitempty"`
	Manifest    *PluginManifest        `json:"manifest,omitempty"`
}

// PluginManifest 插件清单（兼容 openclaw 格式）
type PluginManifest struct {
	ID                      string                 `json:"id"`
	Name                    string                 `json:"name"`
	Description             string                 `json:"description"`
	Version                 string                 `json:"version"`
	EnabledByDefault        bool                   `json:"enabledByDefault"`
	Kind                    interface{}            `json:"kind"`
	Channels                []string               `json:"channels"`
	Providers               []string               `json:"providers"`
	Skills                  []string               `json:"skills"`
	ConfigSchema            map[string]interface{} `json:"configSchema"`
	Contracts               PluginManifestContracts `json:"contracts"`
	UiHints                 map[string]interface{} `json:"uiHints"`
	ChannelConfigs          map[string]interface{} `json:"channelConfigs"`
	ProviderAuthChoices     []interface{}          `json:"providerAuthChoices"`
	ProviderAuthEnvVars     map[string]interface{} `json:"providerAuthEnvVars"`
	CliBackends             []string               `json:"cliBackends"`
	AutoEnableWhenConfiguredProviders []string      `json:"autoEnableWhenConfiguredProviders"`
	LegacyPluginIds         []string               `json:"legacyPluginIds"`
}

// PluginManifestContracts 插件清单合约
type PluginManifestContracts struct {
	SpeechProviders            []string `json:"speechProviders"`
	MediaUnderstandingProviders []string `json:"mediaUnderstandingProviders"`
	ImageGenerationProviders []string `json:"imageGenerationProviders"`
	WebFetchProviders         []string `json:"webFetchProviders"`
	WebSearchProviders        []string `json:"webSearchProviders"`
	Tools                     []string `json:"tools"`
}

// PluginEvent 插件事件
type PluginEvent struct {
	PluginID   string    `json:"plugin_id"`
	EventType  string    `json:"event_type"`
	Message    string    `json:"message"`
	Timestamp  int64     `json:"timestamp"`
	Payload    map[string]interface{} `json:"payload,omitempty"`
}

// PluginConfig 插件配置
type PluginConfig struct {
	Enabled   bool
	Path      string
	Allowlist []string
}

// Manager 插件管理器
type Manager struct {
	pluginsPath string
	plugins     map[string]*Plugin
	events      []PluginEvent
	config      PluginConfig
	mu          sync.RWMutex
}

// NewManagerFromConfig 从配置创建插件管理器
func NewManagerFromConfig(config *infrastructure.Config) *Manager {
	pluginConfig := loadPluginConfig(config)
	return NewManager(pluginConfig.Path, pluginConfig)
}

// loadPluginConfig 加载插件配置
func loadPluginConfig(config *infrastructure.Config) PluginConfig {
	allowlistStr := config.GetString("plugins.allowlist")
	allowlist := []string{}
	if allowlistStr != "" {
		for _, item := range strings.Split(allowlistStr, ",") {
			item = strings.TrimSpace(item)
			if item != "" {
				allowlist = append(allowlist, item)
			}
		}
	}

	return PluginConfig{
		Enabled:   config.GetBool("plugins.enabled"),
		Path:      config.GetString("plugins.path"),
		Allowlist: allowlist,
	}
}

// NewManager 创建插件管理器
func NewManager(pluginsPath string, config PluginConfig) *Manager {
	return &Manager{
		pluginsPath: pluginsPath,
		plugins:     make(map[string]*Plugin),
		events:      []PluginEvent{},
		config:      config,
	}
}

// Start 启动插件管理器
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 加载所有插件
	if err := m.LoadPlugins(); err != nil {
		return err
	}
	
	// 启动启用的插件
	for id, plugin := range m.plugins {
		if plugin.Enabled {
			if err := m.startPlugin(id); err != nil {
				m.addEvent(id, "error", fmt.Sprintf("Failed to start plugin: %v", err))
			}
		}
	}
	
	m.addEvent("manager", "started", "Plugin manager started")
	return nil
}

// Stop 停止插件管理器
func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 停止所有插件
	for id, plugin := range m.plugins {
		if plugin.Status == "active" {
			m.stopPlugin(id)
		}
	}
	
	m.addEvent("manager", "stopped", "Plugin manager stopped")
}

// StartChannelPlugin 启动渠道插件
func (m *Manager) StartChannelPlugin(channelID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 查找并启动与渠道相关的插件
	for id, plugin := range m.plugins {
		if plugin.Enabled && plugin.Manifest != nil {
			for _, channel := range plugin.Manifest.Channels {
				if channel == channelID {
					if err := m.startPlugin(id); err != nil {
						return err
					}
					break
				}
			}
		}
	}
	
	return nil
}

// StopChannelPlugin 停止渠道插件
func (m *Manager) StopChannelPlugin(channelID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 查找并停止与渠道相关的插件
	for id, plugin := range m.plugins {
		if plugin.Status == "active" && plugin.Manifest != nil {
			for _, channel := range plugin.Manifest.Channels {
				if channel == channelID {
					m.stopPlugin(id)
					break
				}
			}
		}
	}
}

// LoadPlugins 加载所有插件
func (m *Manager) LoadPlugins() error {
	if err := os.MkdirAll(m.pluginsPath, 0755); err != nil {
		return err
	}

	entries, err := ioutil.ReadDir(m.pluginsPath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			pluginPath := filepath.Join(m.pluginsPath, entry.Name())
			manifestPath := filepath.Join(pluginPath, "openclaw.plugin.json")

			if _, err := os.Stat(manifestPath); err == nil {
				plugin, err := m.loadPlugin(pluginPath)
				if err == nil {
					m.plugins[plugin.ID] = plugin
					m.addEvent(plugin.ID, "loaded", "Plugin loaded")
				}
			}
		}
	}

	return nil
}

// ListPlugins 列出所有插件
func (m *Manager) ListPlugins() []Plugin {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	plugins := make([]Plugin, 0, len(m.plugins))
	for _, plugin := range m.plugins {
		plugins = append(plugins, *plugin)
	}
	return plugins
}

// GetPlugins 获取所有插件
func (m *Manager) GetPlugins() map[string]*Plugin {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	// 返回插件副本
	pluginsCopy := make(map[string]*Plugin)
	for id, plugin := range m.plugins {
		pluginsCopy[id] = plugin
	}
	return pluginsCopy
}

// GetPlugin 获取插件
func (m *Manager) GetPlugin(id string) (*Plugin, error) {
	m.mu.RLock()
	plugin, ok := m.plugins[id]
	m.mu.RUnlock()
	
	if !ok {
		return nil, fmt.Errorf("plugin not found: %s", id)
	}
	return plugin, nil
}

// InstallPlugin 安装插件
func (m *Manager) InstallPlugin(pluginPath string) error {
	manifestPath := filepath.Join(pluginPath, "openclaw.plugin.json")
	if _, err := os.Stat(manifestPath); err != nil {
		return fmt.Errorf("plugin manifest not found: %s", manifestPath)
	}

	manifest, err := m.loadManifest(manifestPath)
	if err != nil {
		return err
	}

	targetPath := filepath.Join(m.pluginsPath, manifest.ID)

	if _, err := os.Stat(targetPath); err == nil {
		return fmt.Errorf("plugin already exists: %s", manifest.ID)
	}

	if err := copyDir(pluginPath, targetPath); err != nil {
		return err
	}

	plugin, err := m.loadPlugin(targetPath)
	if err != nil {
		return err
	}

	m.mu.Lock()
	m.plugins[plugin.ID] = plugin
	m.addEvent(plugin.ID, "installed", "Plugin installed")
	m.mu.Unlock()

	// 如果默认启用，启动插件
	if plugin.Enabled {
		if err := m.StartPlugin(plugin.ID); err != nil {
			m.mu.Lock()
			m.addEvent(plugin.ID, "error", fmt.Sprintf("Failed to start plugin after installation: %v", err))
			m.mu.Unlock()
		}
	}

	return nil
}

// UninstallPlugin 卸载插件
func (m *Manager) UninstallPlugin(id string) error {
	m.mu.Lock()
	plugin, ok := m.plugins[id]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("plugin not found: %s", id)
	}

	// 停止插件
	if plugin.Status == "active" {
		m.stopPlugin(id)
	}

	if err := os.RemoveAll(plugin.Path); err != nil {
		m.mu.Unlock()
		return err
	}

	delete(m.plugins, id)
	m.addEvent(id, "uninstalled", "Plugin uninstalled")
	m.mu.Unlock()

	return nil
}

// EnablePlugin 启用插件
func (m *Manager) EnablePlugin(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	plugin, ok := m.plugins[id]
	if !ok {
		return fmt.Errorf("plugin not found: %s", id)
	}

	plugin.Enabled = true
	m.addEvent(id, "enabled", "Plugin enabled")
	
	// 启动插件
	if err := m.startPlugin(id); err != nil {
		return err
	}

	return nil
}

// DisablePlugin 禁用插件
func (m *Manager) DisablePlugin(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	plugin, ok := m.plugins[id]
	if !ok {
		return fmt.Errorf("plugin not found: %s", id)
	}

	// 停止插件
	if plugin.Status == "active" {
		m.stopPlugin(id)
	}

	plugin.Enabled = false
	m.addEvent(id, "disabled", "Plugin disabled")

	return nil
}

// StartPlugin 启动插件
func (m *Manager) StartPlugin(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	return m.startPlugin(id)
}

// startPlugin 启动插件（内部方法）
func (m *Manager) startPlugin(id string) error {
	plugin, ok := m.plugins[id]
	if !ok {
		return fmt.Errorf("plugin not found: %s", id)
	}

	if !plugin.Enabled {
		return fmt.Errorf("plugin is disabled: %s", id)
	}

	plugin.Status = "active"
	plugin.LastStartedAt = time.Now().Unix()
	plugin.Error = ""
	m.addEvent(id, "started", "Plugin started")

	// 这里可以添加插件启动的具体逻辑
	// 例如加载插件模块、初始化插件等

	return nil
}

// StopPlugin 停止插件
func (m *Manager) StopPlugin(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, ok := m.plugins[id]; !ok {
		return fmt.Errorf("plugin not found: %s", id)
	}

	m.stopPlugin(id)
	return nil
}

// stopPlugin 停止插件（内部方法）
func (m *Manager) stopPlugin(id string) {
	plugin, ok := m.plugins[id]
	if !ok {
		return
	}

	plugin.Status = "inactive"
	m.addEvent(id, "stopped", "Plugin stopped")

	// 这里可以添加插件停止的具体逻辑
	// 例如清理插件资源、停止插件进程等
}

// UpdatePluginConfig 更新插件配置
func (m *Manager) UpdatePluginConfig(id string, config map[string]interface{}) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	plugin, ok := m.plugins[id]
	if !ok {
		return fmt.Errorf("plugin not found: %s", id)
	}

	plugin.Config = config
	m.addEvent(id, "config_updated", "Plugin configuration updated")

	// 如果插件正在运行，可能需要重启插件以应用新配置
	if plugin.Status == "active" {
		m.stopPlugin(id)
		if err := m.startPlugin(id); err != nil {
			plugin.Status = "error"
			plugin.Error = err.Error()
			m.addEvent(id, "error", fmt.Sprintf("Failed to restart plugin after config update: %v", err))
			return err
		}
	}

	return nil
}

// GetPluginStatus 获取插件状态
func (m *Manager) GetPluginStatus(id string) (string, error) {
	plugin, err := m.GetPlugin(id)
	if err != nil {
		return "", err
	}
	return plugin.Status, nil
}

// GetPluginEvents 获取插件事件
func (m *Manager) GetPluginEvents(pluginID string, limit int) []PluginEvent {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	events := []PluginEvent{}
	for _, event := range m.events {
		if event.PluginID == pluginID {
			events = append(events, event)
		}
	}
	
	// 限制返回数量
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	
	return events
}

// GetManagerEvents 获取管理器事件
func (m *Manager) GetManagerEvents(limit int) []PluginEvent {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	events := []PluginEvent{}
	for _, event := range m.events {
		if event.PluginID == "manager" {
			events = append(events, event)
		}
	}
	
	// 限制返回数量
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	
	return events
}

// addEvent 添加插件事件
func (m *Manager) addEvent(pluginID, eventType, message string) {
	event := PluginEvent{
		PluginID:   pluginID,
		EventType: eventType,
		Message:   message,
		Timestamp: time.Now().Unix(),
		Payload:   make(map[string]interface{}),
	}
	m.events = append(m.events, event)
	
	// 限制事件数量
	if len(m.events) > 1000 {
		m.events = m.events[len(m.events)-1000:]
	}
}

// loadPlugin 加载插件
func (m *Manager) loadPlugin(pluginPath string) (*Plugin, error) {
	manifestPath := filepath.Join(pluginPath, "openclaw.plugin.json")
	manifest, err := m.loadManifest(manifestPath)
	if err != nil {
		return nil, err
	}

	plugin := &Plugin{
		ID:          manifest.ID,
		Name:        manifest.Name,
		Description: manifest.Description,
		Version:     manifest.Version,
		Path:        pluginPath,
		Enabled:     manifest.EnabledByDefault,
		Status:      "inactive",
		Manifest:    manifest,
		Config:      make(map[string]interface{}),
	}

	return plugin, nil
}

// loadManifest 加载插件清单
func (m *Manager) loadManifest(manifestPath string) (*PluginManifest, error) {
	data, err := ioutil.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}

	var manifest PluginManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}

	return &manifest, nil
}

// copyDir 复制目录
func copyDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}

	entries, err := ioutil.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			data, err := ioutil.ReadFile(srcPath)
			if err != nil {
				return err
			}
			if err := ioutil.WriteFile(dstPath, data, entry.Mode()); err != nil {
				return err
			}
		}
	}

	return nil
}
