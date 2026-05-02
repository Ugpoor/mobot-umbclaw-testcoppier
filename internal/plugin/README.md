# mobot 插件系统 (Plugins)

mobot 的插件系统完全继承 OpenClaw 的架构设计，提供完整的插件管理、加载、激活和 MCP 支持功能。

## 目录

- [核心概念](#核心概念)
- [快速开始](#快速开始)
- [插件类型](#插件类型)
- [插件加载](#插件加载)
- [插件激活](#插件激活)
- [MCP 支持](#mcp-支持)
- [激活边界](#激活边界)
- [使用示例](#使用示例)

## 核心概念

### PluginID
插件标识符：
```go
plugin.PluginID("discord")
plugin.PluginID("telegram")
```

### 插件类型

| 类型 | 说明 |
|------|------|
| `channel` | 渠道插件（如 Discord、Slack） |
| `provider` | 提供者插件（如 LLM、语音） |
| `tool` | 工具插件（如文件操作、代码执行） |
| `skill` | 技能插件（如对话、问答） |
| `processor` | 处理器插件（如文本处理） |

### 插件状态

| 状态 | 说明 |
|------|------|
| `inactive` | 未激活 |
| `loading` | 加载中 |
| `active` | 活跃 |
| `error` | 错误 |
| `stopping` | 停止中 |

## 快速开始

```go
package main

import "github.com/mobot/internal/plugin"

func main() {
    // 创建插件加载器
    loader := plugin.NewLoader("/path/to/plugins", newLogger())

    // 加载所有插件
    if err := loader.LoadAll(); err != nil {
        log.Fatal(err)
    }

    // 激活插件
    if err := loader.Activate(plugin.PluginID("discord")); err != nil {
        log.Fatal(err)
    }

    // 列出所有插件
    plugins := loader.List(nil, nil)
    for _, p := range plugins {
        fmt.Printf("%s (%s) - %s\n", p.Name, p.ID, p.Status)
    }
}
```

## 插件类型

### PluginManifest
插件清单，定义插件的基本信息：

```go
type PluginManifest struct {
    ID            PluginID
    Name          string
    Description   string
    Version       string
    Author        string
    License       string
    Homepage      string
    Repository    string
    EnabledByDefault bool
    Kind          PluginKind
    Channels      []string
    Providers     []string
    Skills        []string
    ConfigSchema  PluginConfigSchema
    Contracts     *PluginContract
    UiHints       map[string]interface{}
    ChannelConfigs map[string]interface{}
    Dependencies  map[string]string
}
```

### Plugin
插件实例：

```go
type Plugin struct {
    ID            PluginID
    Name          string
    Description   string
    Version       string
    Author        string
    Path          string
    Config        map[string]interface{}
    Enabled       bool
    Status        PluginStatus
    Kind          PluginKind
    Manifest      *PluginManifest
    LoadedAt      time.Time
    ActivatedAt   time.Time
    LastError     string
    ErrorCount    int
    Dependencies  []PluginID
    Hooks         PluginHooks
    Tools         []PluginTool
    Providers     []PluginProvider
}
```

### PluginHooks
插件钩子：

```go
type PluginHooks struct {
    OnInitialize   func(config map[string]interface{}) error
    OnActivate     func() error
    OnDeactivate   func() error
    OnConfigChange func(config map[string]interface{}) error
    OnMessage      func(msg interface{}) error
}
```

## 插件加载

### 创建加载器

```go
loader := plugin.NewLoader("/path/to/plugins", logger)

// 设置事件处理器
loader.SetEventHandler(func(event plugin.PluginEvent) {
    fmt.Printf("[%s] %s: %s\n", event.Type, event.PluginID, event.Message)
})
```

### 加载插件

```go
// 加载所有插件
if err := loader.LoadAll(); err != nil {
    log.Fatal(err)
}

// 从路径加载单个插件
if err := loader.LoadFromPath("/path/to/plugin"); err != nil {
    log.Fatal(err)
}

// 从 Go 插件加载
plugin, err := loader.LoadFromGoPlugin("/path/to/plugin.so")
if err != nil {
    log.Fatal(err)
}
```

### 管理插件

```go
// 获取插件
p, err := loader.Get(plugin.PluginID("discord"))

// 激活插件
if err := loader.Activate(plugin.PluginID("discord")); err != nil {
    log.Fatal(err)
}

// 停用插件
if err := loader.Deactivate(plugin.PluginID("discord")); err != nil {
    log.Fatal(err)
}

// 启用/禁用插件
if err := loader.Enable(plugin.PluginID("discord")); err != nil {
    log.Fatal(err)
}
if err := loader.Disable(plugin.PluginID("discord")); err != nil {
    log.Fatal(err)
}

// 更新配置
newConfig := map[string]interface{}{
    "token": "your-token",
    "prefix": "!",
}
if err := loader.UpdateConfig(plugin.PluginID("discord"), newConfig); err != nil {
    log.Fatal(err)
}
```

### 插件查询

```go
// 按类型获取
channelPlugins := loader.GetByKind(plugin.PluginKindChannel)

// 按渠道获取
discordPlugins := loader.GetByChannel("discord")

// 获取活跃插件
activePlugins := loader.GetActive()

// 带过滤器查询
filter := &plugin.PluginFilter{
    Kind:    plugin.PluginKindTool,
    Enabled: &true,
}
sort := &plugin.PluginSortOptions{
    Field:     plugin.PluginSortName,
    Ascending: true,
}
plugins := loader.List(filter, sort)
```

## 插件激活

### 激活边界

| 边界类型 | 说明 | 隔离级别 |
|---------|------|--------|
| `direct` | 直接激活（进程内） | 无隔离 |
| `process` | 进程隔离 | 中等 |
| `container` | 容器隔离 | 高 |

### 激活管理器

```go
config := &plugin.PluginSandboxConfig{
    Type:        "process",
    Timeout:     60 * time.Second,
    MemoryLimit: 1024 * 1024 * 1024, // 1GB
}

am := plugin.NewActivationManager(config)

// 激活插件
ctx := context.Background()
err := am.ActivatePlugin(plugin, plugin.BoundaryTypeProcess, ctx)

// 停用插件
err := am.DeactivatePlugin(plugin.ID)

// 健康检查
statuses := am.CheckHealth()

// 列出边界
boundaries := am.ListBoundaries()
```

## MCP 支持

### MCP 服务器配置

```go
configs := []plugin.MCPServerConfig{
    {
        ID:          "python-mcp",
        Name:        "Python MCP",
        Transport:   plugin.MCPTransportHTTP,
        URL:         "http://localhost:8000",
        Headers:     map[string]string{"Authorization": "Bearer token"},
        Enabled:     true,
        Timeout:     30 * time.Second,
    },
    {
        ID:          "stdio-mcp",
        Name:        "Stdio MCP",
        Transport:   plugin.MCPTransportStdio,
        Command:     "python",
        Args:        []string{"-m", "mcp.server"},
        Env:         []string{"PYTHONPATH=/path/to/mcp"},
        Enabled:     true,
        Timeout:     30 * time.Second,
    },
}
```

### MCP 客户端

```go
// 创建 MCP 客户端
client := plugin.NewMCPClient(plugin.PluginID("my-plugin"))

// 添加服务器
for _, config := range configs {
    if err := client.AddServer(&config); err != nil {
        log.Fatal(err)
    }
}

// 初始化
if err := client.Initialize(); err != nil {
    log.Fatal(err)
}

// 列出工具
tools, err := client.ListToolsForServer("python-mcp")
if err != nil {
    log.Fatal(err)
}

// 调用工具
result, err := client.CallTool(
    "python-mcp",
    "code_execute",
    map[string]interface{}{
        "code": "print('Hello, MCP!')",
        "language": "python",
    },
)
if err != nil {
    log.Fatal(err)
}

// 关闭
if err := client.Shutdown(); err != nil {
    log.Fatal(err)
}
```

### MCP 管理器

```go
// 创建 MCP 管理器
manager := plugin.NewMCPManager()

// 为插件创建客户端
client := manager.CreateClient(plugin.PluginID("my-plugin"))

// 列出所有工具
allTools, serverMap, err := manager.ListAllTools()
if err != nil {
    log.Fatal(err)
}

// 移除客户端
if err := manager.RemoveClient(plugin.PluginID("my-plugin")); err != nil {
    log.Fatal(err)
}
```

## 激活边界

### 进程隔离

```go
// 创建进程隔离边界
config := &plugin.PluginSandboxConfig{
    Type:        "process",
    Timeout:     60 * time.Second,
    MemoryLimit: 1024 * 1024 * 1024,
}

boundary := plugin.NewProcessActivationBoundary(config)

// 激活插件
ctx := context.Background()
err := boundary.Activate(plugin, ctx)

// 健康检查
status, err := boundary.HealthCheck()

// 停用
if err := boundary.Deactivate(); err != nil {
    log.Fatal(err)
}
```

### 容器隔离

```go
// 创建容器隔离边界
config := &plugin.PluginSandboxConfig{
    Type:        "container",
    Timeout:     60 * time.Second,
    MemoryLimit: 2048 * 1024 * 1024,
}

boundary := plugin.NewContainerActivationBoundary(config)

// 激活插件
ctx := context.Background()
err := boundary.Activate(plugin, ctx)

// 健康检查
status, err := boundary.HealthCheck()

// 停用
if err := boundary.Deactivate(); err != nil {
    log.Fatal(err)
}
```

### 直接激活

```go
// 创建直接激活边界
boundary := plugin.NewDirectActivationBoundary()

// 激活插件
ctx := context.Background()
err := boundary.Activate(plugin, ctx)

// 健康检查
status, err := boundary.HealthCheck()

// 停用
if err := boundary.Deactivate(); err != nil {
    log.Fatal(err)
}
```

## 插件健康和指标

### 健康状态

```go
// 获取插件健康状态
status := loader.GetHealthStatus(plugin.PluginID("discord"))
fmt.Printf("Plugin %s: healthy=%v, errorCount=%d\n", status.PluginID, status.Healthy, status.ErrorCount)

// 检查所有激活插件的健康
statuses := am.CheckHealth()
for _, status := range statuses {
    fmt.Printf("%s: %v\n", status.PluginID, status.Healthy)
}
```

### 插件指标

```go
// 获取插件指标
metrics := loader.GetMetrics(plugin.PluginID("discord"))
fmt.Printf("Uptime: %s, ErrorRate: %.2f\n", metrics.Uptime, metrics.ErrorRate)
```

## 插件事件

### 事件类型

| 事件 | 说明 |
|------|------|
| `loaded` | 插件加载 |
| `activated` | 插件激活 |
| `deactivated` | 插件停用 |
| `error` | 插件错误 |
| `config_change` | 配置变更 |
| `unloaded` | 插件卸载 |

### 事件处理

```go
// 设置事件处理器
loader.SetEventHandler(func(event plugin.PluginEvent) {
    switch event.Type {
    case plugin.PluginEventLoaded:
        fmt.Printf("Plugin %s loaded\n", event.PluginID)
    case plugin.PluginEventActivated:
        fmt.Printf("Plugin %s activated\n", event.PluginID)
    case plugin.PluginEventError:
        fmt.Printf("Plugin %s error: %s\n", event.PluginID, event.Error)
    }
})

// 获取事件历史
events := loader.GetEvents(plugin.PluginID("discord"), 10)
for _, event := range events {
    fmt.Printf("[%s] %s\n", event.Type, event.Message)
}
```

## 完整示例

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"
    "github.com/mobot/internal/plugin"
)

func main() {
    // 创建插件加载器
    loader := plugin.NewLoader("/plugins", &simpleLogger{})

    // 设置事件处理器
    loader.SetEventHandler(func(event plugin.PluginEvent) {
        fmt.Printf("[%s] %s: %s\n", event.Type, event.PluginID, event.Message)
    })

    // 加载所有插件
    if err := loader.LoadAll(); err != nil {
        log.Fatal(err)
    }

    // 激活 Discord 插件
    discordID := plugin.PluginID("discord")
    if err := loader.Activate(discordID); err != nil {
        log.Fatal(err)
    }

    // 获取插件
    discord, err := loader.Get(discordID)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Activated plugin: %s v%s\n", discord.Name, discord.Version)

    // 更新配置
    newConfig := map[string]interface{}{
        "token": "your-discord-token",
        "prefix": "!",
        "guilds": []string{"123456789"},
    }
    if err := loader.UpdateConfig(discordID, newConfig); err != nil {
        log.Fatal(err)
    }

    // 检查健康状态
    status := loader.GetHealthStatus(discordID)
    fmt.Printf("Plugin health: %v\n", status.Healthy)

    // 停用插件
    if err := loader.Deactivate(discordID); err != nil {
        log.Fatal(err)
    }

    fmt.Println("Plugin deactivated")
}

type simpleLogger struct{}

func (l *simpleLogger) Debug(msg string, args ...interface{}) {
    fmt.Printf("[DEBUG] %s\n", fmt.Sprintf(msg, args...))
}

func (l *simpleLogger) Info(msg string, args ...interface{}) {
    fmt.Printf("[INFO] %s\n", fmt.Sprintf(msg, args...))
}

func (l *simpleLogger) Warn(msg string, args ...interface{}) {
    fmt.Printf("[WARN] %s\n", fmt.Sprintf(msg, args...))
}

func (l *simpleLogger) Error(msg string, args ...interface{}) {
    fmt.Printf("[ERROR] %s\n", fmt.Sprintf(msg, args...))
}
```

## 与 OpenClaw 兼容性

| OpenClaw | mobot | 状态 |
|----------|---------|------|
| `plugin-sdk/` | `internal/plugin/` | ✅ 完整实现 |
| `registry.ts` | `loader.go` | ✅ 已实现 |
| `plugin-load.ts` | `loader.go` | ✅ 已实现 |
| `plugin-activation-boundary.ts` | `activation.go` | ✅ 已实现 |
| `mcp/*.ts` | `mcp.go` | ✅ 已实现 |

## 下一步

- 查看 [Channel 系统](../channel/) 了解渠道管理
- 查看 [Agent 系统](../agent/) 了解智能体管理
- 查看 [Session 系统](../session/) 了解会话管理
