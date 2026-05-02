# mobot 智能体系统 (Agents)

mobot 的智能体系统完全继承 OpenClaw 的架构设计，提供完整的智能体管理、配置、权限控制和沙箱隔离功能。

## 目录

- [核心概念](#核心概念)
- [快速开始](#快速开始)
- [类型定义](#类型定义)
- [Agent 管理器](#agent-管理器)
- [权限系统](#权限系统)
- [沙箱策略](#沙箱策略)
- [使用示例](#使用示例)

## 核心概念

### AgentID
每个智能体都有唯一的标识符：
```go
agent.AgentID("main")
agent.AgentID("codex")
```

默认智能体 ID 为 `main`。

### 三种运行时类型
- **Embedded**: 嵌入式运行时（默认）
- **ACP**: Python 插件运行时

### 五种思考级别
- `off` - 关闭
- `minimal` - 最低
- `low` - 低
- `medium` - 中（默认）
- `high` - 高
- `xhigh` - 极高
- `adaptive` - 自适应

### 五种权限类型
- `read_workspace` - 读取工作区
- `write_workspace` - 写入工作区
- `execute_tools` - 执行工具
- `spawn_subagent` - 生成子智能体
- `access_memory` - 访问记忆

## 快速开始

```go
package main

import "github.com/mobot/internal/agent"

func main() {
    // 创建智能体管理器
    am := agent.NewAgentManager(nil)

    // 创建智能体配置
    config := &agent.AgentConfig{
        Id:              "codex",
        IsDefault:       false,
        Name:            "CodeX",
        ThinkingDefault: agent.AgentThinkingHigh,
        Skills:          []string{"code", "git"},
    }

    // 添加智能体
    a, _ := am.AddAgent(config)

    // 获取默认智能体
    defaultAgent := am.GetDefaultAgent()
}
```

## 类型定义

### AgentConfig
智能体配置，包含所有智能体相关的设置：

```go
type AgentConfig struct {
    Id                 AgentID
    IsDefault          bool
    Name               string
    Workspace          string
    AgentDir           string
    Model              *AgentModelConfig
    ThinkingDefault    AgentThinkingLevel
    ReasoningDefault   AgentReasoningVisibility
    FastModeDefault    bool
    Skills             []string
    MemorySearch       *AgentMemorySearchConfig
    HumanDelay         *AgentHumanDelayConfig
    Heartbeat          *AgentHeartbeatConfig
    Identity           *AgentIdentityConfig
    GroupChat          *AgentGroupChatConfig
    Subagents          *AgentSubagentsConfig
    Sandbox            *AgentSandboxConfig
    Params             map[string]interface{}
    Tools              *AgentToolsConfig
    Runtime            *AgentRuntimeConfig
}
```

### AgentModelConfig
模型配置，支持主模型和备用模型：

```go
type AgentModelConfig struct {
    Primary   string    // "anthropic/claude-3-opus"
    Fallbacks []string  // ["openai/gpt-4", "anthropic/claude-3-sonnet"]
}
```

### AgentSandboxConfig
沙箱配置，提供安全隔离：

```go
type AgentSandboxConfig struct {
    Mode                  string                 // "off" | "non-main" | "all"
    Backend               string                 // "docker" | "ssh"
    WorkspaceAccess       string                 // "none" | "ro" | "rw"
    SessionToolsVisibility string                 // "spawned" | "all"
    Scope                 string                 // "session" | "agent" | "shared"
    Docker                map[string]interface{}
    SSH                   map[string]interface{}
}
```

## Agent 管理器

### 基本操作

```go
am := agent.NewAgentManager(config)

// 列出所有智能体
agents := am.ListAgents()

// 获取智能体
a, err := am.GetAgent("codex")

// 添加智能体
a, err := am.AddAgent(config)

// 更新智能体
a, err := am.UpdateAgent("codex", newConfig)

// 删除智能体（不能删除默认智能体）
err := am.DeleteAgent("codex")
```

### 默认智能体

```go
// 获取默认智能体
defaultAgent := am.GetDefaultAgent()

// 获取所有智能体 ID
ids := am.ListAgentIds()
```

### 状态管理

```go
// 设置智能体状态
err := am.SetAgentStatus("codex", "inactive")

// 更新最后活跃时间
err := am.UpdateLastActive("codex")
```

### 智能体作用域

```go
// 获取智能体作用域
scope := am.GetAgentScope("codex", "session-123")
fmt.Println(scope.Kind)           // "session"
fmt.Println(scope.WorkspaceAccess) // "rw"
```

### 模型配置解析

```go
// 获取智能体模型配置（带默认值回退）
model := am.GetAgentModel("codex")
if model != nil {
    fmt.Println(model.Primary)
}

// 获取思考级别（带默认值回退）
thinking := am.GetAgentThinkingLevel("codex")
```

### 绑定管理

```go
// 添加路由绑定
binding := &agent.AgentRouteBinding{
    Type:    agent.AgentBindingRoute,
    AgentId: "codex",
    Match: &agent.AgentBindingMatch{
        Channel: "discord",
        GuildId: "123456789",
    },
}
am.AddBinding(binding)

// 解析匹配的智能体
match := &agent.AgentBindingMatch{
    Channel: "discord",
    GuildId: "123456789",
}
agentId, found := am.ResolveAgentForMatch(match)
```

## 权限系统

### AgentScopeManager

```go
asm := agent.NewAgentScopeManager()

// 授予权限
scope := &agent.AgentScope{
    Kind:           agent.AgentScopeKindSession,
    AgentId:        "codex",
    SessionId:      "session-123",
    WorkspaceRoot:  "/workspace",
    WorkspaceAccess: "rw",
}
permissions := []agent.AgentPermission{
    agent.AgentPermissionReadWorkspace,
    agent.AgentPermissionExecuteTools,
}
asm.GrantPermissions("codex", permissions, scope, "admin")

// 检查权限
hasPerm := asm.HasPermission("codex", agent.AgentPermissionReadWorkspace)

// 获取权限
perm, exists := asm.GetPermissions("codex")

// 撤销权限
asm.RevokePermissions("codex")

// 列出所有权限
allPerms := asm.ListAllPermissions()
```

## 路径策略

```go
pp := agent.NewPathPolicy()

// 添加允许模式
pp.AddAllowedPattern("**/*.go")
pp.AddAllowedPattern("/workspace/src/**")

// 添加拒绝模式
pp.AddDeniedPattern("**/.env")
pp.AddDeniedPattern("/secrets/**")

// 添加只读模式
pp.AddReadOnlyPattern("**/package.json")

// 检查路径
allowed := pp.IsPathAllowed("/workspace/src/main.go")
readOnly := pp.IsPathReadOnly("/workspace/package.json")
```

## 工作区策略

```go
awp := agent.NewAgentWorkspacePolicy("codex", "/workspace")

// 添加路径策略
awp.PathPolicy.AddAllowedPattern("**/*.go")
awp.PathPolicy.AddDeniedPattern("**/.env")

// 解析路径
fullPath := awp.ResolvePath("src/main.go")

// 检查权限
canRead := awp.CanRead("src/main.go")
canWrite := awp.CanWrite("src/main.go")
canExecute := awp.CanExecute("scripts/build.sh")
```

## 子智能体策略

```go
asp := agent.NewAgentSubagentPolicy()

// 允许所有子智能体
asp.AllowAllAgents()

// 或允许特定子智能体
asp.AllowAgents = []agent.AgentID{"helper", "reviewer"}

// 要求明确的智能体 ID
asp.RequireAgentId = true

// 检查是否可以生成
canSpawn := asp.CanSpawnAgent("helper")
```

## 技能策略

```go
asp := agent.NewAgentSkillPolicy()

// 允许所有技能
asp.AllowAllSkills()

// 或使用白名单/黑名单
asp.AllowList = []string{"code", "git", "filesystem"}
asp.DenyList = []string{"secrets", "admin"}

// 检查技能
allowed := asp.IsSkillAllowed("code/read")
```

## 沙箱策略

```go
asp := agent.NewAgentSandboxPolicy()

// 配置沙箱
asp.Mode = "non-main"
asp.WorkspaceAccess = "ro"
asp.Scope = "session"

// 检查沙箱状态
enabled := asp.IsSandboxEnabled()
canWrite := asp.CanWriteWorkspace()

// 检查会话可见性
accessible := asp.IsSessionAccessible("target-session", "spawned-from")
```

## 完整配置示例

```go
config := &agent.AgentsConfig{
    Defaults: &agent.AgentDefaultsConfig{
        Model: &agent.AgentModelConfig{
            Primary: "anthropic/claude-3-opus",
            Fallbacks: []string{"openai/gpt-4"},
        },
        ThinkingDefault: agent.AgentThinkingMedium,
    },
    List: []*agent.AgentConfig{
        {
            Id:              "main",
            IsDefault:       true,
            Name:            "Main",
            ThinkingDefault: agent.AgentThinkingMedium,
            Skills:          []string{"*"},
            Sandbox: &agent.AgentSandboxConfig{
                Mode:            "off",
                WorkspaceAccess: "rw",
            },
        },
        {
            Id:              "codex",
            Name:            "CodeX",
            ThinkingDefault: agent.AgentThinkingHigh,
            Skills:          []string{"code", "git"},
            Sandbox: &agent.AgentSandboxConfig{
                Mode:            "non-main",
                WorkspaceAccess: "ro",
            },
            Subagents: &agent.AgentSubagentsConfig{
                AllowAgents: []string{"helper"},
            },
        },
    },
}

am := agent.NewAgentManager(config)
```

## 与 OpenClaw 兼容性

mobot 的 Agent 系统完全兼容 OpenClaw 的配置格式：

| OpenClaw | mobot | 状态 |
|----------|---------|------|
| `AgentConfig` | `agent.AgentConfig` | ✅ 完全兼容 |
| `agent-scope.ts` | `agent/scope.go` | ✅ 已实现 |
| `agent-paths.ts` | 集成在配置中 | ✅ 已实现 |
| `subagent-registry.ts` | `AgentSubagentsConfig` | ✅ 已实现 |

## 下一步

- 查看 [UMB 总线](../umb/) 了解智能体间通信
- 查看 [Cron 系统](../cron/) 了解任务调度
- 查看 [会话系统](../session/) 了解会话管理
