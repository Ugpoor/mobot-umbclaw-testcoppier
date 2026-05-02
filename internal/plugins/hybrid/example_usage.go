package hybrid

// 本文件展示混合插件系统的使用示例
// 注意：这不是可执行代码，仅用于文档说明

/*

========================================
混合插件系统使用示例
========================================

## 1. 基本初始化

```go
import "github.com/openclaw/mobot/internal/plugins/hybrid"

// 创建混合插件管理器
manager := hybrid.NewHybridManager(
    "/path/to/plugins",  // 插件目录
    "node",              // Node.js 可执行路径
    mqttClient,          // MQTT 客户端（可选）
    logger,              // 日志记录器
)

// 初始化
if err := manager.Init(); err != nil {
    log.Fatal(err)
}

// 启动
if err := manager.Start(); err != nil {
    log.Fatal(err)
}

// 停止时
defer manager.Stop()
```


## 2. 插件导入方式

### 2.1 自动决策导入（推荐）

系统会根据插件特征自动决定运行时：

```go
// 自动分析并决策
decision, err := manager.ImportPlugin("/path/to/plugin/discord")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("插件 %s 将运行在 %s 模式 (置信度: %.2f)\n",
    decision.PluginID, decision.Decision, decision.Confidence)
fmt.Printf("决策原因: %v\n", decision.Reasons)
// 输出示例:
// 插件 discord 将运行在 node_shared 模式 (置信度: 0.70)
// 决策原因: ["Low-frequency plugin, shared process is sufficient"]
```

### 2.2 用户指定运行时

```go
// 用户建议运行时（非强制）
decision, err := manager.ImportPluginWithPreference(
    "/path/to/plugin/experimental",
    hybrid.PluginTypeNodeIsolated,  // 建议独立进程
    false,                          // 不强制
)

// 用户强制指定运行时
decision, err := manager.ImportPluginWithPreference(
    "/path/to/plugin/critical",
    hybrid.PluginTypeGo,  // 强制使用 Go 原生
    true,                 // 强制
)
```

### 2.3 获取决策报告

```go
report, err := manager.GetDecisionReport("/path/to/plugin")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("决策: %s\n", report.Decision)
fmt.Printf("置信度: %.2f\n", report.Confidence)
fmt.Printf("建议: %s\n", report.Suggestion)
```


## 3. 手动注册插件

### 3.1 注册 Go 原生插件

```go
// 创建 Go 插件实例
plugin := &MyGoPlugin{
    BaseGoPlugin: hybrid.BaseGoPlugin{
        Metadata: hybrid.PluginMetadata{
            ID:       "my-go-plugin",
            Name:     "My Go Plugin",
            Version:  "1.0.0",
            Type:     hybrid.PluginTypeGo,
            Channels: []string{"custom"},
        },
    },
}

// 注册
if err := manager.RegisterGoPlugin(plugin); err != nil {
    log.Fatal(err)
}

// 启用
if err := manager.EnablePlugin("my-go-plugin"); err != nil {
    log.Fatal(err)
}
```

### 3.2 注册 Node.js 共享插件

```go
metadata := hybrid.PluginMetadata{
    ID:       "discord",
    Name:     "Discord Bot",
    Version:  "1.0.0",
    Type:     hybrid.PluginTypeNodeShared,
    Channels: []string{"discord"},
    Config: map[string]interface{}{
        "token": "your-bot-token",
    },
}

if err := manager.RegisterNodeSharedPlugin(metadata); err != nil {
    log.Fatal(err)
}

// 加载到共享宿主
if err := manager.EnablePlugin("discord"); err != nil {
    log.Fatal(err)
}
```

### 3.3 注册 Node.js 独立插件

```go
metadata := hybrid.PluginMetadata{
    ID:       "experimental-ai",
    Name:     "Experimental AI",
    Version:  "0.1.0",
    Type:     hybrid.PluginTypeNodeIsolated,
    Channels: []string{"ai"},
    Description: "Experimental AI plugin (alpha)",
}

if err := manager.RegisterNodeIsolatedPlugin(metadata); err != nil {
    log.Fatal(err)
}

// 启动独立进程
if err := manager.EnablePlugin("experimental-ai"); err != nil {
    log.Fatal(err)
}
```


## 4. 执行插件

### 4.1 直接执行指定插件

```go
request := hybrid.NewPluginRequest("send_message", "discord", map[string]interface{}{
    "channel_id": "123456789",
    "content":    "Hello from hybrid system!",
})

response, err := manager.Execute(ctx, "discord", request)
if err != nil {
    log.Fatal(err)
}

if response.Success {
    fmt.Printf("消息已发送: %v\n", response.Data)
} else {
    fmt.Printf("发送失败: %s\n", response.Error)
}
```

### 4.2 按渠道路由执行

```go
// 系统会自动选择最合适的插件处理该渠道
request := hybrid.NewPluginRequest("receive", "discord", map[string]interface{}{
    "event": "message_create",
})

response, err := manager.RouteByChannel(ctx, "discord", request)
if err != nil {
    log.Fatal(err)
}
```


## 5. 健康检查与故障转移

### 5.1 查看插件健康状态

```go
// 获取单个插件健康状态
health := manager.GetPluginHealth("discord")
if health != nil {
    fmt.Printf("状态: %s\n", health.CurrentStatus)
    fmt.Printf("连续健康检查: %d\n", health.ConsecutiveHealthy)
    fmt.Printf("连续失败: %d\n", health.ConsecutiveUnhealthy)
    fmt.Printf("总检查次数: %d\n", health.TotalChecks)
}

// 获取所有插件健康状态
allHealth := manager.GetAllPluginHealth()
for pluginID, health := range allHealth {
    fmt.Printf("%s: %s\n", pluginID, health.CurrentStatus)
}
```

### 5.2 设置故障转移策略

```go
// 为插件设置故障转移策略
manager.SetPluginFailoverStrategy("discord", hybrid.FailoverStrategyRestart)
manager.SetPluginFailoverStrategy("experimental-ai", hybrid.FailoverStrategyIsolate)
manager.SetPluginFailoverStrategy("unstable-plugin", hybrid.FailoverStrategyCircuitBreak)

// 可用策略:
// - FailoverStrategyRestart:      重启插件
// - FailoverStrategyIsolate:      隔离到独立进程（共享→独立）
// - FailoverStrategyFallback:     切换到备用插件
// - FailoverStrategyCircuitBreak: 熔断，暂停服务5分钟后尝试恢复
```

### 5.3 健康检查器配置

```go
// 获取健康检查器进行高级配置
checker := manager.GetHealthChecker()

// 设置特定插件的故障转移策略
checker.SetFailoverStrategy("my-plugin", hybrid.FailoverStrategyIsolate)

// 获取健康历史
history := checker.GetHealthHistory("discord")
for _, result := range history {
    fmt.Printf("%s: %s (响应: %dms)\n",
        time.Unix(result.CheckedAt, 0),
        result.Status,
        result.ResponseTime)
}
```


## 6. 决策规则说明

决策引擎使用以下规则（按优先级排序）：

| 优先级 | 规则 | 条件 | 决策 |
|--------|------|------|------|
| 100 | 用户强制指定 | `force=true` | 用户指定 |
| 90 | Go 语言 | 检测到 `.go` 文件 | GoNative |
| 85 | 实验性插件 | `stability=experimental` | NodeIsolated |
| 80 | 高频+稳定 | `frequency=high && stability=stable` | GoNative |
| 75 | 崩溃历史 | `crash_history > 2` | NodeIsolated |
| 70 | 原生依赖 | 依赖 `sqlite3`, `bcrypt` 等 | NodeIsolated |
| 65 | 高频+不稳定 | `frequency=high && stability!=stable` | NodeShared |
| 60 | 低频使用 | `frequency=low` | NodeShared |
| 0 | 默认 | 其他情况 | NodeShared |


## 7. 配置文件示例

### 7.1 hybrid-config.json

```json
{
  "plugins": {
    "go": [
      {
        "id": "telegram-go",
        "name": "Telegram Go",
        "version": "1.0.0",
        "type": "go",
        "channels": ["telegram"]
      }
    ],
    "node_shared": [
      {
        "id": "discord",
        "name": "Discord Bot",
        "version": "1.0.0",
        "type": "node_shared",
        "channels": ["discord"],
        "config": {
          "token": "${DISCORD_TOKEN}"
        }
      }
    ],
    "node_isolated": [
      {
        "id": "experimental-ai",
        "name": "Experimental AI",
        "version": "0.1.0",
        "type": "node_isolated",
        "channels": ["ai"],
        "description": "Experimental AI plugin (alpha)"
      }
    ]
  }
}
```


## 8. 完整工作流示例

```go
package main

import (
    "context"
    "log"
    "time"

    "github.com/openclaw/mobot/internal/infrastructure"
    "github.com/openclaw/mobot/internal/plugins/hybrid"
)

func main() {
    // 1. 初始化日志
    logger := infrastructure.NewLogger()

    // 2. 创建混合插件管理器
    manager := hybrid.NewHybridManager(
        "./plugins",
        "node",
        nil,  // MQTT 客户端（可选）
        logger,
    )

    // 3. 初始化
    if err := manager.Init(); err != nil {
        log.Fatal(err)
    }

    // 4. 自动发现并导入插件
    pluginDirs := []string{"./plugins/discord", "./plugins/experimental"}
    for _, dir := range pluginDirs {
        decision, err := manager.ImportPlugin(dir)
        if err != nil {
            logger.Warn("Failed to import %s: %v", dir, err)
            continue
        }

        // 根据决策设置故障转移策略
        switch decision.Decision {
        case hybrid.PluginTypeNodeShared:
            manager.SetPluginFailoverStrategy(decision.PluginID, hybrid.FailoverStrategyIsolate)
        case hybrid.PluginTypeNodeIsolated:
            manager.SetPluginFailoverStrategy(decision.PluginID, hybrid.FailoverStrategyRestart)
        }
    }

    // 5. 启动管理器（启动健康检查）
    if err := manager.Start(); err != nil {
        log.Fatal(err)
    }
    defer manager.Stop()

    // 6. 启用插件
    for _, plugin := range manager.ListPlugins() {
        if err := manager.EnablePlugin(plugin.ID); err != nil {
            logger.Warn("Failed to enable %s: %v", plugin.ID, err)
        }
    }

    // 7. 执行插件
    ctx := context.Background()
    request := hybrid.NewPluginRequest("send_message", "discord", map[string]interface{}{
        "content": "Hello from hybrid system!",
    })

    response, err := manager.Execute(ctx, "discord", request)
    if err != nil {
        log.Fatal(err)
    }

    logger.Info("Response: %v", response.Data)

    // 8. 监控健康状态
    ticker := time.NewTicker(30 * time.Second)
    for range ticker.C {
        health := manager.GetAllPluginHealth()
        for id, h := range health {
            if h.CurrentStatus == hybrid.HealthStatusUnhealthy {
                logger.Warn("Plugin %s is unhealthy!", id)
            }
        }
    }
}
```


## 9. 故障转移行为

当插件被检测为不健康时，根据策略执行不同操作：

1. **Restart 策略**:
   - 停止插件 → 等待2秒 → 重新启动
   - 适用于：Go插件、独立Node插件

2. **Isolate 策略**:
   - 从共享宿主卸载 → 注册为独立插件 → 启动独立进程
   - 适用于：共享Node插件故障，需要隔离

3. **Fallback 策略**:
   - 查找同渠道的其他插件 → 将请求路由到备用插件
   - 适用于：有多个同类型插件时

4. **CircuitBreak 策略**:
   - 停止插件 → 标记为熔断 → 5分钟后尝试重启
   - 适用于：频繁故障的不稳定插件


## 10. 性能对比

| 运行时类型 | 启动时间 | 内存占用 | 执行延迟 | 适用场景 |
|------------|----------|----------|----------|----------|
| GoNative | ~10ms | ~5MB | <1ms | 高频核心功能 |
| NodeShared | ~500ms | ~50MB | 5-20ms | 稳定低频插件 |
| NodeIsolated | ~1s | ~80MB | 10-30ms | 实验性/不稳定插件 |


## 11. 共享 Node Modules 管理

### 11.1 自动收集并安装依赖

```go
// 获取共享宿主
sharedHost := manager.nodeSharedHost

// 同步所有插件的依赖到共享 node_modules
for _, plugin := range manager.ListPlugins() {
    if plugin.Type == hybrid.PluginTypeNodeShared {
        pluginPath := filepath.Join("./plugins", plugin.ID)
        if err := sharedHost.SyncPluginDependencies(pluginPath); err != nil {
            logger.Warn("Failed to sync deps for %s: %v", plugin.ID, err)
        }
    }
}

// 列出已安装的共享依赖
deps, err := sharedHost.ListSharedDependencies()
if err != nil {
    log.Fatal(err)
}

fmt.Println("Shared dependencies:")
for _, dep := range deps {
    fmt.Printf("  - %s\n", dep)
}
// 输出:
// Shared dependencies:
//   - axios@1.2.0
//   - lodash@4.17.21
//   - mqtt@5.0.3
//   - ws@8.0.0
```

### 11.2 手动管理共享依赖

```go
// 创建共享模块管理器
modulesMgr := hybrid.NewSharedModulesManager(
    "./plugins",
    "node",
    logger,
)

// 初始化共享目录
if err := modulesMgr.InitSharedModules(); err != nil {
    log.Fatal(err)
}

// 收集所有插件的依赖
allDeps, err := modulesMgr.CollectDependencies()
if err != nil {
    log.Fatal(err)
}

fmt.Println("Collected dependencies:")
for name, version := range allDeps {
    fmt.Printf("  %s@%s\n", name, version)
}

// 安装所有依赖到共享目录
if err := modulesMgr.InstallDependencies(); err != nil {
    log.Fatal(err)
}

// 添加单个依赖
if err := modulesMgr.AddDependency("axios", "1.2.0"); err != nil {
    log.Fatal(err)
}

// 检查依赖是否已安装
if modulesMgr.HasDependency("axios") {
    path := modulesMgr.GetDependencyPath("axios")
    fmt.Printf("axios installed at: %s\n", path)
}
```

### 11.3 插件代码中使用共享依赖

```javascript
// plugins/discord/index.js
class DiscordPlugin {
  async init(context) {
    // 方式1: 使用全局 require（自动从共享目录加载）
    this.axios = require('axios');
    this.mqtt = require('mqtt');
    
    // 方式2: 使用 context.require（明确从共享目录加载）
    this.lodash = context.require('lodash');
    
    this.mqtt = context.mqtt;
    this.metadata = context.metadata;
  }
  
  async execute(request) {
    // 使用共享的 axios 发送请求
    const response = await this.axios.get('https://api.discord.com');
    return response.data;
  }
}

module.exports = DiscordPlugin;
```

### 11.4 目录结构

```
plugins/
├── node_modules/              # 共享依赖目录
│   ├── mqtt/
│   ├── axios/
│   ├── lodash/
│   └── ...
├── package.json               # 共享依赖清单
├── plugin-host.js             # 宿主脚本
│
├── discord/                   # 插件 A（共享进程）
│   ├── index.js
│   └── package.json          # 声明依赖，但不安装
│
├── telegram/                  # 插件 B（共享进程）
│   ├── index.js
│   └── package.json
│
└── experimental/              # 插件 C（独立进程）
    ├── index.js
    ├── package.json
    └── node_modules/         # 独立进程有自己的依赖
```

*/
