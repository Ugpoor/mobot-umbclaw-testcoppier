package hooks

import (
	"fmt"
	"sync"
	"time"
)

// HookType 钩子类型
type HookType string

const (
	HookTypePreInit       HookType = "pre_init"
	HookTypePostInit      HookType = "post_init"
	HookTypePreShutdown   HookType = "pre_shutdown"
	HookTypePostShutdown  HookType = "post_shutdown"
	HookTypePreExecute    HookType = "pre_execute"
	HookTypePostExecute   HookType = "post_execute"
	HookTypePreAgentRun   HookType = "pre_agent_run"
	HookTypePostAgentRun  HookType = "post_agent_run"
	HookTypePrePluginLoad HookType = "pre_plugin_load"
	HookTypePostPluginLoad HookType = "post_plugin_load"
	HookTypePreToolCall   HookType = "pre_tool_call"
	HookTypePostToolCall  HookType = "post_tool_call"
	HookTypePreMessage    HookType = "pre_message"
	HookTypePostMessage   HookType = "post_message"
	HookTypeError         HookType = "error"
	HookTypeWarning       HookType = "warning"
	HookTypeInfo          HookType = "info"
)

// HookContext 钩子上下文
type HookContext struct {
	Type      HookType                 `json:"type"`
	Payload   map[string]interface{}   `json:"payload"`
	Timestamp time.Time                `json:"timestamp"`
	Metadata  map[string]interface{}   `json:"metadata"`
}

// HookFunc 钩子函数类型
type HookFunc func(*HookContext) error

// Hook 钩子结构
type Hook struct {
	ID      string    `json:"id"`
	Type    HookType  `json:"type"`
	Name    string    `json:"name"`
	Handler HookFunc  `json:"handler"`
	Enabled bool      `json:"enabled"`
	Priority int       `json:"priority"`
	CreatedAt time.Time `json:"created_at"`
}

// Manager 钩子管理器
type Manager struct {
	hooks     map[HookType][]Hook
	mu        sync.RWMutex
	logger    Logger
}

// Logger 日志接口
type Logger interface {
	Info(format string, args ...interface{})
	Error(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Debug(format string, args ...interface{})
}

// NewManager 创建钩子管理器实例
func NewManager(logger Logger) *Manager {
	return &Manager{
		hooks:  make(map[HookType][]Hook),
		logger: logger,
	}
}

// Register 注册钩子
func (m *Manager) Register(hook Hook) error {
	if hook.ID == "" {
		return fmt.Errorf("hook ID is required")
	}

	if hook.Name == "" {
		return fmt.Errorf("hook name is required")
	}

	if hook.Handler == nil {
		return fmt.Errorf("hook handler is required")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// 检查是否已存在
	hooks := m.hooks[hook.Type]
	for i, existing := range hooks {
		if existing.ID == hook.ID {
			// 更新现有钩子
			hooks[i] = hook
			m.hooks[hook.Type] = hooks
			m.logger.Info("Hook updated: %s (type: %s)", hook.Name, hook.Type)
			return nil
		}
	}

	// 添加新钩子
	hook.CreatedAt = time.Now()
	if hook.Priority == 0 {
		hook.Priority = 50 // 默认优先级
	}

	m.hooks[hook.Type] = append(m.hooks[hook.Type], hook)
	m.logger.Info("Hook registered: %s (type: %s)", hook.Name, hook.Type)

	// 按优先级排序
	m.sortHooksByPriority(hook.Type)

	return nil
}

// Unregister 注销钩子
func (m *Manager) Unregister(hookID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for hookType, hooks := range m.hooks {
		for i, hook := range hooks {
			if hook.ID == hookID {
				// 删除钩子
				hooks = append(hooks[:i], hooks[i+1:]...)
				m.hooks[hookType] = hooks
				m.logger.Info("Hook unregistered: %s (type: %s)", hook.Name, hookType)
				return nil
			}
		}
	}

	return fmt.Errorf("hook not found: %s", hookID)
}

// GetHooks 获取指定类型的钩子
func (m *Manager) GetHooks(hookType HookType) []Hook {
	m.mu.RLock()
	defer m.mu.RUnlock()

	hooks := m.hooks[hookType]
	result := make([]Hook, len(hooks))
	copy(result, hooks)

	return result
}

// GetAllHooks 获取所有钩子
func (m *Manager) GetAllHooks() map[HookType][]Hook {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[HookType][]Hook)
	for hookType, hooks := range m.hooks {
		result[hookType] = make([]Hook, len(hooks))
		copy(result[hookType], hooks)
	}

	return result
}

// EnableHook 启用钩子
func (m *Manager) EnableHook(hookID string) error {
	return m.setHookEnabled(hookID, true)
}

// DisableHook 禁用钩子
func (m *Manager) DisableHook(hookID string) error {
	return m.setHookEnabled(hookID, false)
}

// setHookEnabled 设置钩子启用状态
func (m *Manager) setHookEnabled(hookID string, enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for hookType, hooks := range m.hooks {
		for i, hook := range hooks {
			if hook.ID == hookID {
				hooks[i].Enabled = enabled
				m.hooks[hookType] = hooks
				status := "enabled"
				if !enabled {
					status = "disabled"
				}
				m.logger.Info("Hook %s: %s (type: %s)", status, hook.Name, hookType)
				return nil
			}
		}
	}

	return fmt.Errorf("hook not found: %s", hookID)
}

// Trigger 触发钩子
func (m *Manager) Trigger(hookType HookType, payload map[string]interface{}) error {
	m.mu.RLock()
	hooks := m.hooks[hookType]
	m.mu.RUnlock()

	context := &HookContext{
		Type:      hookType,
		Payload:   payload,
		Timestamp: time.Now(),
		Metadata:  make(map[string]interface{}),
	}

	for _, hook := range hooks {
		if !hook.Enabled {
			continue
		}

		m.logger.Debug("Triggering hook: %s (type: %s)", hook.Name, hookType)

		if err := hook.Handler(context); err != nil {
			m.logger.Error("Error in hook %s: %v", hook.Name, err)
			// 继续执行其他钩子
		}
	}

	return nil
}

// TriggerWithMetadata 带元数据触发钩子
func (m *Manager) TriggerWithMetadata(hookType HookType, payload map[string]interface{}, metadata map[string]interface{}) error {
	m.mu.RLock()
	hooks := m.hooks[hookType]
	m.mu.RUnlock()

	context := &HookContext{
		Type:      hookType,
		Payload:   payload,
		Timestamp: time.Now(),
		Metadata:  metadata,
	}

	for _, hook := range hooks {
		if !hook.Enabled {
			continue
		}

		m.logger.Debug("Triggering hook: %s (type: %s)", hook.Name, hookType)

		if err := hook.Handler(context); err != nil {
			m.logger.Error("Error in hook %s: %v", hook.Name, err)
			// 继续执行其他钩子
		}
	}

	return nil
}

// HasHooks 检查是否有指定类型的钩子
func (m *Manager) HasHooks(hookType HookType) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	hooks := m.hooks[hookType]
	for _, hook := range hooks {
		if hook.Enabled {
			return true
		}
	}

	return false
}

// CountHooks 统计钩子数量
func (m *Manager) CountHooks() map[HookType]int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	counts := make(map[HookType]int)
	for hookType, hooks := range m.hooks {
		counts[hookType] = len(hooks)
	}

	return counts
}

// CountEnabledHooks 统计启用的钩子数量
func (m *Manager) CountEnabledHooks() map[HookType]int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	counts := make(map[HookType]int)
	for hookType, hooks := range m.hooks {
		enabled := 0
		for _, hook := range hooks {
			if hook.Enabled {
				enabled++
			}
		}
		counts[hookType] = enabled
	}

	return counts
}

// Clear 清空所有钩子
func (m *Manager) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.hooks = make(map[HookType][]Hook)
	m.logger.Info("All hooks cleared")
}

// sortHooksByPriority 按优先级排序钩子
func (m *Manager) sortHooksByPriority(hookType HookType) {
	hooks := m.hooks[hookType]

	// 按优先级从高到低排序
	for i := 0; i < len(hooks)-1; i++ {
		for j := i + 1; j < len(hooks); j++ {
			if hooks[i].Priority < hooks[j].Priority {
				hooks[i], hooks[j] = hooks[j], hooks[i]
			}
		}
	}

	m.hooks[hookType] = hooks
}

// GetHook 获取指定 ID 的钩子
func (m *Manager) GetHook(hookID string) (*Hook, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, hooks := range m.hooks {
		for _, hook := range hooks {
			if hook.ID == hookID {
				return &hook, nil
			}
		}
	}

	return nil, fmt.Errorf("hook not found: %s", hookID)
}

// UpdateHookPriority 更新钩子优先级
func (m *Manager) UpdateHookPriority(hookID string, priority int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for hookType, hooks := range m.hooks {
		for i, hook := range hooks {
			if hook.ID == hookID {
				hooks[i].Priority = priority
				m.hooks[hookType] = hooks
				// 重新排序
				m.sortHooksByPriority(hookType)
				m.logger.Info("Hook priority updated: %s (priority: %d)", hook.Name, priority)
				return nil
			}
		}
	}

	return fmt.Errorf("hook not found: %s", hookID)
}

// BatchRegister 批量注册钩子
func (m *Manager) BatchRegister(hooks []Hook) error {
	for _, hook := range hooks {
		if err := m.Register(hook); err != nil {
			return fmt.Errorf("failed to register hook %s: %w", hook.ID, err)
		}
	}

	return nil
}

// BatchUnregister 批量注销钩子
func (m *Manager) BatchUnregister(hookIDs []string) error {
	for _, hookID := range hookIDs {
		if err := m.Unregister(hookID); err != nil {
			m.logger.Error("Failed to unregister hook %s: %v", hookID, err)
		}
	}

	return nil
}

// BatchEnable 批量启用钩子
func (m *Manager) BatchEnable(hookIDs []string) error {
	for _, hookID := range hookIDs {
		if err := m.EnableHook(hookID); err != nil {
			m.logger.Error("Failed to enable hook %s: %v", hookID, err)
		}
	}

	return nil
}

// BatchDisable 批量禁用钩子
func (m *Manager) BatchDisable(hookIDs []string) error {
	for _, hookID := range hookIDs {
		if err := m.DisableHook(hookID); err != nil {
			m.logger.Error("Failed to disable hook %s: %v", hookID, err)
		}
	}

	return nil
}
