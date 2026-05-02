# 钩子系统 (Hooks)

mobot 的钩子系统提供了一个灵活的事件处理机制，允许在系统的不同生命周期阶段执行自定义逻辑。

## 目录结构

```
internal/
├── hooks/             # 钩子系统
│   ├── hooks.go       # 钩子管理核心
│   └── README.md      # 本文件
```

## 功能模块

### 钩子类型

| 钩子类型 | 描述 | 触发时机 |
|---------|------|----------|
| `pre_init` | 初始化前 | 系统初始化前 |
| `post_init` | 初始化后 | 系统初始化后 |
| `pre_shutdown` | 关闭前 | 系统关闭前 |
| `post_shutdown` | 关闭后 | 系统关闭后 |
| `pre_execute` | 执行前 | 执行命令前 |
| `post_execute` | 执行后 | 执行命令后 |
| `pre_agent_run` | 智能体运行前 | 智能体运行前 |
| `post_agent_run` | 智能体运行后 | 智能体运行后 |
| `pre_plugin_load` | 插件加载前 | 插件加载前 |
| `post_plugin_load` | 插件加载后 | 插件加载后 |
| `pre_tool_call` | 工具调用前 | 工具调用前 |
| `post_tool_call` | 工具调用后 | 工具调用后 |
| `pre_message` | 消息处理前 | 消息处理前 |
| `post_message` | 消息处理后 | 消息处理后 |
| `error` | 错误事件 | 发生错误时 |
| `warning` | 警告事件 | 发生警告时 |
| `info` | 信息事件 | 发生信息时 |

### 主要功能

- **钩子管理**：注册、注销、启用、禁用钩子
- **事件触发**：触发钩子并传递上下文信息
- **优先级管理**：支持钩子优先级排序
- **批量操作**：支持批量注册、注销、启用、禁用钩子
- **状态管理**：跟踪钩子的启用/禁用状态
- **统计信息**：提供钩子数量和状态统计

## 使用示例

### 基本使用

```go
import (
	"github.com/mobot/mobot/internal/hooks"
	"github.com/mobot/mobot/internal/infrastructure"
)

// 创建日志记录器
logger := infrastructure.NewLogger()

// 创建钩子管理器	hookManager := hooks.NewManager(logger)

// 注册钩子	hook := hooks.Hook{
	ID:      "example-hook",
	Type:    hooks.HookTypePostInit,
	Name:    "Example Hook",
	Handler: func(ctx *hooks.HookContext) error {
		// 处理钩子逻辑
		logger.Info("Post init hook triggered with payload: %v", ctx.Payload)
		return nil
	},
	Enabled:  true,
	Priority: 50,
}

// 注册钩子	err := hookManager.Register(hook)

// 触发钩子	payload := map[string]interface{}{
	"status": "initialized",
	"time":   time.Now(),
}
	err := hookManager.Trigger(hooks.HookTypePostInit, payload)

// 禁用钩子	err := hookManager.DisableHook("example-hook")

// 启用钩子	err := hookManager.EnableHook("example-hook")

// 注销钩子	err := hookManager.Unregister("example-hook")
```

### 带元数据的钩子触发

```go
// 触发带元数据的钩子
metadata := map[string]interface{}{
	"service": "auth",
	"version": "1.0.0",
}
	err := hookManager.TriggerWithMetadata(hooks.HookTypePreExecute, payload, metadata)
```

### 批量操作

```go
// 批量注册钩子	hooks := []hooks.Hook{
	{
		ID:      "hook-1",
		Type:    hooks.HookTypePreInit,
		Name:    "Pre Init Hook 1",
		Handler: func(ctx *hooks.HookContext) error {
			logger.Info("Pre init hook 1 triggered")
			return nil
		},
		Enabled: true,
	},
	{
		ID:      "hook-2",
		Type:    hooks.HookTypePreInit,
		Name:    "Pre Init Hook 2",
		Handler: func(ctx *hooks.HookContext) error {
			logger.Info("Pre init hook 2 triggered")
			return nil
		},
		Enabled: true,
	},
}
	err := hookManager.BatchRegister(hooks)

// 批量启用钩子	hookIDs := []string{"hook-1", "hook-2"}
	err := hookManager.BatchEnable(hookIDs)
```

### 优先级管理

```go
// 注册不同优先级的钩子	highPriorityHook := hooks.Hook{
	ID:      "high-priority",
	Type:    hooks.HookTypePreExecute,
	Name:    "High Priority Hook",
	Handler: func(ctx *hooks.HookContext) error {
		logger.Info("High priority hook triggered first")
		return nil
	},
	Enabled:  true,
	Priority: 100, // 高优先级
}

lowPriorityHook := hooks.Hook{
	ID:      "low-priority",
	Type:    hooks.HookTypePreExecute,
	Name:    "Low Priority Hook",
	Handler: func(ctx *hooks.HookContext) error {
		logger.Info("Low priority hook triggered second")
		return nil
	},
	Enabled:  true,
	Priority: 10, // 低优先级
}

// 注册钩子	hookManager.Register(highPriorityHook)
	hookManager.Register(lowPriorityHook)

// 触发钩子（按优先级顺序执行）	hookManager.Trigger(hooks.HookTypePreExecute, nil)
```

## 钩子上下文

钩子函数接收一个 `HookContext` 参数，包含以下信息：

```go
type HookContext struct {
	Type      HookType                 // 钩子类型
	Payload   map[string]interface{}   // 触发时传递的负载
	Timestamp time.Time                // 触发时间
	Metadata  map[string]interface{}   // 附加元数据
}
```

## 最佳实践

1. **命名规范**：为钩子 ID 使用唯一且有意义的名称
2. **优先级设置**：根据钩子的重要性设置适当的优先级
3. **错误处理**：在钩子处理函数中妥善处理错误
4. **性能考虑**：钩子处理函数应尽量简洁，避免阻塞操作
5. **状态管理**：根据系统状态合理启用/禁用钩子
6. **日志记录**：在钩子中记录重要事件，便于调试和监控

## 集成示例

### 与认证系统集成

```go
// 注册认证相关钩子	authHook := hooks.Hook{
	ID:      "auth-validation",
	Type:    hooks.HookTypePreToolCall,
	Name:    "Authentication Validation",
	Handler: func(ctx *hooks.HookContext) error {
		// 验证用户认证
		userID, ok := ctx.Payload["user_id"].(string)
		if !ok {
			return fmt.Errorf("user ID not found")
		}

		// 检查用户权限
		if !hasPermission(userID, ctx.Payload["tool"].(string)) {
			return fmt.Errorf("permission denied")
		}

		return nil
	},
	Enabled: true,
}
	hookManager.Register(authHook)
```

### 与监控系统集成

```go
// 注册监控钩子	monitoringHook := hooks.Hook{
	ID:      "performance-monitor",
	Type:    hooks.HookTypePostExecute,
	Name:    "Performance Monitor",
	Handler: func(ctx *hooks.HookContext) error {
		// 记录执行时间
		duration, ok := ctx.Payload["duration"].(time.Duration)
		if ok {
			// 发送到监控系统
			metrics.RecordExecutionTime(ctx.Payload["command"].(string), duration)
		}

		return nil
	},
	Enabled: true,
}
	hookManager.Register(monitoringHook)
```

### 与插件系统集成

```go
// 注册插件加载钩子	pluginHook := hooks.Hook{
	ID:      "plugin-validator",
	Type:    hooks.HookTypePrePluginLoad,
	Name:    "Plugin Validator",
	Handler: func(ctx *hooks.HookContext) error {
		// 验证插件
		pluginPath, ok := ctx.Payload["path"].(string)
		if !ok {
			return fmt.Errorf("plugin path not found")
		}

		// 检查插件签名
		if !validatePluginSignature(pluginPath) {
			return fmt.Errorf("invalid plugin signature")
		}

		return nil
	},
	Enabled: true,
}
	hookManager.Register(pluginHook)
```

## 性能优化

1. **缓存钩子**：钩子管理器内部使用映射存储钩子，快速查找
2. **优先级排序**：钩子按优先级排序，确保执行顺序
3. **并发安全**：使用读写锁保证并发安全
4. **批量操作**：支持批量注册和管理钩子，减少锁竞争
5. **惰性触发**：只执行启用的钩子，避免不必要的计算

## 错误处理

- **钩子错误**：单个钩子的错误不会影响其他钩子的执行
- **注册错误**：注册钩子时会验证必要字段
- **触发错误**：触发钩子时会记录错误但继续执行其他钩子

## 总结

mobot 的钩子系统提供了一个灵活、强大的事件处理机制，具有以下特点：

- **丰富的钩子类型**：覆盖系统的各个生命周期阶段
- **灵活的优先级**：支持钩子优先级排序
- **强大的上下文**：传递详细的上下文信息
- **批量操作**：支持批量管理钩子
- **统计功能**：提供钩子状态和数量统计
- **并发安全**：支持并发环境下的安全操作

这些功能使钩子系统成为 mobot 中一个重要的扩展点，允许开发者在不修改核心代码的情况下，通过注册钩子来定制和增强系统功能。
