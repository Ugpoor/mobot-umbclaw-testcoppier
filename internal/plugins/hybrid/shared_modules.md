# 共享 Node Modules 架构

## 概述

mobot 的混合插件系统中，所有运行在 **Node.js 共享单进程** 中的插件共用同一个 `node_modules` 目录。这种设计有以下优势：

1. **节省磁盘空间** - 避免每个插件重复安装相同依赖
2. **内存共享** - 相同依赖只加载一次，节省内存
3. **版本一致性** - 所有插件使用相同版本的依赖
4. **快速启动** - 无需为每个插件单独安装依赖

## 架构图

```
┌─────────────────────────────────────────────────────────────┐
│                    Node.js Shared Host                       │
│                    (单进程共享宿主)                           │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐          │
│  │   Plugin A  │  │   Plugin B  │  │   Plugin C  │          │
│  │  (discord)  │  │ (telegram)  │  │   (slack)   │          │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘          │
│         │                │                │                 │
│         └────────────────┼────────────────┘                 │
│                          │                                  │
│                    ┌─────┴─────┐                            │
│                    │  require() │  ← 共享模块解析器           │
│                    └─────┬─────┘                            │
│                          │                                  │
│  ┌───────────────────────┼───────────────────────────────┐  │
│  │                       ▼                                │  │
│  │  ┌─────────────────────────────────────────────────┐   │  │
│  │  │         Shared node_modules Directory            │   │  │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐        │   │  │
│  │  │  │  mqtt    │ │  axios   │ │  lodash  │  ...   │   │  │
│  │  │  └──────────┘ └──────────┘ └──────────┘        │   │  │
│  │  └─────────────────────────────────────────────────┘   │  │
│  └────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

## 工作原理

### 1. 模块解析劫持

宿主脚本启动时，会劫持 Node.js 的模块解析机制：

```javascript
const originalResolveFilename = Module._resolveFilename;

Module._resolveFilename = function(request, parent, isMain) {
  // 相对路径保持原样
  if (request.startsWith('.') || request.startsWith('/')) {
    return originalResolveFilename.call(this, request, parent, isMain);
  }
  
  // 优先从共享 node_modules 解析
  try {
    const sharedPath = path.join(sharedNodeModulesPath, request);
    return originalResolveFilename.call(this, sharedPath, parent, isMain);
  } catch (e) {
    // 回退到默认解析
    return originalResolveFilename.call(this, request, parent, isMain);
  }
};
```

### 2. 插件加载

加载插件时，创建独立的模块上下文，但共享 `node_modules`：

```javascript
async loadPlugin(metadata) {
  // 插件代码路径
  const pluginCodePath = path.join(__dirname, metadata.path);
  
  // 创建插件模块，使用共享的 node_modules
  const pluginModule = new Module(path.join(pluginCodePath, 'index.js'), module);
  pluginModule.paths = [this.sharedNodeModulesPath];
  
  // 加载插件代码
  pluginModule.require(pluginPath);
}
```

### 3. 依赖注入

插件初始化时，注入自定义的 `require` 函数：

```javascript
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
```

## 目录结构

```
plugins/
├── node_modules/              # 共享依赖目录
│   ├── mqtt/
│   ├── axios/
│   ├── lodash/
│   └── ...
├── package.json               # 共享依赖清单
├── plugin-host.js             # 宿主脚本
│
├── discord/                   # 插件 A
│   ├── index.js
│   └── package.json          # 声明依赖，但不安装
│
├── telegram/                  # 插件 B
│   ├── index.js
│   └── package.json
│
└── slack/                     # 插件 C
    ├── index.js
    └── package.json
```

## 依赖管理

### 自动收集依赖

系统会自动扫描所有插件的 `package.json`，收集依赖：

```go
// 收集所有插件的依赖
deps := manager.CollectDependencies()
// 结果: {"mqtt": "^5.0.3", "axios": "^1.0.0", "lodash": "^4.17.0"}
```

### 依赖冲突处理

当多个插件依赖不同版本的同一个包时：

1. **警告日志** - 记录版本冲突
2. **使用最新版本** - 自动选择最高版本
3. **手动覆盖** - 可在配置中指定版本

```go
// 冲突示例
// Plugin A: axios@1.0.0
// Plugin B: axios@1.2.0
// 结果: 使用 axios@1.2.0，并记录警告
```

### 安装依赖

```bash
# 自动安装所有收集的依赖
cd plugins && npm install

# 或添加单个依赖
npm install axios@1.2.0
```

## API 使用

### 在 HybridManager 中管理共享依赖

```go
// 获取共享宿主
sharedHost := manager.nodeSharedHost

// 安装新依赖
err := sharedHost.InstallSharedDependency("axios", "1.2.0")

// 列出所有依赖
deps, err := sharedHost.ListSharedDependencies()
// 输出: ["axios@1.2.0", "lodash@4.17.21", "mqtt@5.0.3"]

// 同步插件依赖到共享目录
err := sharedHost.SyncPluginDependencies("./plugins/discord")
```

### 使用 SharedModulesManager

```go
// 创建管理器
modulesMgr := hybrid.NewSharedModulesManager(
    "./plugins",
    "node",
    logger,
)

// 初始化共享目录
err := modulesMgr.InitSharedModules()

// 收集所有插件依赖
deps, err := modulesMgr.CollectDependencies()

// 安装依赖
err := modulesMgr.InstallDependencies()

// 添加单个依赖
err := modulesMgr.AddDependency("axios", "1.2.0")

// 检查依赖是否已安装
if modulesMgr.HasDependency("axios") {
    path := modulesMgr.GetDependencyPath("axios")
    // 输出: ./plugins/node_modules/axios
}
```

## 插件开发指南

### 编写插件代码

插件代码无需关心 `node_modules` 位置，正常使用 `require`：

```javascript
// plugins/discord/index.js
const axios = require('axios');
const mqtt = require('mqtt');

class DiscordPlugin {
  async init(context) {
    this.mqtt = context.mqtt;
    this.metadata = context.metadata;
    // 也可以使用 context.require 明确从共享目录加载
    this.axios = context.require('axios');
  }
  
  async execute(request) {
    // 使用 axios 发送 HTTP 请求
    const response = await axios.get('https://api.example.com');
    return response.data;
  }
}

module.exports = DiscordPlugin;
```

### 声明依赖

在插件的 `package.json` 中声明依赖：

```json
{
  "name": "discord-plugin",
  "version": "1.0.0",
  "dependencies": {
    "axios": "^1.0.0",
    "ws": "^8.0.0"
  }
}
```

**注意**：不需要运行 `npm install`，依赖会由系统自动安装到共享目录。

## 与独立进程的对比

| 特性 | 共享进程 (NodeShared) | 独立进程 (NodeIsolated) |
|------|----------------------|------------------------|
| node_modules | 共享同一个 | 每个进程独立 |
| 内存占用 | 低（共享依赖） | 高（重复加载） |
| 磁盘占用 | 低（一份依赖） | 高（多份依赖） |
| 依赖冲突 | 需要版本统一 | 每个插件独立 |
| 启动速度 | 快 | 慢（需安装依赖） |
| 适用场景 | 稳定插件 | 实验性/隔离需求 |

## 故障排除

### 依赖找不到

```
Error: Cannot find module 'xxx'
```

**解决**：
1. 检查插件的 `package.json` 是否声明了该依赖
2. 运行 `SyncPluginDependencies` 同步依赖
3. 手动安装：`npm install xxx`

### 版本冲突

```
Warning: Dependency conflict: axios@1.0.0 vs 1.2.0
```

**解决**：
1. 系统会自动使用最新版本
2. 如需特定版本，在根 `package.json` 中锁定版本
3. 将冲突插件迁移到独立进程

### 内存泄漏

共享进程中的某个插件可能导致内存泄漏。

**解决**：
1. 使用健康检查监控内存使用
2. 设置故障转移策略为 `Isolate`
3. 重启共享宿主

## 最佳实践

1. **核心依赖预装** - 在根 `package.json` 中预装常用依赖（mqtt、axios、lodash）
2. **版本范围** - 使用 `^` 允许小版本更新，但锁定主版本
3. **定期清理** - 使用 `CleanUnusedDependencies` 清理未使用的依赖
4. **监控冲突** - 关注日志中的依赖冲突警告
5. **隔离不稳定插件** - 将实验性插件放在独立进程中
