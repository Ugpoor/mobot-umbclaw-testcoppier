# mobot 架构设计

## 一、整体架构

mobot 采用 UMB (Unidirectional Message Bus) 架构，结合 Go 调度器、Python Agent 和 MQTT 总线，实现高效、可靠的智能助手系统。

### 核心组件

1. **Go 调度器**：负责系统核心逻辑、任务调度和资源管理
2. **Python Agent**：负责 AI 模型交互、技能执行和本地应用程序控制
3. **MQTT 总线**：基于 NanoMQ，提供组件间的消息传递
4. **存储系统**：保留原有的文件存储系统和矢量数据库
5. **国际化支持**：提供英文和中文基础语言包，支持拓展其他语种

### 架构图

```
┌─────────────────────────────────────────────────────────┐
│                    mobot System                      │
├─────────────────┬─────────────────┬────────────────────┤
│  Go Scheduler   │  MQTT Bus      │  Python Agents     │
│                 │  (NanoMQ)      │                    │
├─────────────────┼─────────────────┼────────────────────┤
│  - 任务调度     │  - 消息路由     │  - AI 模型交互     │
│  - 资源管理     │  - 服务发现     │  - 技能执行        │
│  - 配置管理     │  - 健康监控     │  - 本地应用控制     │
│  - 渠道管理     │                │  - 音视频处理       │
└─────────────────┴─────────────────┴────────────────────┘
          │               │                │
          └───────────────┼────────────────┘
                          ▼
              ┌───────────────────────┐
              │     存储系统          │
              │ - 文件存储 (skills)  │
              │ - 矢量数据库          │
              └───────────────────────┘
```

## 二、目录结构

```
mobot/
├── cmd/                  # Go 调度器入口
│   └── main.go           # 主程序
├── internal/             # Go 内部包
│   ├── domain/           # 领域模型
│   │   ├── agent.go      # 智能体领域
│   │   ├── channel.go    # 渠道领域
│   │   ├── gateway.go    # 网关领域
│   │   ├── skill.go      # 技能领域
│   │   └── i18n.go       # 国际化领域
│   ├── application/      # 应用服务
│   │   ├── agent_service.go    # 智能体服务
│   │   ├── channel_service.go  # 渠道服务
│   │   ├── gateway_service.go  # 网关服务
│   │   ├── skill_service.go    # 技能服务
│   │   └── i18n_service.go     # 国际化服务
│   ├── infrastructure/   # 基础设施
│   │   ├── config.go     # 配置管理
│   │   ├── logger.go     # 日志系统
│   │   ├── mqtt.go       # MQTT 客户端
│   │   └── storage.go    # 存储管理
│   └── adapter/          # 适配器
│       ├── http.go       # HTTP 适配器
│       ├── ws.go         # WebSocket 适配器
│       └── cli.go        # 命令行适配器
├── python/               # Python Agent
│   ├── agents/           # 智能体实现
│   │   ├── base_agent.py # 基础智能体
│   │   ├── llm_agent.py  # LLM 智能体
│   │   └── tool_agent.py # 工具智能体
│   ├── skills/           # 技能执行
│   │   ├── executor.py   # 技能执行器
│   │   └── loader.py     # 技能加载器
│   ├── tools/            # 工具集
│   │   ├── audio.py      # 音频工具
│   │   ├── video.py      # 视频工具
│   │   ├── cli.py        # 命令行工具
│   │   └── gui.py        # GUI 工具
│   ├── mqtt/             # MQTT 客户端
│   │   └── client.py     # MQTT 客户端实现
│   └── main.py           # Python Agent 入口
├── i18n/                 # 国际化资源
│   ├── en.json           # 英文语言包
│   ├── zh.json           # 中文语言包
│   └── index.js          # 国际化加载器
├── config/               # 配置文件
│   ├── config.yaml       # 主配置文件
│   └── mqtt.yaml         # MQTT 配置
├── scripts/              # 脚本文件
│   ├── start.sh          # 启动脚本
│   └── build.sh          # 构建脚本
├── go.mod                # Go 模块定义
├── go.sum                # Go 依赖校验
├── requirements.txt      # Python 依赖
└── Dockerfile            # Docker 构建文件
```

## 三、通信协议

### MQTT 主题结构

```
mobot/
├── agent/{agent_id}/     # 智能体相关消息
│   ├── task              # 任务下发
│   ├── result            # 任务结果
│   └── status            # 智能体状态
├── channel/{channel_id}/ # 渠道相关消息
│   ├── message           # 消息传递
│   └── status            # 渠道状态
├── skill/                # 技能相关消息
│   ├── execute           # 技能执行
│   └── result            # 技能结果
└── system/               # 系统相关消息
    ├── health            # 健康检查
    ├── config            # 配置更新
    └── broadcast         # 广播消息
```

### 消息格式

```json
{
  "id": "message-123",
  "type": "task",
  "timestamp": 1775526150,
  "payload": {
    "task_id": "task-456",
    "action": "execute_skill",
    "parameters": {
      "skill_id": "skill-1",
      "input": "Hello world"
    }
  }
}
```

## 四、核心功能模块

### 1. Go 调度器

- **任务调度**：管理和分配任务给 Python Agent
- **资源管理**：监控和管理系统资源
- **配置管理**：加载和管理系统配置
- **渠道管理**：处理和管理各种通信渠道
- **健康监控**：监控系统和组件健康状态

### 2. Python Agent

- **AI 模型交互**：与 LLM 模型进行交互
- **技能执行**：执行和管理技能
- **本地应用控制**：控制本地 CLI 和 GUI 应用程序
- **音视频处理**：处理本地音视频设备
- **结果处理**：处理和返回任务结果

### 3. MQTT 总线

- **消息路由**：路由消息到正确的组件
- **服务发现**：发现和注册系统组件
- **健康监控**：监控组件健康状态
- **消息持久化**：确保消息可靠传递

### 4. 存储系统

- **文件存储**：存储技能文件和其他资源
- **矢量数据库**：存储和检索向量数据
- **配置存储**：存储系统配置

### 5. 国际化支持

- **语言包**：提供英文和中文基础语言包
- **翻译映射**：支持外部翻译映射文件
- **动态切换**：支持运行时语言切换

## 五、部署方案

### Docker 部署

```yaml
# docker-compose.yml
version: '3.8'

services:
  nanomq:
    image: emqx/nanomq:latest
    ports:
      - "1883:1883"
      - "8083:8083"
    volumes:
      - ./config/mqtt.yaml:/etc/nanomq/nanomq.conf

  mobot-scheduler:
    build: .
    depends_on:
      - nanomq
    volumes:
      - ./skills:/app/skills
      - ./config:/app/config
    environment:
      - MQTT_BROKER=nanomq:1883

  mobot-agent:
    build: .
    depends_on:
      - nanomq
    volumes:
      - ./skills:/app/skills
      - ./config:/app/config
    environment:
      - MQTT_BROKER=nanomq:1883
```

## 六、性能优化

1. **并发处理**：利用 Go 的 goroutines 和 Python 的多线程
2. **消息缓存**：使用 Redis 缓存热点消息
3. **技能预加载**：预加载常用技能
4. **连接池**：使用连接池管理 MQTT 连接
5. **负载均衡**：支持多个 Python Agent 负载均衡

## 七、安全性

1. **消息加密**：使用 TLS 加密 MQTT 消息
2. **认证授权**：实现基于角色的访问控制
3. **输入验证**：验证所有输入数据
4. **沙箱隔离**：隔离 Python Agent 执行环境
5. **日志审计**：记录所有操作日志

## 八、扩展性

1. **插件系统**：支持自定义插件
2. **多语言支持**：支持添加新的语言包
3. **多 Agent 类型**：支持不同类型的 Python Agent
4. **多渠道集成**：支持添加新的通信渠道
5. **云边协同**：支持边缘设备和云端协同
