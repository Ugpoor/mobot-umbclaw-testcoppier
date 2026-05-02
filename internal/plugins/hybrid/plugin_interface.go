package hybrid

import (
	"context"
	"encoding/json"
	"time"
)

// PluginType 插件类型
type PluginType string

const (
	// PluginTypeGo Go原生插件 - 高性能，直接编译
	PluginTypeGo PluginType = "go"
	
	// PluginTypeNodeShared Node.js共享进程插件 - 稳定插件共享单进程
	PluginTypeNodeShared PluginType = "node_shared"
	
	// PluginTypeNodeIsolated Node.js独立进程插件 - 实验性/不稳定插件独立运行
	PluginTypeNodeIsolated PluginType = "node_isolated"
)

// PluginStatus 插件状态
type PluginStatus string

const (
	PluginStatusInactive PluginStatus = "inactive"
	PluginStatusLoading  PluginStatus = "loading"
	PluginStatusActive   PluginStatus = "active"
	PluginStatusError    PluginStatus = "error"
	PluginStatusStopping PluginStatus = "stopping"
)

// PluginMetadata 插件元数据
type PluginMetadata struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Version     string                 `json:"version"`
	Author      string                 `json:"author"`
	Type        PluginType             `json:"type"`
	Status      string                 `json:"status"`
	Channels    []string               `json:"channels"`
	Config      map[string]interface{} `json:"config"`
	Path        string                 `json:"path"`
}

// PluginRequest 插件请求
type PluginRequest struct {
	ID        string                 `json:"id"`
	Action    string                 `json:"action"`
	Channel   string                 `json:"channel"`
	Payload   map[string]interface{} `json:"payload"`
	Timestamp int64                  `json:"timestamp"`
	Context   map[string]interface{} `json:"context"`
}

// PluginResponse 插件响应
type PluginResponse struct {
	RequestID string                 `json:"request_id"`
	Success   bool                   `json:"success"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Timestamp int64                  `json:"timestamp"`
}

// PluginEvent 插件事件
type PluginEvent struct {
	PluginID  string                 `json:"plugin_id"`
	EventType string                 `json:"event_type"`
	Payload   map[string]interface{} `json:"payload"`
	Timestamp int64                  `json:"timestamp"`
}

// Runtime 插件运行时接口
type Runtime interface {
	// 生命周期管理
	Init(ctx context.Context, config map[string]interface{}) error
	Start() error
	Stop() error
	Destroy() error
	
	// 执行接口
	Execute(ctx context.Context, request PluginRequest) (PluginResponse, error)
	
	// 状态查询
	GetStatus() PluginStatus
	GetMetadata() PluginMetadata
	GetStats() RuntimeStats
}

// RuntimeStats 运行时统计
type RuntimeStats struct {
	StartTime     int64   `json:"start_time"`
	ExecuteCount  int64   `json:"execute_count"`
	ErrorCount    int64   `json:"error_count"`
	AvgExecTime   float64 `json:"avg_exec_time_ms"`
	MemoryUsageMB int64   `json:"memory_usage_mb"`
}

// Host 插件宿主接口（用于Node.js共享进程）
type Host interface {
	// 宿主管理
	Init() error
	Start() error
	Stop() error
	
	// 插件管理
	LoadPlugin(metadata PluginMetadata) error
	UnloadPlugin(pluginID string) error
	ReloadPlugin(pluginID string) error
	
	// 执行
	Execute(ctx context.Context, pluginID string, request PluginRequest) (PluginResponse, error)
	
	// 查询
	GetLoadedPlugins() []string
	GetPluginStatus(pluginID string) PluginStatus
	IsHealthy() bool
}

// Manager 插件管理器接口
type Manager interface {
	// 初始化
	Init() error
	Start() error
	Stop() error
	
	// 插件注册
	RegisterGoPlugin(plugin Runtime) error
	RegisterNodeSharedPlugin(metadata PluginMetadata) error
	RegisterNodeIsolatedPlugin(metadata PluginMetadata) error
	
	// 插件生命周期
	EnablePlugin(pluginID string) error
	DisablePlugin(pluginID string) error
	ReloadPlugin(pluginID string) error
	InstallPlugin(pluginID string) error
	UninstallPlugin(pluginID string) error
	
	// 执行
	Execute(ctx context.Context, pluginID string, request PluginRequest) (PluginResponse, error)
	RouteByChannel(ctx context.Context, channel string, request PluginRequest) (PluginResponse, error)
	
	// 查询
	GetPlugin(pluginID string) (Runtime, error)
	ListPlugins() []PluginMetadata
	GetPluginsByType(pluginType PluginType) []PluginMetadata
	GetPluginsByChannel(channel string) []PluginMetadata
	
	// 事件订阅
	SubscribeEvents(callback func(event PluginEvent))
}

// NewPluginRequest 创建新的插件请求
func NewPluginRequest(action, channel string, payload map[string]interface{}) PluginRequest {
	return PluginRequest{
		ID:        generateRequestID(),
		Action:    action,
		Channel:   channel,
		Payload:   payload,
		Timestamp: time.Now().UnixMilli(),
		Context:   make(map[string]interface{}),
	}
}

func generateRequestID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(result)
}

// ToJSON 转换为JSON
func (r PluginRequest) ToJSON() ([]byte, error) {
	return json.Marshal(r)
}

// FromJSON 从JSON解析
func (r *PluginRequest) FromJSON(data []byte) error {
	return json.Unmarshal(data, r)
}

// ToJSON 转换为JSON
func (r PluginResponse) ToJSON() ([]byte, error) {
	return json.Marshal(r)
}

// FromJSON 从JSON解析
func (r *PluginResponse) FromJSON(data []byte) error {
	return json.Unmarshal(data, r)
}
