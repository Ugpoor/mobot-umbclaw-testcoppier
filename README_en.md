# Mobot: mobot

Mobot: This is a bus-architecture project that attempts to reproduce OpenClaw's main features. I believe that OpenClaw's gateway architecture is overly heavyweight for most Agent use cases. To meet the wider needs of AI agents, I want to implement a generative system that truly conforms to the core characteristics of generative AI. In this experimental project, besides the graphical interface, I have implemented the basic functions of OpenClaw. Especially in realizing the automatic tool calling function between agents and their tools, I have conducted preliminary tests and the functions are basically normal. As a reference for subsequent formal projects, during the project practice, I deeply studied and understood OpenClaw's core agent functions (skills, memory-session, agents, sandbox, workspace, channel, CLI), which provided the foundation for subsequent rewriting of Claw using a bus architecture independently. Thanks to OpenClaw, this era-defining work.

Mobot: mobot is an OpenClaw reproduction based on the UMB architecture. It is a Go-based hybrid plugin architecture AI assistant system that completely inherits OpenClaw's core design philosophy, but abandons the gateway pattern in favor of a more compact and streamlined UMB (Unified Message Bus) architecture. I hope it will be sufficient to handle most current proprietary needs. I pay tribute to OpenClaw here because it is because of it that this attempt exists.

> **🌐 Language | 语言**: [English](README_en.md) | [中文](README.md)

## Core Features

| Feature | Description |
|---------|-------------|
| **Bus Architecture** | UMB (Unified Message Bus) architecture, lightweight and compact |
| **Agent System** | Support for creating, starting, stopping, and status management of multiple Agents |
| **Automatic Tool Calling** | LLM Agent can automatically call tools (weather, code execution, etc.) |
| **Session Management** | Complete session lifecycle management + message history |
| **Memory System** | Vector database support based on chromem-go |
| **Multi-language Support** | Internationalization framework (Chinese, English) |

## Command Line Guide

### View Help Information

```bash
# View all available commands
./umbclaw --help

# View detailed help for specific commands
./umbclaw chat --help
./umbclaw agents --help
./umbclaw sessions --help
```

### Agent Management

Agent is the core component of mobot, responsible for handling user requests and executing tasks.

#### List Agents

```bash
# List all Agents
./umbclaw agents list
```

#### Create Agent

```bash
# Create a new Agent
./umbclaw agents create --name "my-agent" --description "My AI assistant"
```

#### Start/Stop Agent

```bash
# Start a specified Agent (will set it as active)
./umbclaw agents start <agent-id>

# Stop a running Agent
./umbclaw agents stop <agent-id>
```

#### Update/Delete Agent

```bash
# Update Agent configuration
./umbclaw agents update <agent-id> --name "new-name"

# Delete Agent
./umbclaw agents delete <agent-id>
```

### Chat with Agent

Mobot provides an interactive chat interface.

#### Start Chat

```bash
# Start interactive chat (automatically uses active agent)
./umbclaw chat

# Chat with a specified Agent
./umbclaw chat --agent <agent-id>
```

**Interactive Example:**

```
$ ./umbclaw chat
🦹 魔博 🦹

Current Agent: agent-xxx (My Assistant)
Workspace: workspace/agent-xxx
=== Chat with Agent ===
Enter 'exit' or 'quit' to end the conversation, enter 'tools' to view available tools

> Hello
I am Mobot, your AI assistant. How can I help you?

> What's the weather in Suzhou today?
🤔 Thinking...

============================================================
🛠️  Tool Call Process:
============================================================

📦 Tool #1: weather
   Arguments: {"city":"Suzhou"}
   Result: 🌤️ Suzhou Weather:
Temperature: 20°C
Weather: Light rain
Humidity: 88%
Wind Speed: 13 km/h

============================================================

💬 Answer:
Today's weather in Suzhou: Temperature 20°C, light rain, humidity 88%, wind speed 13 km/h.

> exit
Ending conversation...
```

### Session Management

Session is the basic unit of interaction between users and Agents.

```bash
# List all sessions
./umbclaw sessions list

# View session details
./umbclaw sessions view <session-id>

# Edit session
./umbclaw sessions edit <session-id>

# Delete session
./umbclaw sessions delete <session-id>
```

### Skills Management

Skill is a tool and capability that an Agent can call.

```bash
# List all available skills
./umbclaw skills list

# Run a skill
./umbclaw skills run <skill-name>

# Search skills
./umbclaw skills search <keyword>
```

### Secrets Management

Secret management commands:

```bash
# List all secrets
./umbclaw secrets list

# Add a secret
./umbclaw secrets add <name> <value>
```

### Configuration Management

```bash
# View all configurations
./umbclaw config list

# Set a configuration item
./umbclaw config set <key> <value>

# Get a configuration item
./umbclaw config get <key>
```

### Language Settings

```bash
# Set language
./umbclaw language set zh  # Set to Chinese
./umbclaw language set en  # Set to English

# View current language
./umbclaw language get

# List supported languages
./umbclaw language list
```

### Tasks Management

```bash
# List all tasks
./umbclaw tasks list

# Add a task
./umbclaw tasks add --name "my-task" --type "cron" --schedule "0 * * * *"

# Get task details
./umbclaw tasks get <task-id>

# Update task
./umbclaw tasks update <task-id> --schedule "0 9 * * *"

# Delete task
./umbclaw tasks delete <task-id>

# Run task
./umbclaw tasks run <task-id>

# Cancel task
./umbclaw tasks cancel <task-id>
```

### Flows Management

```bash
# List all flows
./umbclaw flows list

# Create a flow
./umbclaw flows create --goal "Complete some goal"

# Get flow details
./umbclaw flows get <flow-id>

# Delete flow
./umbclaw flows delete <flow-id>

# Run task in flow
./umbclaw flows run-task --flow-id <id> --label "step1" --task "task-name"

# Set flow to wait
./umbclaw flows wait <flow-id>

# Resume flow
./umbclaw flows resume <flow-id>

# Finish flow
./umbclaw flows finish <flow-id>

# Cancel flow
./umbclaw flows cancel <flow-id>
```

### Gateway Management

```bash
# Start Gateway
./umbclaw gateway start

# Stop Gateway
./umbclaw gateway stop

# Restart Gateway
./umbclaw gateway restart

# View Gateway status
./umbclaw gateway status

# Configure Gateway
./umbclaw gateway config
```

### ACP (Agent Communication Protocol) Management

```bash
# Create ACP
./umbclaw acp create <name>

# Delete ACP
./umbclaw acp delete <name>

# List ACPs
./umbclaw acp list

# Test ACP
./umbclaw acp test <name>
```

### MCP (Model Context Protocol) Management

```bash
# Add MCP server
./umbclaw mcp add <server-config>

# Remove MCP server
./umbclaw mcp remove <server-id>

# List MCP servers
./umbclaw mcp list

# List MCP clients
./umbclaw mcp clients
```

### Models Management

```bash
# List all models
./umbclaw models list

# Add model
./umbclaw models add --provider openai --model gpt-4 --api-key <key>

# Delete model
./umbclaw models delete <model-id>
```

### Vector Management

```bash
# Add vector
./umbclaw vector add --key <key> --value <value>

# Search vector
./umbclaw vector search <query>

# Delete vector
./umbclaw vector delete <key>
```

### Memory Management

```bash
# Add memory
./umbclaw memory add <content>

# Delete memory
./umbclaw memory delete <memory-id>

# Clear memory
./umbclaw memory clear
```

### Plugins Management

```bash
# List all installed plugins
./umbclaw plugin list

# Install plugin
./umbclaw plugin install <plugin-path>

# Uninstall plugin
./umbclaw plugin uninstall <plugin-id>
```

### Hooks Management

```bash
# List all hooks
./umbclaw hooks list

# Add hook
./umbclaw hooks add <hook-config>

# Enable hook
./umbclaw hooks enable <hook-id>

# Disable hook
./umbclaw hooks disable <hook-id>
```

### Channels Management

```bash
# List all channels
./umbclaw channels list

# Add channel
./umbclaw channels add <channel-config>

# Delete channel
./umbclaw channels delete <channel-id>

# Enable channel
./umbclaw channels enable <channel-id>

# Disable channel
./umbclaw channels disable <channel-id>
```

### Heartbeat Management

```bash
# Start heartbeat
./umbclaw heartbeat start

# Stop heartbeat
./umbclaw heartbeat stop

# View heartbeat status
./umbclaw heartbeat status

# Run heartbeat manually
./umbclaw heartbeat run

# Configure heartbeat
./umbclaw heartbeat config --enabled --every "1h"
```

### Tmux Session Management

```bash
# List tmux sessions
./umbclaw tmux list

# Create tmux session
./umbclaw tmux create <session-name>
```

### System Information

```bash
# View system information
./umbclaw system info
```

### Other Commands

```bash
# Setup wizard
./umbclaw setup

# First-time onboarding
./umbclaw onboard

# Configuration wizard
./umbclaw configure

# TUI interface
./umbclaw tui dashboard  # Dashboard
./umbclaw tui config     # Config interface
./umbclaw tui skills     # Skills interface
```

## Quick Start

### Prerequisites

- Go 1.24+
- SQLite3

### Installation

```bash
# Clone the project
git clone https://github.com/openclaw/umbclaw
cd umbclaw

# Install Go dependencies
go mod tidy

# Build the project
go build -o umbclaw ./cmd/umbclaw
```

### Run

```bash
# View help
./umbclaw --help

# Start interactive chat
./umbclaw chat

# List agents
./umbclaw agents list
```

## Directory Structure

```
umbclaw/
├── cmd/                    # Command line entry
├── internal/
│   ├── agent/             # Agent core
│   ├── application/        # Application service layer
│   ├── cli/               # CLI commands
│   ├── domain/            # Domain model
│   ├── infrastructure/     # Infrastructure
│   ├── memory/            # Memory system
│   ├── repository/        # Data repository layer
│   ├── session/           # Session system
│   └── tools/            # Tools system
├── i18n/                  # Internationalization files
├── config/                # Configuration files
├── data/                  # Data directory
├── logs/                  # Log directory
└── workspace/             # Workspace directory
```

## Documentation

- **[Memory Session Guide](MEMORY_SESSION_GUIDE.md)** - Memory & Session System Guide

## License

Consistent with OpenClaw.

## Acknowledgments

Thanks to the OpenClaw team's open source contribution. Mobot inherits OpenClaw's core architecture design.

---

**mobot - AI Assistant Based on Bus Architecture**
