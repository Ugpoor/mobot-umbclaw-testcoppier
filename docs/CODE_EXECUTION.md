# Mobot 代码执行机制

## 概述

Mobot 的代码执行机制参考了 OpenClaw 的设计理念，实现了基于工具调用（Tool Calling）模式的代码执行能力。用户可以在聊天过程中直接执行 Python、Bash 等代码。

## 架构设计

```
┌─────────────────────────────────────────────────────────┐
│                    聊天界面层                           │
│  - ChatCommand: 交互式聊天入口                          │
│  - 支持工具调用格式识别 (JSON格式)                      │
├─────────────────────────────────────────────────────────┤
│                    LLM 层                              │
│  - OpenAI API 调用                                     │
│  - 上下文管理                                          │
├─────────────────────────────────────────────────────────┤
│                    工具管理层                           │
│  - ToolExecutor: 工具执行接口                          │
│  - CodeExecutor: 代码执行实现                          │
├─────────────────────────────────────────────────────────┤
│                    执行引擎层                           │
│  - os/exec: 系统命令执行                                │
│  - 输出捕获                                            │
└─────────────────────────────────────────────────────────┘
```

## 核心组件

### 1. 工具定义接口

```go
// internal/tools/tool_calling.go
type ToolDefinition struct {
    Name        string                 // 工具名称
    Description string                 // 工具描述
    Parameters  map[string]interface{} // 参数定义
}

type ToolCallResult struct {
    ToolName string      // 工具名称
    Result   interface{} // 执行结果
    Error    string      // 错误信息
}

type ToolExecutor interface {
    Execute(toolName string, params map[string]interface{}) (ToolCallResult, error)
    ListTools() []ToolDefinition
}
```

### 2. 代码执行器

```go
// internal/tools/code_executor.go
type CodeExecutor struct {
    workingDir string        // 工作目录
    timeout    time.Duration // 超时时间
}
```

## 支持的工具

| 工具名称 | 描述 | 参数 |
|---------|------|------|
| `exec` | 执行系统命令 | `command` (string), `args` (array) |
| `python` | 执行 Python 代码 | `code` (string) |
| `bash` | 执行 Bash 命令 | `command` (string) |

## 使用方法

### 启动聊天

```bash
./mobot chat
```

### 查看工具列表

```bash
> tools

可用工具列表:
=============

工具: exec
描述: Execute a system command
参数:
  - command: string (required) - The command to execute
  - args: array - Arguments for the command

工具: python
描述: Execute Python code
参数:
  - code: string (required) - Python code to execute

工具: bash
描述: Execute bash command
参数:
  - command: string (required) - Bash command to execute
```

### 执行 Python 代码

```bash
> {"tool":"python","params":{"code":"print(1+2+3)"}}
正在执行工具调用...
执行结果:
6
```

### 执行 Bash 命令

```bash
> {"tool":"bash","params":{"command":"echo 'Hello World'"}}
正在执行工具调用...
执行结果:
Hello World
```

### 执行系统命令

```bash
> {"tool":"exec","params":{"command":"ls","args":["-la"]}}
正在执行工具调用...
执行结果:
total 200
drwxr-xr-x  20 user  staff   640 Apr 13 10:00 .
drwxr-xr-x   5 user  staff   160 Apr 12 14:30 ..
...
```

## 执行流程

```
用户输入 → 格式检测 → 工具调用 → 命令执行 → 结果返回
```

1. **格式检测**: 检查输入是否为 JSON 格式的工具调用
2. **工具解析**: 解析工具名称和参数
3. **权限检查**: 验证工具使用权限（预留）
4. **命令执行**: 调用相应的执行器执行代码
5. **结果返回**: 返回执行结果或错误信息

## 安全特性

- **工作目录限制**: 默认限制在当前目录
- **输出捕获**: 同时捕获 stdout 和 stderr
- **错误处理**: 完整的错误信息返回
- **超时控制**: 默认 30 秒超时

## 扩展机制

### 添加新工具

```go
func (c *CodeExecutor) Execute(toolName string, params map[string]interface{}) (ToolCallResult, error) {
    switch toolName {
    case "exec":
        return c.executeCommand(params)
    case "python":
        return c.executePython(params)
    case "bash":
        return c.executeBash(params)
    // 添加新工具
    case "javascript":
        return c.executeJavaScript(params)
    default:
        return ToolCallResult{}, fmt.Errorf("unknown tool: %s", toolName)
    }
}
```

### 更新工具列表

```go
func (c *CodeExecutor) ListTools() []ToolDefinition {
    return []ToolDefinition{
        // ... 现有工具 ...
        {
            Name:        "javascript",
            Description: "Execute JavaScript code",
            Parameters: map[string]interface{}{
                "code": "string (required) - JavaScript code to execute",
            },
        },
    }
}
```

## 与 OpenClaw 的对比

| 特性 | OpenClaw | Mobot |
|------|----------|-------|
| 工具调用格式 | XML/JSON | JSON |
| 沙箱隔离 | Docker 容器 | 进程隔离 |
| 策略系统 | 多层策略 | 预留 |
| 权限控制 | 复杂权限体系 | 预留 |
| 支持语言 | 多语言 | Python/Bash/Exec |

## 未来规划

1. **沙箱隔离**: 引入 Docker 容器隔离
2. **策略系统**: 实现多层工具策略
3. **权限控制**: 添加细粒度权限管理
4. **更多语言支持**: 添加 JavaScript、Go 等语言
5. **代码审查**: 添加代码安全审查机制