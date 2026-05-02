package main

import (
	"context"
	"fmt"
	"time"

	"github.com/openclaw/mobot/internal/plugins/hybrid"
)

// ExampleGoPlugin 示例Go原生插件
type ExampleGoPlugin struct {
	*hybrid.BaseGoPlugin
}

// NewExampleGoPlugin 创建示例插件
func NewExampleGoPlugin() *ExampleGoPlugin {
	metadata := hybrid.PluginMetadata{
		ID:          "go-example",
		Name:        "Go Example Plugin",
		Description: "A high-performance Go native plugin example",
		Version:     "1.0.0",
		Author:      "mobot",
		Type:        hybrid.PluginTypeGo,
		Channels:    []string{"example", "test"},
		Config: map[string]interface{}{
			"greeting": "Hello from Go!",
		},
	}
	
	return &ExampleGoPlugin{
		BaseGoPlugin: hybrid.NewBaseGoPlugin(metadata),
	}
}

// Execute 执行插件逻辑
func (p *ExampleGoPlugin) Execute(ctx context.Context, request hybrid.PluginRequest) (hybrid.PluginResponse, error) {
	// 获取配置
	config := p.GetMetadata().Config
	greeting := "Hello"
	if g, ok := config["greeting"].(string); ok {
		greeting = g
	}
	
	// 处理请求
	action := request.Action
	payload := request.Payload
	
	var result map[string]interface{}
	
	switch action {
	case "echo":
		// 回声测试
		result = map[string]interface{}{
			"message":   payload["message"],
			"timestamp": time.Now().Unix(),
			"greeting":  greeting,
		}
		
	case "ping":
		// 性能测试
		start := time.Now()
		// 模拟一些计算
		sum := 0
		for i := 0; i < 1000000; i++ {
			sum += i
		}
		duration := time.Since(start)
		
		result = map[string]interface{}{
			"status":    "pong",
			"duration":  duration.Milliseconds(),
			"sum":       sum,
		}
		
	case "info":
		// 返回插件信息
		metadata := p.GetMetadata()
		stats := p.GetStats()
		
		result = map[string]interface{}{
			"id":          metadata.ID,
			"name":        metadata.Name,
			"version":     metadata.Version,
			"type":        metadata.Type,
			"channels":    metadata.Channels,
			"status":      p.GetStatus(),
			"stats":       stats,
		}
		
	default:
		return hybrid.PluginResponse{
			RequestID: request.ID,
			Success:   false,
			Error:     fmt.Sprintf("unknown action: %s", action),
			Timestamp: time.Now().UnixMilli(),
		}, fmt.Errorf("unknown action: %s", action)
	}
	
	return hybrid.PluginResponse{
		RequestID: request.ID,
		Success:   true,
		Data:      result,
		Timestamp: time.Now().UnixMilli(),
	}, nil
}

// main函数用于独立测试
func main() {
	plugin := NewExampleGoPlugin()
	
	ctx := context.Background()
	if err := plugin.Init(ctx, nil); err != nil {
		fmt.Printf("Failed to init plugin: %v\n", err)
		return
	}
	
	if err := plugin.Start(); err != nil {
		fmt.Printf("Failed to start plugin: %v\n", err)
		return
	}
	
	// 测试echo
	request := hybrid.NewPluginRequest("echo", "example", map[string]interface{}{
		"message": "Hello World",
	})
	
	response, err := plugin.Execute(ctx, request)
	if err != nil {
		fmt.Printf("Execute error: %v\n", err)
		return
	}
	
	fmt.Printf("Response: %+v\n", response)
}
