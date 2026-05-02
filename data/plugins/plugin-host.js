const MQTT = require('mqtt');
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
