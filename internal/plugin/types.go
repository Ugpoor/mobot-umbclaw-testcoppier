package plugin

import (
	"time"
)

type PluginID string

type PluginKind string

const (
	PluginKindChannel    PluginKind = "channel"
	PluginKindProvider   PluginKind = "provider"
	PluginKindTool       PluginKind = "tool"
	PluginKindSkill      PluginKind = "skill"
	PluginKindProcessor  PluginKind = "processor"
)

type PluginStatus string

const (
	PluginStatusInactive PluginStatus = "inactive"
	PluginStatusLoading  PluginStatus = "loading"
	PluginStatusActive   PluginStatus = "active"
	PluginStatusError    PluginStatus = "error"
	PluginStatusStopping PluginStatus = "stopping"
)

type PluginConfigSchema map[string]interface{}

type PluginContract struct {
	SpeechProviders            []string `json:"speechProviders"`
	MediaUnderstandingProviders []string `json:"mediaUnderstandingProviders"`
	ImageGenerationProviders  []string `json:"imageGenerationProviders"`
	WebFetchProviders         []string `json:"webFetchProviders"`
	WebSearchProviders        []string `json:"webSearchProviders"`
	Tools                     []string `json:"tools"`
}

type PluginManifest struct {
	ID            PluginID `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Version       string   `json:"version"`
	Author        string   `json:"author"`
	License       string   `json:"license"`
	Homepage      string   `json:"homepage"`
	Repository    string   `json:"repository"`
	EnabledByDefault bool   `json:"enabledByDefault"`
	Kind          PluginKind `json:"kind"`
	Channels      []string `json:"channels"`
	Providers     []string `json:"providers"`
	Skills        []string `json:"skills"`
	ConfigSchema  PluginConfigSchema `json:"configSchema"`
	Contracts     *PluginContract `json:"contracts"`
	UiHints       map[string]interface{} `json:"uiHints"`
	ChannelConfigs map[string]interface{} `json:"channelConfigs"`
	Dependencies  map[string]string `json:"dependencies"`
	AutoEnableWhenConfiguredProviders []string `json:"autoEnableWhenConfiguredProviders"`
	LegacyPluginIds []string `json:"legacyPluginIds"`
}

type Plugin struct {
	ID            PluginID `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Version       string   `json:"version"`
	Author        string   `json:"author"`
	Path          string   `json:"path"`
	Config        map[string]interface{} `json:"config"`
	Enabled       bool     `json:"enabled"`
	Status        PluginStatus `json:"status"`
	Kind          PluginKind `json:"kind"`
	Manifest      *PluginManifest `json:"manifest,omitempty"`
	LoadedAt      time.Time `json:"loadedAt"`
	ActivatedAt   time.Time `json:"activatedAt,omitempty"`
	LastError     string    `json:"lastError,omitempty"`
	ErrorCount    int       `json:"errorCount"`
	Dependencies  []PluginID `json:"dependencies,omitempty"`
	Hooks         PluginHooks `json:"hooks,omitempty"`
	Tools         []PluginTool `json:"tools,omitempty"`
	Providers     []PluginProvider `json:"providers,omitempty"`
}

type PluginHooks struct {
	OnInitialize   func(config map[string]interface{}) error `json:"-"`
	OnActivate     func() error `json:"-"`
	OnDeactivate   func() error `json:"-"`
	OnConfigChange func(config map[string]interface{}) error `json:"-"`
	OnMessage      func(msg interface{}) error `json:"-"`
}

type PluginTool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
	Handler     func(input map[string]interface{}) (interface{}, error) `json:"-"`
}

type PluginProvider struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	ConfigSchema map[string]interface{} `json:"configSchema"`
	AuthMethods []string `json:"authMethods"`
	Models      []string `json:"models"`
}

type PluginEventType string

const (
	PluginEventLoaded     PluginEventType = "loaded"
	PluginEventActivated  PluginEventType = "activated"
	PluginEventDeactivated PluginEventType = "deactivated"
	PluginEventError      PluginEventType = "error"
	PluginEventConfigChange PluginEventType = "config_change"
	PluginEventUnloaded   PluginEventType = "unloaded"
)

type PluginEvent struct {
	PluginID PluginID `json:"pluginId"`
	Type     PluginEventType `json:"type"`
	Message  string `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Error    string `json:"error,omitempty"`
}

type PluginLogger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}

type PluginContext struct {
	PluginID PluginID
	RootPath string
	ConfigPath string
	DataPath string
	CachePath string
	Logger PluginLogger
}

type PluginActivationBoundary struct {
	PluginID PluginID `json:"pluginId"`
	Boundary string   `json:"boundary"` // "process" | "sandbox" | "container"
	Config    map[string]interface{} `json:"config,omitempty"`
}

type PluginSandboxConfig struct {
	Type        string `json:"type"` // "none" | "process" | "container"
	Timeout     time.Duration `json:"timeout"`
	MemoryLimit int64 `json:"memoryLimit"`
	CPULimit    float64 `json:"cpuLimit"`
	Network隔离 bool    `json:"networkIsolation"`
}

type PluginHealthStatus struct {
	PluginID   PluginID `json:"pluginId"`
	Healthy    bool    `json:"healthy"`
	LastCheck  time.Time `json:"lastCheck"`
	Latency    time.Duration `json:"latency"`
	ErrorCount int `json:"errorCount"`
	Message    string `json:"message,omitempty"`
}

type PluginDependency struct {
	PluginID PluginID `json:"pluginId"`
	Version  string  `json:"version"`
	Optional bool    `json:"optional"`
	Loaded   bool    `json:"loaded"`
}

type PluginMetrics struct {
	PluginID PluginID `json:"pluginId"`
	Uptime   time.Duration `json:"uptime"`
	MemoryUsage int64 `json:"memoryUsage"`
	CPUUsage float64 `json:"cpuUsage"`
	RequestCount int64 `json:"requestCount"`
	ErrorRate float64 `json:"errorRate"`
}

type PluginFilter struct {
	Kind     PluginKind `json:"kind,omitempty"`
	Enabled  *bool     `json:"enabled,omitempty"`
	Status   PluginStatus `json:"status,omitempty"`
	Channel  string `json:"channel,omitempty"`
	Provider string `json:"provider,omitempty"`
}

type PluginSortField string

const (
	PluginSortName    PluginSortField = "name"
	PluginSortVersion PluginSortField = "version"
	PluginSortStatus  PluginSortField = "status"
	PluginSortLoaded  PluginSortField = "loadedAt"
)

type PluginSortOptions struct {
	Field     PluginSortField `json:"field"`
	Ascending bool           `json:"ascending"`
}
