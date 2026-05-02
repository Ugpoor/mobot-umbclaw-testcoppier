package hybrid

import (
	"context"
	"fmt"
	"sync"

	"github.com/openclaw/mobot/internal/infrastructure"
)

// HybridManager 混合插件管理器
type HybridManager struct {
	// 三种运行时
	goRegistry       *GoPluginRegistry
	nodeSharedHost   *NodeSharedHost
	nodeIsolatedMgr  *NodeIsolatedManager
	
	// 插件分类
	goPlugins        map[string]Runtime
	sharedPlugins    map[string]*PluginMetadata
	isolatedPlugins  map[string]*PluginMetadata
	
	// 基础设施
	mqttClient       *infrastructure.MQTTClient
	logger           *infrastructure.Logger
	
	// 健康检查与决策
	healthChecker    *HealthChecker
	decisionEngine   *DecisionEngine
	
	// 事件订阅
	eventCallbacks   []func(event PluginEvent)
	
	mu               sync.RWMutex
	ctx              context.Context
	cancel           context.CancelFunc
}

// NewHybridManager 创建混合插件管理器
func NewHybridManager(
	pluginsPath, nodePath string,
	mqttClient *infrastructure.MQTTClient,
	logger *infrastructure.Logger,
) *HybridManager {
	manager := &HybridManager{
		goRegistry:      NewGoPluginRegistry(),
		nodeSharedHost:  NewNodeSharedHost(pluginsPath, nodePath, mqttClient, logger),
		nodeIsolatedMgr: NewNodeIsolatedManager(pluginsPath, nodePath, mqttClient, logger),
		goPlugins:       make(map[string]Runtime),
		sharedPlugins:   make(map[string]*PluginMetadata),
		isolatedPlugins: make(map[string]*PluginMetadata),
		mqttClient:      mqttClient,
		logger:          logger,
		decisionEngine:  NewDecisionEngine(),
	}
	
	// 创建健康检查器（需要manager实例）
	manager.healthChecker = NewHealthChecker(manager, logger)
	
	return manager
}

// Init 初始化管理器
func (m *HybridManager) Init() error {
	m.ctx, m.cancel = context.WithCancel(context.Background())
	
	// 初始化三种运行时
	if err := m.nodeSharedHost.Init(); err != nil {
		return fmt.Errorf("failed to init node shared host: %w", err)
	}
	
	if err := m.nodeIsolatedMgr.Init(); err != nil {
		return fmt.Errorf("failed to init node isolated manager: %w", err)
	}
	
	return nil
}

// Start 启动管理器
func (m *HybridManager) Start() error {
	// 启动Node.js共享宿主
	if err := m.nodeSharedHost.Start(); err != nil {
		m.logger.Warn("Failed to start node shared host: %v", err)
	}
	
	// 启动Node.js独立进程管理器
	if err := m.nodeIsolatedMgr.Start(); err != nil {
		m.logger.Warn("Failed to start node isolated manager: %v", err)
	}
	
	// 启动健康检查器
	if err := m.healthChecker.Start(); err != nil {
		m.logger.Warn("Failed to start health checker: %v", err)
	}
	
	m.logger.Info("Hybrid plugin manager started")
	return nil
}

// Stop 停止管理器
func (m *HybridManager) Stop() error {
	if m.cancel != nil {
		m.cancel()
	}
	
	// 停止健康检查器
	if m.healthChecker != nil {
		m.healthChecker.Stop()
	}
	
	// 停止所有Go插件
	m.mu.Lock()
	for _, plugin := range m.goPlugins {
		plugin.Stop()
	}
	m.mu.Unlock()
	
	// 停止Node.js宿主
	m.nodeSharedHost.Stop()
	
	// 停止Node.js独立进程
	m.nodeIsolatedMgr.Stop()
	
	m.logger.Info("Hybrid plugin manager stopped")
	return nil
}

// ==================== 插件注册 ====================

// RegisterGoPlugin 注册Go原生插件
func (m *HybridManager) RegisterGoPlugin(plugin Runtime) error {
	metadata := plugin.GetMetadata()
	
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.goPlugins[metadata.ID]; exists {
		return fmt.Errorf("go plugin already registered: %s", metadata.ID)
	}
	
	// 注册到Go注册表
	if err := m.goRegistry.Register(plugin); err != nil {
		return err
	}
	
	m.goPlugins[metadata.ID] = plugin
	m.logger.Info("Go plugin registered: %s", metadata.ID)
	
	return nil
}

// RegisterNodeSharedPlugin 注册Node.js共享插件
func (m *HybridManager) RegisterNodeSharedPlugin(metadata PluginMetadata) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.sharedPlugins[metadata.ID]; exists {
		return fmt.Errorf("node shared plugin already registered: %s", metadata.ID)
	}
	
	m.sharedPlugins[metadata.ID] = &metadata
	m.logger.Info("Node shared plugin registered: %s", metadata.ID)
	
	return nil
}

// RegisterNodeIsolatedPlugin 注册Node.js独立插件
func (m *HybridManager) RegisterNodeIsolatedPlugin(metadata PluginMetadata) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.isolatedPlugins[metadata.ID]; exists {
		return fmt.Errorf("node isolated plugin already registered: %s", metadata.ID)
	}
	
	m.isolatedPlugins[metadata.ID] = &metadata
	m.logger.Info("Node isolated plugin registered: %s", metadata.ID)
	
	return nil
}

// ==================== 插件生命周期 ====================

// EnablePlugin 启用插件
func (m *HybridManager) EnablePlugin(pluginID string) error {
	// 检查插件类型并启用
	if plugin, err := m.goRegistry.Get(pluginID); err == nil {
		return plugin.Start()
	}
	
	if metadata, exists := m.sharedPlugins[pluginID]; exists {
		return m.nodeSharedHost.LoadPlugin(*metadata)
	}
	
	if metadata, exists := m.isolatedPlugins[pluginID]; exists {
		return m.nodeIsolatedMgr.LoadPlugin(*metadata)
	}
	
	return fmt.Errorf("plugin not found: %s", pluginID)
}

// DisablePlugin 禁用插件
func (m *HybridManager) DisablePlugin(pluginID string) error {
	// 检查插件类型并禁用
	if plugin, err := m.goRegistry.Get(pluginID); err == nil {
		return plugin.Stop()
	}
	
	if _, exists := m.sharedPlugins[pluginID]; exists {
		return m.nodeSharedHost.UnloadPlugin(pluginID)
	}
	
	if _, exists := m.isolatedPlugins[pluginID]; exists {
		return m.nodeIsolatedMgr.UnloadPlugin(pluginID)
	}
	
	return fmt.Errorf("plugin not found: %s", pluginID)
}

// ReloadPlugin 重新加载插件
func (m *HybridManager) ReloadPlugin(pluginID string) error {
	// 检查插件类型并重新加载
	if plugin, err := m.goRegistry.Get(pluginID); err == nil {
		if err := plugin.Stop(); err != nil {
			return err
		}
		return plugin.Start()
	}
	
	if _, exists := m.sharedPlugins[pluginID]; exists {
		return m.nodeSharedHost.ReloadPlugin(pluginID)
	}
	
	if _, exists := m.isolatedPlugins[pluginID]; exists {
		return m.nodeIsolatedMgr.ReloadPlugin(pluginID)
	}
	
	return fmt.Errorf("plugin not found: %s", pluginID)
}

// ==================== 插件执行 ====================

// Execute 执行指定插件
func (m *HybridManager) Execute(ctx context.Context, pluginID string, request PluginRequest) (PluginResponse, error) {
	// 优先检查Go插件（性能最好）
	if plugin, err := m.goRegistry.Get(pluginID); err == nil {
		return plugin.Execute(ctx, request)
	}
	
	// 检查Node.js共享插件
	if _, exists := m.sharedPlugins[pluginID]; exists {
		return m.nodeSharedHost.Execute(ctx, pluginID, request)
	}
	
	// 检查Node.js独立插件
	if _, exists := m.isolatedPlugins[pluginID]; exists {
		return m.nodeIsolatedMgr.Execute(ctx, pluginID, request)
	}
	
	return PluginResponse{}, fmt.Errorf("plugin not found: %s", pluginID)
}

// RouteByChannel 按渠道路由执行
func (m *HybridManager) RouteByChannel(ctx context.Context, channel string, request PluginRequest) (PluginResponse, error) {
	// 按优先级查找插件：Go > Shared > Isolated
	
	// 1. 查找Go插件
	goPlugins := m.goRegistry.ListByChannel(channel)
	for _, plugin := range goPlugins {
		if plugin.GetStatus() == PluginStatusActive {
			return plugin.Execute(ctx, request)
		}
	}
	
	// 2. 查找Node.js共享插件
	m.mu.RLock()
	for _, metadata := range m.sharedPlugins {
		for _, ch := range metadata.Channels {
			if ch == channel {
				m.mu.RUnlock()
				return m.nodeSharedHost.Execute(ctx, metadata.ID, request)
			}
		}
	}
	m.mu.RUnlock()
	
	// 3. 查找Node.js独立插件
	m.mu.RLock()
	for _, metadata := range m.isolatedPlugins {
		for _, ch := range metadata.Channels {
			if ch == channel {
				m.mu.RUnlock()
				return m.nodeIsolatedMgr.Execute(ctx, metadata.ID, request)
			}
		}
	}
	m.mu.RUnlock()
	
	return PluginResponse{}, fmt.Errorf("no active plugin found for channel: %s", channel)
}

// ==================== 插件查询 ====================

// GetPlugin 获取插件运行时
func (m *HybridManager) GetPlugin(pluginID string) (Runtime, error) {
	// 优先检查Go插件
	if plugin, err := m.goRegistry.Get(pluginID); err == nil {
		return plugin, nil
	}
	
	// 对于Node.js插件，返回一个包装器
	if metadata, exists := m.sharedPlugins[pluginID]; exists {
		return &NodePluginWrapper{
			metadata:    *metadata,
			executeFunc: func(ctx context.Context, req PluginRequest) (PluginResponse, error) {
				return m.nodeSharedHost.Execute(ctx, pluginID, req)
			},
			statusFunc: func() PluginStatus {
				return m.nodeSharedHost.GetPluginStatus(pluginID)
			},
		}, nil
	}
	
	if metadata, exists := m.isolatedPlugins[pluginID]; exists {
		return &NodePluginWrapper{
			metadata:    *metadata,
			executeFunc: func(ctx context.Context, req PluginRequest) (PluginResponse, error) {
				return m.nodeIsolatedMgr.Execute(ctx, pluginID, req)
			},
			statusFunc: func() PluginStatus {
				return m.nodeIsolatedMgr.GetPluginStatus(pluginID)
			},
		}, nil
	}
	
	return nil, fmt.Errorf("plugin not found: %s", pluginID)
}

// ListPlugins 列出所有插件
func (m *HybridManager) ListPlugins() []PluginMetadata {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	var plugins []PluginMetadata
	
	// Go插件
	for _, plugin := range m.goPlugins {
		plugins = append(plugins, plugin.GetMetadata())
	}
	
	// Node.js共享插件
	for _, metadata := range m.sharedPlugins {
		plugins = append(plugins, *metadata)
	}
	
	// Node.js独立插件
	for _, metadata := range m.isolatedPlugins {
		plugins = append(plugins, *metadata)
	}
	
	return plugins
}

// GetPluginsByType 按类型获取插件
func (m *HybridManager) GetPluginsByType(pluginType PluginType) []PluginMetadata {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	var plugins []PluginMetadata
	
	switch pluginType {
	case PluginTypeGo:
		for _, plugin := range m.goPlugins {
			plugins = append(plugins, plugin.GetMetadata())
		}
	case PluginTypeNodeShared:
		for _, metadata := range m.sharedPlugins {
			plugins = append(plugins, *metadata)
		}
	case PluginTypeNodeIsolated:
		for _, metadata := range m.isolatedPlugins {
			plugins = append(plugins, *metadata)
		}
	}
	
	return plugins
}

// GetPluginsByChannel 按渠道获取插件
func (m *HybridManager) GetPluginsByChannel(channel string) []PluginMetadata {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	var plugins []PluginMetadata
	
	// Go插件
	for _, plugin := range m.goPlugins {
		metadata := plugin.GetMetadata()
		for _, ch := range metadata.Channels {
			if ch == channel {
				plugins = append(plugins, metadata)
				break
			}
		}
	}
	
	// Node.js共享插件
	for _, metadata := range m.sharedPlugins {
		for _, ch := range metadata.Channels {
			if ch == channel {
				plugins = append(plugins, *metadata)
				break
			}
		}
	}
	
	// Node.js独立插件
	for _, metadata := range m.isolatedPlugins {
		for _, ch := range metadata.Channels {
			if ch == channel {
				plugins = append(plugins, *metadata)
				break
			}
		}
	}
	
	return plugins
}

// SubscribeEvents 订阅插件事件
func (m *HybridManager) SubscribeEvents(callback func(event PluginEvent)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.eventCallbacks = append(m.eventCallbacks, callback)
}

// publishEvent 发布事件
func (m *HybridManager) publishEvent(event PluginEvent) {
	m.mu.RLock()
	callbacks := make([]func(event PluginEvent), len(m.eventCallbacks))
	copy(callbacks, m.eventCallbacks)
	m.mu.RUnlock()
	
	for _, callback := range callbacks {
		go callback(event)
	}
}

// NodePluginWrapper Node.js插件包装器
type NodePluginWrapper struct {
	metadata    PluginMetadata
	executeFunc func(ctx context.Context, request PluginRequest) (PluginResponse, error)
	statusFunc  func() PluginStatus
}

func (w *NodePluginWrapper) Init(ctx context.Context, config map[string]interface{}) error {
	return nil
}

func (w *NodePluginWrapper) Start() error {
	return nil
}

func (w *NodePluginWrapper) Stop() error {
	return nil
}

func (w *NodePluginWrapper) Destroy() error {
	return nil
}

func (w *NodePluginWrapper) Execute(ctx context.Context, request PluginRequest) (PluginResponse, error) {
	return w.executeFunc(ctx, request)
}

func (w *NodePluginWrapper) GetStatus() PluginStatus {
	return w.statusFunc()
}

func (w *NodePluginWrapper) GetMetadata() PluginMetadata {
	return w.metadata
}

func (w *NodePluginWrapper) GetStats() RuntimeStats {
	return RuntimeStats{}
}

// ==================== 智能导入与决策 ====================

// ImportPlugin 智能导入插件（自动决策运行时）
func (m *HybridManager) ImportPlugin(pluginPath string) (*RuntimeDecision, error) {
	m.logger.Info("Importing plugin: %s", pluginPath)
	
	// 使用决策引擎自动决定运行时
	decision, err := m.decisionEngine.Decide(pluginPath, "", false)
	if err != nil {
		return nil, fmt.Errorf("failed to decide runtime: %w", err)
	}
	
	m.logger.Info("Runtime decision for %s: %s (confidence: %.2f)", 
		decision.PluginID, decision.Decision, decision.Confidence)
	
	// 根据决策结果注册插件
	switch decision.Decision {
	case PluginTypeGo:
		// Go插件需要手动编译注册，这里只记录决策
		m.logger.Info("Plugin %s should be compiled as Go native plugin", decision.PluginID)
		
	case PluginTypeNodeShared:
		metadata := PluginMetadata{
			ID:   decision.PluginID,
			Type: PluginTypeNodeShared,
		}
		if err := m.RegisterNodeSharedPlugin(metadata); err != nil {
			return nil, fmt.Errorf("failed to register shared plugin: %w", err)
		}
		
	case PluginTypeNodeIsolated:
		metadata := PluginMetadata{
			ID:   decision.PluginID,
			Type: PluginTypeNodeIsolated,
		}
		if err := m.RegisterNodeIsolatedPlugin(metadata); err != nil {
			return nil, fmt.Errorf("failed to register isolated plugin: %w", err)
		}
	}
	
	return decision, nil
}

// ImportPluginWithPreference 带用户偏好的插件导入
func (m *HybridManager) ImportPluginWithPreference(pluginPath string, preference PluginType, force bool) (*RuntimeDecision, error) {
	m.logger.Info("Importing plugin with preference: %s -> %s (force: %v)", pluginPath, preference, force)
	
	// 使用决策引擎，传入用户偏好
	decision, err := m.decisionEngine.Decide(pluginPath, preference, force)
	if err != nil {
		return nil, fmt.Errorf("failed to decide runtime: %w", err)
	}
	
	// 如果用户强制指定，覆盖决策结果
	if force {
		decision.Decision = preference
		decision.Reasons = append([]string{"User forced runtime selection"}, decision.Reasons...)
	}
	
	m.logger.Info("Runtime decision for %s: %s (confidence: %.2f)", 
		decision.PluginID, decision.Decision, decision.Confidence)
	
	return decision, nil
}

// GetDecisionReport 获取插件决策报告
func (m *HybridManager) GetDecisionReport(pluginPath string) (*DecisionReport, error) {
	return m.decisionEngine.GenerateReport(pluginPath)
}

// ==================== 健康检查接口 ====================

// GetHealthChecker 获取健康检查器
func (m *HybridManager) GetHealthChecker() *HealthChecker {
	return m.healthChecker
}

// GetPluginHealth 获取插件健康状态
func (m *HybridManager) GetPluginHealth(pluginID string) *PluginHealthState {
	return m.healthChecker.GetHealthStatus(pluginID)
}

// SetPluginFailoverStrategy 设置插件故障转移策略
func (m *HybridManager) SetPluginFailoverStrategy(pluginID string, strategy FailoverStrategy) {
	m.healthChecker.SetFailoverStrategy(pluginID, strategy)
	m.logger.Info("Set failover strategy for %s: %s", pluginID, strategy)
}

// GetAllPluginHealth 获取所有插件健康状态
func (m *HybridManager) GetAllPluginHealth() map[string]*PluginHealthState {
	plugins := m.ListPlugins()
	health := make(map[string]*PluginHealthState)
	
	for _, plugin := range plugins {
		if state := m.healthChecker.GetHealthStatus(plugin.ID); state != nil {
			health[plugin.ID] = state
		}
	}
	
	return health
}

// InstallPlugin 安装插件
func (m *HybridManager) InstallPlugin(pluginID string) error {
	// 实现安装逻辑
	return nil
}

// UninstallPlugin 卸载插件
func (m *HybridManager) UninstallPlugin(pluginID string) error {
	// 实现卸载逻辑
	return nil
}
