package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

// 导入 WebSocket 包
import "github.com/gorilla/websocket"

// Runtime MCP 运行时
type Runtime struct {
	servers    map[string]*ServerInstance
	configs    map[string]*Config
	mu         sync.RWMutex
	shutdownCh chan struct{}
}

// ServerInstance 服务器实例
type ServerInstance struct {
	ID        string
	Server    *Server
	Config    *Config
	HTTP      *http.Server
	Status    string
	StartedAt time.Time
	StoppedAt time.Time
}

// ServerStatus 服务器状态
type ServerStatus string

const (
	ServerStatusStarting ServerStatus = "starting"
	ServerStatusRunning  ServerStatus = "running"
	ServerStatusStopping ServerStatus = "stopping"
	ServerStatusStopped  ServerStatus = "stopped"
	ServerStatusError    ServerStatus = "error"
)

// NewRuntime 创建 MCP 运行时实例
func NewRuntime() *Runtime {
	return &Runtime{
		servers:    make(map[string]*ServerInstance),
		configs:    make(map[string]*Config),
		shutdownCh: make(chan struct{}),
	}
}

// StartServer 启动 MCP 服务器
func (r *Runtime) StartServer(config *Config) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if config.ID == "" {
		return fmt.Errorf("server ID is required")
	}

	if !config.Enabled {
		return fmt.Errorf("server is disabled")
	}

	// 检查服务器是否已运行
	if instance, exists := r.servers[config.ID]; exists {
		if instance.Status == string(ServerStatusRunning) {
			return fmt.Errorf("server already running")
		}
	}

	// 创建服务器实例
	server := NewServer()
	instance := &ServerInstance{
		ID:        config.ID,
		Server:    server,
		Config:    config,
		Status:    string(ServerStatusStarting),
		StartedAt: time.Now(),
	}

	r.servers[config.ID] = instance
	r.configs[config.ID] = config

	// 根据传输类型启动服务器
	switch config.Transport {
	case string(TransportTypeHTTP), string(TransportTypeHTTPS):
		return r.startHTTPServer(instance)
	case string(TransportTypeSTDIO):
		return r.startSTDIOServer(instance)
	case string(TransportTypeWS):
		return r.startWSServer(instance)
	default:
		instance.Status = string(ServerStatusError)
		return fmt.Errorf("unsupported transport type: %s", config.Transport)
	}
}

// startHTTPServer 启动 HTTP 服务器
func (r *Runtime) startHTTPServer(instance *ServerInstance) error {
	// 创建 HTTP 处理器
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var request Request
		if err := decodeJSON(req.Body, &request); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		response := instance.Server.HandleRequest(&request)
		if err := encodeJSON(w, response); err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	})

	// 创建 HTTP 服务器
	httpServer := &http.Server{
		Addr:         instance.Config.Endpoint,
		Handler:      handler,
		ReadTimeout:  time.Duration(instance.Config.Timeout) * time.Second,
		WriteTimeout: time.Duration(instance.Config.Timeout) * time.Second,
	}

	instance.HTTP = httpServer

	// 启动服务器
	go func() {
		r.mu.Lock()
		instance.Status = string(ServerStatusRunning)
		r.mu.Unlock()

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			r.mu.Lock()
			instance.Status = string(ServerStatusError)
			r.mu.Unlock()
			fmt.Printf("MCP server error: %v\n", err)
		}
	}()

	return nil
}

// startSTDIOServer 启动 STDIO 服务器
func (r *Runtime) startSTDIOServer(instance *ServerInstance) error {
	// 实现 STDIO 服务器
	instance.Status = string(ServerStatusStarting)

	// 启动一个 goroutine 处理 STDIO 输入输出
	go func() {
		defer func() {
			r.mu.Lock()
			instance.Status = string(ServerStatusStopped)
			r.mu.Unlock()
		}()

		// 从标准输入读取请求
		decoder := json.NewDecoder(os.Stdin)
		encoder := json.NewEncoder(os.Stdout)

		for {
			var request Request
			if err := decoder.Decode(&request); err != nil {
				if err == io.EOF {
					break
				}
				fmt.Printf("Error decoding request: %v\n", err)
				continue
			}

			// 处理请求
			response := instance.Server.HandleRequest(&request)

			// 写入响应
			if err := encoder.Encode(response); err != nil {
				fmt.Printf("Error encoding response: %v\n", err)
				continue
			}
		}
	}()

	instance.Status = string(ServerStatusRunning)
	return nil
}

// 定义 WebSocket 升级器
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// 允许所有来源的请求，实际生产环境中应该根据需要进行限制
		return true
	},
}

// startWSServer 启动 WebSocket 服务器
func (r *Runtime) startWSServer(instance *ServerInstance) error {
	// 实现 WebSocket 服务器
	instance.Status = string(ServerStatusStarting)

	// 创建 WebSocket 处理器
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		// 升级 HTTP 连接为 WebSocket 连接
		conn, err := upgrader.Upgrade(w, req, nil)
		if err != nil {
			fmt.Printf("Failed to upgrade to WebSocket: %v\n", err)
			return
		}
		defer conn.Close()

		for {
			// 读取消息
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					fmt.Printf("WebSocket error: %v\n", err)
				}
				break
			}

			if messageType != websocket.TextMessage {
				continue
			}

			// 解析请求
			var request Request
			if err := json.Unmarshal(message, &request); err != nil {
				fmt.Printf("Error decoding request: %v\n", err)
				continue
			}

			// 处理请求
			response := instance.Server.HandleRequest(&request)

			// 发送响应
			responseData, err := json.Marshal(response)
			if err != nil {
				fmt.Printf("Error encoding response: %v\n", err)
				continue
			}

			if err := conn.WriteMessage(websocket.TextMessage, responseData); err != nil {
				fmt.Printf("Error writing response: %v\n", err)
				break
			}
		}
	})

	// 创建 HTTP 服务器
	httpServer := &http.Server{
		Addr:         instance.Config.Endpoint,
		Handler:      handler,
		ReadTimeout:  time.Duration(instance.Config.Timeout) * time.Second,
		WriteTimeout: time.Duration(instance.Config.Timeout) * time.Second,
	}

	instance.HTTP = httpServer

	// 启动服务器
	go func() {
		r.mu.Lock()
		instance.Status = string(ServerStatusRunning)
		r.mu.Unlock()

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			r.mu.Lock()
			instance.Status = string(ServerStatusError)
			r.mu.Unlock()
			fmt.Printf("MCP WebSocket server error: %v\n", err)
		}
	}()

	return nil
}

// StopServer 停止 MCP 服务器
func (r *Runtime) StopServer(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	instance, exists := r.servers[id]
	if !exists {
		return fmt.Errorf("server not found: %s", id)
	}

	if instance.Status == string(ServerStatusStopped) {
		return nil
	}

	instance.Status = string(ServerStatusStopping)

	// 停止 HTTP 服务器
	if instance.HTTP != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := instance.HTTP.Shutdown(ctx); err != nil {
			return err
		}
	}

	instance.Status = string(ServerStatusStopped)
	instance.StoppedAt = time.Now()

	return nil
}

// StopAllServers 停止所有 MCP 服务器
func (r *Runtime) StopAllServers() error {
	r.mu.Lock()
	serverIDs := make([]string, 0, len(r.servers))
	for id := range r.servers {
		serverIDs = append(serverIDs, id)
	}
	r.mu.Unlock()

	var lastErr error
	for _, id := range serverIDs {
		if err := r.StopServer(id); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

// GetServer 获取服务器实例
func (r *Runtime) GetServer(id string) (*ServerInstance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	instance, exists := r.servers[id]
	if !exists {
		return nil, fmt.Errorf("server not found: %s", id)
	}

	return instance, nil
}

// ListServers 列出所有服务器实例
func (r *Runtime) ListServers() []*ServerInstance {
	r.mu.RLock()
	defer r.mu.RUnlock()

	servers := make([]*ServerInstance, 0, len(r.servers))
	for _, instance := range r.servers {
		servers = append(servers, instance)
	}

	return servers
}

// ListRunningServers 列出运行中的服务器实例
func (r *Runtime) ListRunningServers() []*ServerInstance {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var servers []*ServerInstance
	for _, instance := range r.servers {
		if instance.Status == string(ServerStatusRunning) {
			servers = append(servers, instance)
		}
	}

	return servers
}

// RegisterHandler 注册 MCP 处理函数
func (r *Runtime) RegisterHandler(serverID string, method string, handler HandlerFunc) error {
	r.mu.RLock()
	instance, exists := r.servers[serverID]
	r.mu.RUnlock()

	if !exists {
		return fmt.Errorf("server not found: %s", serverID)
	}

	instance.Server.RegisterHandler(method, handler)
	return nil
}

// GetServerStatus 获取服务器状态
func (r *Runtime) GetServerStatus(id string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	instance, exists := r.servers[id]
	if !exists {
		return "", fmt.Errorf("server not found: %s", id)
	}

	return instance.Status, nil
}

// Shutdown 关闭 MCP 运行时
func (r *Runtime) Shutdown() error {
	// 停止所有服务器
	if err := r.StopAllServers(); err != nil {
		return err
	}

	// 关闭通道
	close(r.shutdownCh)

	return nil
}

// WaitForShutdown 等待关闭信号
func (r *Runtime) WaitForShutdown() {
	<-r.shutdownCh
}

// GetServerStats 获取服务器统计信息
func (r *Runtime) GetServerStats() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	running := 0
	stopped := 0
	error := 0

	for _, instance := range r.servers {
		switch instance.Status {
		case string(ServerStatusRunning):
			running++
		case string(ServerStatusStopped):
			stopped++
		case string(ServerStatusError):
			error++
		}
	}

	return map[string]interface{}{
		"total":    len(r.servers),
		"running":  running,
		"stopped":  stopped,
		"error":    error,
		"configs":  len(r.configs),
	}
}

// decodeJSON 解码 JSON
func decodeJSON(r interface{}, v interface{}) error {
	body, ok := r.(io.Reader)
	if !ok {
		return fmt.Errorf("invalid reader type")
	}
	return json.NewDecoder(body).Decode(v)
}

// encodeJSON 编码 JSON
func encodeJSON(w interface{}, v interface{}) error {
	writer, ok := w.(http.ResponseWriter)
	if !ok {
		return fmt.Errorf("invalid writer type")
	}
	writer.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(writer).Encode(v)
}
