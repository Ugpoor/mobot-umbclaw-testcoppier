# MCP (Model Context Protocol) 系统

mobot 的 MCP 系统实现了 Model Context Protocol，用于与外部模型和服务进行通信。

## 目录结构

```
internal/
├── mcp/               # MCP 系统
│   ├── mcp.go         # MCP 核心实现
│   ├── config.go      # MCP 配置管理
│   ├── runtime.go     # MCP 运行时
│   └── README.md      # 本文件
```

## 功能模块

### 1. MCP 核心 (mcp.go)

MCP 核心实现了 MCP 协议的基本功能，包括请求/响应结构、客户端和服务器。

#### 主要功能
- **请求/响应结构**：定义 MCP 协议的请求和响应格式
- **客户端**：实现 MCP 客户端，用于调用外部 MCP 服务
- **服务器**：实现 MCP 服务器，用于处理 MCP 请求
- **处理函数**：支持注册自定义处理函数

#### 使用示例

```go
import (
	"github.com/mobot/mobot/internal/mcp"
)

// 创建 MCP 客户端
client := mcp.NewClient("http://localhost:8080/mcp")

// 调用 MCP 方法
params := map[string]interface{}{
	"text": "Hello, MCP!",
}

response, err := client.Call("echo", params)
if err != nil {
	fmt.Printf("Error: %v\n", err)
	return
}

fmt.Printf("Result: %v\n", response.Result)

// 创建 MCP 服务器
server := mcp.NewServer()

// 注册处理函数
server.RegisterHandler("echo", func(req *mcp.Request) (interface{}, error) {
	text, ok := req.Params["text"].(string)
	if !ok {
		return nil, fmt.Errorf("text parameter is required")
	}

	return map[string]interface{}{
		"echo": text,
	}, nil
})

// 处理请求
request := &mcp.Request{
	ID:     "req-1",
	Method: "echo",
	Params: map[string]interface{}{
		"text": "Hello, World!",
	},
}

response := server.HandleRequest(request)
fmt.Printf("Response: %v\n", response)
```

### 2. MCP 配置管理 (config.go)

MCP 配置管理器用于管理 MCP 服务器和客户端的配置。

#### 支持的传输类型
- `http`：HTTP 传输
- `https`：HTTPS 传输
- `stdio`：标准输入输出传输
- `websocket`：WebSocket 传输

#### 支持的认证类型
- `none`：无认证
- `api_key`：API 密钥认证
- `bearer`：Bearer 令牌认证
- `basic`：基本认证（用户名/密码）
- `oauth2`：OAuth 2.0 认证

#### 主要功能
- **配置管理**：创建、更新、删除和列出配置
- **状态管理**：启用/禁用配置
- **验证**：验证配置的有效性
- **导入/导出**：支持配置的导入和导出

#### 使用示例

```go
import (
	"github.com/mobot/mobot/internal/mcp"
)

// 创建配置管理器
configManager := mcp.NewConfigManager()

// 创建 MCP 配置
config := &mcp.Config{
	ID:          "mcp-server-1",
	Name:        "Local MCP Server",
	Description: "Local MCP server for testing",
	Endpoint:    "localhost:8080",
	Transport:   string(mcp.TransportTypeHTTP),
	Timeout:     30,
	Headers: map[string]string{
		"X-API-Key": "your-api-key",
	},
	Auth: &mcp.AuthConfig{
		Type: string(mcp.AuthTypeAPIKey),
		Config: map[string]interface{}{
			"api_key": "your-api-key",
		},
		Enabled: true,
	},
	Enabled: true,
}

// 添加配置
err := configManager.CreateConfig(config)

// 获取配置
config, err := configManager.GetConfig("mcp-server-1")

// 启用/禁用配置
err := configManager.EnableConfig("mcp-server-1")
err := configManager.DisableConfig("mcp-server-1")

// 列出所有配置
configs := configManager.ListConfigs()

// 按传输类型获取配置
httpConfigs := configManager.GetConfigByTransport(string(mcp.TransportTypeHTTP))
```

### 3. MCP 运行时 (runtime.go)

MCP 运行时用于管理 MCP 服务器的生命周期，包括启动、停止和监控。

#### 服务器状态
- `starting`：启动中
- `running`：运行中
- `stopping`：停止中
- `stopped`：已停止
- `error`：错误

#### 主要功能
- **服务器管理**：启动、停止和监控服务器
- **生命周期管理**：管理服务器的完整生命周期
- **状态监控**：实时监控服务器状态
- **统计信息**：获取服务器统计信息

#### 使用示例

```go
import (
	"github.com/mobot/mobot/internal/mcp"
)

// 创建 MCP 运行时
runtime := mcp.NewRuntime()

// 启动服务器
config := &mcp.Config{
	ID:          "mcp-server-1",
	Name:        "Local MCP Server",
	Endpoint:    "localhost:8080",
	Transport:   string(mcp.TransportTypeHTTP),
	Enabled:     true,
}

err := runtime.StartServer(config)

// 注册处理函数
err := runtime.RegisterHandler("mcp-server-1", "echo", func(req *mcp.Request) (interface{}, error) {
	text, ok := req.Params["text"].(string)
	if !ok {
		return nil, fmt.Errorf("text parameter is required")
	}

	return map[string]interface{}{
		"echo": text,
	}, nil
})

// 获取服务器状态
status, err := runtime.GetServerStatus("mcp-server-1")

// 停止服务器
err := runtime.StopServer("mcp-server-1")

// 停止所有服务器
err := runtime.StopAllServers()

// 获取服务器统计信息
stats := runtime.GetServerStats()

// 关闭运行时
err := runtime.Shutdown()
```

## 传输类型

### HTTP/HTTPS 传输
- **优点**：广泛支持，易于实现
- **适用场景**：远程服务调用，跨网络通信
- **配置**：需要指定 endpoint 为 `host:port` 格式

### STDIO 传输
- **优点**：进程间通信，低延迟
- **适用场景**：本地插件通信，同一主机内的服务
- **配置**：endpoint 通常为 `stdio`

### WebSocket 传输
- **优点**：实时通信，双向数据流
- **适用场景**：需要实时交互的服务
- **配置**：endpoint 为 WebSocket URL 格式

## 认证方式

### API Key 认证
- **配置**：需要提供 `api_key`
- **使用**：在请求头中添加 `X-API-Key` 或作为查询参数

### Bearer 令牌认证
- **配置**：需要提供 `token`
- **使用**：在请求头中添加 `Authorization: Bearer <token>`

### 基本认证
- **配置**：需要提供 `username` 和 `password`
- **使用**：在请求头中添加 `Authorization: Basic <base64-encoded credentials>`

### OAuth 2.0 认证
- **配置**：需要提供 `client_id`、`client_secret` 和 `token_url`
- **使用**：先获取访问令牌，然后使用 Bearer 认证

## 错误处理

### MCP 错误码
- `404`：方法未找到
- `500`：内部服务器错误

### 常见错误
- **连接错误**：网络连接失败，检查 endpoint 和网络设置
- **认证错误**：认证失败，检查认证配置
- **超时错误**：请求超时，检查网络和服务状态
- **方法错误**：调用了不存在的方法，检查方法名称

## 性能优化

- **连接池**：对 HTTP 客户端使用连接池
- **超时设置**：合理设置请求超时
- **并发处理**：支持并发请求处理
- **缓存**：对频繁调用的结果进行缓存

## 安全最佳实践

- **使用 HTTPS**：生产环境中使用 HTTPS 传输
- **强认证**：使用合适的认证方式，避免使用弱认证
- **最小权限**：只授予必要的权限
- **加密传输**：对敏感数据进行加密
- **定期轮换密钥**：定期更新认证密钥

## 集成示例

### 与插件系统集成

```go
import (
	"github.com/mobot/mobot/internal/mcp"
	"github.com/mobot/mobot/internal/plugin"
)

// 创建 MCP 服务器用于插件通信
func createPluginMCP() error {
	runtime := mcp.NewRuntime()

	config := &mcp.Config{
		ID:          "plugin-mcp",
		Name:        "Plugin MCP Server",
		Endpoint:    "localhost:8081",
		Transport:   string(mcp.TransportTypeHTTP),
		Enabled:     true,
	}

	err := runtime.StartServer(config)
	if err != nil {
		return err
	}

	// 注册插件相关处理函数
	runtime.RegisterHandler("plugin-mcp", "plugin.list", func(req *mcp.Request) (interface{}, error) {
		// 列出所有插件
		plugins := plugin.GetAllPlugins()
		return plugins, nil
	})

	runtime.RegisterHandler("plugin-mcp", "plugin.enable", func(req *mcp.Request) (interface{}, error) {
		// 启用插件
		pluginID, ok := req.Params["id"].(string)
		if !ok {
			return nil, fmt.Errorf("plugin ID is required")
		}

		err := plugin.EnablePlugin(pluginID)
		return map[string]interface{}{"success": err == nil}, nil
	})

	return nil
}
```

### 与工具系统集成

```go
import (
	"github.com/mobot/mobot/internal/mcp"
	"github.com/mobot/mobot/internal/tools"
)

// 通过 MCP 暴露工具功能
func exposeToolsViaMCP() error {
	runtime := mcp.NewRuntime()

	config := &mcp.Config{
		ID:          "tools-mcp",
		Name:        "Tools MCP Server",
		Endpoint:    "localhost:8082",
		Transport:   string(mcp.TransportTypeHTTP),
		Enabled:     true,
	}

	err := runtime.StartServer(config)
	if err != nil {
		return err
	}

	// 注册文件工具处理函数
	runtime.RegisterHandler("tools-mcp", "file.read", func(req *mcp.Request) (interface{}, error) {
		path, ok := req.Params["path"].(string)
		if !ok {
			return nil, fmt.Errorf("path parameter is required")
		}

		content, err := tools.FileTool.ReadFile(path)
		if err != nil {
			return nil, err
		}

		return map[string]interface{}{"content": content}, nil
	})

	// 注册命令行工具处理函数
	runtime.RegisterHandler("tools-mcp", "cli.execute", func(req *mcp.Request) (interface{}, error) {
		command, ok := req.Params["command"].(string)
		if !ok {
			return nil, fmt.Errorf("command parameter is required")
		}

		args, _ := req.Params["args"].([]string)
		output, err := tools.CLITool.Execute(command, args...)
		if err != nil {
			return nil, err
		}

		return map[string]interface{}{"output": output}, nil
	})

	return nil
}
```

## 总结

mobot 的 MCP 系统提供了完整的 Model Context Protocol 实现，包括：

- **核心协议**：实现 MCP 协议的基本功能
- **配置管理**：灵活的配置管理系统
- **运行时**：完整的服务器生命周期管理
- **多种传输**：支持 HTTP、HTTPS、STDIO 和 WebSocket
- **多种认证**：支持多种认证方式

这些功能共同构成了一个强大的 MCP 系统，为 mobot 与外部服务的通信提供了可靠的基础。
