package hybrid

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// BaseGoPlugin Go原生插件基类
type BaseGoPlugin struct {
	metadata   PluginMetadata
	status     PluginStatus
	config     map[string]interface{}
	
	// 统计
	startTime    int64
	execCount    int64
	errorCount   int64
	totalExecTime int64 // 毫秒
	
	// 生命周期
	ctx    context.Context
	cancel context.CancelFunc
	mu     sync.RWMutex
}

// NewBaseGoPlugin 创建Go插件基类
func NewBaseGoPlugin(metadata PluginMetadata) *BaseGoPlugin {
	return &BaseGoPlugin{
		metadata: metadata,
		status:   PluginStatusInactive,
		config:   make(map[string]interface{}),
	}
}

// Init 初始化
func (p *BaseGoPlugin) Init(ctx context.Context, config map[string]interface{}) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if p.status != PluginStatusInactive {
		return fmt.Errorf("plugin already initialized")
	}
	
	p.ctx, p.cancel = context.WithCancel(ctx)
	p.config = config
	p.status = PluginStatusLoading
	
	return nil
}

// Start 启动
func (p *BaseGoPlugin) Start() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if p.status != PluginStatusLoading {
		return fmt.Errorf("plugin not in loading state")
	}
	
	p.startTime = time.Now().Unix()
	p.status = PluginStatusActive
	
	return nil
}

// Stop 停止
func (p *BaseGoPlugin) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	if p.status != PluginStatusActive {
		return nil
	}
	
	p.status = PluginStatusStopping
	
	if p.cancel != nil {
		p.cancel()
	}
	
	p.status = PluginStatusInactive
	return nil
}

// Destroy 销毁
func (p *BaseGoPlugin) Destroy() error {
	return p.Stop()
}

// GetStatus 获取状态
func (p *BaseGoPlugin) GetStatus() PluginStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.status
}

// GetMetadata 获取元数据
func (p *BaseGoPlugin) GetMetadata() PluginMetadata {
	return p.metadata
}

// GetStats 获取统计
func (p *BaseGoPlugin) GetStats() RuntimeStats {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	execCount := atomic.LoadInt64(&p.execCount)
	var avgTime float64
	if execCount > 0 {
		avgTime = float64(atomic.LoadInt64(&p.totalExecTime)) / float64(execCount)
	}
	
	return RuntimeStats{
		StartTime:     p.startTime,
		ExecuteCount:  execCount,
		ErrorCount:    atomic.LoadInt64(&p.errorCount),
		AvgExecTime:   avgTime,
		MemoryUsageMB: 0, // Go插件内存统计需要额外实现
	}
}

// RecordExecution 记录执行
func (p *BaseGoPlugin) RecordExecution(duration time.Duration, err error) {
	atomic.AddInt64(&p.execCount, 1)
	atomic.AddInt64(&p.totalExecTime, duration.Milliseconds())
	if err != nil {
		atomic.AddInt64(&p.errorCount, 1)
	}
}

// GoPluginWrapper Go插件包装器
type GoPluginWrapper struct {
	*BaseGoPlugin
	handler func(ctx context.Context, request PluginRequest) (PluginResponse, error)
}

// NewGoPlugin 创建Go插件
func NewGoPlugin(metadata PluginMetadata, handler func(ctx context.Context, request PluginRequest) (PluginResponse, error)) *GoPluginWrapper {
	return &GoPluginWrapper{
		BaseGoPlugin: NewBaseGoPlugin(metadata),
		handler:      handler,
	}
}

// Execute 执行
func (p *GoPluginWrapper) Execute(ctx context.Context, request PluginRequest) (PluginResponse, error) {
	if p.GetStatus() != PluginStatusActive {
		return PluginResponse{
			RequestID: request.ID,
			Success:   false,
			Error:     "plugin not active",
			Timestamp: time.Now().UnixMilli(),
		}, fmt.Errorf("plugin not active")
	}
	
	start := time.Now()
	response, err := p.handler(ctx, request)
	p.RecordExecution(time.Since(start), err)
	
	if err != nil {
		return PluginResponse{
			RequestID: request.ID,
			Success:   false,
			Error:     err.Error(),
			Timestamp: time.Now().UnixMilli(),
		}, err
	}
	
	response.RequestID = request.ID
	response.Timestamp = time.Now().UnixMilli()
	return response, nil
}

// GoPluginRegistry Go插件注册表
type GoPluginRegistry struct {
	plugins map[string]Runtime
	mu      sync.RWMutex
}

// NewGoPluginRegistry 创建Go插件注册表
func NewGoPluginRegistry() *GoPluginRegistry {
	return &GoPluginRegistry{
		plugins: make(map[string]Runtime),
	}
}

// Register 注册插件
func (r *GoPluginRegistry) Register(plugin Runtime) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	metadata := plugin.GetMetadata()
	if _, exists := r.plugins[metadata.ID]; exists {
		return fmt.Errorf("plugin already registered: %s", metadata.ID)
	}
	
	r.plugins[metadata.ID] = plugin
	return nil
}

// Unregister 注销插件
func (r *GoPluginRegistry) Unregister(pluginID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	plugin, exists := r.plugins[pluginID]
	if !exists {
		return fmt.Errorf("plugin not found: %s", pluginID)
	}
	
	// 停止插件
	if plugin.GetStatus() == PluginStatusActive {
		plugin.Stop()
	}
	
	delete(r.plugins, pluginID)
	return nil
}

// Get 获取插件
func (r *GoPluginRegistry) Get(pluginID string) (Runtime, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	plugin, exists := r.plugins[pluginID]
	if !exists {
		return nil, fmt.Errorf("plugin not found: %s", pluginID)
	}
	
	return plugin, nil
}

// List 列出所有插件
func (r *GoPluginRegistry) List() []Runtime {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	plugins := make([]Runtime, 0, len(r.plugins))
	for _, plugin := range r.plugins {
		plugins = append(plugins, plugin)
	}
	return plugins
}

// ListByChannel 按渠道列出插件
func (r *GoPluginRegistry) ListByChannel(channel string) []Runtime {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var plugins []Runtime
	for _, plugin := range r.plugins {
		metadata := plugin.GetMetadata()
		for _, ch := range metadata.Channels {
			if ch == channel {
				plugins = append(plugins, plugin)
				break
			}
		}
	}
	return plugins
}
