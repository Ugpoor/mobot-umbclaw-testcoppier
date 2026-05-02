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

// NodeIsolatedManager Node.js独立进程管理器
type NodeIsolatedManager struct {
	pluginsPath string
	nodePath    string
	
	// 每个插件一个进程
	processes map[string]*PluginProcess
	
	mqttClient *infrastructure.MQTTClient
	logger     *infrastructure.Logger
	
	mu     sync.RWMutex
	ctx    context.Context
	cancel context.CancelFunc
}

// PluginProcess 插件进程
type PluginProcess struct {
	PluginID    string
	Metadata    PluginMetadata
	Cmd         *exec.Cmd
	Status      PluginStatus
	StartTime   int64
	RestartCount int
	
	// 响应通道
	responseCh map[string]chan PluginResponse
	mu         sync.RWMutex
}

// NewNodeIsolatedManager 创建Node.js独立进程管理器
func NewNodeIsolatedManager(pluginsPath, nodePath string, mqttClient *infrastructure.MQTTClient, logger *infrastructure.Logger) *NodeIsolatedManager {
	return &NodeIsolatedManager{
		pluginsPath: pluginsPath,
		nodePath:    nodePath,
		processes:   make(map[string]*PluginProcess),
		mqttClient:  mqttClient,
		logger:      logger,
	}
}

// Init 初始化
func (m *NodeIsolatedManager) Init() error {
	m.ctx, m.cancel = context.WithCancel(context.Background())
	return nil
}

// Start 启动管理器
func (m *NodeIsolatedManager) Start() error {
	// 订阅响应主题
	go m.subscribeResponses()
	return nil
}

// Stop 停止管理器
func (m *NodeIsolatedManager) Stop() error {
	if m.cancel != nil {
		m.cancel()
	}
	
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 停止所有插件进程
	for _, proc := range m.processes {
		m.stopProcess(proc)
	}
	
	return nil
}

// LoadPlugin 加载插件（启动独立进程）
func (m *NodeIsolatedManager) LoadPlugin(metadata PluginMetadata) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.processes[metadata.ID]; exists {
		return fmt.Errorf("plugin already loaded: %s", metadata.ID)
	}
	
	proc := &PluginProcess{
		PluginID:     metadata.ID,
		Metadata:     metadata,
		Status:       PluginStatusLoading,
		responseCh:   make(map[string]chan PluginResponse),
	}
	
	if err := m.startProcess(proc); err != nil {
		return fmt.Errorf("failed to start plugin process: %w", err)
	}
	
	m.processes[metadata.ID] = proc
	return nil
}

// UnloadPlugin 卸载插件（停止进程）
func (m *NodeIsolatedManager) UnloadPlugin(pluginID string) error {
	m.mu.Lock()
	proc, exists := m.processes[pluginID]
	if !exists {
		m.mu.Unlock()
		return fmt.Errorf("plugin not loaded: %s", pluginID)
	}
	
	delete(m.processes, pluginID)
	m.mu.Unlock()
	
	m.stopProcess(proc)
	return nil
}

// ReloadPlugin 重新加载插件
func (m *NodeIsolatedManager) ReloadPlugin(pluginID string) error {
	m.mu.RLock()
	proc, exists := m.processes[pluginID]
	m.mu.RUnlock()
	
	if !exists {
		return fmt.Errorf("plugin not loaded: %s", pluginID)
	}
	
	// 停止旧进程
	m.stopProcess(proc)
	
	// 启动新进程
	proc.RestartCount++
	proc.Status = PluginStatusLoading
	proc.StartTime = 0
	
	if err := m.startProcess(proc); err != nil {
		return fmt.Errorf("failed to restart plugin: %w", err)
	}
	
	m.mu.Lock()
	m.processes[pluginID] = proc
	m.mu.Unlock()
	
	return nil
}

// Execute 执行插件
func (m *NodeIsolatedManager) Execute(ctx context.Context, pluginID string, request PluginRequest) (PluginResponse, error) {
	m.mu.RLock()
	proc, exists := m.processes[pluginID]
	m.mu.RUnlock()
	
	if !exists {
		return PluginResponse{}, fmt.Errorf("plugin not found: %s", pluginID)
	}
	
	if proc.Status != PluginStatusActive {
		return PluginResponse{}, fmt.Errorf("plugin not active: %s", pluginID)
	}
	
	// 创建响应通道
	responseChan := make(chan PluginResponse, 1)
	proc.mu.Lock()
	proc.responseCh[request.ID] = responseChan
	proc.mu.Unlock()
	
	defer func() {
		proc.mu.Lock()
		delete(proc.responseCh, request.ID)
		proc.mu.Unlock()
	}()
	
	// 发送执行命令
	cmd := map[string]interface{}{
		"action":  "execute",
		"request": request,
	}
	
	topic := fmt.Sprintf("mobot/plugin/%s/command", pluginID)
	data, _ := json.Marshal(cmd)
	
	if err := m.mqttClient.Publish(topic, data); err != nil {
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
func (m *NodeIsolatedManager) GetLoadedPlugins() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	plugins := make([]string, 0, len(m.processes))
	for id := range m.processes {
		plugins = append(plugins, id)
	}
	return plugins
}

// GetPluginStatus 获取插件状态
func (m *NodeIsolatedManager) GetPluginStatus(pluginID string) PluginStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	if proc, exists := m.processes[pluginID]; exists {
		return proc.Status
	}
	return PluginStatusInactive
}

// IsPluginHealthy 检查插件健康
func (m *NodeIsolatedManager) IsPluginHealthy(pluginID string) bool {
	m.mu.RLock()
	proc, exists := m.processes[pluginID]
	m.mu.RUnlock()
	
	if !exists {
		return false
	}
	
	if proc.Cmd == nil || proc.Cmd.Process == nil {
		return false
	}
	
	// 检查进程是否存在
	process, err := os.FindProcess(proc.Cmd.Process.Pid)
	if err != nil {
		return false
	}
	
	err = process.Signal(os.Signal(nil))
	return err == nil
}

// startProcess 启动插件进程
func (m *NodeIsolatedManager) startProcess(proc *PluginProcess) error {
	// 创建插件启动脚本
	scriptPath, err := m.createPluginScript(proc.Metadata)
	if err != nil {
		return err
	}
	
	// 启动Node.js进程
	proc.Cmd = exec.Command(m.nodePath, scriptPath)
	proc.Cmd.Stdout = os.Stdout
	proc.Cmd.Stderr = os.Stderr
	
	if err := proc.Cmd.Start(); err != nil {
		return fmt.Errorf("failed to start node process: %w", err)
	}
	
	proc.StartTime = time.Now().Unix()
	proc.Status = PluginStatusActive
	
	m.logger.Info("Plugin %s started with PID: %d (restart count: %d)", 
		proc.PluginID, proc.Cmd.Process.Pid, proc.RestartCount)
	
	// 监控进程
	go m.monitorProcess(proc)
	
	return nil
}

// stopProcess 停止插件进程
func (m *NodeIsolatedManager) stopProcess(proc *PluginProcess) {
	proc.Status = PluginStatusStopping
	
	if proc.Cmd != nil && proc.Cmd.Process != nil {
		// 优雅停止
		proc.Cmd.Process.Signal(os.Interrupt)
		time.Sleep(500 * time.Millisecond)
		
		// 强制终止
		if proc.Cmd.Process != nil {
			proc.Cmd.Process.Kill()
		}
	}
	
	proc.Status = PluginStatusInactive
	m.logger.Info("Plugin %s stopped", proc.PluginID)
}

// monitorProcess 监控进程
func (m *NodeIsolatedManager) monitorProcess(proc *PluginProcess) {
	if proc.Cmd == nil {
		return
	}
	
	err := proc.Cmd.Wait()
	
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 检查是否还在进程列表中（可能已被手动卸载）
	if _, exists := m.processes[proc.PluginID]; !exists {
		return
	}
	
	if err != nil {
		m.logger.Error("Plugin %s process exited with error: %v", proc.PluginID, err)
		proc.Status = PluginStatusError
		
		// 自动重启（最多3次）
		if proc.RestartCount < 3 {
			m.logger.Info("Restarting plugin %s (attempt %d/3)", proc.PluginID, proc.RestartCount+1)
			time.Sleep(2 * time.Second)
			proc.RestartCount++
			if err := m.startProcess(proc); err != nil {
				m.logger.Error("Failed to restart plugin %s: %v", proc.PluginID, err)
			}
		}
	} else {
		proc.Status = PluginStatusInactive
	}
}

// createPluginScript 创建插件启动脚本
func (m *NodeIsolatedManager) createPluginScript(metadata PluginMetadata) (string, error) {
	script := fmt.Sprintf(`const MQTT = require('mqtt');
const path = require('path');

const PLUGIN_ID = '%s';
const PLUGIN_PATH = path.join(__dirname, '%s', 'index.js');

class IsolatedPlugin {
  constructor() {
    this.mqtt = MQTT.connect('mqtt://localhost:1883');
    this.plugin = null;
    
    this.mqtt.on('connect', () => {
      console.log('Isolated plugin ' + PLUGIN_ID + ' connected to MQTT');
      this.loadPlugin();
      this.subscribeCommands();
    });
  }
  
  async loadPlugin() {
    try {
      const PluginClass = require(PLUGIN_PATH);
      this.plugin = new PluginClass();
      
      await this.plugin.init({
        mqtt: this.mqtt,
        pluginId: PLUGIN_ID
      });
      
      console.log('Plugin ' + PLUGIN_ID + ' loaded');
    } catch (error) {
      console.error('Failed to load plugin ' + PLUGIN_ID + ':', error);
      process.exit(1);
    }
  }
  
  subscribeCommands() {
    const topic = 'mobot/plugin/' + PLUGIN_ID + '/command';
    this.mqtt.subscribe(topic);
    
    this.mqtt.on('message', (t, message) => {
      if (t === topic) {
        const cmd = JSON.parse(message.toString());
        this.handleCommand(cmd);
      }
    });
  }
  
  async handleCommand(cmd) {
    if (cmd.action === 'execute' && this.plugin) {
      try {
        const result = await this.plugin.execute(cmd.request);
        this.publishResponse(cmd.request.id, { success: true, data: result });
      } catch (error) {
        this.publishResponse(cmd.request.id, { success: false, error: error.message });
      }
    }
  }
  
  publishResponse(requestId, response) {
    const topic = 'mobot/plugin/' + PLUGIN_ID + '/response';
    this.mqtt.publish(topic, JSON.stringify({
      request_id: requestId,
      ...response,
      timestamp: Date.now()
    }));
  }
}

const isolatedPlugin = new IsolatedPlugin();

process.on('SIGINT', () => {
  console.log('Shutting down isolated plugin ' + PLUGIN_ID);
  if (isolatedPlugin.plugin && isolatedPlugin.plugin.destroy) {
    isolatedPlugin.plugin.destroy();
  }
  isolatedPlugin.mqtt.end();
  process.exit(0);
});
`, metadata.ID, metadata.Path)

	scriptPath := filepath.Join(m.pluginsPath, fmt.Sprintf("plugin-%s.js", metadata.ID))
	if err := os.WriteFile(scriptPath, []byte(script), 0644); err != nil {
		return "", err
	}
	
	return scriptPath, nil
}

// subscribeResponses 订阅响应
func (m *NodeIsolatedManager) subscribeResponses() {
	// 订阅所有插件的响应
	m.mqttClient.RegisterCallback("mobot/plugin/+/response", func(topic string, payload []byte) {
		var response PluginResponse
		if err := json.Unmarshal(payload, &response); err != nil {
			return
		}
		
		// 从topic中提取pluginID
		// topic格式: mobot/plugin/{pluginId}/response
		var pluginID string
		fmt.Sscanf(topic, "mobot/plugin/%s/response", &pluginID)
		
		m.mu.RLock()
		proc, exists := m.processes[pluginID]
		m.mu.RUnlock()
		
		if !exists {
			return
		}
		
		proc.mu.RLock()
		ch, exists := proc.responseCh[response.RequestID]
		proc.mu.RUnlock()
		
		if exists {
			select {
			case ch <- response:
			default:
			}
		}
	})
}
