package infrastructure

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/spf13/viper"
)

// Config 配置管理结构
type Config struct {
	viper          *viper.Viper
	watcher        *ConfigWatcher
	reloadCallbacks []ConfigReloadCallback
	mu             sync.RWMutex
}

// ConfigReloadCallback 配置重载回调函数
type ConfigReloadCallback func() error

// NewConfig 创建配置管理实例
func NewConfig() *Config {
	v := viper.New()
	v.SetConfigType("yaml")
	v.AddConfigPath("./config")
	v.AddConfigPath(".")
	v.AutomaticEnv()

	// 设置默认值
	SetDefaultConfig(v)

	// 读取主配置文件
	v.SetConfigName("config")
	if err := v.ReadInConfig(); err != nil {
		// 配置文件不存在时使用默认值
	}

	// 合并其他配置文件
	mergeConfigFile(v, "llm")
	mergeConfigFile(v, "storage")
	mergeConfigFile(v, "logging")
	mergeConfigFile(v, "skills")
	mergeConfigFile(v, "plugins")
	mergeConfigFile(v, "channels")
	mergeConfigFile(v, "agents")

	config := &Config{
		viper:          v,
		reloadCallbacks: make([]ConfigReloadCallback, 0),
	}

	// 创建配置监听器
	config.watcher = NewConfigWatcher(v)
	config.watcher.SetCallback(config.handleConfigReload)

	return config
}

// mergeConfigFile 合并配置文件
func mergeConfigFile(v *viper.Viper, name string) {
	v2 := viper.New()
	v2.SetConfigName(name)
	v2.SetConfigType("yaml")
	v2.AddConfigPath("./config")
	v2.AddConfigPath(".")

	if err := v2.ReadInConfig(); err == nil {
		for key, value := range v2.AllSettings() {
			v.Set(key, value)
		}
	}
}

// SetDefaultConfig 设置默认配置
func SetDefaultConfig(v *viper.Viper) {
	// MQTT 配置
	v.SetDefault("mqtt.broker", "tcp://localhost:1883")
	v.SetDefault("mqtt.client_id", "mobot-scheduler")
	v.SetDefault("mqtt.username", "")
	v.SetDefault("mqtt.password", "")
	v.SetDefault("mqtt.qos", 1)
	v.SetDefault("mqtt.retain", false)
	v.SetDefault("mqtt.clean_session", true)

	// HTTP 配置
	v.SetDefault("http.port", 54780)
	v.SetDefault("http.host", "0.0.0.0")
	v.SetDefault("http.timeout", 30)
	v.SetDefault("http.max_header_size", 1<<20)

	// WebSocket 配置
	v.SetDefault("ws.port", 8081)
	v.SetDefault("ws.host", "0.0.0.0")
	v.SetDefault("ws.ping_interval", 30)
	v.SetDefault("ws.write_wait", 10)
	v.SetDefault("ws.pong_wait", 60)

	// LLM 配置
	v.SetDefault("llm.provider", "openai")
	v.SetDefault("llm.model", "gpt-4o-mini")
	v.SetDefault("llm.apiKey", "")
	v.SetDefault("llm.baseUrl", "")
	v.SetDefault("llm.protocol", "http")
	v.SetDefault("llm.contextWindow", 8192)
	v.SetDefault("llm.maxTokens", 1024)

	// 存储配置
	v.SetDefault("storage.type", "file")
	v.SetDefault("storage.path", "./data")
	v.SetDefault("storage.redisUrl", "")
	v.SetDefault("storage.sqlite_path", "./data/mobot.db")

	// 日志配置
	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.file", "./logs/app.log")
	v.SetDefault("logging.rotate", true)
	v.SetDefault("logging.max_size", 100)
	v.SetDefault("logging.max_backups", 5)
	v.SetDefault("logging.max_age", 30)

	// 通道配置
	v.SetDefault("channels.enabled", true)
	v.SetDefault("channels.dmPolicy", "open")
	v.SetDefault("channels.groupPolicy", "open")
	v.SetDefault("channels.allowFrom", "")

	// 技能配置
	v.SetDefault("skills.enabled", true)
	v.SetDefault("skills.path", "./skills")
	v.SetDefault("skills.max_execution_time", 120)
	v.SetDefault("skills.timeout", 60)
	v.SetDefault("skills.concurrency", 5)
	v.SetDefault("skills.allowlist", "")

	// 插件配置
	v.SetDefault("plugins.enabled", true)
	v.SetDefault("plugins.path", "./plugins")
	v.SetDefault("plugins.allowlist", "")

	// Agents 配置
	v.SetDefault("agents.enabled", true)
	v.SetDefault("agents.defaults.model", "")
	v.SetDefault("agents.defaults.workspace", "./workspace")
	v.SetDefault("agents.defaults.timeout", 300)
	v.SetDefault("agents.sandbox", "off")

	// 国际化配置
	v.SetDefault("i18n.path", "./i18n")
	v.SetDefault("i18n.default_language", "en")
	v.SetDefault("i18n.available_languages", []string{"en", "zh"})

	// 安全配置
	v.SetDefault("security.cors.enabled", true)
	v.SetDefault("security.cors.allowed_origins", []string{"*"})
	v.SetDefault("security.cors.allowed_methods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	v.SetDefault("security.cors.allowed_headers", []string{"*"})

	// ClawHub 配置
	v.SetDefault("clawhub.url", "https://clawhub.io")
	v.SetDefault("clawhub.timeout", 30)
	v.SetDefault("clawhub.retries", 3)

	// 代理配置
	v.SetDefault("proxy.http", "")
	v.SetDefault("proxy.https", "")
	v.SetDefault("proxy.no_proxy", "localhost,127.0.0.1")

	// 性能配置
	v.SetDefault("performance.max_workers", 10)
	v.SetDefault("performance.queue_size", 100)
	v.SetDefault("performance.buffer_size", 1024)

	// 监控配置
	v.SetDefault("monitoring.enabled", false)
	v.SetDefault("monitoring.port", 9090)
	v.SetDefault("monitoring.path", "/metrics")

	// 调试配置
	v.SetDefault("debug.enabled", false)
	v.SetDefault("debug.port", 4000)
	v.SetDefault("debug.path", "/debug")

	// 意图分析配置
	v.SetDefault("intent.enabled", true)
	v.SetDefault("intent.threshold", 0.7)
	v.SetDefault("intent.require_confirmation", true)
}

// Get 获取配置值
func (c *Config) Get(key string) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.viper.Get(key)
}

// GetString 获取字符串配置值
func (c *Config) GetString(key string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.viper.GetString(key)
}

// GetInt 获取整数配置值
func (c *Config) GetInt(key string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.viper.GetInt(key)
}

// GetBool 获取布尔配置值
func (c *Config) GetBool(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.viper.GetBool(key)
}

// GetFloat64 获取浮点数配置值
func (c *Config) GetFloat64(key string) float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.viper.GetFloat64(key)
}

// GetMap 获取映射配置值
func (c *Config) GetMap(key string) map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.viper.GetStringMap(key)
}

// GetSlice 获取切片配置值
func (c *Config) GetSlice(key string) []interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.viper.Get(key).([]interface{})
}

// Set 设置配置值
func (c *Config) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.viper.Set(key, value)
}

// Save 保存配置到文件
func (c *Config) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.viper.WriteConfig()
}

// SaveAs 保存配置到指定文件
func (c *Config) SaveAs(path string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.viper.WriteConfigAs(path)
}

// Validate 验证配置
func (c *Config) Validate() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// 验证必填配置
	requiredConfigs := []string{
		"mqtt.broker",
		"http.port",
		"skills.path",
	}

	for _, key := range requiredConfigs {
		if !c.viper.IsSet(key) {
			return fmt.Errorf("required config %s is not set", key)
		}
	}

	// 验证技能目录
	skillsPath := c.viper.GetString("skills.path")
	if _, err := os.Stat(skillsPath); os.IsNotExist(err) {
		if err := os.MkdirAll(skillsPath, 0755); err != nil {
			return fmt.Errorf("failed to create skills directory: %w", err)
		}
	}

	// 验证国际化目录
	i18nPath := c.viper.GetString("i18n.path")
	if _, err := os.Stat(i18nPath); os.IsNotExist(err) {
		if err := os.MkdirAll(i18nPath, 0755); err != nil {
			return fmt.Errorf("failed to create i18n directory: %w", err)
		}
	}

	// 验证存储目录
	storagePath := c.viper.GetString("storage.path")
	if _, err := os.Stat(storagePath); os.IsNotExist(err) {
		if err := os.MkdirAll(storagePath, 0755); err != nil {
			return fmt.Errorf("failed to create storage directory: %w", err)
		}
	}

	return nil
}

// AddReloadCallback 添加配置重载回调
func (c *Config) AddReloadCallback(callback ConfigReloadCallback) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.reloadCallbacks = append(c.reloadCallbacks, callback)
}

// StartWatching 开始监控配置变化
func (c *Config) StartWatching() error {
	return c.watcher.Start()
}

// StopWatching 停止监控配置变化
func (c *Config) StopWatching() error {
	return c.watcher.Stop()
}

// handleConfigReload 处理配置重载
func (c *Config) handleConfigReload() {
	c.mu.Lock()
	callbacks := make([]ConfigReloadCallback, len(c.reloadCallbacks))
	copy(callbacks, c.reloadCallbacks)
	c.mu.Unlock()

	for _, callback := range callbacks {
		if err := callback(); err != nil {
			// 记录错误但继续执行其他回调
			fmt.Printf("Config reload callback error: %v\n", err)
		}
	}
}

// ConfigWatcher 配置监听器
type ConfigWatcher struct {
	viper    *viper.Viper
	callback func()
	running  bool
	mu       sync.Mutex
}

// NewConfigWatcher 创建配置监听器实例
func NewConfigWatcher(v *viper.Viper) *ConfigWatcher {
	return &ConfigWatcher{
		viper: v,
	}
}

// SetCallback 设置回调函数
func (cw *ConfigWatcher) SetCallback(callback func()) {
	cw.callback = callback
}

// Start 开始监控
func (cw *ConfigWatcher) Start() error {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	if cw.running {
		return nil
	}

	cw.running = true

	// 启动监控协程
	go cw.watch()

	return nil
}

// Stop 停止监控
func (cw *ConfigWatcher) Stop() error {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	if !cw.running {
		return nil
	}

	cw.running = false
	return nil
}

// watch 监控配置变化
func (cw *ConfigWatcher) watch() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	lastModTime := make(map[string]time.Time)

	for {
		select {
		case <-ticker.C:
			cw.checkChanges(lastModTime)
		}

		cw.mu.Lock()
		running := cw.running
		cw.mu.Unlock()

		if !running {
			break
		}
	}
}

// checkChanges 检查配置变化
func (cw *ConfigWatcher) checkChanges(lastModTime map[string]time.Time) {
	// 获取配置文件路径
	configFile := cw.viper.ConfigFileUsed()
	if configFile == "" {
		return
	}

	// 检查文件是否存在
	info, err := os.Stat(configFile)
	if err != nil {
		return
	}

	// 检查文件修改时间
	modTime := info.ModTime()
	if lastModTime[configFile].Equal(modTime) {
		return
	}

	// 更新最后修改时间
	lastModTime[configFile] = modTime

	// 重新读取配置
	if err := cw.viper.ReadInConfig(); err != nil {
		return
	}

	// 触发回调
	if cw.callback != nil {
		cw.callback()
	}
}

// GetConfigFile 获取配置文件路径
func (c *Config) GetConfigFile() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.viper.ConfigFileUsed()
}

// GetConfigDir 获取配置目录
func (c *Config) GetConfigDir() string {
	configFile := c.GetConfigFile()
	if configFile == "" {
		return "."
	}
	return filepath.Dir(configFile)
}

// IsSet 检查配置是否存在
func (c *Config) IsSet(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.viper.IsSet(key)
}

// Unset 移除配置
func (c *Config) Unset(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.viper.Set(key, nil)
}

// AllSettings 获取所有配置
func (c *Config) AllSettings() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.viper.AllSettings()
}
