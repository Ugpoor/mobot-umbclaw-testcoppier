package plugin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// ActivationBoundary 插件激活边界接口
type ActivationBoundary interface {
	Activate(plugin *Plugin, ctx context.Context) error
	Deactivate(plugin *Plugin) error
	IsolationLevel() string
	HealthCheck() (*PluginHealthStatus, error)
}

// BoundaryType 激活边界类型
type BoundaryType string

const (
	BoundaryTypeProcess    BoundaryType = "process"
	BoundaryTypeContainer BoundaryType = "container"
	BoundaryTypeSandbox    BoundaryType = "sandbox"
	BoundaryTypeDirect     BoundaryType = "direct"
)

// ProcessActivationBoundary 进程隔离激活边界
type ProcessActivationBoundary struct {
	config    *PluginSandboxConfig
	plugin    *Plugin
	cmd       *exec.Cmd
	ctx       context.Context
	cancel    context.CancelFunc
	startTime time.Time
	mu        sync.Mutex
	running   bool
}

// NewProcessActivationBoundary 创建进程隔离激活边界
func NewProcessActivationBoundary(config *PluginSandboxConfig) *ProcessActivationBoundary {
	return &ProcessActivationBoundary{
		config: config,
	}
}

// Activate 在进程隔离中激活插件
func (pb *ProcessActivationBoundary) Activate(plugin *Plugin, ctx context.Context) error {
	pb.mu.Lock()
	defer pb.mu.Unlock()

	if pb.running {
		return errors.New("plugin already running")
	}

	if plugin.Path == "" {
		return errors.New("plugin path is empty")
	}

	pluginBinary := filepath.Join(plugin.Path, plugin.Manifest.ID+".so")
	if _, err := os.Stat(pluginBinary); os.IsNotExist(err) {
		return fmt.Errorf("plugin binary not found: %s", pluginBinary)
	}

	pb.ctx, pb.cancel = context.WithCancel(ctx)
	cmd := exec.CommandContext(pb.ctx, pluginBinary)
	cmd.Dir = plugin.Path
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("PLUGIN_ID=%s", plugin.ID),
		fmt.Sprintf("PLUGIN_NAME=%s", plugin.Name),
		fmt.Sprintf("PLUGIN_VERSION=%s", plugin.Version),
		fmt.Sprintf("PLUGIN_PATH=%s", plugin.Path),
	)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start plugin process: %w", err)
	}

	pb.cmd = cmd
	pb.plugin = plugin
	pb.running = true
	pb.startTime = time.Now()

	go pb.waitProcessExit()

	return nil
}

// Deactivate 停用插件
func (pb *ProcessActivationBoundary) Deactivate() error {
	pb.mu.Lock()
	defer pb.mu.Unlock()

	if !pb.running {
		return nil
	}

	if pb.cancel != nil {
		pb.cancel()
	}

	if pb.cmd != nil && pb.cmd.Process != nil {
		if err := pb.cmd.Process.Kill(); err != nil {
			return fmt.Errorf("failed to kill plugin process: %w", err)
		}
		_, err := pb.cmd.Process.Wait()
		if err != nil {
			return fmt.Errorf("process wait error: %w", err)
		}
	}

	pb.running = false
	pb.cmd = nil

	return nil
}

// IsolationLevel 获取隔离级别
func (pb *ProcessActivationBoundary) IsolationLevel() string {
	return "process"
}

// HealthCheck 健康检查
func (pb *ProcessActivationBoundary) HealthCheck() (*PluginHealthStatus, error) {
	pb.mu.Lock()
	defer pb.mu.Unlock()

	if !pb.running {
		return &PluginHealthStatus{
			PluginID:  pb.plugin.ID,
			Healthy:   false,
			LastCheck: time.Now(),
			Message:   "process not running",
		}, nil
	}

	if pb.cmd == nil || pb.cmd.Process == nil {
		return &PluginHealthStatus{
			PluginID:  pb.plugin.ID,
			Healthy:   false,
			LastCheck: time.Now(),
			Message:   "process is nil",
		}, nil
	}

	// 检查进程是否仍然运行
	if pb.cmd.ProcessState != nil && pb.cmd.ProcessState.Exited() {
		exitCode := pb.cmd.ProcessState.ExitCode()
		return &PluginHealthStatus{
			PluginID:  pb.plugin.ID,
			Healthy:   false,
			LastCheck: time.Now(),
			Message:   fmt.Sprintf("process exited with code %d", exitCode),
		}, nil
	}

	latency := time.Since(pb.startTime)
	return &PluginHealthStatus{
		PluginID:  pb.plugin.ID,
		Healthy:   true,
		LastCheck: time.Now(),
		Latency:   latency,
	}, nil
}

func (pb *ProcessActivationBoundary) waitProcessExit() {
	if pb.cmd == nil {
		return
	}

	pb.cmd.Wait()
	pb.mu.Lock()
	pb.running = false
	pb.mu.Unlock()
}

// ContainerActivationBoundary 容器激活边界
type ContainerActivationBoundary struct {
	config    *PluginSandboxConfig
	containerID string
	plugin    *Plugin
	mu        sync.Mutex
	running   bool
}

// NewContainerActivationBoundary 创建容器激活边界
func NewContainerActivationBoundary(config *PluginSandboxConfig) *ContainerActivationBoundary {
	return &ContainerActivationBoundary{
		config:  config,
		running: false,
	}
}

// Activate 在容器中激活插件
func (cb *ContainerActivationBoundary) Activate(plugin *Plugin, ctx context.Context) error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.running {
		return errors.New("plugin container already running")
	}

	// 实现 Docker 容器启动
	// 这里是一个模拟实现，实际应该调用 Docker API
	
	// 生成容器 ID
	cb.containerID = fmt.Sprintf("container-%d", time.Now().UnixNano())
	
	// 模拟容器启动
	fmt.Printf("Starting Docker container %s for plugin %s\n", cb.containerID, plugin.Name)
	
	// 实际实现中应该：
	// 1. 构建 Docker 镜像（如果不存在）
	// 2. 创建并启动 Docker 容器
	// 3. 配置容器网络和资源限制
	// 4. 等待容器启动完成

	cb.plugin = plugin
	cb.running = true

	return nil
}

// Deactivate 停用插件
func (cb *ContainerActivationBoundary) Deactivate() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if !cb.running {
		return nil
	}

	// 实现 Docker 容器停止
	// 这里是一个模拟实现，实际应该调用 Docker API
	
	if cb.containerID != "" {
		fmt.Printf("Stopping Docker container %s for plugin %s\n", cb.containerID, cb.plugin.Name)
		
		// 实际实现中应该：
		// 1. 停止 Docker 容器
		// 2. 清理容器资源
		// 3. 可选：删除容器
		
		cb.containerID = ""
	}

	cb.running = false
	return nil
}

// IsolationLevel 获取隔离级别
func (cb *ContainerActivationBoundary) IsolationLevel() string {
	return "container"
}

// HealthCheck 健康检查
func (cb *ContainerActivationBoundary) HealthCheck() (*PluginHealthStatus, error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if !cb.running {
		return &PluginHealthStatus{
			PluginID:  cb.plugin.ID,
			Healthy:   false,
			LastCheck: time.Now(),
			Message:   "container not running",
		}, nil
	}

	return &PluginHealthStatus{
		PluginID:  cb.plugin.ID,
		Healthy:   true,
		LastCheck: time.Now(),
	}, nil
}

// DirectActivationBoundary 直接激活边界（无隔离）
type DirectActivationBoundary struct {
	plugin *Plugin
	running bool
	mu      sync.Mutex
}

// NewDirectActivationBoundary 创建直接激活边界
func NewDirectActivationBoundary() *DirectActivationBoundary {
	return &DirectActivationBoundary{
		running: false,
	}
}

// Activate 直接激活插件（进程内）
func (db *DirectActivationBoundary) Activate(plugin *Plugin, ctx context.Context) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if db.running {
		return errors.New("plugin already activated")
	}

	if plugin.Hooks.OnActivate != nil {
		if err := plugin.Hooks.OnActivate(); err != nil {
			return fmt.Errorf("activation hook failed: %w", err)
		}
	}

	db.plugin = plugin
	db.running = true

	return nil
}

// Deactivate 停用插件
func (db *DirectActivationBoundary) Deactivate() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if !db.running {
		return nil
	}

	if db.plugin.Hooks.OnDeactivate != nil {
		if err := db.plugin.Hooks.OnDeactivate(); err != nil {
			return fmt.Errorf("deactivation hook failed: %w", err)
		}
	}

	db.running = false
	return nil
}

// IsolationLevel 获取隔离级别
func (db *DirectActivationBoundary) IsolationLevel() string {
	return "direct"
}

// HealthCheck 健康检查
func (db *DirectActivationBoundary) HealthCheck() (*PluginHealthStatus, error) {
	db.mu.Lock()
	defer db.mu.Unlock()

	return &PluginHealthStatus{
		PluginID:  db.plugin.ID,
		Healthy:   db.running,
		LastCheck: time.Now(),
	}, nil
}

// ActivationManager 激活管理器
type ActivationManager struct {
	mu        sync.RWMutex
	boundaries map[PluginID]ActivationBoundary
	config    *PluginSandboxConfig
}

// NewActivationManager 创建激活管理器
func NewActivationManager(defaultConfig *PluginSandboxConfig) *ActivationManager {
	if defaultConfig == nil {
		defaultConfig = &PluginSandboxConfig{
			Type:        "none",
			Timeout:     60 * time.Second,
			MemoryLimit: 0,
		}
	}

	return &ActivationManager{
		boundaries: make(map[PluginID]ActivationBoundary),
		config:     defaultConfig,
	}
}

// ActivatePlugin 激活插件
func (am *ActivationManager) ActivatePlugin(plugin *Plugin, boundaryType BoundaryType, ctx context.Context) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	var boundary ActivationBoundary

	switch boundaryType {
	case BoundaryTypeProcess:
		boundary = NewProcessActivationBoundary(am.config)
	case BoundaryTypeContainer:
		boundary = NewContainerActivationBoundary(am.config)
	case BoundaryTypeDirect:
		boundary = NewDirectActivationBoundary()
	default:
		boundary = NewDirectActivationBoundary()
	}

	if err := boundary.Activate(plugin, ctx); err != nil {
		return err
	}

	am.boundaries[plugin.ID] = boundary
	return nil
}

// DeactivatePlugin 停用插件
func (am *ActivationManager) DeactivatePlugin(pluginID PluginID) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	boundary, exists := am.boundaries[pluginID]
	if !exists {
		return nil
	}

	if err := boundary.Deactivate(); err != nil {
		return err
	}

	delete(am.boundaries, pluginID)
	return nil
}

// GetBoundary 获取激活边界
func (am *ActivationManager) GetBoundary(pluginID PluginID) (ActivationBoundary, bool) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	boundary, exists := am.boundaries[pluginID]
	return boundary, exists
}

// CheckHealth 检查所有插件健康
func (am *ActivationManager) CheckHealth() []*PluginHealthStatus {
	am.mu.RLock()
	defer am.mu.RUnlock()

	var statuses []*PluginHealthStatus

	for pluginID, boundary := range am.boundaries {
		status, err := boundary.HealthCheck()
		if err != nil {
			statuses = append(statuses, &PluginHealthStatus{
				PluginID:  pluginID,
				Healthy:   false,
				LastCheck: time.Now(),
				Message:   err.Error(),
			})
		} else {
			statuses = append(statuses, status)
		}
	}

	return statuses
}

// ListBoundaries 列出所有激活边界
func (am *ActivationManager) ListBoundaries() map[PluginID]string {
	am.mu.RLock()
	defer am.mu.RUnlock()

	result := make(map[PluginID]string)
	for id, boundary := range am.boundaries {
		result[id] = boundary.IsolationLevel()
	}

	return result
}

// IsPluginActive 检查插件是否活跃
func (am *ActivationManager) IsPluginActive(pluginID PluginID) bool {
	am.mu.RLock()
	defer am.mu.RUnlock()

	_, exists := am.boundaries[pluginID]
	return exists
}

// SetDefaultConfig 设置默认配置
func (am *ActivationManager) SetDefaultConfig(config *PluginSandboxConfig) {
	am.mu.Lock()
	defer am.mu.Unlock()

	am.config = config
}

// GetDefaultConfig 获取默认配置
func (am *ActivationManager) GetDefaultConfig() *PluginSandboxConfig {
	am.mu.RLock()
	defer am.mu.RUnlock()

	return am.config
}
