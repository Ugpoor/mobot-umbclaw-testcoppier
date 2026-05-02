# mobot 配置管理 (Config)

mobot 的配置管理系统基于 Viper 库，提供完整的配置加载、校验、热重载和默认配置功能。

## 目录

- [核心概念](#核心概念)
- [快速开始](#快速开始)
- [配置结构](#配置结构)
- [默认配置](#默认配置)
- [配置校验](#配置校验)
- [配置热重载](#配置热重载)
- [配置管理](#配置管理)
- [使用示例](#使用示例)

## 核心概念

### Config
配置管理结构，提供配置的加载、获取、设置和保存功能：

```go
type Config struct {
	viper          *viper.Viper
	watcher        *ConfigWatcher
	reloadCallbacks []ConfigReloadCallback
	mu             sync.RWMutex
}
```

### ConfigReloadCallback
配置重载回调函数，用于在配置变化时执行特定操作：

```go
type ConfigReloadCallback func() error
```

## 快速开始

```go
package main

import (
	"fmt"
	"log"
	"github.com/openclaw/mobot/internal/infrastructure"
)

func main() {
    // 创建配置管理实例
    config := infrastructure.NewConfig()

    // 验证配置
    if err := config.Validate(); err != nil {
        log.Fatal(err)
    }

    // 获取配置值
    mqttBroker := config.GetString("mqtt.broker")
    httpPort := config.GetInt("http.port")

    fmt.Printf("MQTT Broker: %s\n", mqttBroker)
    fmt.Printf("HTTP Port: %d\n", httpPort)

    // 启动配置热重载
    if err := config.StartWatching(); err != nil {
        log.Fatal(err)
    }

    // 添加配置重载回调
    config.AddReloadCallback(func() error {
        fmt.Println("Config reloaded!")
        newBroker := config.GetString("mqtt.broker")
        fmt.Printf("New MQTT Broker: %s\n", newBroker)
        return nil
    })

    // 等待信号
    select {}
}
```

## 配置结构

mobot 的配置采用 YAML 格式，默认配置文件为 `config.yaml`。

### 配置文件示例

```yaml
# MQTT 配置
mqtt:
  broker: tcp://localhost:1883
  client_id: mobot-scheduler
  username: ""
  password: ""
  qos: 1
  retain: false
  clean_session: true

# HTTP 配置
http:
  port: 8080
  host: 0.0.0.0
  timeout: 30
  max_header_size: 1048576

# WebSocket 配置
ws:
  port: 8081
  host: 0.0.0.0
  ping_interval: 30
  write_wait: 10
  pong_wait: 60

# 技能配置
skills:
  path: ./skills
  max_execution_time: 120
  timeout: 60
  concurrency: 5

# 国际化配置
i18n:
  path: ./i18n
  default_language: en
  available_languages:
    - en
    - zh

# 日志配置
logger:
  level: info
  format: json
  file: ""
  max_size: 100
  max_backups: 5
  max_age: 30

# 存储配置
storage:
  type: file
  path: ./data
  sqlite_path: ./data/mobot.db

# 安全配置
security:
  cors:
    enabled: true
    allowed_origins:
      - "*"
    allowed_methods:
      - GET
      - POST
      - PUT
      - DELETE
      - OPTIONS
    allowed_headers:
      - "*"

# ClawHub 配置
clawhub:
  url: https://clawhub.io
  timeout: 30
  retries: 3

# 代理配置
proxy:
  http: ""
  https: ""
  no_proxy: localhost,127.0.0.1

# 性能配置
performance:
  max_workers: 10
  queue_size: 100
  buffer_size: 1024

# 监控配置
monitoring:
  enabled: false
  port: 9090
  path: /metrics

# 调试配置
debug:
  enabled: false
  port: 4000
  path: /debug
```

## 默认配置

mobot 提供了完整的默认配置，确保系统在没有配置文件时也能正常运行。

### MQTT 配置

| 配置项 | 默认值 | 描述 |
|--------|--------|------|
| `mqtt.broker` | `tcp://localhost:1883` | MQTT 代理地址 |
| `mqtt.client_id` | `mobot-scheduler` | 客户端 ID |
| `mqtt.username` | `""` | 用户名 |
| `mqtt.password` | `""` | 密码 |
| `mqtt.qos` | `1` | QoS 级别 |
| `mqtt.retain` | `false` | 保留消息 |
| `mqtt.clean_session` | `true` | 清理会话 |

### HTTP 配置

| 配置项 | 默认值 | 描述 |
|--------|--------|------|
| `http.port` | `8080` | HTTP 端口 |
| `http.host` | `0.0.0.0` | HTTP 主机 |
| `http.timeout` | `30` | 超时时间（秒） |
| `http.max_header_size` | `1048576` | 最大头部大小 |

### 技能配置

| 配置项 | 默认值 | 描述 |
|--------|--------|------|
| `skills.path` | `./skills` | 技能目录 |
| `skills.max_execution_time` | `120` | 最大执行时间（秒） |
| `skills.timeout` | `60` | 超时时间（秒） |
| `skills.concurrency` | `5` | 并发数 |

### 国际化配置

| 配置项 | 默认值 | 描述 |
|--------|--------|------|
| `i18n.path` | `./i18n` | 国际化目录 |
| `i18n.default_language` | `en` | 默认语言 |
| `i18n.available_languages` | `["en", "zh"]` | 可用语言 |

### 日志配置

| 配置项 | 默认值 | 描述 |
|--------|--------|------|
| `logger.level` | `info` | 日志级别 |
| `logger.format` | `json` | 日志格式 |
| `logger.file` | `""` | 日志文件 |
| `logger.max_size` | `100` | 最大文件大小（MB） |
| `logger.max_backups` | `5` | 最大备份数 |
| `logger.max_age` | `30` | 最大保留天数 |

### 存储配置

| 配置项 | 默认值 | 描述 |
|--------|--------|------|
| `storage.type` | `file` | 存储类型 |
| `storage.path` | `./data` | 存储目录 |
| `storage.sqlite_path` | `./data/mobot.db` | SQLite 数据库路径 |

## 配置校验

配置管理系统提供了配置校验功能，确保配置的完整性和正确性。

### 验证配置

```go
// 验证配置
if err := config.Validate(); err != nil {
    log.Fatal(err)
}
```

### 验证内容

1. **必填配置**：验证必要的配置项是否存在
2. **目录检查**：验证技能、国际化和存储目录是否存在，不存在则自动创建
3. **格式检查**：验证配置格式是否正确

## 配置热重载

mobot 支持配置热重载，当配置文件发生变化时，系统会自动重新加载配置并通知相关组件。

### 启动配置监控

```go
// 启动配置热重载
if err := config.StartWatching(); err != nil {
    log.Fatal(err)
}

// 停止配置热重载
if err := config.StopWatching(); err != nil {
    log.Fatal(err)
}
```

### 添加配置重载回调

```go
// 添加配置重载回调
config.AddReloadCallback(func() error {
    // 配置重载时执行的操作
    fmt.Println("Config reloaded!")
    return nil
})

// 添加多个回调
config.AddReloadCallback(func() error {
    // 另一个回调
    return nil
})
```

## 配置管理

### 获取配置值

```go
// 获取字符串
mqttBroker := config.GetString("mqtt.broker")

// 获取整数
httpPort := config.GetInt("http.port")

// 获取布尔值
corsEnabled := config.GetBool("security.cors.enabled")

// 获取浮点数
timeout := config.GetFloat64("http.timeout")

// 获取映射
mqttConfig := config.GetMap("mqtt")

// 获取切片
languages := config.GetSlice("i18n.available_languages")

// 通用获取
value := config.Get("any.key")
```

### 设置配置值

```go
// 设置配置值
config.Set("mqtt.broker", "tcp://new-broker:1883")
config.Set("http.port", 8081)

// 保存配置
if err := config.Save(); err != nil {
    log.Fatal(err)
}

// 保存到指定文件
if err := config.SaveAs("/path/to/config.yaml"); err != nil {
    log.Fatal(err)
}
```

### 配置检查

```go
// 检查配置是否存在
if config.IsSet("mqtt.broker") {
    fmt.Println("MQTT broker is set")
}

// 移除配置
config.Unset("mqtt.username")

// 获取所有配置
allSettings := config.AllSettings()
fmt.Printf("All settings: %v\n", allSettings)
```

### 配置文件操作

```go
// 获取配置文件路径
configFile := config.GetConfigFile()
fmt.Printf("Config file: %s\n", configFile)

// 获取配置目录
configDir := config.GetConfigDir()
fmt.Printf("Config directory: %s\n", configDir)
```

## 环境变量

mobot 支持从环境变量加载配置，环境变量会覆盖配置文件中的值。

### 环境变量格式

环境变量使用大写字母和下划线，对应配置文件中的小写字母和点号。

| 配置项 | 环境变量 |
|--------|----------|
| `mqtt.broker` | `MQTT_BROKER` |
| `http.port` | `HTTP_PORT` |
| `skills.path` | `SKILLS_PATH` |
| `i18n.default_language` | `I18N_DEFAULT_LANGUAGE` |

### 示例

```bash
# 设置环境变量
export MQTT_BROKER="tcp://broker.example.com:1883"
export HTTP_PORT="8080"

# 启动应用
./mobot
```

## 配置优先级

mobot 的配置优先级从高到低：

1. **环境变量**：最高优先级，覆盖其他配置
2. **配置文件**：次高优先级，覆盖默认配置
3. **默认配置**：最低优先级

## 错误处理

### 常见错误

| 错误 | 描述 | 解决方案 |
|------|------|----------|
| `required config xxx is not set` | 必填配置未设置 | 检查配置文件或设置环境变量 |
| `failed to create directory` | 目录创建失败 | 检查权限和路径 |
| `failed to read config file` | 配置文件读取失败 | 检查配置文件格式 |
| `failed to write config file` | 配置文件写入失败 | 检查权限和磁盘空间 |

## 性能优化

1. **配置缓存**：配置值会被缓存，减少文件读取
2. **并发安全**：使用读写锁确保并发安全
3. **延迟加载**：只在需要时读取配置文件
4. **批量更新**：支持批量设置和保存配置

## 安全性

1. **敏感信息**：密码等敏感信息应通过环境变量设置
2. **配置验证**：确保配置值符合预期格式
3. **目录权限**：确保配置文件和目录权限正确
4. **备份**：定期备份配置文件

## 与 OpenClaw 兼容性

| OpenClaw | mobot | 状态 |
|----------|---------|------|
| `config-*.ts` | `config.go` | ✅ 已实现 |
| `config-schema.ts` | `Validate()` | ✅ 已实现 |
| `config-reload.ts` | `ConfigWatcher` | ✅ 已实现 |
| `defaults.ts` | `SetDefaultConfig()` | ✅ 已实现 |

## 下一步

- 查看 [Logger 系统](./logger.go) 了解日志管理
- 查看 [MQTT 客户端](./mqtt.go) 了解消息传递
- 查看 [Storage 系统](./storage.go) 了解存储管理
