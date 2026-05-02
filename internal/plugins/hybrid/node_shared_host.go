package hybrid

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/openclaw/mobot/internal/infrastructure"
)

// NodeSharedHost Node.js共享进程宿主
type NodeSharedHost struct {
	pluginsPath string
	nodePath    string
	hostScript  string
	
	cmd        *exec.Cmd
	mqttClient *infrastructure.MQTTClient
	logger     *infrastructure.Logger
	
	// 共享模块管理器
	modulesMgr *SharedModulesManager
	
	// 插件状态
	plugins    map[string]*PluginMetadata
	status     map[string]PluginStatus
	
	// 响应通道
	responseCh map[string]chan PluginResponse
	
	mu         sync.RWMutex
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewNodeSharedHost 创建Node.js共享宿主
func NewNodeSharedHost(pluginsPath, nodePath string, mqttClient *infrastructure.MQTTClient, logger *infrastructure.Logger) *NodeSharedHost {
	host := &NodeSharedHost{
		pluginsPath: pluginsPath,
		nodePath:    nodePath,
		mqttClient:  mqttClient,
		logger:      logger,
		plugins:     make(map[string]*PluginMetadata),
		status:      make(map[string]PluginStatus),
		responseCh:  make(map[string]chan PluginResponse),
	}
	
	// 创建共享模块管理器
	host.modulesMgr = NewSharedModulesManager(pluginsPath, nodePath, logger)
	
	return host
}

// Init 初始化
func (h *NodeSharedHost) Init() error {
	h.ctx, h.cancel = context.WithCancel(context.Background())
	
	// 初始化共享 node_modules
	if err := h.modulesMgr.InitSharedModules(); err != nil {
		return fmt.Errorf("failed to init shared modules: %w", err)
	}
	
	// 创建宿主脚本
	if err := h.createHostScript(); err != nil {
		return fmt.Errorf("failed to create host script: %w", err)
	}
	
	return nil
}

// Start 启动宿主
func (h *NodeSharedHost) Start() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if h.cmd != nil && h.cmd.Process != nil {
		return fmt.Errorf("host already running")
	}
	
	// 安装共享依赖（如果尚未安装）
	if err := h.modulesMgr.InstallDependencies(); err != nil {
		h.logger.Warn("Failed to install shared dependencies: %v", err)
		// 继续启动，因为可能依赖已经存在
	}
	
	// 启动Node.js宿主进程
	// 使用相对于工作目录的路径（只传递文件名）
	h.cmd = exec.Command(h.nodePath, "plugin-host.js")
	h.cmd.Stdout = os.Stdout
	h.cmd.Stderr = os.Stderr
	h.cmd.Dir = h.pluginsPath
	
	if err := h.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start node host: %w", err)
	}
	
	h.logger.Info("Node.js shared host started with PID: %d", h.cmd.Process.Pid)
	
	// 订阅响应主题
	go h.subscribeResponses()
	
	// 等待宿主就绪
	time.Sleep(500 * time.Millisecond)
	
	return nil
}

// Stop 停止宿主
func (h *NodeSharedHost) Stop() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if h.cancel != nil {
		h.cancel()
	}
	
	if h.cmd != nil && h.cmd.Process != nil {
		// 优雅停止
		h.cmd.Process.Signal(os.Interrupt)
		time.Sleep(1 * time.Second)
		
		// 强制终止
		if h.cmd.Process != nil {
			h.cmd.Process.Kill()
		}
	}
	
	h.logger.Info("Node.js shared host stopped")
	return nil
}

// LoadPlugin 加载插件
func (h *NodeSharedHost) LoadPlugin(metadata PluginMetadata) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if _, exists := h.plugins[metadata.ID]; exists {
		return fmt.Errorf("plugin already loaded: %s", metadata.ID)
	}
	
	// 发送加载命令
	cmd := map[string]interface{}{
		"action":   "load",
		"pluginId": metadata.ID,
		"metadata": metadata,
	}
	
	if err := h.publishCommand(cmd); err != nil {
		return err
	}
	
	h.plugins[metadata.ID] = &metadata
	h.status[metadata.ID] = PluginStatusLoading
	
	return nil
}

// UnloadPlugin 卸载插件
func (h *NodeSharedHost) UnloadPlugin(pluginID string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if _, exists := h.plugins[pluginID]; !exists {
		return fmt.Errorf("plugin not loaded: %s", pluginID)
	}
	
	cmd := map[string]interface{}{
		"action":   "unload",
		"pluginId": pluginID,
	}
	
	if err := h.publishCommand(cmd); err != nil {
		return err
	}
	
	delete(h.plugins, pluginID)
	delete(h.status, pluginID)
	
	return nil
}

// ReloadPlugin 重新加载插件
func (h *NodeSharedHost) ReloadPlugin(pluginID string) error {
	if err := h.UnloadPlugin(pluginID); err != nil {
		return err
	}
	
	h.mu.RLock()
	metadata, exists := h.plugins[pluginID]
	h.mu.RUnlock()
	
	if !exists {
		return fmt.Errorf("plugin metadata not found: %s", pluginID)
	}
	
	return h.LoadPlugin(*metadata)
}

// Execute 执行插件
func (h *NodeSharedHost) Execute(ctx context.Context, pluginID string, request PluginRequest) (PluginResponse, error) {
	h.mu.RLock()
	status, exists := h.status[pluginID]
	h.mu.RUnlock()
	
	if !exists {
		return PluginResponse{}, fmt.Errorf("plugin not found: %s", pluginID)
	}
	
	if status != PluginStatusActive {
		return PluginResponse{}, fmt.Errorf("plugin not active: %s", pluginID)
	}
	
	// 创建响应通道
	responseChan := make(chan PluginResponse, 1)
	h.mu.Lock()
	h.responseCh[request.ID] = responseChan
	h.mu.Unlock()
	
	defer func() {
		h.mu.Lock()
		delete(h.responseCh, request.ID)
		h.mu.Unlock()
	}()
	
	// 发送执行命令
	cmd := map[string]interface{}{
		"action":   "execute",
		"pluginId": pluginID,
		"request":  request,
	}
	
	if err := h.publishCommand(cmd); err != nil {
		return PluginResponse{}, err
	}
	
	// 等待响应
	select {
	case response := <-responseChan:
		return response, nil
	case <-ctx.Done():
		return PluginResponse{}, ctx.Err()
	case <-time.After(30 * time.Second):
		return PluginResponse{}, fmt.Errorf("execution timeout")
	}
}

// GetLoadedPlugins 获取已加载插件列表
func (h *NodeSharedHost) GetLoadedPlugins() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	
	plugins := make([]string, 0, len(h.plugins))
	for id := range h.plugins {
		plugins = append(plugins, id)
	}
	return plugins
}

// GetPluginStatus 获取插件状态
func (h *NodeSharedHost) GetPluginStatus(pluginID string) PluginStatus {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.status[pluginID]
}

// ==================== 共享模块管理接口 ====================

// GetSharedModulesManager 获取共享模块管理器
func (h *NodeSharedHost) GetSharedModulesManager() *SharedModulesManager {
	return h.modulesMgr
}

// InstallSharedDependency 安装共享依赖
func (h *NodeSharedHost) InstallSharedDependency(name, version string) error {
	return h.modulesMgr.AddDependency(name, version)
}

// ListSharedDependencies 列出所有共享依赖
func (h *NodeSharedHost) ListSharedDependencies() ([]string, error) {
	return h.modulesMgr.ListDependencies()
}

// SyncPluginDependencies 同步插件依赖到共享目录
func (h *NodeSharedHost) SyncPluginDependencies(pluginPath string) error {
	return h.modulesMgr.SyncPluginDependencies(pluginPath)
}

// IsHealthy 检查宿主健康
func (h *NodeSharedHost) IsHealthy() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	
	if h.cmd == nil || h.cmd.Process == nil {
		return false
	}
	
	// 检查进程是否存在
	process, err := os.FindProcess(h.cmd.Process.Pid)
	if err != nil {
		return false
	}
	
	// 发送信号0检查进程状态
	err = process.Signal(os.Signal(nil))
	return err == nil
}

// publishCommand 发布命令
func (h *NodeSharedHost) publishCommand(cmd map[string]interface{}) error {
	data, err := json.Marshal(cmd)
	if err != nil {
		return err
	}
	
	return h.mqttClient.Publish("mobot/plugin/host/command", data)
}

// subscribeResponses 订阅响应
func (h *NodeSharedHost) subscribeResponses() {
	h.mqttClient.RegisterCallback("mobot/plugin/host/response", func(topic string, payload []byte) {
		var response PluginResponse
		if err := json.Unmarshal(payload, &response); err != nil {
			h.logger.Error("Failed to unmarshal response: %v", err)
			return
		}
		
		h.mu.RLock()
		ch, exists := h.responseCh[response.RequestID]
		h.mu.RUnlock()
		
		if exists {
			select {
			case ch <- response:
			default:
			}
		}
	})
	
	// 订阅状态更新
	h.mqttClient.RegisterCallback("mobot/plugin/host/status", func(topic string, payload []byte) {
		var status map[string]PluginStatus
		if err := json.Unmarshal(payload, &status); err != nil {
			return
		}
		
		h.mu.Lock()
		for id, s := range status {
			h.status[id] = s
		}
		h.mu.Unlock()
	})
}

// createHostScript 创建宿主脚本
func (h *NodeSharedHost) createHostScript() error {
	script := `const MQTT = require('mqtt');
const path = require('path');
const Module = require('module');

class PluginHost {
  constructor() {
    this.plugins = new Map();
    this.mqtt = MQTT.connect('mqtt://localhost:1883');
    
    // 设置共享的 node_modules 路径
    this.sharedNodeModulesPath = path.join(__dirname, 'node_modules');
    
    // 修改 Module 的加载逻辑，使其优先从共享 node_modules 加载
    this.setupSharedModules();
    
    this.mqtt.on('connect', () => {
      console.log('Plugin Host connected to MQTT');
      this.subscribeToCommands();
    });
  }
  
  setupSharedModules() {
    const originalResolveFilename = Module._resolveFilename;
    const sharedNodeModulesPath = this.sharedNodeModulesPath;
    
    Module._resolveFilename = function(request, parent, isMain) {
      // 如果是相对路径或绝对路径，保持原样
      if (request.startsWith('.') || request.startsWith('/')) {
        return originalResolveFilename.call(this, request, parent, isMain);
      }
      
      // 尝试从共享 node_modules 解析
      try {
        const sharedPath = path.join(sharedNodeModulesPath, request);
        return originalResolveFilename.call(this, sharedPath, parent, isMain);
      } catch (e) {
        // 如果共享目录没有，回退到默认解析
        return originalResolveFilename.call(this, request, parent, isMain);
      }
    };
  }
  
  subscribeToCommands() {
    this.mqtt.subscribe('mobot/plugin/host/command');
    this.mqtt.on('message', (topic, message) => {
      const cmd = JSON.parse(message.toString());
      this.handleCommand(cmd);
    });
  }
  
  async handleCommand(cmd) {
    switch (cmd.action) {
      case 'load':
        await this.loadPlugin(cmd.metadata);
        break;
      case 'unload':
        await this.unloadPlugin(cmd.pluginId);
        break;
      case 'execute':
        await this.executePlugin(cmd.pluginId, cmd.request);
        break;
    }
  }
  
  async loadPlugin(metadata) {
    try {
      // 插件代码路径
      const pluginCodePath = path.join(__dirname, metadata.path);
      
      // 创建插件模块，使用共享的 node_modules
      const pluginModule = new Module(path.join(pluginCodePath, 'index.js'), module);
      pluginModule.paths = [this.sharedNodeModulesPath];
      
      // 加载插件代码
      const pluginPath = path.join(pluginCodePath, 'index.js');
      pluginModule.require(pluginPath);
      
      const PluginClass = pluginModule.exports;
      const plugin = new PluginClass();
      
      await plugin.init({
        mqtt: this.mqtt,
        metadata: metadata,
        require: (id) => {
          // 优先从共享 node_modules 加载
          try {
            return require(path.join(this.sharedNodeModulesPath, id));
          } catch (e) {
            return require(id);
          }
        }
      });
      
      this.plugins.set(metadata.id, plugin);
      this.publishStatus(metadata.id, 'active');
      console.log('Plugin loaded:', metadata.id);
    } catch (error) {
      console.error('Failed to load plugin:', error);
      this.publishStatus(metadata.id, 'error');
    }
  }
  
  async unloadPlugin(pluginId) {
    const plugin = this.plugins.get(pluginId);
    if (plugin) {
      if (plugin.destroy) {
        await plugin.destroy();
      }
      this.plugins.delete(pluginId);
      this.publishStatus(pluginId, 'inactive');
    }
  }
  
  async executePlugin(pluginId, request) {
    const plugin = this.plugins.get(pluginId);
    if (!plugin) {
      this.publishResponse(request.id, { success: false, error: 'Plugin not found' });
      return;
    }
    
    try {
      const result = await plugin.execute(request);
      this.publishResponse(request.id, { success: true, data: result });
    } catch (error) {
      this.publishResponse(request.id, { success: false, error: error.message });
    }
  }
  
  publishResponse(requestId, response) {
    this.mqtt.publish('mobot/plugin/host/response', JSON.stringify({
      request_id: requestId,
      ...response,
      timestamp: Date.now()
    }));
  }
  
  publishStatus(pluginId, status) {
    this.mqtt.publish('mobot/plugin/host/status', JSON.stringify({
      [pluginId]: status
    }));
  }
}

const host = new PluginHost();

// 保持运行
process.on('SIGINT', () => {
  console.log('Shutting down plugin host...');
  host.mqtt.end();
  process.exit(0);
});
`

	h.hostScript = filepath.Join(h.pluginsPath, "plugin-host.js")
	return os.WriteFile(h.hostScript, []byte(script), 0644)
}
