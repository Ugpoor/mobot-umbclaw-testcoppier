package hybrid

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/openclaw/mobot/internal/infrastructure"
)

// HealthStatus 健康状态
type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusDegraded  HealthStatus = "degraded"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
	HealthStatusUnknown   HealthStatus = "unknown"
)

// HealthCheckResult 健康检查结果
type HealthCheckResult struct {
	PluginID     string       `json:"plugin_id"`
	Status       HealthStatus `json:"status"`
	ResponseTime int64        `json:"response_time_ms"`
	ErrorRate    float64      `json:"error_rate"`
	LastError    string       `json:"last_error,omitempty"`
	CheckedAt    int64        `json:"checked_at"`
}

// FailoverStrategy 故障转移策略
type FailoverStrategy string

const (
	FailoverStrategyRestart     FailoverStrategy = "restart"     // 重启插件
	FailoverStrategyIsolate     FailoverStrategy = "isolate"     // 隔离到独立进程
	FailoverStrategyFallback    FailoverStrategy = "fallback"    // 切换到备用插件
	FailoverStrategyCircuitBreak FailoverStrategy = "circuit_break" // 熔断
)

// HealthChecker 健康检查器
type HealthChecker struct {
	manager          *HybridManager
	logger           *infrastructure.Logger
	
	// 检查配置
	checkInterval    time.Duration
	timeout          time.Duration
	healthyThreshold int
	unhealthyThreshold int
	
	// 状态跟踪
	pluginHealth     map[string]*PluginHealthState
	history          map[string][]HealthCheckResult
	
	// 故障转移
	failoverEnabled  bool
	failoverStrategies map[string]FailoverStrategy
	
	// 控制
	ctx              context.Context
	cancel           context.CancelFunc
	mu               sync.RWMutex
}

// PluginHealthState 插件健康状态
type PluginHealthState struct {
	PluginID          string
	ConsecutiveHealthy   int
	ConsecutiveUnhealthy int
	CurrentStatus        HealthStatus
	LastCheckTime        int64
	LastHealthyTime      int64
	TotalChecks          int64
	FailedChecks         int64
}

// NewHealthChecker 创建健康检查器
func NewHealthChecker(manager *HybridManager, logger *infrastructure.Logger) *HealthChecker {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &HealthChecker{
		manager:            manager,
		logger:             logger,
		checkInterval:      30 * time.Second,
		timeout:            10 * time.Second,
		healthyThreshold:   2,
		unhealthyThreshold: 3,
		pluginHealth:       make(map[string]*PluginHealthState),
		history:            make(map[string][]HealthCheckResult),
		failoverEnabled:    true,
		failoverStrategies: make(map[string]FailoverStrategy),
		ctx:                ctx,
		cancel:             cancel,
	}
}

// Start 启动健康检查
func (hc *HealthChecker) Start() error {
	hc.logger.Info("Starting plugin health checker")
	
	go hc.checkLoop()
	go hc.failoverLoop()
	
	return nil
}

// Stop 停止健康检查
func (hc *HealthChecker) Stop() error {
	hc.cancel()
	hc.logger.Info("Plugin health checker stopped")
	return nil
}

// checkLoop 检查循环
func (hc *HealthChecker) checkLoop() {
	ticker := time.NewTicker(hc.checkInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-hc.ctx.Done():
			return
		case <-ticker.C:
			hc.checkAllPlugins()
		}
	}
}

// checkAllPlugins 检查所有插件
func (hc *HealthChecker) checkAllPlugins() {
	plugins := hc.manager.ListPlugins()
	
	for _, metadata := range plugins {
		go hc.checkPlugin(metadata.ID)
	}
}

// checkPlugin 检查单个插件
func (hc *HealthChecker) checkPlugin(pluginID string) {
	start := time.Now()
	
	// 创建健康检查请求
	request := NewPluginRequest("health", "", map[string]interface{}{
		"check": "ping",
	})
	
	ctx, cancel := context.WithTimeout(hc.ctx, hc.timeout)
	defer cancel()
	
	// 执行检查
	response, err := hc.manager.Execute(ctx, pluginID, request)
	
	duration := time.Since(start).Milliseconds()
	
	// 分析结果
	result := HealthCheckResult{
		PluginID:     pluginID,
		ResponseTime: duration,
		CheckedAt:    time.Now().Unix(),
	}
	
	if err != nil || !response.Success {
		result.Status = HealthStatusUnhealthy
		if err != nil {
			result.LastError = err.Error()
		} else {
			result.LastError = response.Error
		}
	} else if duration > 5000 { // 5秒以上认为是降级
		result.Status = HealthStatusDegraded
	} else {
		result.Status = HealthStatusHealthy
	}
	
	// 更新状态
	hc.updateHealthState(result)
	
	// 保存历史
	hc.saveHistory(result)
	
	// 触发故障转移检查
	hc.evaluateFailover(pluginID)
}

// updateHealthState 更新健康状态
func (hc *HealthChecker) updateHealthState(result HealthCheckResult) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	
	state, exists := hc.pluginHealth[result.PluginID]
	if !exists {
		state = &PluginHealthState{
			PluginID: result.PluginID,
		}
		hc.pluginHealth[result.PluginID] = state
	}
	
	state.TotalChecks++
	state.LastCheckTime = result.CheckedAt
	
	switch result.Status {
	case HealthStatusHealthy:
		state.ConsecutiveHealthy++
		state.ConsecutiveUnhealthy = 0
		state.LastHealthyTime = result.CheckedAt
		
		if state.ConsecutiveHealthy >= hc.healthyThreshold {
			state.CurrentStatus = HealthStatusHealthy
		}
		
	case HealthStatusDegraded:
		state.ConsecutiveHealthy = 0
		state.ConsecutiveUnhealthy++
		
	case HealthStatusUnhealthy:
		state.ConsecutiveHealthy = 0
		state.ConsecutiveUnhealthy++
		state.FailedChecks++
		
		if state.ConsecutiveUnhealthy >= hc.unhealthyThreshold {
			state.CurrentStatus = HealthStatusUnhealthy
		}
	}
}

// saveHistory 保存历史记录
func (hc *HealthChecker) saveHistory(result HealthCheckResult) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	
	history := hc.history[result.PluginID]
	history = append(history, result)
	
	// 只保留最近100条记录
	if len(history) > 100 {
		history = history[len(history)-100:]
	}
	
	hc.history[result.PluginID] = history
}

// evaluateFailover 评估是否需要故障转移
func (hc *HealthChecker) evaluateFailover(pluginID string) {
	if !hc.failoverEnabled {
		return
	}
	
	hc.mu.RLock()
	state, exists := hc.pluginHealth[pluginID]
	strategy, hasStrategy := hc.failoverStrategies[pluginID]
	hc.mu.RUnlock()
	
	if !exists || state.CurrentStatus != HealthStatusUnhealthy {
		return
	}
	
	// 使用默认策略
	if !hasStrategy {
		strategy = hc.determineFailoverStrategy(pluginID)
	}
	
	hc.logger.Warn("Plugin %s is unhealthy, triggering failover with strategy: %s", 
		pluginID, strategy)
	
	go hc.executeFailover(pluginID, strategy)
}

// determineFailoverStrategy 确定故障转移策略
func (hc *HealthChecker) determineFailoverStrategy(pluginID string) FailoverStrategy {
	// 根据插件类型决定策略
	plugin, err := hc.manager.GetPlugin(pluginID)
	if err != nil {
		return FailoverStrategyRestart
	}
	
	metadata := plugin.GetMetadata()
	
	switch metadata.Type {
	case PluginTypeGo:
		// Go插件通常稳定，直接重启
		return FailoverStrategyRestart
		
	case PluginTypeNodeShared:
		// 共享插件故障，隔离到独立进程
		return FailoverStrategyIsolate
		
	case PluginTypeNodeIsolated:
		// 独立插件故障，尝试重启
		return FailoverStrategyRestart
		
	default:
		return FailoverStrategyRestart
	}
}

// executeFailover 执行故障转移
func (hc *HealthChecker) executeFailover(pluginID string, strategy FailoverStrategy) error {
	switch strategy {
	case FailoverStrategyRestart:
		return hc.restartPlugin(pluginID)
		
	case FailoverStrategyIsolate:
		return hc.isolatePlugin(pluginID)
		
	case FailoverStrategyFallback:
		return hc.activateFallback(pluginID)
		
	case FailoverStrategyCircuitBreak:
		return hc.circuitBreak(pluginID)
		
	default:
		return fmt.Errorf("unknown failover strategy: %s", strategy)
	}
}

// restartPlugin 重启插件
func (hc *HealthChecker) restartPlugin(pluginID string) error {
	hc.logger.Info("Restarting plugin: %s", pluginID)
	
	// 先停止
	if err := hc.manager.DisablePlugin(pluginID); err != nil {
		hc.logger.Warn("Failed to disable plugin %s: %v", pluginID, err)
	}
	
	// 等待一下
	time.Sleep(2 * time.Second)
	
	// 重新启动
	if err := hc.manager.EnablePlugin(pluginID); err != nil {
		return fmt.Errorf("failed to restart plugin %s: %w", pluginID, err)
	}
	
	hc.logger.Info("Plugin %s restarted successfully", pluginID)
	
	// 重置健康状态
	hc.mu.Lock()
	if state, exists := hc.pluginHealth[pluginID]; exists {
		state.ConsecutiveUnhealthy = 0
		state.CurrentStatus = HealthStatusUnknown
	}
	hc.mu.Unlock()
	
	return nil
}

// isolatePlugin 隔离插件到独立进程
func (hc *HealthChecker) isolatePlugin(pluginID string) error {
	hc.logger.Info("Isolating plugin to independent process: %s", pluginID)
	
	// 获取插件元数据
	plugin, err := hc.manager.GetPlugin(pluginID)
	if err != nil {
		return err
	}
	
	metadata := plugin.GetMetadata()
	
	// 从共享宿主卸载
	if err := hc.manager.DisablePlugin(pluginID); err != nil {
		hc.logger.Warn("Failed to disable shared plugin %s: %v", pluginID, err)
	}
	
	// 重新注册为独立插件
	metadata.Type = PluginTypeNodeIsolated
	if err := hc.manager.RegisterNodeIsolatedPlugin(metadata); err != nil {
		return fmt.Errorf("failed to register isolated plugin %s: %w", pluginID, err)
	}
	
	// 启动独立插件
	if err := hc.manager.EnablePlugin(pluginID); err != nil {
		return fmt.Errorf("failed to start isolated plugin %s: %w", pluginID, err)
	}
	
	hc.logger.Info("Plugin %s isolated successfully", pluginID)
	return nil
}

// activateFallback 激活备用插件
func (hc *HealthChecker) activateFallback(pluginID string) error {
	hc.logger.Info("Activating fallback for plugin: %s", pluginID)
	
	// 查找同渠道的备用插件
	plugin, err := hc.manager.GetPlugin(pluginID)
	if err != nil {
		return err
	}
	
	metadata := plugin.GetMetadata()
	
	// 查找同渠道的其他插件
	candidates := hc.manager.GetPluginsByChannel(metadata.Channels[0])
	
	for _, candidate := range candidates {
		if candidate.ID != pluginID {
			hc.logger.Info("Activating fallback plugin: %s", candidate.ID)
			// 这里可以实现流量切换到备用插件的逻辑
			return nil
		}
	}
	
	return fmt.Errorf("no fallback plugin found for %s", pluginID)
}

// circuitBreak 熔断
func (hc *HealthChecker) circuitBreak(pluginID string) error {
	hc.logger.Info("Circuit breaking plugin: %s", pluginID)
	
	// 停止插件
	if err := hc.manager.DisablePlugin(pluginID); err != nil {
		return err
	}
	
	// 标记为熔断状态
	hc.mu.Lock()
	if state, exists := hc.pluginHealth[pluginID]; exists {
		state.CurrentStatus = HealthStatusUnhealthy
	}
	hc.mu.Unlock()
	
	// 5分钟后尝试恢复
	go func() {
		time.Sleep(5 * time.Minute)
		hc.logger.Info("Attempting to recover circuit-broken plugin: %s", pluginID)
		hc.restartPlugin(pluginID)
	}()
	
	return nil
}

// failoverLoop 故障转移循环
func (hc *HealthChecker) failoverLoop() {
	// 可以在这里实现更复杂的故障转移逻辑
	// 例如：集群协调、负载均衡等
}

// GetHealthStatus 获取插件健康状态
func (hc *HealthChecker) GetHealthStatus(pluginID string) *PluginHealthState {
	hc.mu.RLock()
	defer hc.mu.RUnlock()
	
	if state, exists := hc.pluginHealth[pluginID]; exists {
		// 返回副本
		return &PluginHealthState{
			PluginID:             state.PluginID,
			ConsecutiveHealthy:   state.ConsecutiveHealthy,
			ConsecutiveUnhealthy: state.ConsecutiveUnhealthy,
			CurrentStatus:        state.CurrentStatus,
			LastCheckTime:        state.LastCheckTime,
			LastHealthyTime:      state.LastHealthyTime,
			TotalChecks:          state.TotalChecks,
			FailedChecks:         state.FailedChecks,
		}
	}
	
	return nil
}

// GetHealthHistory 获取健康检查历史
func (hc *HealthChecker) GetHealthHistory(pluginID string) []HealthCheckResult {
	hc.mu.RLock()
	defer hc.mu.RUnlock()
	
	history := hc.history[pluginID]
	result := make([]HealthCheckResult, len(history))
	copy(result, history)
	return result
}

// SetFailoverStrategy 设置插件的故障转移策略
func (hc *HealthChecker) SetFailoverStrategy(pluginID string, strategy FailoverStrategy) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	hc.failoverStrategies[pluginID] = strategy
}
