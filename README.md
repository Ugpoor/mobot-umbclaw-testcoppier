# 魔博：mobot

魔博：这是一个试图复现openclaw主要功能的总线结构项目。我认为openclaw采用gateway架构在大多数Agent使用场景下是过重的安排，为满足更广泛的AI agent需求，我希望实现一个真正符合生成式AI核心特点的生成式系统。在本实验项目中，除了图形界面以外，实现了基本的openclaw的功能，特别是实现agent与其工具自动调用的功能上我进行了初步测试，功能基本正常。作为后续正式项目的参考，在项目实践过程中，我深度学习并理解了openclaw的核心agent功能（skills、memory-session、agents、sandbox、workspace、channel、CLI），这为后续独立采用总线架构重写claw提供了基础，感谢openClaw这个划时代作品。

魔博：mobot 是一个基于UMB架构的openclaw复现。它是基于 Go 语言的混合插件架构 AI 助手系统，完全继承 OpenClaw 的核心设计理念，但核心架构抛弃了gateway网关模式，而是采用更紧凑简洁的总线UMB模式，我希望它足以应付目前大多数专有需求。这里致敬 OpenClaw ，是因为它，才有了这个尝试。

> **🌐 Language | 语言**: [English](README_en.md) | 中文

## 核心特性

| 特性 | 说明 |
|------|------|
| **总线架构** | 采用 UMB (Unified Message Bus) 架构，轻量紧凑 |
| **Agent 系统** | 支持多个 Agent 的创建、启动、停止和状态管理 |
| **工具自动调用** | LLM Agent 可自动调用工具（天气、代码执行等） |
| **Session 管理** | 完整的会话生命周期管理 + 消息历史 |
| **Memory 系统** | 基于 chromem-go 的向量数据库支持 |
| **多语言支持** | 国际化框架支持（中文、English） |

## 命令行使用指南

### 查看帮助信息

```bash
# 查看所有可用命令
./umbclaw --help

# 查看特定命令的详细帮助
./umbclaw chat --help
./umbclaw agents --help
./umbclaw sessions --help
```

### Agent 管理

Agent（智能体）是 mobot 的核心组件，负责处理用户请求和执行任务。

#### 查看 Agent 列表

```bash
# 列出所有 Agent
./umbclaw agents list
```

#### 创建 Agent

```bash
# 创建新 Agent
./umbclaw agents create --name "my-agent" --description "我的智能助手"
```

#### 启动/停止 Agent

```bash
# 启动指定 Agent（会将其设为 active）
./umbclaw agents start <agent-id>

# 停止运行中的 Agent
./umbclaw agents stop <agent-id>
```

#### 更新/删除 Agent

```bash
# 更新 Agent 配置
./umbclaw agents update <agent-id> --name "new-name"

# 删除 Agent
./umbclaw agents delete <agent-id>
```

### 与 Agent 对话

mobot 提供交互式聊天界面。

#### 启动聊天

```bash
# 启动交互式对话（自动使用 active agent）
./umbclaw chat

# 指定 Agent 进行对话
./umbclaw chat --agent <agent-id>
```

**交互示例：**

```
$ ./umbclaw chat
🦹 魔博 🦹

当前智能体: agent-xxx (我的助手)
工作空间: workspace/agent-xxx
=== 与智能体聊天 ===
输入'exit'或'quit'结束对话，输入'tools'查看可用工具

> 你好
我是魔博，你的智能助手。有什么我可以帮你的吗？

> 今天苏州天气如何
🤔 正在思考...

============================================================
🛠️  工具调用过程:
============================================================

📦 工具 #1: weather
   参数: {"city":"苏州"}
   结果: 🌤️ 苏州 天气情况：
温度：20°C
天气：小雨
湿度：88%
风速：13 km/h

============================================================

💬 回答:
今天苏州的天气情况是：气温20°C，天气为小雨，湿度为88%，风速为13 km/h。

> exit
正在结束对话...
```

### Session 管理

Session（会话）是用户与 Agent 交互的基本单元。

```bash
# 查看所有会话
./umbclaw sessions list

# 查看会话详情
./umbclaw sessions view <session-id>

# 编辑会话
./umbclaw sessions edit <session-id>

# 删除会话
./umbclaw sessions delete <session-id>
```

### Skills 管理

Skill（技能）是 Agent 可以调用的工具和能力。

```bash
# 列出所有可用技能
./umbclaw skills list

# 运行技能
./umbclaw skills run <skill-name>

# 搜索技能
./umbclaw skills search <keyword>
```

### Secrets 管理

密钥管理命令：

```bash
# 列出所有密钥
./umbclaw secrets list

# 添加密钥
./umbclaw secrets add <name> <value>
```

### 配置管理

```bash
# 查看所有配置
./umbclaw config list

# 设置配置项
./umbclaw config set <key> <value>

# 获取配置项
./umbclaw config get <key>
```

### 语言设置

```bash
# 设置语言
./umbclaw language set zh  # 设置为中文
./umbclaw language set en  # 设置为English

# 查看当前语言
./umbclaw language get

# 列出支持的语言
./umbclaw language list
```

### Tasks 任务管理

```bash
# 列出所有任务
./umbclaw tasks list

# 添加任务
./umbclaw tasks add --name "my-task" --type "cron" --schedule "0 * * * *"

# 获取任务详情
./umbclaw tasks get <task-id>

# 更新任务
./umbclaw tasks update <task-id> --schedule "0 9 * * *"

# 删除任务
./umbclaw tasks delete <task-id>

# 运行任务
./umbclaw tasks run <task-id>

# 取消任务
./umbclaw tasks cancel <task-id>
```

### Flows 工作流管理

```bash
# 列出所有工作流
./umbclaw flows list

# 创建工作流
./umbclaw flows create --goal "完成某个目标"

# 获取工作流详情
./umbclaw flows get <flow-id>

# 删除工作流
./umbclaw flows delete <flow-id>

# 在工作流中运行任务
./umbclaw flows run-task --flow-id <id> --label "step1" --task "task-name"

# 设置工作流等待
./umbclaw flows wait <flow-id>

# 恢复工作流
./umbclaw flows resume <flow-id>

# 结束工作流
./umbclaw flows finish <flow-id>

# 取消工作流
./umbclaw flows cancel <flow-id>
```

### Gateway 管理

```bash
# 启动 Gateway
./umbclaw gateway start

# 停止 Gateway
./umbclaw gateway stop

# 重启 Gateway
./umbclaw gateway restart

# 查看 Gateway 状态
./umbclaw gateway status

# 配置 Gateway
./umbclaw gateway config
```

### ACP (Agent Communication Protocol) 管理

```bash
# 创建 ACP
./umbclaw acp create <name>

# 删除 ACP
./umbclaw acp delete <name>

# 列出 ACP
./umbclaw acp list

# 测试 ACP
./umbclaw acp test <name>
```

### MCP (Model Context Protocol) 管理

```bash
# 添加 MCP 服务器
./umbclaw mcp add <server-config>

# 移除 MCP 服务器
./umbclaw mcp remove <server-id>

# 列出 MCP 服务器
./umbclaw mcp list

# 列出 MCP 客户端
./umbclaw mcp clients
```

### Models 模型管理

```bash
# 列出所有模型
./umbclaw models list

# 添加模型
./umbclaw models add --provider openai --model gpt-4 --api-key <key>

# 删除模型
./umbclaw models delete <model-id>
```

### Vector 向量管理

```bash
# 添加向量
./umbclaw vector add --key <key> --value <value>

# 搜索向量
./umbclaw vector search <query>

# 删除向量
./umbclaw vector delete <key>
```

### Memory 记忆管理

```bash
# 添加记忆
./umbclaw memory add <content>

# 删除记忆
./umbclaw memory delete <memory-id>

# 清空记忆
./umbclaw memory clear
```

### Plugins 插件管理

```bash
# 列出所有已安装插件
./umbclaw plugin list

# 安装插件
./umbclaw plugin install <plugin-path>

# 卸载插件
./umbclaw plugin uninstall <plugin-id>
```

### Hooks 钩子管理

```bash
# 列出所有钩子
./umbclaw hooks list

# 添加钩子
./umbclaw hooks add <hook-config>

# 启用钩子
./umbclaw hooks enable <hook-id>

# 禁用钩子
./umbclaw hooks disable <hook-id>
```

### Channels 渠道管理

```bash
# 列出所有渠道
./umbclaw channels list

# 添加渠道
./umbclaw channels add <channel-config>

# 删除渠道
./umbclaw channels delete <channel-id>

# 启用渠道
./umbclaw channels enable <channel-id>

# 禁用渠道
./umbclaw channels disable <channel-id>
```

### Heartbeat 心跳管理

```bash
# 启动心跳
./umbclaw heartbeat start

# 停止心跳
./umbclaw heartbeat stop

# 查看心跳状态
./umbclaw heartbeat status

# 手动运行心跳
./umbclaw heartbeat run

# 配置心跳
./umbclaw heartbeat config --enabled --every "1h"
```

### Tmux 会话管理

```bash
# 列出 tmux 会话
./umbclaw tmux list

# 创建 tmux 会话
./umbclaw tmux create <session-name>
```

### System 系统信息

```bash
# 查看系统信息
./umbclaw system info
```

### 其他命令

```bash
# 设置向导
./umbclaw setup

# 首次引导
./umbclaw onboard

# 配置向导
./umbclaw configure

# TUI 界面
./umbclaw tui dashboard  # 仪表盘
./umbclaw tui config     # 配置界面
./umbclaw tui skills     # 技能界面
```

## 快速开始

### 前置要求

- Go 1.24+
- SQLite3

### 安装

```bash
# 克隆项目
git clone https://github.com/openclaw/umbclaw
cd umbclaw

# 安装 Go 依赖
go mod tidy

# 构建项目
go build -o umbclaw ./cmd/umbclaw
```

### 运行

```bash
# 查看帮助
./umbclaw --help

# 启动交互式聊天
./umbclaw chat

# 列出 agents
./umbclaw agents list
```

## 目录结构

```
umbclaw/
├── cmd/                    # 命令行入口
├── internal/
│   ├── agent/             # Agent 核心
│   ├── application/        # 应用服务层
│   ├── cli/               # CLI 命令
│   ├── domain/            # 领域模型
│   ├── infrastructure/     # 基础设施
│   ├── memory/            # Memory 系统
│   ├── repository/        # 数据仓储层
│   ├── session/           # Session 系统
│   └── tools/            # 工具系统
├── i18n/                  # 国际化文件
├── config/                # 配置文件
├── data/                  # 数据目录
├── logs/                  # 日志目录
└── workspace/             # 工作空间目录
```

## 文档

- **[内存会话指南](MEMORY_SESSION_GUIDE.md)** - Memory & Session 系统使用指南

## 许可证

与 OpenClaw 保持一致。

## 致谢

感谢 OpenClaw 团队的开源贡献，mobot 继承了 OpenClaw 的核心架构设计。

---

**mobot - 基于总线架构的 AI 助手**
