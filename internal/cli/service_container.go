package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/openclaw/mobot/internal/application"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
	"github.com/openclaw/mobot/internal/plugins/hybrid"
	"github.com/openclaw/mobot/internal/skills"
	"github.com/openclaw/mobot/internal/tools"
)

// ServiceContainer 服务容器，统一管理所有服务
type ServiceContainer struct {
	// 核心服务
	AgentService         *application.AgentService
	SessionService       *application.SessionService
	SkillService         *application.SkillService
	SkillExecutor        *application.SkillExecutor
	TaskService          *application.TaskService
	ChannelService       *application.ChannelService
	GatewayService       *application.GatewayService
	I18nService          *application.I18nService
	SchedulerService     *application.SchedulerService
	CompactionService    *application.CompactionService
	MemorySearchService  *application.MemorySearchService
	MemoryManager        *application.MemoryManager
	SubagentService      *application.SubagentService

	// 插件管理器 - 使用混合架构
	PluginManager   hybrid.Manager

	// 管理器
	SkillManager    *skills.Manager
	ToolManager     *tools.ToolManager

	// 基础设施
	MQTTClient        *infrastructure.MQTTClient
	Logger            *infrastructure.Logger
	Config            *infrastructure.Config
	LLMService        infrastructure.LLMService
	ClawHubClient     *infrastructure.ClawHubClient
	SubagentRegistry  *infrastructure.InMemorySubagentRegistry
}

// GlobalServices 全局服务容器实例
var GlobalServices *ServiceContainer

// InitServices 初始化所有服务
func InitServices() error {
	// 初始化配置
	config := infrastructure.NewConfig()
	if err := config.Validate(); err != nil {
		fmt.Printf("Failed to validate config: %v\n", err)
	}

	// 初始化日志记录器（从配置读取）
	logger := infrastructure.NewLoggerFromConfig(config)

	// 初始化MQTT客户端（如果配置了）
	var mqttClient *infrastructure.MQTTClient
	if config.GetString("mqtt.broker") != "" {
		mqttClient = infrastructure.NewMQTTClient(config, logger)
	}

	// 初始化混合插件管理器（集成健康检查和自动决策）
	basePath := config.GetString("storage.path")
	if basePath == "" {
		basePath = "./data"
	}
	pluginsPath := filepath.Join(basePath, "plugins")
	nodePath := "node"

	pluginManager := hybrid.NewHybridManager(pluginsPath, nodePath, mqttClient, logger)

	if err := pluginManager.Init(); err != nil {
		logger.Error("Failed to init plugin manager: %v", err)
		return err
	}

	if err := loadPluginsFromConfig(pluginManager, pluginsPath, logger); err != nil {
		logger.Warn("Failed to load plugins from config: %v", err)
	}
	
	logger.Info("Hybrid plugin manager initialized with health checking and auto-failover")

	if err := pluginManager.Start(); err != nil {
		logger.Error("Failed to start plugin manager: %v", err)
		return err
	}

	// 初始化存储仓库
	db := infrastructure.NewDatabase()
	agentRepo := db.NewAgentRepository()
	sessionRepo := db.NewSessionRepository()
	taskRepo := db.NewTaskRepository()
	channelRepo := db.NewChannelRepository()

	// 初始化技能管理器（从配置读取路径）
	skillsPath := config.GetString("skills.path")
	if skillsPath == "" {
		skillsPath = "./skills"
	}
	skillManager := skills.NewManager(skillsPath)

	// 初始化服务（从配置读取）
	agentService := application.NewAgentServiceFromConfig(agentRepo, mqttClient, logger, skillManager, config)
	sessionService := application.NewSessionService(sessionRepo, logger)
	taskService := application.NewTaskService(taskRepo, logger)

	// 初始化渠道服务（从配置读取）
	channelService := application.NewChannelServiceFromConfig(channelRepo, mqttClient, logger, nil, config)

	// 初始化网关服务（带完整依赖）
	gatewayRepo := db.NewGatewayRepository()
	gatewayService := application.NewGatewayServiceWithDependencies(
		gatewayRepo,
		logger,
		skillManager,
		nil,
		agentService,
		sessionService,
		channelService,
	)
	
	// 检查是否存在默认网关，如果不存在则创建
	if gateways, err := gatewayRepo.List(); err == nil && len(gateways) == 0 {
		defaultGateway := &domain.Gateway{
			ID:          "default",
			Name:        "Default Gateway",
			Description: "Default gateway for mobot",
			Status:      "stopped",
			URL:         "ws://127.0.0.1:18789",
			DefaultPort: 18789,
			Config:      map[string]interface{}{},
		}
		if err := gatewayRepo.Create(defaultGateway); err != nil {
			logger.Warn("Failed to create default gateway: %v", err)
		} else {
			logger.Info("Created default gateway")
		}
	}

	// 初始化技能服务（从配置读取）
	skillService := application.NewSkillServiceFromConfig(nil, mqttClient, logger, config)

	// 初始化技能执行器
	skillExecutor := application.NewSkillExecutor(nil, mqttClient, logger, skillsPath)

	// 初始化 ClawHub 客户端
	clawHubURL := config.GetString("clawhub.url")
	clawHubToken := config.GetString("clawhub.token")
	clawHubClient := infrastructure.NewClawHubClient(clawHubURL, clawHubToken, logger)

	// 初始化LLM服务（从配置读取）
	llmService := infrastructure.NewLLMService(config)

	// 初始化国际化服务
	i18nService := application.NewI18nService()

	// 初始化调度器服务
	schedulerService := application.NewSchedulerService(logger, nil)

	// 初始化记忆管理服务
	compactionService := application.NewCompactionService(sessionService, llmService, logger, config)
	memorySearchService := application.NewMemorySearchService(sessionService, logger, config)
	memoryManager := application.NewMemoryManager(sessionService, compactionService, memorySearchService, logger, config)

	// 初始化子代理服务
	maxDepth := config.GetInt("agents.subagent.max_depth")
	if maxDepth <= 0 {
		maxDepth = 3
	}
	subagentRegistry := infrastructure.NewInMemorySubagentRegistry(logger, maxDepth)
	subagentService := application.NewSubagentService(subagentRegistry, logger, config, agentService, sessionService)

	// 初始化工具管理器
	providerName := config.GetString("llm.provider")
	if providerName == "" {
		providerName = "openai"
	}
	toolProvider := tools.NewToolProvider(providerName)
	toolManager := tools.NewToolManager(toolProvider)

	// 注册代码执行器作为工具执行器
	codeExecutor := tools.NewCodeExecutor("./workspace", 30)
	codeExecutor.SetClawHubClient(clawHubClient)
	toolManager.RegisterExecutor("code", codeExecutor)

	GlobalServices = &ServiceContainer{
		AgentService:         agentService,
		SessionService:       sessionService,
		SkillService:         skillService,
		SkillExecutor:        skillExecutor,
		TaskService:          taskService,
		ChannelService:       channelService,
		GatewayService:       gatewayService,
		I18nService:          i18nService,
		SchedulerService:     schedulerService,
		CompactionService:    compactionService,
		MemorySearchService:  memorySearchService,
		MemoryManager:        memoryManager,
		SubagentService:      subagentService,
		PluginManager:        pluginManager,
		SkillManager:         skillManager,
		ToolManager:          toolManager,
		MQTTClient:           mqttClient,
		Logger:               logger,
		Config:               config,
		LLMService:           llmService,
		ClawHubClient:        clawHubClient,
		SubagentRegistry:     subagentRegistry,
	}

	logger.Info("Services initialized successfully with hybrid plugin architecture")
	return nil
}

// loadPluginsFromConfig 从配置文件加载插件
func loadPluginsFromConfig(manager *hybrid.HybridManager, pluginsPath string, logger *infrastructure.Logger) error {
	configPath := filepath.Join(pluginsPath, "hybrid-config.json")

	data, err := os.ReadFile(configPath)
	if err != nil {
		logger.Info("No hybrid-config.json found, will use auto-detection for plugins")
		// 尝试自动发现并导入插件
		return autoDiscoverPlugins(manager, pluginsPath, logger)
	}

	var config struct {
		Plugins struct {
			Go           []hybrid.PluginMetadata `json:"go"`
			NodeShared   []hybrid.PluginMetadata `json:"node_shared"`
			NodeIsolated []hybrid.PluginMetadata `json:"node_isolated"`
		} `json:"plugins"`
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse plugin config: %w", err)
	}

	// 注册Go插件
	for _, metadata := range config.Plugins.Go {
		if metadata.Type == hybrid.PluginTypeGo {
			logger.Info("Registering Go plugin: %s", metadata.ID)
			// Go插件需要动态加载，这里只是注册元数据
			// 实际插件实例需要在编译时或动态加载时创建
		}
	}

	// 注册Node.js共享插件
	for _, metadata := range config.Plugins.NodeShared {
		if metadata.Type == hybrid.PluginTypeNodeShared {
			logger.Info("Registering Node.js shared plugin: %s", metadata.ID)
			if err := manager.RegisterNodeSharedPlugin(metadata); err != nil {
				logger.Warn("Failed to register shared plugin %s: %v", metadata.ID, err)
			}
		}
	}

	// 注册Node.js独立插件
	for _, metadata := range config.Plugins.NodeIsolated {
		if metadata.Type == hybrid.PluginTypeNodeIsolated {
			logger.Info("Registering Node.js isolated plugin: %s", metadata.ID)
			if err := manager.RegisterNodeIsolatedPlugin(metadata); err != nil {
				logger.Warn("Failed to register isolated plugin %s: %v", metadata.ID, err)
			}
		}
	}

	return nil
}

// autoDiscoverPlugins 自动发现并导入插件
func autoDiscoverPlugins(manager *hybrid.HybridManager, pluginsPath string, logger *infrastructure.Logger) error {
	entries, err := os.ReadDir(pluginsPath)
	if err != nil {
		return fmt.Errorf("failed to read plugins directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pluginPath := filepath.Join(pluginsPath, entry.Name())

		// 检查是否是有效的插件目录
		manifestPath := filepath.Join(pluginPath, "openclaw.plugin.json")
		if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
			continue
		}

		logger.Info("Auto-discovering plugin: %s", entry.Name())

		// 使用智能导入（自动决策运行时）
		decision, err := manager.ImportPlugin(pluginPath)
		if err != nil {
			logger.Warn("Failed to import plugin %s: %v", entry.Name(), err)
			continue
		}

		logger.Info("Plugin %s will run as %s (confidence: %.2f)",
			decision.PluginID, decision.Decision, decision.Confidence)
		logger.Info("Decision reasons: %v", decision.Reasons)

		// 根据决策设置故障转移策略
		switch decision.Decision {
		case hybrid.PluginTypeNodeShared:
			// 共享插件故障时隔离到独立进程
			manager.SetPluginFailoverStrategy(decision.PluginID, hybrid.FailoverStrategyIsolate)
		case hybrid.PluginTypeNodeIsolated:
			// 独立插件故障时重启
			manager.SetPluginFailoverStrategy(decision.PluginID, hybrid.FailoverStrategyRestart)
		}
	}

	return nil
}

// GetAgentService 获取智能体服务
func GetAgentService() *application.AgentService {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.AgentService
}

// GetSessionService 获取会话服务
func GetSessionService() *application.SessionService {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.SessionService
}

// GetSkillService 获取技能服务
func GetSkillService() *application.SkillService {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.SkillService
}

// GetTaskService 获取任务服务
func GetTaskService() *application.TaskService {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.TaskService
}

// GetChannelService 获取渠道服务
func GetChannelService() *application.ChannelService {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.ChannelService
}

// GetGatewayService 获取网关服务
func GetGatewayService() *application.GatewayService {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.GatewayService
}

// GetPluginManager 获取插件管理器
func GetPluginManager() hybrid.Manager {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.PluginManager
}

// GetSkillManager 获取技能管理器
func GetSkillManager() *skills.Manager {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.SkillManager
}

// GetSchedulerService 获取调度器服务
func GetSchedulerService() *application.SchedulerService {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.SchedulerService
}

// GetLogger 获取日志记录器
func GetLogger() *infrastructure.Logger {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.Logger
}

// GetI18nService 获取国际化服务
func GetI18nService() *application.I18nService {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.I18nService
}

// GetToolManager 获取工具管理器
func GetToolManager() *tools.ToolManager {
	if GlobalServices == nil {
		return nil
	}
	return GlobalServices.ToolManager
}

// CloseServices 关闭所有服务
func CloseServices() error {
	if GlobalServices == nil {
		return nil
	}

	// 关闭插件管理器
	if GlobalServices.PluginManager != nil {
		GlobalServices.PluginManager.Stop()
	}

	// 关闭MQTT连接
	if GlobalServices.MQTTClient != nil {
		GlobalServices.MQTTClient.Disconnect()
	}

	// 关闭技能管理器
	if GlobalServices.SkillManager != nil {
		GlobalServices.SkillManager.Shutdown()
	}

	GlobalServices.Logger.Info("Services closed successfully")
	return nil
}
