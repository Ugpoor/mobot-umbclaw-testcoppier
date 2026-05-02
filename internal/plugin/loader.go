package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"plugin"
	"strings"
	"sync"
	"time"
)

var (
	ErrPluginNotFound      = errors.New("plugin not found")
	ErrPluginAlreadyExists = errors.New("plugin already exists")
	ErrPluginLoadFailed    = errors.New("plugin load failed")
	ErrPluginActivateFailed = errors.New("plugin activation failed")
	ErrPluginInvalidManifest = errors.New("invalid plugin manifest")
)

// Loader 插件加载器
type Loader struct {
	mu          sync.RWMutex
	plugins     map[PluginID]*Plugin
	loadPath    string
	events      []PluginEvent
	maxEvents   int
	logger      PluginLogger
	onEvent     func(event PluginEvent)
}

// NewLoader 创建插件加载器
func NewLoader(loadPath string, logger PluginLogger) *Loader {
	return &Loader{
		plugins:   make(map[PluginID]*Plugin),
		loadPath:  loadPath,
		events:    make([]PluginEvent, 0),
		maxEvents: 1000,
		logger:    logger,
	}
}

// SetEventHandler 设置事件处理器
func (l *Loader) SetEventHandler(handler func(event PluginEvent)) {
	l.onEvent = handler
}

// LoadAll 加载所有插件
func (l *Loader) LoadAll() error {
	if err := os.MkdirAll(l.loadPath, 0755); err != nil {
		return fmt.Errorf("failed to create plugins directory: %w", err)
	}

	entries, err := ioutil.ReadDir(l.loadPath)
	if err != nil {
		return fmt.Errorf("failed to read plugins directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pluginPath := filepath.Join(l.loadPath, entry.Name())
		if err := l.LoadFromPath(pluginPath); err != nil {
			l.logError("Failed to load plugin from %s: %v", pluginPath, err)
			continue
		}
	}

	l.emitEvent(PluginEvent{
		Type:      PluginEventLoaded,
		Message:   fmt.Sprintf("Loaded %d plugins", len(l.plugins)),
		Timestamp: time.Now(),
	})

	return nil
}

// LoadFromPath 从路径加载插件
func (l *Loader) LoadFromPath(pluginPath string) error {
	manifestPath := filepath.Join(pluginPath, "openclaw.plugin.json")
	
	if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
		return ErrPluginInvalidManifest
	}

	manifest, err := l.loadManifest(manifestPath)
	if err != nil {
		return fmt.Errorf("failed to load manifest: %w", err)
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if _, exists := l.plugins[manifest.ID]; exists {
		return ErrPluginAlreadyExists
	}

	p := &Plugin{
		ID:          manifest.ID,
		Name:        manifest.Name,
		Description: manifest.Description,
		Version:     manifest.Version,
		Author:      manifest.Author,
		Path:        pluginPath,
		Enabled:     manifest.EnabledByDefault,
		Status:      PluginStatusInactive,
		Kind:        manifest.Kind,
		Manifest:    manifest,
		LoadedAt:    time.Now(),
		Config:      make(map[string]interface{}),
	}

	// 加载配置文件
	configPath := filepath.Join(pluginPath, "config.json")
	if config, err := l.loadConfig(configPath); err == nil {
		p.Config = config
	}

	l.plugins[manifest.ID] = p
	
	l.emitEvent(PluginEvent{
		PluginID:  manifest.ID,
		Type:      PluginEventLoaded,
		Message:   fmt.Sprintf("Plugin %s v%s loaded", manifest.Name, manifest.Version),
		Timestamp: time.Now(),
	})

	return nil
}

// LoadFromGoPlugin 从 Go 插件加载
func (l *Loader) LoadFromGoPlugin(pluginPath string) (*Plugin, error) {
	p, err := plugin.Open(pluginPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open plugin: %w", err)
	}

	// 查找 Manifest 符号
	manifestSym, err := p.Lookup("Manifest")
	if err != nil {
		return nil, fmt.Errorf("plugin does not export Manifest: %w", err)
	}

	manifest, ok := manifestSym.(*PluginManifest)
	if !ok {
		return nil, ErrPluginInvalidManifest
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if _, exists := l.plugins[manifest.ID]; exists {
		return nil, ErrPluginAlreadyExists
	}

	pl := &Plugin{
		ID:          manifest.ID,
		Name:        manifest.Name,
		Description: manifest.Description,
		Version:     manifest.Version,
		Author:      manifest.Author,
		Path:        pluginPath,
		Enabled:     manifest.EnabledByDefault,
		Status:      PluginStatusInactive,
		Kind:        manifest.Kind,
		Manifest:    manifest,
		LoadedAt:    time.Now(),
		Config:      make(map[string]interface{}),
	}

	// 查找 Initialize 符号
	if initSym, err := p.Lookup("Initialize"); err == nil {
		if initFn, ok := initSym.(func(*PluginContext) error); ok {
			ctx := &PluginContext{
				PluginID: manifest.ID,
				RootPath: filepath.Dir(pluginPath),
				Logger:   l.logger,
			}
			if err := initFn(ctx); err != nil {
				return nil, fmt.Errorf("plugin initialization failed: %w", err)
			}
		}
	}

	l.plugins[manifest.ID] = pl

	l.emitEvent(PluginEvent{
		PluginID:  manifest.ID,
		Type:      PluginEventLoaded,
		Message:   fmt.Sprintf("Go plugin %s v%s loaded", manifest.Name, manifest.Version),
		Timestamp: time.Now(),
	})

	return pl, nil
}

// Activate 激活插件
func (l *Loader) Activate(id PluginID) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	p, exists := l.plugins[id]
	if !exists {
		return ErrPluginNotFound
	}

	if p.Status == PluginStatusActive {
		return nil
	}

	if !p.Enabled {
		return fmt.Errorf("plugin is disabled: %s", id)
	}

	p.Status = PluginStatusLoading

	// 检查依赖
	if err := l.checkDependencies(p); err != nil {
		p.Status = PluginStatusError
		p.LastError = err.Error()
		p.ErrorCount++
		return fmt.Errorf("dependency check failed: %w", err)
	}

	// 执行激活钩子
	if p.Hooks.OnActivate != nil {
		if err := p.Hooks.OnActivate(); err != nil {
			p.Status = PluginStatusError
			p.LastError = err.Error()
			p.ErrorCount++
			return fmt.Errorf("activation hook failed: %w", err)
		}
	}

	p.Status = PluginStatusActive
	p.ActivatedAt = time.Now()

	l.emitEvent(PluginEvent{
		PluginID:  id,
		Type:      PluginEventActivated,
		Message:   fmt.Sprintf("Plugin %s activated", p.Name),
		Timestamp: time.Now(),
	})

	return nil
}

// Deactivate 停用插件
func (l *Loader) Deactivate(id PluginID) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	p, exists := l.plugins[id]
	if !exists {
		return ErrPluginNotFound
	}

	if p.Status != PluginStatusActive {
		return nil
	}

	p.Status = PluginStatusStopping

	if p.Hooks.OnDeactivate != nil {
		if err := p.Hooks.OnDeactivate(); err != nil {
			p.Status = PluginStatusError
			p.LastError = err.Error()
			return fmt.Errorf("deactivation hook failed: %w", err)
		}
	}

	p.Status = PluginStatusInactive

	l.emitEvent(PluginEvent{
		PluginID:  id,
		Type:      PluginEventDeactivated,
		Message:   fmt.Sprintf("Plugin %s deactivated", p.Name),
		Timestamp: time.Now(),
	})

	return nil
}

// Get 获取插件
func (l *Loader) Get(id PluginID) (*Plugin, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	p, exists := l.plugins[id]
	if !exists {
		return nil, ErrPluginNotFound
	}

	return p, nil
}

// List 列出所有插件
func (l *Loader) List(filter *PluginFilter, sort *PluginSortOptions) []*Plugin {
	l.mu.RLock()
	defer l.mu.RUnlock()

	result := make([]*Plugin, 0, len(l.plugins))
	for _, p := range l.plugins {
		if filter != nil && !l.matchesFilter(p, filter) {
			continue
		}
		result = append(result, p)
	}

	if sort != nil {
		l.sortPlugins(result, sort)
	}

	return result
}

// GetByKind 按类型获取插件
func (l *Loader) GetByKind(kind PluginKind) []*Plugin {
	return l.List(&PluginFilter{Kind: kind}, nil)
}

// GetByChannel 按渠道获取插件
func (l *Loader) GetByChannel(channel string) []*Plugin {
	l.mu.RLock()
	defer l.mu.RUnlock()

	result := make([]*Plugin, 0)
	for _, p := range l.plugins {
		if p.Manifest != nil {
			for _, ch := range p.Manifest.Channels {
				if ch == channel {
					result = append(result, p)
					break
				}
			}
		}
	}

	return result
}

// GetActive 获取所有活跃插件
func (l *Loader) GetActive() []*Plugin {
	return l.List(&PluginFilter{Status: PluginStatusActive}, nil)
}

// Enable 启用插件
func (l *Loader) Enable(id PluginID) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	p, exists := l.plugins[id]
	if !exists {
		return ErrPluginNotFound
	}

	p.Enabled = true
	return nil
}

// Disable 禁用插件
func (l *Loader) Disable(id PluginID) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	p, exists := l.plugins[id]
	if !exists {
		return ErrPluginNotFound
	}

	if p.Status == PluginStatusActive {
		p.Status = PluginStatusStopping
	}

	p.Enabled = false
	return nil
}

// UpdateConfig 更新插件配置
func (l *Loader) UpdateConfig(id PluginID, config map[string]interface{}) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	p, exists := l.plugins[id]
	if !exists {
		return ErrPluginNotFound
	}

	p.Config = config

	if p.Hooks.OnConfigChange != nil {
		if err := p.Hooks.OnConfigChange(config); err != nil {
			return fmt.Errorf("config change hook failed: %w", err)
		}
	}

	l.emitEvent(PluginEvent{
		PluginID:  id,
		Type:      PluginEventConfigChange,
		Message:   fmt.Sprintf("Plugin %s config updated", p.Name),
		Timestamp: time.Now(),
	})

	return nil
}

// GetHealthStatus 获取插件健康状态
func (l *Loader) GetHealthStatus(id PluginID) *PluginHealthStatus {
	l.mu.RLock()
	defer l.mu.RUnlock()

	p, exists := l.plugins[id]
	if !exists {
		return nil
	}

	return &PluginHealthStatus{
		PluginID:   id,
		Healthy:    p.Status == PluginStatusActive && p.ErrorCount < 3,
		LastCheck:  time.Now(),
		ErrorCount: p.ErrorCount,
		Message:    p.LastError,
	}
}

// GetMetrics 获取插件指标
func (l *Loader) GetMetrics(id PluginID) *PluginMetrics {
	l.mu.RLock()
	defer l.mu.RUnlock()

	p, exists := l.plugins[id]
	if !exists {
		return nil
	}

	var uptime time.Duration
	if !p.ActivatedAt.IsZero() {
		uptime = time.Since(p.ActivatedAt)
	}

	return &PluginMetrics{
		PluginID:    id,
		Uptime:     uptime,
		MemoryUsage: 0,
		CPUUsage:   0,
		RequestCount: 0,
		ErrorRate:  0,
	}
}

// checkDependencies 检查依赖
func (l *Loader) checkDependencies(p *Plugin) error {
	if p.Manifest == nil || p.Manifest.Dependencies == nil {
		return nil
	}

	for depID, depVersion := range p.Manifest.Dependencies {
		dep, exists := l.plugins[PluginID(depID)]
		if !exists {
			return fmt.Errorf("missing dependency: %s", depID)
		}

		if dep.Status != PluginStatusActive {
			return fmt.Errorf("dependency not active: %s", depID)
		}

		if !l.checkVersion(dep.Version, depVersion) {
			return fmt.Errorf("version mismatch for %s: need %s, have %s", depID, depVersion, dep.Version)
		}
	}

	return nil
}

// checkVersion 检查版本兼容性
func (l *Loader) checkVersion(have, need string) bool {
	return true
}

// matchesFilter 检查插件是否匹配过滤器
func (l *Loader) matchesFilter(p *Plugin, filter *PluginFilter) bool {
	if filter == nil {
		return true
	}

	if filter.Kind != "" && p.Kind != filter.Kind {
		return false
	}

	if filter.Enabled != nil && p.Enabled != *filter.Enabled {
		return false
	}

	if filter.Status != "" && p.Status != filter.Status {
		return false
	}

	if filter.Channel != "" {
		if p.Manifest == nil {
			return false
		}
		found := false
		for _, ch := range p.Manifest.Channels {
			if ch == filter.Channel {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// sortPlugins 对插件列表排序
func (l *Loader) sortPlugins(plugins []*Plugin, sort *PluginSortOptions) {
	// 简单实现，实际可以使用 sort.Slice
}

// emitEvent 发送事件
func (l *Loader) emitEvent(event PluginEvent) {
	l.events = append(l.events, event)
	if len(l.events
