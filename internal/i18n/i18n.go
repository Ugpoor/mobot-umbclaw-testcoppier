package i18n

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"
)

type LanguagePack struct {
	Name    string                 `json:"name"`
	Code    string                 `json:"code"`
	Strings map[string]interface{} `json:"strings"`
}

type Translations struct {
	WelcomeMsg              string `json:"welcomeMsg"`
	ModeTitle               string `json:"modeTitle"`
	ExpertMode              string `json:"expertMode"`
	NoviceMode              string `json:"noviceMode"`
	SelectModeMsg           string `json:"selectModeMsg"`
	ConfigFilesTitle        string `json:"configFilesTitle"`
	MainConfig              string `json:"mainConfig"`
	StorageConfig           string `json:"storageConfig"`
	LoggingConfig           string `json:"loggingConfig"`
	SkillsConfig            string `json:"skillsConfig"`
	PluginsConfig           string `json:"pluginsConfig"`
	ManualEditMsg           string `json:"manualEditMsg"`
	StartCmdMsg             string `json:"startCmdMsg"`
	StartingServerMsg       string `json:"startingServerMsg"`
	ConfigPageMsg           string `json:"configPageMsg"`
	SaveConfigMsg           string `json:"saveConfigMsg"`
	AutoApplyMsg            string `json:"autoApplyMsg"`
	ServerStartedMsg        string `json:"serverStartedMsg"`
	InvalidChoiceMsg        string `json:"invalidChoiceMsg"`
	GuideCompleteMsg        string `json:"guideCompleteMsg"`
	PressCtrlCToStop        string `json:"pressCtrlCToStop"`
	ReceivedFormData        string `json:"receivedFormData"`
	ConfigFilesWritten      string `json:"configFilesWritten"`
	WriteConfigFailed       string `json:"writeConfigFailed"`
	SystemConfig            string `json:"systemConfig"`
	AppName                 string `json:"appName"`
	TitleText               string `json:"titleText"`
	LLMConfig               string `json:"llmConfig"`
	StorageConfiguration    string `json:"storageConfiguration"`
	LoggingConfiguration    string `json:"loggingConfiguration"`
	SkillsConfiguration     string `json:"skillsConfiguration"`
	PluginsConfiguration    string `json:"pluginsConfiguration"`
	ChannelsConfiguration   string `json:"channelsConfiguration"`
	AgentsConfiguration     string `json:"agentsConfiguration"`
	SystemName              string `json:"systemName"`
	Port                    string `json:"port"`
	Authentication          string `json:"authentication"`
	Workspace               string `json:"workspace"`
	LLMProvider             string `json:"llmProvider"`
	LLMModel                string `json:"llmModel"`
	LLMApiKey               string `json:"llmApiKey"`
	LLMBaseUrl              string `json:"llmBaseUrl"`
	StorageType             string `json:"storageType"`
	StoragePath             string `json:"storagePath"`
	RedisUrl                string `json:"redisUrl"`
	LogLevel                string `json:"logLevel"`
	LogFile                 string `json:"logFile"`
	LogRotate               string `json:"logRotate"`
	SkillsEnabled           string `json:"skillsEnabled"`
	SkillsPath              string `json:"skillsPath"`
	SkillsAllowlist         string `json:"skillsAllowlist"`
	PluginsEnabled          string `json:"pluginsEnabled"`
	PluginsPath             string `json:"pluginsPath"`
	PluginsAllowlist        string `json:"pluginsAllowlist"`
	ChannelsEnabled         string `json:"channelsEnabled"`
	ChannelsAllowFrom       string `json:"channelsAllowFrom"`
	ChannelsDmScope         string `json:"channelsDmScope"`
	AgentsEnabled           string `json:"agentsEnabled"`
	AgentsDefaultsModel     string `json:"agentsDefaultsModel"`
	AgentsDefaultsWorkspace string `json:"agentsDefaultsWorkspace"`
	AgentsDefaultsTimeout   string `json:"agentsDefaultsTimeout"`
	ConfigurationSaved      string `json:"configurationSaved"`
	ConfigurationSavedSuccessfully string `json:"configurationSavedSuccessfully"`
	FollowingConfigFilesUpdated    string `json:"followingConfigFilesUpdated"`
	SystemWillApplyConfig   string `json:"systemWillApplyConfig"`
	ReturnToConfigPage      string `json:"returnToConfigPage"`
	ConfigurationPage       string `json:"configurationPage"`
	ServicePort             string `json:"servicePort"`
	WorkspaceDirectory      string `json:"workspaceDirectory"`
	DefaultLLMProvider      string `json:"defaultLLMProvider"`
	DefaultLLMModel         string `json:"defaultLLMModel"`
	EnterApiKey             string `json:"enterApiKey"`
	EnterApiBaseUrl         string `json:"enterApiBaseUrl"`
	EnterApiBaseUrlOptional string `json:"enterApiBaseUrlOptional"`
	LocalStorage            string `json:"localStorage"`
	EnterRedisUrl           string `json:"enterRedisUrl"`
	EnterRedisUrlWhen       string `json:"enterRedisUrlWhen"`
	Enable                  string `json:"enable"`
	Disable                 string `json:"disable"`
	CommaSeparatedSkillIds  string `json:"commaSeparatedSkillIds"`
	CommaSeparatedPluginIds string `json:"commaSeparatedPluginIds"`
	CommaSeparatedChannelIds string `json:"commaSeparatedChannelIds"`
	Global                  string `json:"global"`
	PerChannelPeer          string `json:"perChannelPeer"`
	DefaultWorkspace        string `json:"defaultWorkspace"`
	DefaultTimeout          string `json:"defaultTimeout"`
	SaveConfiguration       string `json:"saveConfiguration"`
	Yes                     string `json:"yes"`
	No                      string `json:"no"`
	CustomModel             string `json:"customModel"`
	ExpertModeTitle         string `json:"expertModeTitle"`
	ExpertModeFileList      string `json:"expertModeFileList"`
	NoviceModeTitle         string `json:"noviceModeTitle"`
	NoviceModeHttpPage      string `json:"noviceModeHttpPage"`
	Chinese                 string `json:"chinese"`
	English                 string `json:"english"`
	SelectLanguage          string `json:"selectLanguage"`
	BasicSettings           string `json:"basicSettings"`
	ModuleSettings          string `json:"moduleSettings"`
	Select                  string `json:"select"`
	ModelAdvancedSettings   string `json:"modelAdvancedSettings"`
	ApiProtocol             string `json:"apiProtocol"`
	ContextWindow           string `json:"contextWindow"`
	MaxTokens               string `json:"maxTokens"`
	DmPolicy                string `json:"dmPolicy"`
	GroupPolicy             string `json:"groupPolicy"`
	AllowFrom               string `json:"allowFrom"`
	InheritFromChannel      string `json:"inheritFromChannel"`
	Feishu                  string `json:"feishu"`
	FeishuAppId             string `json:"feishuAppId"`
	FeishuAppSecret         string `json:"feishuAppSecret"`
	WeCom                   string `json:"weCom"`
	WeComBotId              string `json:"weComBotId"`
	WeComSecret             string `json:"weComSecret"`
	Telegram                string `json:"telegram"`
	TelegramBotToken        string `json:"telegramBotToken"`
	TelegramChatId          string `json:"telegramChatId"`
	QQ                      string `json:"qq"`
	QQAppId                 string `json:"qqAppId"`
	QQAppKey                string `json:"qqAppKey"`
	WhatsApp                string `json:"whatsApp"`
	WhatsAppApiKey          string `json:"whatsAppApiKey"`
	WhatsAppPhoneNumber     string `json:"whatsAppPhoneNumber"`
	Discord                 string `json:"discord"`
	DiscordBotToken         string `json:"discordBotToken"`
	DiscordChannelId        string `json:"discordChannelId"`
	SandboxSettings         string `json:"sandboxSettings"`
	SandboxMode             string `json:"sandboxMode"`
	AddChannel              string `json:"addChannel"`
	Remove                  string `json:"remove"`
	Delete                  string `json:"delete"`
	AddAgent                string `json:"addAgent"`
	AgentConfiguration      string `json:"agentConfiguration"`
	HelpLLMProvider         string `json:"helpLLMProvider"`
	HelpLLMModel            string `json:"helpLLMModel"`
	HelpLLMApiKey           string `json:"helpLLMApiKey"`
	HelpLLMBaseUrl          string `json:"helpLLMBaseUrl"`
	HelpApiProtocol         string `json:"helpApiProtocol"`
	HelpContextWindow       string `json:"helpContextWindow"`
	HelpMaxTokens           string `json:"helpMaxTokens"`
	HelpStorageType         string `json:"helpStorageType"`
	HelpStoragePath         string `json:"helpStoragePath"`
	HelpRedisUrl            string `json:"helpRedisUrl"`
	HelpLogLevel            string `json:"helpLogLevel"`
	HelpLogFile             string `json:"helpLogFile"`
	HelpLogRotate           string `json:"helpLogRotate"`
	HelpDmPolicy            string `json:"helpDmPolicy"`
	HelpGroupPolicy         string `json:"helpGroupPolicy"`
	HelpAllowFrom           string `json:"helpAllowFrom"`
	HelpSkillsEnabled       string `json:"helpSkillsEnabled"`
	HelpSkillsPath          string `json:"helpSkillsPath"`
	HelpSkillsAllowlist     string `json:"helpSkillsAllowlist"`
	HelpPluginsEnabled      string `json:"helpPluginsEnabled"`
	HelpPluginsPath         string `json:"helpPluginsPath"`
	HelpPluginsAllowlist    string `json:"helpPluginsAllowlist"`
	HelpAgentsEnabled       string `json:"helpAgentsEnabled"`
	HelpAgentsDefaultsModel string `json:"helpAgentsDefaultsModel"`
	HelpAgentsDefaultsWorkspace string `json:"helpAgentsDefaultsWorkspace"`
	HelpAgentsDefaultsTimeout string `json:"helpAgentsDefaultsTimeout"`
	HelpSandboxMode         string `json:"helpSandboxMode"`
	DescLLMOpenAI           string `json:"descLLMOpenAI"`
	DescLLMAnthropic        string `json:"descLLMAnthropic"`
	DescLLMGoogle           string `json:"descLLMGoogle"`
	DescLLMAzure            string `json:"descLLMAzure"`
	DescLLMCustom           string `json:"descLLMCustom"`
	DescProtoCompletions    string `json:"descProtoCompletions"`
	DescProtoResponses      string `json:"descProtoResponses"`
	DescProtoGoogle         string `json:"descProtoGoogle"`
	DescProtoAnthropic      string `json:"descProtoAnthropic"`
	DescStorageLocal        string `json:"descStorageLocal"`
	DescStorageRedis        string `json:"descStorageRedis"`
	DescLogDebug            string `json:"descLogDebug"`
	DescLogInfo             string `json:"descLogInfo"`
	DescLogWarn             string `json:"descLogWarn"`
	DescLogError            string `json:"descLogError"`
	DescLogRotateOn         string `json:"descLogRotateOn"`
	DescLogRotateOff        string `json:"descLogRotateOff"`
	DescDmOpen              string `json:"descDmOpen"`
	DescDmClosed            string `json:"descDmClosed"`
	DescDmFriendOnly        string `json:"descDmFriendOnly"`
	DescGroupOpen           string `json:"descGroupOpen"`
	DescGroupClosed         string `json:"descGroupClosed"`
	DescSandboxOff          string `json:"descSandboxOff"`
	DescSandboxNonMain      string `json:"descSandboxNonMain"`
	DescSandboxAll          string `json:"descSandboxAll"`
	SetupWizard      string `json:"setupWizard"`
	Usage                   string `json:"usage"`
	Purpose                 string `json:"purpose"`
	DefaultAIModelSettings  string `json:"defaultAIModelSettings"`
	ChannelsSettings        string `json:"channelsSettings"`
	AgentsConfig            string `json:"agentsConfig"`
	TmuxSessionList         string `json:"tmuxSessionList"`
	NoActiveSessions        string `json:"noActiveSessions"`
	SessionNotFound         string `json:"sessionNotFound"`
	SessionCreated          string `json:"sessionCreated"`
	SessionStarted          string `json:"sessionStarted"`
	SessionStopped          string `json:"sessionStopped"`
	CreateTmuxSession       string `json:"createTmuxSession"`
	StartTmuxSession        string `json:"startTmuxSession"`
	StopTmuxSession         string `json:"stopTmuxSession"`
	EnterSessionName        string `json:"enterSessionName"`
	EnterSessionNamePrompt  string `json:"enterSessionNamePrompt"`
	EnterSessionToStart     string `json:"enterSessionToStart"`
	EnterSessionToStop      string `json:"enterSessionToStop"`
	ConfigSavedSuccess      string `json:"configSavedSuccess"`
	ConfigSavedInfo1        string `json:"configSavedInfo1"`
	ConfigSavedInfo2        string `json:"configSavedInfo2"`
	BackToConfig            string `json:"backToConfig"`
	CLILanguageSet          string `json:"cliLanguageSet"`
	CLILanguageGet          string `json:"cliLanguageGet"`
	CLILanguageListTitle    string `json:"cliLanguageListTitle"`
	CLILanguageZh           string `json:"cliLanguageZh"`
	CLILanguageEn           string `json:"cliLanguageEn"`
	CLIPluginInstallSuccess string `json:"cliPluginInstallSuccess"`
	CLIPluginInstallFailed  string `json:"cliPluginInstallFailed"`
	CLIPluginUninstallSuccess string `json:"cliPluginUninstallSuccess"`
	CLIPluginNotFound       string `json:"cliPluginNotFound"`
	CLIPluginPathRequired   string `json:"cliPluginPathRequired"`
	CLIPluginNameRequired   string `json:"cliPluginNameRequired"`
	CLIConfigSetSuccess     string `json:"cliConfigSetSuccess"`
	CLIConfigKeyRequired    string `json:"cliConfigKeyRequired"`
	CLISkillInstallSuccess  string `json:"cliSkillInstallSuccess"`
	CLISkillUninstallSuccess string `json:"cliSkillUninstallSuccess"`
	CLIIvalidLanguage       string `json:"cliInvalidLanguage"`
	CLIPleaseSpecifyLang    string `json:"cliPleaseSpecifyLang"`
	CLICommandHelp          string `json:"cliCommandHelp"`
	CLICommandVersion       string `json:"cliCommandVersion"`
	AgentCreated            string `json:"agentCreated"`
	AgentUpdated            string `json:"agentUpdated"`
	AgentDeleted            string `json:"agentDeleted"`
	AgentStarted            string `json:"agentStarted"`
	AgentStopped            string `json:"agentStopped"`
	AgentNotFound           string `json:"agentNotFound"`
	AgentIdRequired         string `json:"agentIdRequired"`
	AgentNameRequired       string `json:"agentNameRequired"`
	GatewayStarted          string `json:"gatewayStarted"`
	GatewayStopped          string `json:"gatewayStopped"`
	GatewayRunning          string `json:"gatewayRunning"`
	GatewayStoppedStatus    string `json:"gatewayStoppedStatus"`
	ChannelCreated          string `json:"channelCreated"`
	ChannelDeleted          string `json:"channelDeleted"`
	ChannelStarted          string `json:"channelStarted"`
	ChannelStopped          string `json:"channelStopped"`
	ModelSet               string `json:"modelSet"`
	ThinkLevelSet          string `json:"thinkLevelSet"`
	FastModeEnabled         string `json:"fastModeEnabled"`
	FastModeDisabled        string `json:"fastModeDisabled"`
	VerboseModeEnabled      string `json:"verboseModeEnabled"`
	VerboseModeDisabled     string `json:"verboseModeDisabled"`
	SessionReset            string `json:"sessionReset"`
	TaskAborted             string `json:"taskAborted"`
	EnterMessage            string `json:"enterMessage"`
	ChatWithAgent           string `json:"chatWithAgent"`
	ChatAlias               string `json:"chatAlias"`
	ChatEndConversation     string `json:"chatEndConversation"`
	EndingConversation      string `json:"endingConversation"`
	UnknownCommand          string `json:"unknownCommand"`
	NoAgentsFound           string `json:"noAgentsFound"`
	NoSessionsFound         string `json:"noSessionsFound"`
	NoChannelsFound         string `json:"noChannelsFound"`
	NoModelsFound           string `json:"noModelsFound"`
	ServiceNotAvailable     string `json:"serviceNotAvailable"`
	OperationFailed         string `json:"operationFailed"`
	Welcome                 string `json:"welcome"`
	Mode                    string `json:"mode"`
	PressCtrlC              string `json:"pressCtrlC"`
	StatusHeader            string `json:"statusHeader"`
	StatusModel             string `json:"statusModel"`
	StatusThinkLevel        string `json:"statusThinkLevel"`
	StatusFastMode          string `json:"statusFastMode"`
	StatusVerboseMode       string `json:"statusVerboseMode"`
	StatusAgents            string `json:"statusAgents"`
	StatusSessions          string `json:"statusSessions"`
	StatusFooter            string `json:"statusFooter"`
	AvailableModels         string `json:"availableModels"`
	AvailableCommands       string `json:"availableCommands"`
	AgentInteraction        string `json:"agentInteraction"`
	SessionManagement       string `json:"sessionManagement"`
	ModelSettings           string `json:"modelSettings"`
	System                  string `json:"system"`
	LanguageChanged         string `json:"languageChanged"`
	LanguageNotFound        string `json:"languageNotFound"`
	LanguageListHeader      string `json:"languageListHeader"`
	LanguageAdded           string `json:"languageAdded"`
	LanguageDeleted         string `json:"languageDeleted"`
	LanguageCodeRequired    string `json:"languageCodeRequired"`
	LanguageNameRequired    string `json:"languageNameRequired"`
	ChannelUpdated          string `json:"channelUpdated"`
	SessionUpdated          string `json:"sessionUpdated"`
	SessionDeleted          string `json:"sessionDeleted"`
	GatewayUpdated          string `json:"gatewayUpdated"`
	NoGatewaysFound         string `json:"noGatewaysFound"`
	InvalidPort             string `json:"invalidPort"`
	CreatedViaTUI           string `json:"createdViaTUI"`
	ResponseReceived        string `json:"responseReceived"`
	ResponseUnderstood      string `json:"responseUnderstood"`
	ResponseProcessing      string `json:"responseProcessing"`
	ResponseGoodQuestion    string `json:"responseGoodQuestion"`
	ResponseProcessingTask  string `json:"responseProcessingTask"`
	ResponseAnalyzing       string `json:"responseAnalyzing"`
	UnknownModel            string `json:"unknownModel"`
	ModelDefault            string `json:"modelDefault"`
	UnknownThinkLevel       string `json:"unknownThinkLevel"`
	AvailableLevels         string `json:"availableLevels"`
	HelpListAgents          string `json:"helpListAgents"`
	HelpGetAgent            string `json:"helpGetAgent"`
	HelpChatAgent           string `json:"helpChatAgent"`
	HelpListSessions        string `json:"helpListSessions"`
	HelpGetSession          string `json:"helpGetSession"`
	HelpCreateSession       string `json:"helpCreateSession"`
	HelpCloseSession        string `json:"helpCloseSession"`
	HelpResetSession        string `json:"helpResetSession"`
	HelpAbortTask           string `json:"helpAbortTask"`
	HelpListModels          string `json:"helpListModels"`
	HelpSetModel            string `json:"helpSetModel"`
	HelpSetThinkLevel       string `json:"helpSetThinkLevel"`
	HelpSetFastMode         string `json:"helpSetFastMode"`
	HelpSetVerboseMode      string `json:"helpSetVerboseMode"`
	HelpShowStatus          string `json:"helpShowStatus"`
	HelpSetLanguage         string `json:"helpSetLanguage"`
	HelpListLanguages       string `json:"helpListLanguages"`
	HelpShowHelp            string `json:"helpShowHelp"`
	HelpExit                string `json:"helpExit"`
	FailedConnectUMB        string `json:"failedConnectUMB"`
	ConnectedUMB            string `json:"connectedUMB"`
	RequestFailed           string `json:"requestFailed"`
	UMBAnyInput             string `json:"umbAnyInput"`
	Name                    string `json:"name"`
	Alias                   string `json:"alias"`
	On                      string `json:"on"`
	Off                     string `json:"off"`
	Response                string `json:"response"`
	Gateways                string `json:"gateways"`
	Session                 string `json:"session"`
	SoulSettings            string `json:"soulSettings"`
	AgentsDefaultsSoulName  string `json:"agentsDefaultsSoulName"`
	HelpAgentsDefaultsSoulName string `json:"helpAgentsDefaultsSoulName"`
	ExampleSoulName         string `json:"exampleSoulName"`
	AgentsDefaultsSoulEmoji string `json:"agentsDefaultsSoulEmoji"`
	HelpAgentsDefaultsSoulEmoji string `json:"helpAgentsDefaultsSoulEmoji"`
	ExampleSoulEmoji        string `json:"exampleSoulEmoji"`
	SkillsSettings          string `json:"skillsSettings"`
	AgentsDefaultsSkills    string `json:"agentsDefaultsSkills"`
	HelpAgentsDefaultsSkills string `json:"helpAgentsDefaultsSkills"`
	ExampleSkills           string `json:"exampleSkills"`
	AgentsDefaultsSecretSkills string `json:"agentsDefaultsSecretSkills"`
	HelpAgentsDefaultsSecretSkills string `json:"helpAgentsDefaultsSecretSkills"`
	ExampleSecretSkills     string `json:"exampleSecretSkills"`
	DirectorySettings       string `json:"directorySettings"`
	AgentsDefaultsAllowDirs string `json:"agentsDefaultsAllowDirs"`
	HelpAgentsDefaultsAllowDirs string `json:"helpAgentsDefaultsAllowDirs"`
	ExampleAllowDirs        string `json:"exampleAllowDirs"`
	AgentsDefaultsDenyDirs  string `json:"agentsDefaultsDenyDirs"`
	HelpAgentsDefaultsDenyDirs string `json:"helpAgentsDefaultsDenyDirs"`
	ExampleDenyDirs         string `json:"exampleDenyDirs"`
	ClawhubSettings         string `json:"clawhubSettings"`
	ClawhubApiKey           string `json:"clawhubApiKey"`
	HelpClawhubApiKey       string `json:"helpClawhubApiKey"`
	ExampleApiKey           string `json:"exampleApiKey"`
	SchedulerConfiguration  string `json:"schedulerConfiguration"`
	SchedulerEnabled        string `json:"schedulerEnabled"`
	HelpSchedulerEnabled    string `json:"helpSchedulerEnabled"`
	SchedulerMqttUrl        string `json:"schedulerMqttUrl"`
	HelpSchedulerMqttUrl    string `json:"helpSchedulerMqttUrl"`
	Strings                 map[string]string `json:"strings"`
}

var (
	languagePacks   map[string]*LanguagePack
	currentLang     string
	translations    map[string]Translations
	builtinStrings  map[string]map[string]string
	mu              sync.RWMutex
)

func init() {
	languagePacks = make(map[string]*LanguagePack)
	translations = make(map[string]Translations)
	builtinStrings = make(map[string]map[string]string)
	
	initBuiltinStrings()
	loadLanguagePacks()
	loadLanguageFromConfig()
	
	if currentLang == "" {
		currentLang = detectSystemLanguage()
	}
	
	buildTranslations()
}

func initBuiltinStrings() {
	builtinStrings["zh"] = map[string]string{
		"welcomeMsg":              "欢迎使用 魔博！这个向导将帮助您完成初始配置。",
		"modeTitle":               "请选择配置模式:",
		"expertMode":              "1. 老手模式 - 显示配置文件清单，手工配置",
		"noviceMode":              "2. 新手模式 - 启动 HTTP 配置页面",
		"selectModeMsg":           "请选择模式 (1/2): ",
		"configFilesTitle":        "以下是需要配置的文件:",
		"mainConfig":              "1. 主配置文件:",
		"storageConfig":           "2. 存储配置:",
		"loggingConfig":           "3. 日志配置:",
		"skillsConfig":            "4. 技能配置:",
		"pluginsConfig":           "5. 插件配置:",
		"manualEditMsg":           "请根据需要手工编辑这些配置文件，然后启动系统。",
		"startCmdMsg":             "启动命令:",
		"startingServerMsg":       "正在启动配置服务器...",
		"configPageMsg":           "配置页面地址: http://localhost:54780/config",
		"saveConfigMsg":           "请在浏览器中打开上述地址，完成配置后点击 '保存配置' 按钮。",
		"autoApplyMsg":            "配置保存后，系统会自动应用新配置并启动。",
		"serverStartedMsg":        "配置服务器已启动，监听端口 54780",
		"invalidChoiceMsg":        "无效的选择，请重新运行向导。",
		"guideCompleteMsg":        "引导向导完成!",
		"pressCtrlCToStop":        "按 Ctrl-C 停止服务器",
		"receivedFormData":        "收到表单数据: systemName=%s, port=%s, llmProvider=%s",
		"configFilesWritten":      "配置文件写入成功",
		"writeConfigFailed":       "写入配置文件失败: %v",
		"systemConfig":            "系统配置",
		"llmConfig":               "大语言模型配置",
		"storageConfiguration":    "存储配置",
		"basicSettings":           "基础设置",
		"moduleSettings":          "模块设置",
		"addChannel":              "添加渠道",
		"remove":                  "删除",
		"delete":                  "删除",
		"addAgent":                "添加代理",
		"agentConfiguration":      "代理配置",
		"modelAdvancedSettings":   "高级设置",
		"apiProtocol":             "协议类型",
		"contextWindow":           "最大上下文",
		"maxTokens":               "最大输出",
		"dmPolicy":                "私聊策略",
		"groupPolicy":             "群组策略",
		"allowFrom":               "允许来源",
		"inheritFromChannel":      "继承通道设置",
		"feishu":                  "飞书",
		"feishuAppId":             "飞书 App ID",
		"feishuAppSecret":         "飞书 App Secret",
		"weCom":                   "企业微信",
		"weComBotId":              "企业微信 Bot ID",
		"weComSecret":             "企业微信 Secret",
		"telegram":                "Telegram",
		"telegramBotToken":        "Telegram Bot Token",
		"telegramChatId":          "Telegram Chat ID",
		"qq":                      "QQ",
		"qqAppId":                 "QQ App ID",
		"qqAppKey":                "QQ App Key",
		"whatsApp":                "WhatsApp",
		"whatsAppApiKey":          "WhatsApp API Key",
		"whatsAppPhoneNumber":     "WhatsApp 电话号码",
		"discord":                 "Discord",
		"discordBotToken":         "Discord Bot Token",
		"discordChannelId":        "Discord Channel ID",
		"soulSettings":            "Soul 设置",
		"agentsDefaultsSoulName":  "Soul 名称",
		"helpAgentsDefaultsSoulName": "代理的 Soul 显示名称，用于个性化展示。",
		"exampleSoulName":         "Code Assistant",
		"agentsDefaultsSoulEmoji": "Soul 表情",
		"helpAgentsDefaultsSoulEmoji": "代理的 Soul 表情符号，增强视觉识别。",
		"exampleSoulEmoji":        "👨‍💻",
		"skillsSettings":          "技能清单设置",
		"agentsDefaultsSkills":    "技能清单",
		"helpAgentsDefaultsSkills": "代理默认可用的技能列表，逗号分隔。",
		"exampleSkills":           "python_runner, file_reader, web_search",
		"agentsDefaultsSecretSkills": "加密技能清单",
		"helpAgentsDefaultsSecretSkills": "代理可用的敏感技能列表，逗号分隔。",
		"exampleSecretSkills":     "api_keys, credentials",
		"directorySettings":       "目录权限设置",
		"agentsDefaultsAllowDirs": "允许访问目录",
		"helpAgentsDefaultsAllowDirs": "代理允许访问的目录列表，逗号分隔。",
		"exampleAllowDirs":        "./workspace, ./data",
		"agentsDefaultsDenyDirs":  "拒绝访问目录",
		"helpAgentsDefaultsDenyDirs": "代理禁止访问的目录列表，逗号分隔。",
		"exampleDenyDirs":         "/etc, /root",
		"sandboxSettings":         "沙箱设置",
		"sandboxMode":             "沙箱模式",
		"clawhubSettings":         "Clawhub 设置",
		"clawhubApiKey":           "Clawhub API Key",
		"helpClawhubApiKey":       "访问 Clawhub 技能市场的 API 密钥。",
		"exampleApiKey":           "your-clawhub-api-key",
		"loggingConfiguration":    "日志配置",
		"skillsConfiguration":     "技能配置",
		"pluginsConfiguration":    "插件配置",
		"channelsConfiguration":   "通道配置",
		"agentsConfiguration":     "代理配置",
		"systemName":              "系统名称",
		"port":                    "端口",
		"authentication":          "启用认证",
		"workspace":               "工作空间",
		"llmProvider":             "LLM 提供商",
		"llmModel":                "LLM 模型",
		"llmApiKey":               "API Key",
		"llmBaseUrl":              "基础地址",
		"storageType":             "存储类型",
		"storagePath":             "存储路径",
		"redisUrl":                "Redis URL",
		"logLevel":                "日志级别",
		"logFile":                 "日志文件",
		"logRotate":               "日志轮转",
		"skillsEnabled":           "启用技能",
		"skillsPath":              "技能路径",
		"skillsAllowlist":         "技能白名单",
		"pluginsEnabled":          "启用插件",
		"pluginsPath":             "插件路径",
		"pluginsAllowlist":        "插件白名单",
		"channelsEnabled":         "启用通道",
		"channelsAllowFrom":       "允许来源",
		"channelsDmScope":         "DM 范围",
		"agentsEnabled":           "启用代理",
		"agentsDefaultsModel":     "默认模型",
		"agentsDefaultsWorkspace": "默认工作空间",
		"agentsDefaultsTimeout":   "默认超时时间(秒)",
		"helpLLMProvider":         "选择大语言模型服务提供商。选择 custom 可配置自定义 API 端点。",
		"helpLLMModel":            "指定要使用的 LLM 模型名称，如 gpt-4o, claude-3-sonnet 等。",
		"helpLLMApiKey":           "API 密钥用于认证，不填则使用环境变量或匿名访问。",
		"helpLLMBaseUrl":          "自定义 API 基础地址，用于本地模型或代理服务。",
		"helpApiProtocol":         "API 协议类型，需与提供商匹配。openai-completions 兼容大多数服务。",
		"helpContextWindow":       "模型能处理的最大上下文 token 数。越大支持更长对话，但消耗更多资源。",
		"helpMaxTokens":           "单次响应的最大 token 数。限制输出长度，影响响应速度。",
		"helpStorageType":         "local: 使用本地文件存储；Redis: 使用 Redis 缓存数据，提升性能。",
		"helpStoragePath":         "本地存储的数据目录路径，存放配置、会话等数据。",
		"helpRedisUrl":            "Redis 服务器连接地址，启用 Redis 存储时必填。",
		"helpLogLevel":            "debug: 详细调试信息；info: 正常运行日志；warn: 仅警告；error: 仅错误。",
		"helpLogFile":             "日志文件保存路径，记录系统运行日志便于排查问题。",
		"helpLogRotate":           "启用后日志文件会按大小或时间自动分割，防止单个文件过大。",
		"helpDmPolicy":            "open: 所有人可私聊；closed: 禁止私聊；friend-only: 仅好友可私聊。",
		"helpGroupPolicy":         "open: 允许加入群组；closed: 群组需邀请才能加入。",
		"helpAllowFrom":           "允许访问的来源列表，* 表示允许所有，多个用逗号分隔。",
		"helpSkillsEnabled":       "启用后系统可使用技能扩展功能，如文件操作、web搜索等。",
		"helpSkillsPath":          "技能插件存放目录，系统会自动加载该目录下的技能。",
		"helpSkillsAllowlist":     "允许使用的技能列表，* 表示全部允许，多个用逗号分隔。",
		"helpPluginsEnabled":      "启用后系统可加载第三方插件扩展功能。",
		"helpPluginsPath":         "插件存放目录，系统会自动加载该目录下的插件。",
		"helpPluginsAllowlist":    "允许使用的插件列表，* 表示全部允许，多个用逗号分隔。",
		"helpAgentsEnabled":       "启用后可创建和管理 AI 代理，实现自动化任务。",
		"helpAgentsDefaultsModel": "新建代理时使用的默认模型，可在创建时覆盖。",
		"helpAgentsDefaultsWorkspace": "代理的默认工作空间目录，存放任务相关文件。",
		"helpAgentsDefaultsTimeout": "代理执行任务的默认超时时间，超时任务会被终止。",
		"helpSandboxMode":         "off: 关闭沙箱；non-main: 非主代理使用沙箱；all: 所有代理使用沙箱。沙箱提供隔离环境，增强安全性。",
		"descLLMOpenAI":           "使用 OpenAI 官方 API，支持 gpt-4o, gpt-4, gpt-3.5-turbo 等模型。",
		"descLLMAnthropic":        "使用 Anthropic Claude API，支持 claude-3-sonnet, claude-3-opus 等模型。",
		"descLLMGoogle":           "使用 Google Gemini API，支持 Gemini Pro, Gemini Ultra 等模型。",
		"descLLMAzure":            "使用 Microsoft Azure OpenAI API，企业级安全合规方案。",
		"descLLMCustom":           "自定义 API 端点，适用于本地部署模型或代理服务。",
		"descProtoCompletions":    "标准 OpenAI Completions 协议，兼容性最强，支持大多数服务。",
		"descProtoResponses":      "OpenAI Responses 格式，支持流式响应和函数调用。",
		"descProtoGoogle":         "Google Generative AI 原生协议。",
		"descProtoAnthropic":      "Anthropic Messages 原生协议，支持 Claude 特有功能。",
		"descStorageLocal":        "使用本地文件系统存储数据，适合单机部署，无需额外依赖。",
		"descStorageRedis":        "使用 Redis 缓存数据，提升读写性能，适合高并发场景。",
		"descLogDebug":            "输出详细调试信息，适合开发阶段排查问题。",
		"descLogInfo":             "输出正常运行日志，记录关键操作和状态。",
		"descLogWarn":             "仅输出警告信息，减少日志量，适合生产环境。",
		"descLogError":            "仅输出错误信息，最小化日志输出。",
		"descLogRotateOn":         "启用日志轮转，自动分割大文件，便于日志管理。",
		"descLogRotateOff":        "不启用日志轮转，所有日志写入单个文件。",
		"descDmOpen":              "允许所有人发送私聊消息。",
		"descDmClosed":            "禁止所有私聊消息。",
		"descDmFriendOnly":        "仅允许好友发送私聊消息。",
		"descGroupOpen":           "允许任何人加入群组。",
		"descGroupClosed":         "群组需要邀请才能加入。",
		"descSandboxOff":          "不启用沙箱模式，智能体具有完整系统权限。",
		"descSandboxNonMain":      "仅非主智能体使用沙箱，主智能体保留完整权限。",
		"descSandboxAll":          "所有智能体均使用沙箱，提供最高安全隔离。",
		"configurationSaved":      "配置保存成功",
		"configurationSavedSuccessfully": "配置保存成功！",
		"followingConfigFilesUpdated":    "以下配置文件已更新：",
		"systemWillApplyConfig":   "系统会自动应用新配置并启动。",
		"returnToConfigPage":      "返回配置页面",
		"configurationPage":       "魔博配置页面",
		"servicePort":             "服务端口",
		"workspaceDirectory":      "工作空间目录",
		"defaultLLMProvider":      "服务提供商",
		"defaultLLMModel":         "模型名称",
		"enterApiKey":             "输入 API 密钥",
		"enterApiBaseUrl":         "输入 API 基础 URL",
		"enterApiBaseUrlOptional": "输入 API 基础 URL（可选）",
		"localStorage":            "本地存储",
		"enterRedisUrl":           "输入 Redis URL",
		"enterRedisUrlWhen":       "输入 Redis URL（当存储类型为 Redis 时）",
		"enable":                  "启用",
		"disable":                 "禁用",
		"commaSeparatedSkillIds":  "逗号分隔的技能 ID 列表",
		"commaSeparatedPluginIds": "逗号分隔的插件 ID 列表",
		"commaSeparatedChannelIds": "逗号分隔的通道 ID 列表",
		"global":                  "全局",
		"perChannelPeer":          "按通道对等",
		"defaultWorkspace":        "默认工作空间",
		"defaultTimeout":          "默认超时",
		"saveConfiguration":       "保存配置",
		"yes":                     "是",
		"no":                      "否",
		"customModel":             "custom",
		"expertModeTitle":         "老手模式 - 配置文件清单",
		"expertModeFileList":      "Expert Mode - Configuration File List",
		"noviceModeTitle":         "新手模式 - HTTP 配置页面",
		"noviceModeHttpPage":      "Novice Mode - HTTP Configuration Page",
		"chinese":                 "中文",
		"english":                 "English",
		"selectLanguage":          "请选择语言:",
		"select":                  "请选择",
		"setupWizard":      "mobot 引导向导",
		"usage":                   "用途",
		"purpose":                 "Purpose",
		"defaultAIModelSettings":  "默认 AI 模型设置",
		"channelsSettings":        "通道设置",
		"agentsConfig":            "Agents 配置",
		"tmuxSessionList":         "tmux 会话列表",
		"noActiveSessions":        "没有活跃的 tmux 会话",
		"sessionNotFound":         "会话 %s 不存在",
		"sessionCreated":          "会话 %s 创建成功",
		"sessionStarted":          "会话 %s 已启动",
		"sessionStopped":          "会话 %s 已停止",
		"createTmuxSession":       "创建 tmux 会话",
		"startTmuxSession":        "启动 tmux 会话",
		"stopTmuxSession":         "停止 tmux 会话",
		"enterSessionName":        "请输入会话名称",
		"enterSessionNamePrompt":  "请输入会话名称: ",
		"enterSessionToStart":     "请输入要启动的会话名称: ",
		"enterSessionToStop":      "请输入要停止的会话名称: ",
		"configSavedSuccess":      "配置保存成功！",
		"configSavedInfo1":        "配置文件已更新。",
		"configSavedInfo2":        "系统将自动应用新配置。",
		"backToConfig":            "返回配置页面",
		"cliLanguageSet":          "语言已设置为: %s",
		"cliLanguageGet":          "当前语言: %s",
		"cliLanguageListTitle":    "支持的语言:",
		"cliLanguageZh":           "zh - 中文",
		"cliLanguageEn":           "en - English",
		"cliPluginInstallSuccess": "插件安装成功！",
		"cliPluginInstallFailed":  "插件安装失败: %v",
		"cliPluginUninstallSuccess": "插件卸载成功！",
		"cliPluginNotFound":       "插件不存在: %s",
		"cliPluginPathRequired":   "请提供插件路径",
		"cliPluginNameRequired":   "请提供插件名称",
		"cliConfigSetSuccess":     "配置设置成功: %s = %s",
		"cliConfigKeyRequired":    "请提供配置键名",
		"cliSkillInstallSuccess":  "技能安装成功: %s",
		"cliSkillUninstallSuccess": "技能卸载成功: %s",
		"cliInvalidLanguage":      "无效的语言代码",
		"cliPleaseSpecifyLang":    "请指定语言代码 (zh 或 en)",
		"cliCommandHelp":          "显示帮助信息",
		"cliCommandVersion":       "显示版本信息",
		"agentCreated":            "智能体创建成功！",
		"agentUpdated":            "智能体更新成功！",
		"agentDeleted":            "智能体删除成功！",
		"agentStarted":            "智能体启动成功！",
		"agentStopped":            "智能体停止成功！",
		"agentNotFound":           "智能体未找到",
		"agentIdRequired":         "需要智能体ID或别名",
		"agentNameRequired":       "需要智能体名称",
		"gatewayStarted":          "网关启动成功！",
		"gatewayStopped":          "网关停止成功！",
		"gatewayRunning":          "网关状态：运行中",
		"gatewayStoppedStatus":    "网关状态：已停止",
		"channelCreated":          "渠道创建成功！",
		"channelDeleted":          "渠道删除成功！",
		"channelStarted":          "渠道启动成功！",
		"channelStopped":          "渠道停止成功！",
		"modelSet":                "模型已设置为：%s",
		"thinkLevelSet":           "思考级别已设置为：%s",
		"fastModeEnabled":         "快速模式已启用",
		"fastModeDisabled":        "快速模式已禁用",
		"verboseModeEnabled":      "详细模式已启用",
		"verboseModeDisabled":     "详细模式已禁用",
		"sessionReset":            "会话已重置，开始新对话。",
		"taskAborted":             "正在中止任务...",
		"enterMessage":            "输入消息：",
		"chatWithAgent":           "=== 与智能体聊天：%s ===",
		"chatAlias":               "别名：%s",
		"chatEndConversation":     "输入'exit'或'quit'结束对话",
		"endingConversation":      "正在结束对话...",
		"unknownCommand":          "未知命令。输入'help'获取可用命令。",
		"noAgentsFound":           "未找到智能体",
		"noSessionsFound":         "未找到会话",
		"noChannelsFound":         "未找到渠道",
		"noModelsFound":           "未找到模型",
		"serviceNotAvailable":     "%s服务不可用",
		"operationFailed":         "%s失败：%w",
		"welcome":                 "=== mobot TUI ===",
		"mode":                    "模式：%s",
		"pressCtrlC":              "按Ctrl+C或输入'exit'退出",
		"statusHeader":            "=== 当前状态 ===",
		"statusModel":             "模型：%s",
		"statusThinkLevel":        "思考级别：%s",
		"statusFastMode":          "快速模式：%s",
		"statusVerboseMode":       "详细模式：%s",
		"statusAgents":            "智能体数量：%d",
		"statusSessions":          "会话数量：%d",
		"statusFooter":            "=====================",
		"availableModels":         "可用模型：",
		"availableCommands":       "可用命令：",
		"agentInteraction":        "=== 智能体交互 ===",
		"sessionManagement":       "=== 会话管理 ===",
		"modelSettings":           "=== 模型设置 ===",
		"system":                  "=== 系统 ===",
		"languageChanged":         "语言已更改为：%s",
		"languageNotFound":        "未找到语言：%s",
		"languageListHeader":      "可用语言：",
		"languageAdded":           "语言包添加成功！",
		"languageDeleted":         "语言包删除成功！",
		"languageCodeRequired":    "需要语言代码",
		"languageNameRequired":    "需要语言名称",
	}

	builtinStrings["en"] = map[string]string{
		"welcomeMsg":              "Welcome to mobot! This wizard will help you complete the initial configuration.",
		"modeTitle":               "Please select configuration mode:",
		"expertMode":              "1. Expert mode - Show configuration file list, manual configuration",
		"noviceMode":              "2. Novice mode - Start HTTP configuration page",
		"selectModeMsg":           "Please select mode (1/2): ",
		"configFilesTitle":        "The following files need to be configured:",
		"mainConfig":              "1. Main configuration file:",
		"storageConfig":           "2. Storage configuration:",
		"loggingConfig":           "3. Logging configuration:",
		"skillsConfig":            "4. Skills configuration:",
		"pluginsConfig":           "5. Plugins configuration:",
		"manualEditMsg":           "Please edit these configuration files manually as needed, then start the system.",
		"startCmdMsg":             "Start command:",
		"startingServerMsg":       "Starting configuration server...",
		"configPageMsg":           "Configuration page address: http://localhost:54780/config",
		"saveConfigMsg":           "Please open the above address in your browser, complete the configuration, and click the 'Save Configuration' button.",
		"autoApplyMsg":            "After saving the configuration, the system will automatically apply the new configuration and start.",
		"serverStartedMsg":        "Configuration server started, listening on port 54780",
		"invalidChoiceMsg":        "Invalid choice, please run the wizard again.",
		"guideCompleteMsg":        "Guide wizard completed!",
		"pressCtrlCToStop":        "Press Ctrl-C to stop the server",
		"receivedFormData":        "Received form data: systemName=%s, port=%s, llmProvider=%s",
		"configFilesWritten":      "Configuration files written successfully",
		"writeConfigFailed":       "Failed to write configuration files: %v",
		"systemConfig":            "System Configuration",
		"llmConfig":               "LLM Configuration",
		"storageConfiguration":    "Storage Configuration",
		"basicSettings":           "Basic Settings",
		"moduleSettings":          "Module Settings",
		"addChannel":              "Add Channel",
		"remove":                  "Remove",
		"delete":                  "Delete",
		"addAgent":                "Add Agent",
		"agentConfiguration":      "Agent Configuration",
		"modelAdvancedSettings":   "Advanced Settings",
		"apiProtocol":             "Protocol",
		"contextWindow":           "Context Window",
		"maxTokens":               "Max Output",
		"dmPolicy":                "DM Policy",
		"groupPolicy":             "Group Policy",
		"allowFrom":               "Allow From",
		"inheritFromChannel":      "Inherit from Channel",
		"feishu":                  "Feishu",
		"feishuAppId":             "Feishu App ID",
		"feishuAppSecret":         "Feishu App Secret",
		"weCom":                   "WeCom",
		"weComBotId":              "WeCom Bot ID",
		"weComSecret":             "WeCom Secret",
		"telegram":                "Telegram",
		"telegramBotToken":        "Telegram Bot Token",
		"telegramChatId":          "Telegram Chat ID",
		"qq":                      "QQ",
		"qqAppId":                 "QQ App ID",
		"qqAppKey":                "QQ App Key",
		"whatsApp":                "WhatsApp",
		"whatsAppApiKey":          "WhatsApp API Key",
		"whatsAppPhoneNumber":     "WhatsApp Phone Number",
		"discord":                 "Discord",
		"discordBotToken":         "Discord Bot Token",
		"discordChannelId":        "Discord Channel ID",
		"soulSettings":            "Soul Settings",
		"agentsDefaultsSoulName":  "Soul Name",
		"helpAgentsDefaultsSoulName": "Agent's Soul display name for personalized presentation.",
		"exampleSoulName":         "Code Assistant",
		"agentsDefaultsSoulEmoji": "Soul Emoji",
		"helpAgentsDefaultsSoulEmoji": "Agent's Soul emoji for visual recognition.",
		"exampleSoulEmoji":        "👨‍💻",
		"skillsSettings":          "Skills Settings",
		"agentsDefaultsSkills":    "Skills List",
		"helpAgentsDefaultsSkills": "Default available skills for agents, comma separated.",
		"exampleSkills":           "python_runner, file_reader, web_search",
		"agentsDefaultsSecretSkills": "Secret Skills List",
		"helpAgentsDefaultsSecretSkills": "Sensitive skills available for agents, comma separated.",
		"exampleSecretSkills":     "api_keys, credentials",
		"directorySettings":       "Directory Settings",
		"agentsDefaultsAllowDirs": "Allowed Directories",
		"helpAgentsDefaultsAllowDirs": "Directories allowed for agent access, comma separated.",
		"exampleAllowDirs":        "./workspace, ./data",
		"agentsDefaultsDenyDirs":  "Denied Directories",
		"helpAgentsDefaultsDenyDirs": "Directories denied for agent access, comma separated.",
		"exampleDenyDirs":         "/etc, /root",
		"sandboxSettings":         "Sandbox Settings",
		"sandboxMode":             "Sandbox Mode",
		"clawhubSettings":         "Clawhub Settings",
		"clawhubApiKey":           "Clawhub API Key",
		"helpClawhubApiKey":       "API key for accessing Clawhub skill market.",
		"exampleApiKey":           "your-clawhub-api-key",
		"loggingConfiguration":    "Logging Configuration",
		"skillsConfiguration":     "Skills Configuration",
		"pluginsConfiguration":    "Plugins Configuration",
		"channelsConfiguration":   "Channels Configuration",
		"agentsConfiguration":     "Agents Configuration",
		"systemName":              "System Name",
		"port":                    "Port",
		"authentication":          "Enable Authentication",
		"workspace":               "Workspace",
		"llmProvider":             "LLM Provider",
		"llmModel":                "LLM Model",
		"llmApiKey":               "API Key",
		"llmBaseUrl":              "Base URL",
		"storageType":             "Storage Type",
		"storagePath":             "Storage Path",
		"redisUrl":                "Redis URL",
		"logLevel":                "Log Level",
		"logFile":                 "Log File",
		"logRotate":               "Log Rotation",
		"skillsEnabled":           "Enable Skills",
		"skillsPath":              "Skills Path",
		"skillsAllowlist":         "Skills Allowlist",
		"pluginsEnabled":          "Enable Plugins",
		"pluginsPath":             "Plugins Path",
		"pluginsAllowlist":        "Plugins Allowlist",
		"channelsEnabled":         "Enable Channels",
		"channelsAllowFrom":       "Allow From",
		"channelsDmScope":         "DM Scope",
		"agentsEnabled":           "Enable Agents",
		"agentsDefaultsModel":     "Default Model",
		"agentsDefaultsWorkspace": "Default Workspace",
		"agentsDefaultsTimeout":   "Timeout",
		"helpLLMProvider":         "Select LLM service provider. Choose 'custom' for custom API endpoints.",
		"helpLLMModel":            "Specify LLM model name like gpt-4o, claude-3-sonnet, etc.",
		"helpLLMApiKey":           "API key for authentication. Leave empty for environment variables or anonymous access.",
		"helpLLMBaseUrl":          "Custom API base URL for local models or proxy services.",
		"helpApiProtocol":         "API protocol type, must match provider. openai-completions is compatible with most services.",
		"helpContextWindow":       "Maximum context tokens the model can process. Larger values support longer conversations but consume more resources.",
		"helpMaxTokens":           "Maximum tokens per response. Limits output length and affects response speed.",
		"helpStorageType":         "local: Use local file storage; Redis: Use Redis for caching to improve performance.",
		"helpStoragePath":         "Local storage directory path for configuration, sessions, and other data.",
		"helpRedisUrl":            "Redis server connection address, required when Redis storage is enabled.",
		"helpLogLevel":            "debug: Detailed debug info; info: Normal logs; warn: Warnings only; error: Errors only.",
		"helpLogFile":             "Log file path for system logs, helpful for troubleshooting.",
		"helpLogRotate":           "When enabled, log files are automatically rotated by size/time to prevent oversized files.",
		"helpDmPolicy":            "open: Everyone can DM; closed: DMs disabled; friend-only: Friends only.",
		"helpGroupPolicy":         "open: Allow group joins; closed: Groups require invitation.",
		"helpAllowFrom":           "List of allowed sources. Use '*' for all, separate multiple with commas.",
		"helpSkillsEnabled":       "Enable to use skill extensions like file operations, web search, etc.",
		"helpSkillsPath":          "Directory where skill plugins are stored. Skills are auto-loaded from this directory.",
		"helpSkillsAllowlist":     "List of allowed skills. Use '*' for all, separate multiple with commas.",
		"helpPluginsEnabled":      "Enable to load third-party plugins to extend functionality.",
		"helpPluginsPath":         "Directory where plugins are stored. Plugins are auto-loaded from this directory.",
		"helpPluginsAllowlist":    "List of allowed plugins. Use '*' for all, separate multiple with commas.",
		"helpAgentsEnabled":       "Enable to create and manage AI agents for automated tasks.",
		"helpAgentsDefaultsModel": "Default model used when creating new agents. Can be overridden per agent.",
		"helpAgentsDefaultsWorkspace": "Default workspace directory for agents to store task-related files.",
		"helpAgentsDefaultsTimeout": "Default timeout for agent tasks. Tasks exceeding this will be terminated.",
		"helpSandboxMode":         "off: Disable sandbox; non-main: Sandbox for non-main agents; all: Sandbox for all agents. Sandbox provides isolated environment for enhanced security.",
		"descLLMOpenAI":           "Use OpenAI official API, supports gpt-4o, gpt-4, gpt-3.5-turbo and other models.",
		"descLLMAnthropic":        "Use Anthropic Claude API, supports claude-3-sonnet, claude-3-opus and other models.",
		"descLLMGoogle":           "Use Google Gemini API, supports Gemini Pro, Gemini Ultra and other models.",
		"descLLMAzure":            "Use Microsoft Azure OpenAI API, enterprise-grade security compliance solution.",
		"descLLMCustom":           "Custom API endpoint, suitable for locally deployed models or proxy services.",
		"descProtoCompletions":    "Standard OpenAI Completions protocol, most compatible with majority of services.",
		"descProtoResponses":      "OpenAI Responses format, supports streaming responses and function calls.",
		"descProtoGoogle":         "Google Generative AI native protocol.",
		"descProtoAnthropic":      "Anthropic Messages native protocol, supports Claude-specific features.",
		"descStorageLocal":        "Use local file system for data storage, suitable for single-machine deployment, no additional dependencies.",
		"descStorageRedis":        "Use Redis for caching, improves read/write performance, suitable for high-concurrency scenarios.",
		"descLogDebug":            "Output detailed debug information, suitable for development phase troubleshooting.",
		"descLogInfo":             "Output normal operation logs, records key operations and status.",
		"descLogWarn":             "Output warnings only, reduces log volume, suitable for production environment.",
		"descLogError":            "Output errors only, minimal log output.",
		"descLogRotateOn":         "Enable log rotation, automatically split large files for easier management.",
		"descLogRotateOff":        "Disable log rotation, all logs written to single file.",
		"descDmOpen":              "Allow everyone to send direct messages.",
		"descDmClosed":            "Disable all direct messages.",
		"descDmFriendOnly":        "Allow only friends to send direct messages.",
		"descGroupOpen":           "Allow anyone to join groups.",
		"descGroupClosed":         "Groups require invitation to join.",
		"descSandboxOff":          "Disable sandbox mode, agents have full system permissions.",
		"descSandboxNonMain":      "Sandbox for non-main agents only, main agent retains full permissions.",
		"descSandboxAll":          "All agents use sandbox, provides highest security isolation.",
		"configurationSaved":      "Configuration Saved",
		"configurationSavedSuccessfully": "Configuration Saved Successfully!",
		"followingConfigFilesUpdated":    "The following configuration files have been updated:",
		"systemWillApplyConfig":   "The system will automatically apply the new configuration and start.",
		"returnToConfigPage":      "Return to Configuration Page",
		"configurationPage":       "mobot Configuration Page",
		"servicePort":             "Service Port",
		"workspaceDirectory":      "Workspace Directory",
		"defaultLLMProvider":      "Service Provider",
		"defaultLLMModel":         "Model Name",
		"enterApiKey":             "Enter API Key",
		"enterApiBaseUrl":         "Enter API Base URL",
		"enterApiBaseUrlOptional": "Enter API Base URL (optional)",
		"localStorage":            "Local Storage",
		"enterRedisUrl":           "Enter Redis URL",
		"enterRedisUrlWhen":       "Enter Redis URL (when storage type is Redis)",
		"enable":                  "Enable",
		"disable":                 "Disable",
		"commaSeparatedSkillIds":  "Comma-separated list of skill IDs",
		"commaSeparatedPluginIds": "Comma-separated list of plugin IDs",
		"commaSeparatedChannelIds": "Comma-separated list of channel IDs",
		"global":                  "Global",
		"perChannelPeer":          "Per-channel Peer",
		"defaultWorkspace":        "Default Workspace",
		"defaultTimeout":          "Timeout",
		"saveConfiguration":       "Save Configuration",
		"yes":                     "Yes",
		"no":                      "No",
		"customModel":             "custom",
		"expertModeTitle":         "Expert Mode - Configuration File List",
		"expertModeFileList":      "Expert Mode - Configuration File List",
		"noviceModeTitle":         "Novice Mode - HTTP Configuration Page",
		"noviceModeHttpPage":      "Novice Mode - HTTP Configuration Page",
		"chinese":                 "Chinese",
		"english":                 "English",
		"selectLanguage":          "Please select language:",
		"select":                  "Please select",
		"setupWizard":      "mobot Setup Wizard",
		"usage":                   "Purpose",
		"purpose":                 "Purpose",
		"defaultAIModelSettings":  "Default AI model settings",
		"channelsSettings":        "Channels settings",
		"agentsConfig":            "Agents configuration",
		"tmuxSessionList":         "tmux session list",
		"noActiveSessions":        "No active tmux sessions",
		"sessionNotFound":         "Session %s not found",
		"sessionCreated":          "Session %s created successfully",
		"sessionStarted":          "Session %s started",
		"sessionStopped":          "Session %s stopped",
		"createTmuxSession":       "Create tmux session",
		"startTmuxSession":        "Start tmux session",
		"stopTmuxSession":         "Stop tmux session",
		"enterSessionName":        "Enter session name",
		"enterSessionNamePrompt":  "Enter session name: ",
		"enterSessionToStart":     "Enter the session name to start: ",
		"enterSessionToStop":      "Enter the session name to stop: ",
		"configSavedSuccess":      "Configuration saved successfully!",
		"configSavedInfo1":        "Configuration files have been updated.",
		"configSavedInfo2":        "The system will automatically apply the new configuration.",
		"backToConfig":            "Back to configuration page",
		"cliLanguageSet":          "Language set to: %s",
		"cliLanguageGet":          "Current language: %s",
		"cliLanguageListTitle":    "Supported languages:",
		"cliLanguageZh":           "zh - Chinese",
		"cliLanguageEn":           "en - English",
		"cliPluginInstallSuccess": "Plugin installed successfully!",
		"cliPluginInstallFailed":  "Failed to install plugin: %v",
		"cliPluginUninstallSuccess": "Plugin uninstalled successfully!",
		"cliPluginNotFound":       "Plugin not found: %s",
		"cliPluginPathRequired":   "Please provide plugin path",
		"cliPluginNameRequired":   "Please provide plugin name",
		"cliConfigSetSuccess":     "Config set successfully: %s = %s",
		"cliConfigKeyRequired":    "Please provide config key",
		"cliSkillInstallSuccess":  "Skill installed successfully: %s",
		"cliSkillUninstallSuccess": "Skill uninstalled successfully: %s",
		"cliInvalidLanguage":      "Invalid language code",
		"cliPleaseSpecifyLang":    "Please specify a language code (zh or en)",
		"cliCommandHelp":          "Show help information",
		"cliCommandVersion":       "Show version information",
		"agentCreated":            "Agent created successfully!",
		"agentUpdated":            "Agent updated successfully!",
		"agentDeleted":            "Agent deleted successfully!",
		"agentStarted":            "Agent started successfully!",
		"agentStopped":            "Agent stopped successfully!",
		"agentNotFound":           "Agent not found",
		"agentIdRequired":         "agent ID or alias is required",
		"agentNameRequired":       "agent name is required",
		"gatewayStarted":          "Gateway started successfully!",
		"gatewayStopped":          "Gateway stopped successfully!",
		"gatewayRunning":          "Gateway status: running",
		"gatewayStoppedStatus":    "Gateway status: stopped",
		"channelCreated":          "Channel created successfully!",
		"channelDeleted":          "Channel deleted successfully!",
		"channelStarted":          "Channel started successfully!",
		"channelStopped":          "Channel stopped successfully!",
		"modelSet":                "Model set to: %s",
		"thinkLevelSet":           "Think level set to: %s",
		"fastModeEnabled":         "Fast mode enabled",
		"fastModeDisabled":        "Fast mode disabled",
		"verboseModeEnabled":      "Verbose mode enabled",
		"verboseModeDisabled":     "Verbose mode disabled",
		"sessionReset":            "Session reset. Starting fresh conversation.",
		"taskAborted":             "Aborting current task...",
		"enterMessage":            "Enter message:",
		"chatWithAgent":           "=== Chat with Agent: %s ===",
		"chatAlias":               "Alias: %s",
		"chatEndConversation":     "Type 'exit' or 'quit' to end the conversation",
		"endingConversation":      "Ending conversation...",
		"unknownCommand":          "Unknown command. Type 'help' for available commands.",
		"noAgentsFound":           "No agents found",
		"noSessionsFound":         "No sessions found",
		"noChannelsFound":         "No channels found",
		"noModelsFound":           "No models found",
		"serviceNotAvailable":     "%s service is not available",
		"operationFailed":         "%s failed: %w",
		"welcome":                 "=== mobot TUI ===",
		"mode":                    "Mode: %s",
		"pressCtrlC":              "Press Ctrl+C or type 'exit' to quit",
		"statusHeader":            "=== Current Status ===",
		"statusModel":             "Model: %s",
		"statusThinkLevel":        "Think Level: %s",
		"statusFastMode":          "Fast Mode: %s",
		"statusVerboseMode":       "Verbose Mode: %s",
		"statusAgents":            "Agents: %d",
		"statusSessions":          "Sessions: %d",
		"statusFooter":            "=====================",
		"availableModels":         "Available models:",
		"availableCommands":       "Available commands:",
		"agentInteraction":        "=== Agent Interaction ===",
		"sessionManagement":       "=== Session Management ===",
		"modelSettings":           "=== Model Settings ===",
		"system":                  "=== System ===",
		"languageChanged":         "Language changed to: %s",
		"languageNotFound":        "Language not found: %s",
		"languageListHeader":      "Available languages:",
		"languageAdded":           "Language pack added successfully!",
		"languageDeleted":         "Language pack deleted successfully!",
		"languageCodeRequired":    "Language code is required",
		"languageNameRequired":    "Language name is required",
	}
}

func getLanguageConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "config", "language.json")
	}
	return filepath.Join(homeDir, ".mobot", "language.json")
}

func loadLanguageFromConfig() {
	path := getLanguageConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var config struct {
		Language string `json:"language"`
	}
	if err := json.Unmarshal(data, &config); err == nil && config.Language != "" {
		currentLang = config.Language
	}
}

func saveLanguageToConfig(lang string) error {
	path := getLanguageConfigPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(struct {
		Language string `json:"language"`
	}{
		Language: lang,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func detectSystemLanguage() string {
	envVars := []string{"LANG", "LANGUAGE", "LC_ALL", "LC_MESSAGES"}
	for _, env := range envVars {
		if val := os.Getenv(env); val != "" {
			if strings.HasPrefix(strings.ToLower(val), "zh") {
				return "zh"
			} else if strings.HasPrefix(strings.ToLower(val), "en") {
				return "en"
			}
		}
	}
	return "zh"
}

func loadLanguagePacks() {
	translationsDir := "i18n"
	
	files, err := os.ReadDir(translationsDir)
	if err != nil {
		return
	}

	for _, file := range files {
		if filepath.Ext(file.Name()) == ".json" {
			lang := filepath.Base(file.Name())[:len(file.Name())-5]
			data, err := os.ReadFile(filepath.Join(translationsDir, file.Name()))
			if err != nil {
				continue
			}
			var pack LanguagePack
			if err := json.Unmarshal(data, &pack); err != nil {
				continue
			}
			languagePacks[lang] = &pack
		}
	}
}

func mergeStrings(lang string) map[string]string {
	result := make(map[string]string)
	
	if builtin, ok := builtinStrings[lang]; ok {
		for k, v := range builtin {
			result[k] = v
		}
	}
	
	if pack, ok := languagePacks[lang]; ok && pack.Strings != nil {
		flattenStrings(result, pack.Strings, "")
	}
	
	return result
}

func flattenStrings(result map[string]string, data map[string]interface{}, prefix string) {
	for key, value := range data {
		switch v := value.(type) {
		case string:
			fullKey := key
			if prefix != "" {
				fullKey = prefix + "." + key
			}
			result[fullKey] = v
			if strings.Contains(fullKey, "_") {
				result[toCamelCase(fullKey)] = v
			}
		case map[string]interface{}:
			newPrefix := key
			if prefix != "" {
				newPrefix = prefix + "." + key
			}
			flattenStrings(result, v, newPrefix)
		}
	}
}

func toCamelCase(s string) string {
	var result strings.Builder
	nextUpper := false
	
	for i, c := range s {
		if c == '_' {
			nextUpper = true
			continue
		}
		if nextUpper && i > 0 {
			result.WriteRune(unicode.ToUpper(c))
			nextUpper = false
		} else {
			result.WriteRune(c)
		}
	}
	return result.String()
}

func buildTranslations() {
	for lang := range builtinStrings {
		translations[lang] = buildTranslationStruct(lang)
	}
	
	for lang := range languagePacks {
		if _, exists := translations[lang]; !exists {
			translations[lang] = buildTranslationStruct(lang)
		}
	}
}

func buildTranslationStruct(lang string) Translations {
	strings := mergeStrings(lang)
	t := Translations{}
	
	t.WelcomeMsg = strings["welcomeMsg"]
	t.ModeTitle = strings["modeTitle"]
	t.ExpertMode = strings["expertMode"]
	t.NoviceMode = strings["noviceMode"]
	t.SelectModeMsg = strings["selectModeMsg"]
	t.ConfigFilesTitle = strings["configFilesTitle"]
	t.MainConfig = strings["mainConfig"]
	t.StorageConfig = strings["storageConfig"]
	t.LoggingConfig = strings["loggingConfig"]
	t.SkillsConfig = strings["skillsConfig"]
	t.PluginsConfig = strings["pluginsConfig"]
	t.ManualEditMsg = strings["manualEditMsg"]
	t.StartCmdMsg = strings["startCmdMsg"]
	t.StartingServerMsg = strings["startingServerMsg"]
	t.ConfigPageMsg = strings["configPageMsg"]
	t.SaveConfigMsg = strings["saveConfigMsg"]
	t.AutoApplyMsg = strings["autoApplyMsg"]
	t.ServerStartedMsg = strings["serverStartedMsg"]
	t.InvalidChoiceMsg = strings["invalidChoiceMsg"]
	t.GuideCompleteMsg = strings["guideCompleteMsg"]
	t.PressCtrlCToStop = strings["pressCtrlCToStop"]
	t.ReceivedFormData = strings["receivedFormData"]
	t.ConfigFilesWritten = strings["configFilesWritten"]
	t.WriteConfigFailed = strings["writeConfigFailed"]
	t.SystemConfig = strings["systemConfig"]
	t.AppName = strings["appName"]
	t.TitleText = strings["titleText"]
	t.LLMConfig = strings["llmConfig"]
	t.StorageConfiguration = strings["storageConfiguration"]
	t.LoggingConfiguration = strings["loggingConfiguration"]
	t.SkillsConfiguration = strings["skillsConfiguration"]
	t.PluginsConfiguration = strings["pluginsConfiguration"]
	t.ChannelsConfiguration = strings["channelsConfiguration"]
	t.AgentsConfiguration = strings["agentsConfiguration"]
	t.SystemName = strings["systemName"]
	t.Port = strings["port"]
	t.Authentication = strings["authentication"]
	t.Workspace = strings["workspace"]
	t.LLMProvider = strings["llmProvider"]
	t.LLMModel = strings["llmModel"]
	t.LLMApiKey = strings["llmApiKey"]
	t.LLMBaseUrl = strings["llmBaseUrl"]
	t.StorageType = strings["storageType"]
	t.StoragePath = strings["storagePath"]
	t.RedisUrl = strings["redisUrl"]
	t.LogLevel = strings["logLevel"]
	t.LogFile = strings["logFile"]
	t.LogRotate = strings["logRotate"]
	t.SkillsEnabled = strings["skillsEnabled"]
	t.SkillsPath = strings["skillsPath"]
	t.SkillsAllowlist = strings["skillsAllowlist"]
	t.PluginsEnabled = strings["pluginsEnabled"]
	t.PluginsPath = strings["pluginsPath"]
	t.PluginsAllowlist = strings["pluginsAllowlist"]
	t.ChannelsEnabled = strings["channelsEnabled"]
	t.ChannelsAllowFrom = strings["channelsAllowFrom"]
	t.ChannelsDmScope = strings["channelsDmScope"]
	t.AgentsEnabled = strings["agentsEnabled"]
	t.AgentsDefaultsModel = strings["agentsDefaultsModel"]
	t.AgentsDefaultsWorkspace = strings["agentsDefaultsWorkspace"]
	t.AgentsDefaultsTimeout = strings["agentsDefaultsTimeout"]
	t.SoulSettings = strings["soulSettings"]
	t.AgentsDefaultsSoulName = strings["agentsDefaultsSoulName"]
	t.HelpAgentsDefaultsSoulName = strings["helpAgentsDefaultsSoulName"]
	t.ExampleSoulName = strings["exampleSoulName"]
	t.AgentsDefaultsSoulEmoji = strings["agentsDefaultsSoulEmoji"]
	t.HelpAgentsDefaultsSoulEmoji = strings["helpAgentsDefaultsSoulEmoji"]
	t.ExampleSoulEmoji = strings["exampleSoulEmoji"]
	t.SkillsSettings = strings["skillsSettings"]
	t.AgentsDefaultsSkills = strings["agentsDefaultsSkills"]
	t.HelpAgentsDefaultsSkills = strings["helpAgentsDefaultsSkills"]
	t.ExampleSkills = strings["exampleSkills"]
	t.AgentsDefaultsSecretSkills = strings["agentsDefaultsSecretSkills"]
	t.HelpAgentsDefaultsSecretSkills = strings["helpAgentsDefaultsSecretSkills"]
	t.ExampleSecretSkills = strings["exampleSecretSkills"]
	t.DirectorySettings = strings["directorySettings"]
	t.AgentsDefaultsAllowDirs = strings["agentsDefaultsAllowDirs"]
	t.HelpAgentsDefaultsAllowDirs = strings["helpAgentsDefaultsAllowDirs"]
	t.ExampleAllowDirs = strings["exampleAllowDirs"]
	t.AgentsDefaultsDenyDirs = strings["agentsDefaultsDenyDirs"]
	t.HelpAgentsDefaultsDenyDirs = strings["helpAgentsDefaultsDenyDirs"]
	t.ExampleDenyDirs = strings["exampleDenyDirs"]
	t.ClawhubSettings = strings["clawhubSettings"]
	t.ClawhubApiKey = strings["clawhubApiKey"]
	t.HelpClawhubApiKey = strings["helpClawhubApiKey"]
	t.ExampleApiKey = strings["exampleApiKey"]
	t.SchedulerConfiguration = strings["schedulerConfiguration"]
	t.SchedulerEnabled = strings["schedulerEnabled"]
	t.HelpSchedulerEnabled = strings["helpSchedulerEnabled"]
	t.SchedulerMqttUrl = strings["schedulerMqttUrl"]
	t.HelpSchedulerMqttUrl = strings["helpSchedulerMqttUrl"]
	t.ConfigurationSaved = strings["configurationSaved"]
	t.ConfigurationSavedSuccessfully = strings["configurationSavedSuccessfully"]
	t.FollowingConfigFilesUpdated = strings["followingConfigFilesUpdated"]
	t.SystemWillApplyConfig = strings["systemWillApplyConfig"]
	t.ReturnToConfigPage = strings["returnToConfigPage"]
	t.ConfigurationPage = strings["configurationPage"]
	t.ServicePort = strings["servicePort"]
	t.WorkspaceDirectory = strings["workspaceDirectory"]
	t.DefaultLLMProvider = strings["defaultLLMProvider"]
	t.DefaultLLMModel = strings["defaultLLMModel"]
	t.EnterApiKey = strings["enterApiKey"]
	t.EnterApiBaseUrl = strings["enterApiBaseUrl"]
	t.EnterApiBaseUrlOptional = strings["enterApiBaseUrlOptional"]
	t.LocalStorage = strings["localStorage"]
	t.EnterRedisUrl = strings["enterRedisUrl"]
	t.EnterRedisUrlWhen = strings["enterRedisUrlWhen"]
	t.Enable = strings["enable"]
	t.Disable = strings["disable"]
	t.CommaSeparatedSkillIds = strings["commaSeparatedSkillIds"]
	t.CommaSeparatedPluginIds = strings["commaSeparatedPluginIds"]
	t.CommaSeparatedChannelIds = strings["commaSeparatedChannelIds"]
	t.Global = strings["global"]
	t.PerChannelPeer = strings["perChannelPeer"]
	t.DefaultWorkspace = strings["defaultWorkspace"]
	t.DefaultTimeout = strings["defaultTimeout"]
	t.SaveConfiguration = strings["saveConfiguration"]
	t.Yes = strings["yes"]
	t.No = strings["no"]
	t.CustomModel = strings["customModel"]
	t.ExpertModeTitle = strings["expertModeTitle"]
	t.ExpertModeFileList = strings["expertModeFileList"]
	t.NoviceModeTitle = strings["noviceModeTitle"]
	t.NoviceModeHttpPage = strings["noviceModeHttpPage"]
	t.Chinese = strings["chinese"]
	t.English = strings["english"]
	t.SelectLanguage = strings["selectLanguage"]
	t.BasicSettings = strings["basicSettings"]
	t.ModuleSettings = strings["moduleSettings"]
	t.Select = strings["select"]
	t.ModelAdvancedSettings = strings["modelAdvancedSettings"]
	t.ApiProtocol = strings["apiProtocol"]
	t.ContextWindow = strings["contextWindow"]
	t.MaxTokens = strings["maxTokens"]
	t.DmPolicy = strings["dmPolicy"]
	t.GroupPolicy = strings["groupPolicy"]
	t.AllowFrom = strings["allowFrom"]
	t.InheritFromChannel = strings["inheritFromChannel"]
	t.Feishu = strings["feishu"]
	t.FeishuAppId = strings["feishuAppId"]
	t.FeishuAppSecret = strings["feishuAppSecret"]
	t.WeCom = strings["weCom"]
	t.WeComBotId = strings["weComBotId"]
	t.WeComSecret = strings["weComSecret"]
	t.Telegram = strings["telegram"]
	t.TelegramBotToken = strings["telegramBotToken"]
	t.TelegramChatId = strings["telegramChatId"]
	t.QQ = strings["qq"]
	t.QQAppId = strings["qqAppId"]
	t.QQAppKey = strings["qqAppKey"]
	t.WhatsApp = strings["whatsApp"]
	t.WhatsAppApiKey = strings["whatsAppApiKey"]
	t.WhatsAppPhoneNumber = strings["whatsAppPhoneNumber"]
	t.Discord = strings["discord"]
	t.DiscordBotToken = strings["discordBotToken"]
	t.DiscordChannelId = strings["discordChannelId"]
	t.SandboxSettings = strings["sandboxSettings"]
	t.SandboxMode = strings["sandboxMode"]
	t.AddChannel = strings["addChannel"]
	t.Remove = strings["remove"]
	t.Delete = strings["delete"]
	t.AddAgent = strings["addAgent"]
	t.AgentConfiguration = strings["agentConfiguration"]
	t.HelpLLMProvider = strings["helpLLMProvider"]
	t.HelpLLMModel = strings["helpLLMModel"]
	t.HelpLLMApiKey = strings["helpLLMApiKey"]
	t.HelpLLMBaseUrl = strings["helpLLMBaseUrl"]
	t.HelpApiProtocol = strings["helpApiProtocol"]
	t.HelpContextWindow = strings["helpContextWindow"]
	t.HelpMaxTokens = strings["helpMaxTokens"]
	t.HelpStorageType = strings["helpStorageType"]
	t.HelpStoragePath = strings["helpStoragePath"]
	t.HelpRedisUrl = strings["helpRedisUrl"]
	t.HelpLogLevel = strings["helpLogLevel"]
	t.HelpLogFile = strings["helpLogFile"]
	t.HelpLogRotate = strings["helpLogRotate"]
	t.HelpDmPolicy = strings["helpDmPolicy"]
	t.HelpGroupPolicy = strings["helpGroupPolicy"]
	t.HelpAllowFrom = strings["helpAllowFrom"]
	t.HelpSkillsEnabled = strings["helpSkillsEnabled"]
	t.HelpSkillsPath = strings["helpSkillsPath"]
	t.HelpSkillsAllowlist = strings["helpSkillsAllowlist"]
	t.HelpPluginsEnabled = strings["helpPluginsEnabled"]
	t.HelpPluginsPath = strings["helpPluginsPath"]
	t.HelpPluginsAllowlist = strings["helpPluginsAllowlist"]
	t.HelpAgentsEnabled = strings["helpAgentsEnabled"]
	t.HelpAgentsDefaultsModel = strings["helpAgentsDefaultsModel"]
	t.HelpAgentsDefaultsWorkspace = strings["helpAgentsDefaultsWorkspace"]
	t.HelpAgentsDefaultsTimeout = strings["helpAgentsDefaultsTimeout"]
	t.HelpSandboxMode = strings["helpSandboxMode"]
	t.DescLLMOpenAI = strings["descLLMOpenAI"]
	t.DescLLMAnthropic = strings["descLLMAnthropic"]
	t.DescLLMGoogle = strings["descLLMGoogle"]
	t.DescLLMAzure = strings["descLLMAzure"]
	t.DescLLMCustom = strings["descLLMCustom"]
	t.DescProtoCompletions = strings["descProtoCompletions"]
	t.DescProtoResponses = strings["descProtoResponses"]
	t.DescProtoGoogle = strings["descProtoGoogle"]
	t.DescProtoAnthropic = strings["descProtoAnthropic"]
	t.DescStorageLocal = strings["descStorageLocal"]
	t.DescStorageRedis = strings["descStorageRedis"]
	t.DescLogDebug = strings["descLogDebug"]
	t.DescLogInfo = strings["descLogInfo"]
	t.DescLogWarn = strings["descLogWarn"]
	t.DescLogError = strings["descLogError"]
	t.DescLogRotateOn = strings["descLogRotateOn"]
	t.DescLogRotateOff = strings["descLogRotateOff"]
	t.DescDmOpen = strings["descDmOpen"]
	t.DescDmClosed = strings["descDmClosed"]
	t.DescDmFriendOnly = strings["descDmFriendOnly"]
	t.DescGroupOpen = strings["descGroupOpen"]
	t.DescGroupClosed = strings["descGroupClosed"]
	t.DescSandboxOff = strings["descSandboxOff"]
	t.DescSandboxNonMain = strings["descSandboxNonMain"]
	t.DescSandboxAll = strings["descSandboxAll"]
	t.SetupWizard = strings["setupWizard"]
	t.Usage = strings["usage"]
	t.Purpose = strings["purpose"]
	t.DefaultAIModelSettings = strings["defaultAIModelSettings"]
	t.ChannelsSettings = strings["channelsSettings"]
	t.AgentsConfig = strings["agentsConfig"]
	t.TmuxSessionList = strings["tmuxSessionList"]
	t.NoActiveSessions = strings["noActiveSessions"]
	t.SessionNotFound = strings["sessionNotFound"]
	t.SessionCreated = strings["sessionCreated"]
	t.SessionStarted = strings["sessionStarted"]
	t.SessionStopped = strings["sessionStopped"]
	t.CreateTmuxSession = strings["createTmuxSession"]
	t.StartTmuxSession = strings["startTmuxSession"]
	t.StopTmuxSession = strings["stopTmuxSession"]
	t.EnterSessionName = strings["enterSessionName"]
	t.EnterSessionNamePrompt = strings["enterSessionNamePrompt"]
	t.EnterSessionToStart = strings["enterSessionToStart"]
	t.EnterSessionToStop = strings["enterSessionToStop"]
	t.ConfigSavedSuccess = strings["configSavedSuccess"]
	t.ConfigSavedInfo1 = strings["configSavedInfo1"]
	t.ConfigSavedInfo2 = strings["configSavedInfo2"]
	t.BackToConfig = strings["backToConfig"]
	t.CLILanguageSet = strings["cliLanguageSet"]
	t.CLILanguageGet = strings["cliLanguageGet"]
	t.CLILanguageListTitle = strings["cliLanguageListTitle"]
	t.CLILanguageZh = strings["cliLanguageZh"]
	t.CLILanguageEn = strings["cliLanguageEn"]
	t.CLIPluginInstallSuccess = strings["cliPluginInstallSuccess"]
	t.CLIPluginInstallFailed = strings["cliPluginInstallFailed"]
	t.CLIPluginUninstallSuccess = strings["cliPluginUninstallSuccess"]
	t.CLIPluginNotFound = strings["cliPluginNotFound"]
	t.CLIPluginPathRequired = strings["cliPluginPathRequired"]
	t.CLIPluginNameRequired = strings["cliPluginNameRequired"]
	t.CLIConfigSetSuccess = strings["cliConfigSetSuccess"]
	t.CLIConfigKeyRequired = strings["cliConfigKeyRequired"]
	t.CLISkillInstallSuccess = strings["cliSkillInstallSuccess"]
	t.CLISkillUninstallSuccess = strings["cliSkillUninstallSuccess"]
	t.CLIIvalidLanguage = strings["cliInvalidLanguage"]
	t.CLIPleaseSpecifyLang = strings["cliPleaseSpecifyLang"]
	t.CLICommandHelp = strings["cliCommandHelp"]
	t.CLICommandVersion = strings["cliCommandVersion"]
	t.AgentCreated = strings["agentCreated"]
	t.AgentUpdated = strings["agentUpdated"]
	t.AgentDeleted = strings["agentDeleted"]
	t.AgentStarted = strings["agentStarted"]
	t.AgentStopped = strings["agentStopped"]
	t.AgentNotFound = strings["agentNotFound"]
	t.AgentIdRequired = strings["agentIdRequired"]
	t.AgentNameRequired = strings["agentNameRequired"]
	t.GatewayStarted = strings["gatewayStarted"]
	t.GatewayStopped = strings["gatewayStopped"]
	t.GatewayRunning = strings["gatewayRunning"]
	t.GatewayStoppedStatus = strings["gatewayStoppedStatus"]
	t.ChannelCreated = strings["channelCreated"]
	t.ChannelDeleted = strings["channelDeleted"]
	t.ChannelStarted = strings["channelStarted"]
	t.ChannelStopped = strings["channelStopped"]
	t.ModelSet = strings["modelSet"]
	t.ThinkLevelSet = strings["thinkLevelSet"]
	t.FastModeEnabled = strings["fastModeEnabled"]
	t.FastModeDisabled = strings["fastModeDisabled"]
	t.VerboseModeEnabled = strings["verboseModeEnabled"]
	t.VerboseModeDisabled = strings["verboseModeDisabled"]
	t.SessionReset = strings["sessionReset"]
	t.TaskAborted = strings["taskAborted"]
	t.EnterMessage = strings["enterMessage"]
	t.ChatWithAgent = strings["chatWithAgent"]
	t.ChatAlias = strings["chatAlias"]
	t.ChatEndConversation = strings["chatEndConversation"]
	t.EndingConversation = strings["endingConversation"]
	t.UnknownCommand = strings["unknownCommand"]
	t.NoAgentsFound = strings["noAgentsFound"]
	t.NoSessionsFound = strings["noSessionsFound"]
	t.NoChannelsFound = strings["noChannelsFound"]
	t.NoModelsFound = strings["noModelsFound"]
	t.ServiceNotAvailable = strings["serviceNotAvailable"]
	t.OperationFailed = strings["operationFailed"]
	t.Welcome = strings["welcome"]
	t.Mode = strings["mode"]
	t.PressCtrlC = strings["pressCtrlC"]
	t.StatusHeader = strings["statusHeader"]
	t.StatusModel = strings["statusModel"]
	t.StatusThinkLevel = strings["statusThinkLevel"]
	t.StatusFastMode = strings["statusFastMode"]
	t.StatusVerboseMode = strings["statusVerboseMode"]
	t.StatusAgents = strings["statusAgents"]
	t.StatusSessions = strings["statusSessions"]
	t.StatusFooter = strings["statusFooter"]
	t.AvailableModels = strings["availableModels"]
	t.AvailableCommands = strings["availableCommands"]
	t.AgentInteraction = strings["agentInteraction"]
	t.SessionManagement = strings["sessionManagement"]
	t.ModelSettings = strings["modelSettings"]
	t.System = strings["system"]
	t.LanguageChanged = strings["languageChanged"]
	t.LanguageNotFound = strings["languageNotFound"]
	t.LanguageListHeader = strings["languageListHeader"]
	t.LanguageAdded = strings["languageAdded"]
	t.LanguageDeleted = strings["languageDeleted"]
	t.LanguageCodeRequired = strings["languageCodeRequired"]
	t.LanguageNameRequired = strings["languageNameRequired"]
	t.ChannelUpdated = strings["channelUpdated"]
	t.SessionUpdated = strings["sessionUpdated"]
	t.SessionDeleted = strings["sessionDeleted"]
	t.GatewayUpdated = strings["gatewayUpdated"]
	t.NoGatewaysFound = strings["noGatewaysFound"]
	t.InvalidPort = strings["invalidPort"]
	t.CreatedViaTUI = strings["createdViaTUI"]
	t.ResponseReceived = strings["responseReceived"]
	t.ResponseUnderstood = strings["responseUnderstood"]
	t.ResponseProcessing = strings["responseProcessing"]
	t.ResponseGoodQuestion = strings["responseGoodQuestion"]
	t.ResponseProcessingTask = strings["responseProcessingTask"]
	t.ResponseAnalyzing = strings["responseAnalyzing"]
	t.UnknownModel = strings["unknownModel"]
	t.ModelDefault = strings["modelDefault"]
	t.UnknownThinkLevel = strings["unknownThinkLevel"]
	t.AvailableLevels = strings["availableLevels"]
	t.HelpListAgents = strings["helpListAgents"]
	t.HelpGetAgent = strings["helpGetAgent"]
	t.HelpChatAgent = strings["helpChatAgent"]
	t.HelpListSessions = strings["helpListSessions"]
	t.HelpGetSession = strings["helpGetSession"]
	t.HelpCreateSession = strings["helpCreateSession"]
	t.HelpCloseSession = strings["helpCloseSession"]
	t.HelpResetSession = strings["helpResetSession"]
	t.HelpAbortTask = strings["helpAbortTask"]
	t.HelpListModels = strings["helpListModels"]
	t.HelpSetModel = strings["helpSetModel"]
	t.HelpSetThinkLevel = strings["helpSetThinkLevel"]
	t.HelpSetFastMode = strings["helpSetFastMode"]
	t.HelpSetVerboseMode = strings["helpSetVerboseMode"]
	t.HelpShowStatus = strings["helpShowStatus"]
	t.HelpSetLanguage = strings["helpSetLanguage"]
	t.HelpListLanguages = strings["helpListLanguages"]
	t.HelpShowHelp = strings["helpShowHelp"]
	t.HelpExit = strings["helpExit"]
	t.FailedConnectUMB = strings["failedConnectUMB"]
	t.ConnectedUMB = strings["connectedUMB"]
	t.RequestFailed = strings["requestFailed"]
	t.UMBAnyInput = strings["umbAnyInput"]
	t.Name = strings["name"]
	t.Alias = strings["alias"]
	t.On = strings["on"]
	t.Off = strings["off"]
	t.Response = strings["response"]
	t.Gateways = strings["gateways"]
	t.Session = strings["session"]
	t.Strings = strings
	
	return t
}

func GetTranslations(lang string) Translations {
	mu.RLock()
	defer mu.RUnlock()
	
	if t, ok := translations[lang]; ok {
		return t
	}
	return translations["zh"]
}

func GetLanguage() string {
	mu.RLock()
	defer mu.RUnlock()
	return currentLang
}

func SetLanguage(lang string) error {
	mu.Lock()
	defer mu.Unlock()
	
	if _, ok := translations[lang]; !ok {
		return fmt.Errorf("language not found: %s", lang)
	}
	
	currentLang = lang
	buildTranslations()
	return saveLanguageToConfig(lang)
}

func ListLanguages() []string {
	mu.RLock()
	defer mu.RUnlock()
	
	langs := make([]string, 0, len(translations))
	for lang := range translations {
		langs = append(langs, lang)
	}
	return langs
}

func GetText(key, lang string, args ...interface{}) string {
	t := GetTranslations(lang)
	
	if t.Strings != nil {
		if val, ok := t.Strings[key]; ok && val != "" {
			return fmt.Sprintf(val, args...)
		}
	}
	
	switch key {
	case "welcomeMsg":
		return fmt.Sprintf(t.WelcomeMsg, args...)
	case "modeTitle":
		return fmt.Sprintf(t.ModeTitle, args...)
	case "expertMode":
		return fmt.Sprintf(t.ExpertMode, args...)
	case "noviceMode":
		return fmt.Sprintf(t.NoviceMode, args...)
	case "selectModeMsg":
		return fmt.Sprintf(t.SelectModeMsg, args...)
	case "configFilesTitle":
		return fmt.Sprintf(t.ConfigFilesTitle, args...)
	case "mainConfig":
		return fmt.Sprintf(t.MainConfig, args...)
	case "storageConfig":
		return fmt.Sprintf(t.StorageConfig, args...)
	case "loggingConfig":
		return fmt.Sprintf(t.LoggingConfig, args...)
	case "skillsConfig":
		return fmt.Sprintf(t.SkillsConfig, args...)
	case "pluginsConfig":
		return fmt.Sprintf(t.PluginsConfig, args...)
	case "manualEditMsg":
		return fmt.Sprintf(t.ManualEditMsg, args...)
	case "startCmdMsg":
		return fmt.Sprintf(t.StartCmdMsg, args...)
	case "startingServerMsg":
		return fmt.Sprintf(t.StartingServerMsg, args...)
	case "configPageMsg":
		return fmt.Sprintf(t.ConfigPageMsg, args...)
	case "saveConfigMsg":
		return fmt.Sprintf(t.SaveConfigMsg, args...)
	case "autoApplyMsg":
		return fmt.Sprintf(t.AutoApplyMsg, args...)
	case "serverStartedMsg":
		return fmt.Sprintf(t.ServerStartedMsg, args...)
	case "invalidChoiceMsg":
		return fmt.Sprintf(t.InvalidChoiceMsg, args...)
	case "guideCompleteMsg":
		return fmt.Sprintf(t.GuideCompleteMsg, args...)
	case "pressCtrlCToStop":
		return fmt.Sprintf(t.PressCtrlCToStop, args...)
	case "receivedFormData":
		return fmt.Sprintf(t.ReceivedFormData, args...)
	case "configFilesWritten":
		return fmt.Sprintf(t.ConfigFilesWritten, args...)
	case "writeConfigFailed":
		return fmt.Sprintf(t.WriteConfigFailed, args...)
	case "systemConfig":
		return fmt.Sprintf(t.SystemConfig, args...)
	case "appName":
		return fmt.Sprintf(t.AppName, args...)
	case "titleText":
		return fmt.Sprintf(t.TitleText, args...)
	case "llmConfig":
		return fmt.Sprintf(t.LLMConfig, args...)
	case "storageConfiguration":
		return fmt.Sprintf(t.StorageConfiguration, args...)
	case "loggingConfiguration":
		return fmt.Sprintf(t.LoggingConfiguration, args...)
	case "skillsConfiguration":
		return fmt.Sprintf(t.SkillsConfiguration, args...)
	case "pluginsConfiguration":
		return fmt.Sprintf(t.PluginsConfiguration, args...)
	case "channelsConfiguration":
		return fmt.Sprintf(t.ChannelsConfiguration, args...)
	case "agentsConfiguration":
		return fmt.Sprintf(t.AgentsConfiguration, args...)
	case "systemName":
		return fmt.Sprintf(t.SystemName, args...)
	case "port":
		return fmt.Sprintf(t.Port, args...)
	case "authentication":
		return fmt.Sprintf(t.Authentication, args...)
	case "workspace":
		return fmt.Sprintf(t.Workspace, args...)
	case "llmProvider":
		return fmt.Sprintf(t.LLMProvider, args...)
	case "llmModel":
		return fmt.Sprintf(t.LLMModel, args...)
	case "llmApiKey":
		return fmt.Sprintf(t.LLMApiKey, args...)
	case "llmBaseUrl":
		return fmt.Sprintf(t.LLMBaseUrl, args...)
	case "storageType":
		return fmt.Sprintf(t.StorageType, args...)
	case "storagePath":
		return fmt.Sprintf(t.StoragePath, args...)
	case "redisUrl":
		return fmt.Sprintf(t.RedisUrl, args...)
	case "logLevel":
		return fmt.Sprintf(t.LogLevel, args...)
	case "logFile":
		return fmt.Sprintf(t.LogFile, args...)
	case "logRotate":
		return fmt.Sprintf(t.LogRotate, args...)
	case "skillsEnabled":
		return fmt.Sprintf(t.SkillsEnabled, args...)
	case "skillsPath":
		return fmt.Sprintf(t.SkillsPath, args...)
	case "skillsAllowlist":
		return fmt.Sprintf(t.SkillsAllowlist, args...)
	case "pluginsEnabled":
		return fmt.Sprintf(t.PluginsEnabled, args...)
	case "pluginsPath":
		return fmt.Sprintf(t.PluginsPath, args...)
	case "pluginsAllowlist":
		return fmt.Sprintf(t.PluginsAllowlist, args...)
	case "channelsEnabled":
		return fmt.Sprintf(t.ChannelsEnabled, args...)
	case "channelsAllowFrom":
		return fmt.Sprintf(t.ChannelsAllowFrom, args...)
	case "channelsDmScope":
		return fmt.Sprintf(t.ChannelsDmScope, args...)
	case "agentsEnabled":
		return fmt.Sprintf(t.AgentsEnabled, args...)
	case "agentsDefaultsModel":
		return fmt.Sprintf(t.AgentsDefaultsModel, args...)
	case "agentsDefaultsWorkspace":
		return fmt.Sprintf(t.AgentsDefaultsWorkspace, args...)
	case "agentsDefaultsTimeout":
		return fmt.Sprintf(t.AgentsDefaultsTimeout, args...)
	case "configurationSaved":
		return fmt.Sprintf(t.ConfigurationSaved, args...)
	case "configurationSavedSuccessfully":
		return fmt.Sprintf(t.ConfigurationSavedSuccessfully, args...)
	case "followingConfigFilesUpdated":
		return fmt.Sprintf(t.FollowingConfigFilesUpdated, args...)
	case "systemWillApplyConfig":
		return fmt.Sprintf(t.SystemWillApplyConfig, args...)
	case "returnToConfigPage":
		return fmt.Sprintf(t.ReturnToConfigPage, args...)
	case "configurationPage":
		return fmt.Sprintf(t.ConfigurationPage, args...)
	case "servicePort":
		return fmt.Sprintf(t.ServicePort, args...)
	case "workspaceDirectory":
		return fmt.Sprintf(t.WorkspaceDirectory, args...)
	case "defaultLLMProvider":
		return fmt.Sprintf(t.DefaultLLMProvider, args...)
	case "defaultLLMModel":
		return fmt.Sprintf(t.DefaultLLMModel, args...)
	case "enterApiKey":
		return fmt.Sprintf(t.EnterApiKey, args...)
	case "enterApiBaseUrl":
		return fmt.Sprintf(t.EnterApiBaseUrl, args...)
	case "enterApiBaseUrlOptional":
		return fmt.Sprintf(t.EnterApiBaseUrlOptional, args...)
	case "localStorage":
		return fmt.Sprintf(t.LocalStorage, args...)
	case "enterRedisUrl":
		return fmt.Sprintf(t.EnterRedisUrl, args...)
	case "enterRedisUrlWhen":
		return fmt.Sprintf(t.EnterRedisUrlWhen, args...)
	case "enable":
		return fmt.Sprintf(t.Enable, args...)
	case "disable":
		return fmt.Sprintf(t.Disable, args...)
	case "commaSeparatedSkillIds":
		return fmt.Sprintf(t.CommaSeparatedSkillIds, args...)
	case "commaSeparatedPluginIds":
		return fmt.Sprintf(t.CommaSeparatedPluginIds, args...)
	case "commaSeparatedChannelIds":
		return fmt.Sprintf(t.CommaSeparatedChannelIds, args...)
	case "global":
		return fmt.Sprintf(t.Global, args...)
	case "perChannelPeer":
		return fmt.Sprintf(t.PerChannelPeer, args...)
	case "defaultWorkspace":
		return fmt.Sprintf(t.DefaultWorkspace, args...)
	case "defaultTimeout":
		return fmt.Sprintf(t.DefaultTimeout, args...)
	case "saveConfiguration":
		return fmt.Sprintf(t.SaveConfiguration, args...)
	case "yes":
		return fmt.Sprintf(t.Yes, args...)
	case "no":
		return fmt.Sprintf(t.No, args...)
	case "customModel":
		return fmt.Sprintf(t.CustomModel, args...)
	case "expertModeTitle":
		return fmt.Sprintf(t.ExpertModeTitle, args...)
	case "expertModeFileList":
		return fmt.Sprintf(t.ExpertModeFileList, args...)
	case "noviceModeTitle":
		return fmt.Sprintf(t.NoviceModeTitle, args...)
	case "noviceModeHttpPage":
		return fmt.Sprintf(t.NoviceModeHttpPage, args...)
	case "chinese":
		return fmt.Sprintf(t.Chinese, args...)
	case "english":
		return fmt.Sprintf(t.English, args...)
	case "selectLanguage":
		return fmt.Sprintf(t.SelectLanguage, args...)
	case "basicSettings":
		return fmt.Sprintf(t.BasicSettings, args...)
	case "moduleSettings":
		return fmt.Sprintf(t.ModuleSettings, args...)
	case "select":
		return fmt.Sprintf(t.Select, args...)
	case "modelAdvancedSettings":
		return fmt.Sprintf(t.ModelAdvancedSettings, args...)
	case "apiProtocol":
		return fmt.Sprintf(t.ApiProtocol, args...)
	case "contextWindow":
		return fmt.Sprintf(t.ContextWindow, args...)
	case "maxTokens":
		return fmt.Sprintf(t.MaxTokens, args...)
	case "dmPolicy":
		return fmt.Sprintf(t.DmPolicy, args...)
	case "groupPolicy":
		return fmt.Sprintf(t.GroupPolicy, args...)
	case "allowFrom":
		return fmt.Sprintf(t.AllowFrom, args...)
	case "inheritFromChannel":
		return fmt.Sprintf(t.InheritFromChannel, args...)
	case "feishu":
		return fmt.Sprintf(t.Feishu, args...)
	case "feishuAppId":
		return fmt.Sprintf(t.FeishuAppId, args...)
	case "feishuAppSecret":
		return fmt.Sprintf(t.FeishuAppSecret, args...)
	case "weCom":
		return fmt.Sprintf(t.WeCom, args...)
	case "weComBotId":
		return fmt.Sprintf(t.WeComBotId, args...)
	case "weComSecret":
		return fmt.Sprintf(t.WeComSecret, args...)
	case "telegram":
		return fmt.Sprintf(t.Telegram, args...)
	case "telegramBotToken":
		return fmt.Sprintf(t.TelegramBotToken, args...)
	case "telegramChatId":
		return fmt.Sprintf(t.TelegramChatId, args...)
	case "qq":
		return fmt.Sprintf(t.QQ, args...)
	case "qqAppId":
		return fmt.Sprintf(t.QQAppId, args...)
	case "qqAppKey":
		return fmt.Sprintf(t.QQAppKey, args...)
	case "whatsApp":
		return fmt.Sprintf(t.WhatsApp, args...)
	case "whatsAppApiKey":
		return fmt.Sprintf(t.WhatsAppApiKey, args...)
	case "whatsAppPhoneNumber":
		return fmt.Sprintf(t.WhatsAppPhoneNumber, args...)
	case "discord":
		return fmt.Sprintf(t.Discord, args...)
	case "discordBotToken":
		return fmt.Sprintf(t.DiscordBotToken, args...)
	case "discordChannelId":
		return fmt.Sprintf(t.DiscordChannelId, args...)
	case "sandboxSettings":
		return fmt.Sprintf(t.SandboxSettings, args...)
	case "sandboxMode":
		return fmt.Sprintf(t.SandboxMode, args...)
	case "addChannel":
		return fmt.Sprintf(t.AddChannel, args...)
	case "remove":
		return fmt.Sprintf(t.Remove, args...)
	case "helpLLMProvider":
		return fmt.Sprintf(t.HelpLLMProvider, args...)
	case "helpLLMModel":
		return fmt.Sprintf(t.HelpLLMModel, args...)
	case "helpLLMApiKey":
		return fmt.Sprintf(t.HelpLLMApiKey, args...)
	case "helpLLMBaseUrl":
		return fmt.Sprintf(t.HelpLLMBaseUrl, args...)
	case "helpApiProtocol":
		return fmt.Sprintf(t.HelpApiProtocol, args...)
	case "helpContextWindow":
		return fmt.Sprintf(t.HelpContextWindow, args...)
	case "helpMaxTokens":
		return fmt.Sprintf(t.HelpMaxTokens, args...)
	case "helpStorageType":
		return fmt.Sprintf(t.HelpStorageType, args...)
	case "helpStoragePath":
		return fmt.Sprintf(t.HelpStoragePath, args...)
	case "helpRedisUrl":
		return fmt.Sprintf(t.HelpRedisUrl, args...)
	case "helpLogLevel":
		return fmt.Sprintf(t.HelpLogLevel, args...)
	case "helpLogFile":
		return fmt.Sprintf(t.HelpLogFile, args...)
	case "helpLogRotate":
		return fmt.Sprintf(t.HelpLogRotate, args...)
	case "helpDmPolicy":
		return fmt.Sprintf(t.HelpDmPolicy, args...)
	case "helpGroupPolicy":
		return fmt.Sprintf(t.HelpGroupPolicy, args...)
	case "helpAllowFrom":
		return fmt.Sprintf(t.HelpAllowFrom, args...)
	case "helpSkillsEnabled":
		return fmt.Sprintf(t.HelpSkillsEnabled, args...)
	case "helpSkillsPath":
		return fmt.Sprintf(t.HelpSkillsPath, args...)
	case "helpSkillsAllowlist":
		return fmt.Sprintf(t.HelpSkillsAllowlist, args...)
	case "helpPluginsEnabled":
		return fmt.Sprintf(t.HelpPluginsEnabled, args...)
	case "helpPluginsPath":
		return fmt.Sprintf(t.HelpPluginsPath, args...)
	case "helpPluginsAllowlist":
		return fmt.Sprintf(t.HelpPluginsAllowlist, args...)
	case "helpAgentsEnabled":
		return fmt.Sprintf(t.HelpAgentsEnabled, args...)
	case "helpAgentsDefaultsModel":
		return fmt.Sprintf(t.HelpAgentsDefaultsModel, args...)
	case "helpAgentsDefaultsWorkspace":
		return fmt.Sprintf(t.HelpAgentsDefaultsWorkspace, args...)
	case "helpAgentsDefaultsTimeout":
		return fmt.Sprintf(t.HelpAgentsDefaultsTimeout, args...)
	case "helpSandboxMode":
		return fmt.Sprintf(t.HelpSandboxMode, args...)
	case "descLLMOpenAI":
		return fmt.Sprintf(t.DescLLMOpenAI, args...)
	case "descLLMAnthropic":
		return fmt.Sprintf(t.DescLLMAnthropic, args...)
	case "descLLMGoogle":
		return fmt.Sprintf(t.DescLLMGoogle, args...)
	case "descLLMAzure":
		return fmt.Sprintf(t.DescLLMAzure, args...)
	case "descLLMCustom":
		return fmt.Sprintf(t.DescLLMCustom, args...)
	case "descProtoCompletions":
		return fmt.Sprintf(t.DescProtoCompletions, args...)
	case "descProtoResponses":
		return fmt.Sprintf(t.DescProtoResponses, args...)
	case "descProtoGoogle":
		return fmt.Sprintf(t.DescProtoGoogle, args...)
	case "descProtoAnthropic":
		return fmt.Sprintf(t.DescProtoAnthropic, args...)
	case "descStorageLocal":
		return fmt.Sprintf(t.DescStorageLocal, args...)
	case "descStorageRedis":
		return fmt.Sprintf(t.DescStorageRedis, args...)
	case "descLogDebug":
		return fmt.Sprintf(t.DescLogDebug, args...)
	case "descLogInfo":
		return fmt.Sprintf(t.DescLogInfo, args...)
	case "descLogWarn":
		return fmt.Sprintf(t.DescLogWarn, args...)
	case "descLogError":
		return fmt.Sprintf(t.DescLogError, args...)
	case "descLogRotateOn":
		return fmt.Sprintf(t.DescLogRotateOn, args...)
	case "descLogRotateOff":
		return fmt.Sprintf(t.DescLogRotateOff, args...)
	case "descDmOpen":
		return fmt.Sprintf(t.DescDmOpen, args...)
	case "descDmClosed":
		return fmt.Sprintf(t.DescDmClosed, args...)
	case "descDmFriendOnly":
		return fmt.Sprintf(t.DescDmFriendOnly, args...)
	case "descGroupOpen":
		return fmt.Sprintf(t.DescGroupOpen, args...)
	case "descGroupClosed":
		return fmt.Sprintf(t.DescGroupClosed, args...)
	case "descSandboxOff":
		return fmt.Sprintf(t.DescSandboxOff, args...)
	case "descSandboxNonMain":
		return fmt.Sprintf(t.DescSandboxNonMain, args...)
	case "descSandboxAll":
		return fmt.Sprintf(t.DescSandboxAll, args...)
	case "setupWizard":
		return fmt.Sprintf(t.SetupWizard, args...)
	case "usage":
		return fmt.Sprintf(t.Usage, args...)
	case "purpose":
		return fmt.Sprintf(t.Purpose, args...)
	case "defaultAIModelSettings":
		return fmt.Sprintf(t.DefaultAIModelSettings, args...)
	case "channelsSettings":
		return fmt.Sprintf(t.ChannelsSettings, args...)
	case "agentsConfig":
		return fmt.Sprintf(t.AgentsConfig, args...)
	case "tmuxSessionList":
		return fmt.Sprintf(t.TmuxSessionList, args...)
	case "noActiveSessions":
		return fmt.Sprintf(t.NoActiveSessions, args...)
	case "sessionNotFound":
		return fmt.Sprintf(t.SessionNotFound, args...)
	case "sessionCreated":
		return fmt.Sprintf(t.SessionCreated, args...)
	case "sessionStarted":
		return fmt.Sprintf(t.SessionStarted, args...)
	case "sessionStopped":
		return fmt.Sprintf(t.SessionStopped, args...)
	case "createTmuxSession":
		return fmt.Sprintf(t.CreateTmuxSession, args...)
	case "startTmuxSession":
		return fmt.Sprintf(t.StartTmuxSession, args...)
	case "stopTmuxSession":
		return fmt.Sprintf(t.StopTmuxSession, args...)
	case "enterSessionName":
		return fmt.Sprintf(t.EnterSessionName, args...)
	case "enterSessionNamePrompt":
		return fmt.Sprintf(t.EnterSessionNamePrompt, args...)
	case "enterSessionToStart":
		return fmt.Sprintf(t.EnterSessionToStart, args...)
	case "enterSessionToStop":
		return fmt.Sprintf(t.EnterSessionToStop, args...)
	case "configSavedSuccess":
		return fmt.Sprintf(t.ConfigSavedSuccess, args...)
	case "configSavedInfo1":
		return fmt.Sprintf(t.ConfigSavedInfo1, args...)
	case "configSavedInfo2":
		return fmt.Sprintf(t.ConfigSavedInfo2, args...)
	case "backToConfig":
		return fmt.Sprintf(t.BackToConfig, args...)
	case "cliLanguageSet":
		return fmt.Sprintf(t.CLILanguageSet, args...)
	case "cliLanguageGet":
		return fmt.Sprintf(t.CLILanguageGet, args...)
	case "cliLanguageListTitle":
		return fmt.Sprintf(t.CLILanguageListTitle, args...)
	case "cliLanguageZh":
		return fmt.Sprintf(t.CLILanguageZh, args...)
	case "cliLanguageEn":
		return fmt.Sprintf(t.CLILanguageEn, args...)
	case "cliPluginInstallSuccess":
		return fmt.Sprintf(t.CLIPluginInstallSuccess, args...)
	case "cliPluginInstallFailed":
		return fmt.Sprintf(t.CLIPluginInstallFailed, args...)
	case "cliPluginUninstallSuccess":
		return fmt.Sprintf(t.CLIPluginUninstallSuccess, args...)
	case "cliPluginNotFound":
		return fmt.Sprintf(t.CLIPluginNotFound, args...)
	case "cliPluginPathRequired":
		return fmt.Sprintf(t.CLIPluginPathRequired, args...)
	case "cliPluginNameRequired":
		return fmt.Sprintf(t.CLIPluginNameRequired, args...)
	case "cliConfigSetSuccess":
		return fmt.Sprintf(t.CLIConfigSetSuccess, args...)
	case "cliConfigKeyRequired":
		return fmt.Sprintf(t.CLIConfigKeyRequired, args...)
	case "cliSkillInstallSuccess":
		return fmt.Sprintf(t.CLISkillInstallSuccess, args...)
	case "cliSkillUninstallSuccess":
		return fmt.Sprintf(t.CLISkillUninstallSuccess, args...)
	case "cliInvalidLanguage":
		return fmt.Sprintf(t.CLIIvalidLanguage, args...)
	case "cliPleaseSpecifyLang":
		return fmt.Sprintf(t.CLIPleaseSpecifyLang, args...)
	case "cliCommandHelp":
		return fmt.Sprintf(t.CLICommandHelp, args...)
	case "cliCommandVersion":
		return fmt.Sprintf(t.CLICommandVersion, args...)
	case "agentCreated":
		return fmt.Sprintf(t.AgentCreated, args...)
	case "agentUpdated":
		return fmt.Sprintf(t.AgentUpdated, args...)
	case "agentDeleted":
		return fmt.Sprintf(t.AgentDeleted, args...)
	case "agentStarted":
		return fmt.Sprintf(t.AgentStarted, args...)
	case "agentStopped":
		return fmt.Sprintf(t.AgentStopped, args...)
	case "agentNotFound":
		return fmt.Sprintf(t.AgentNotFound, args...)
	case "agentIdRequired":
		return fmt.Sprintf(t.AgentIdRequired, args...)
	case "agentNameRequired":
		return fmt.Sprintf(t.AgentNameRequired, args...)
	case "gatewayStarted":
		return fmt.Sprintf(t.GatewayStarted, args...)
	case "gatewayStopped":
		return fmt.Sprintf(t.GatewayStopped, args...)
	case "gatewayRunning":
		return fmt.Sprintf(t.GatewayRunning, args...)
	case "gatewayStoppedStatus":
		return fmt.Sprintf(t.GatewayStoppedStatus, args...)
	case "channelCreated":
		return fmt.Sprintf(t.ChannelCreated, args...)
	case "channelDeleted":
		return fmt.Sprintf(t.ChannelDeleted, args...)
	case "channelStarted":
		return fmt.Sprintf(t.ChannelStarted, args...)
	case "channelStopped":
		return fmt.Sprintf(t.ChannelStopped, args...)
	case "modelSet":
		return fmt.Sprintf(t.ModelSet, args...)
	case "thinkLevelSet":
		return fmt.Sprintf(t.ThinkLevelSet, args...)
	case "fastModeEnabled":
		return fmt.Sprintf(t.FastModeEnabled, args...)
	case "fastModeDisabled":
		return fmt.Sprintf(t.FastModeDisabled, args...)
	case "verboseModeEnabled":
		return fmt.Sprintf(t.VerboseModeEnabled, args...)
	case "verboseModeDisabled":
		return fmt.Sprintf(t.VerboseModeDisabled, args...)
	case "sessionReset":
		return fmt.Sprintf(t.SessionReset, args...)
	case "taskAborted":
		return fmt.Sprintf(t.TaskAborted, args...)
	case "enterMessage":
		return fmt.Sprintf(t.EnterMessage, args...)
	case "chatWithAgent":
		return fmt.Sprintf(t.ChatWithAgent, args...)
	case "chatAlias":
		return fmt.Sprintf(t.ChatAlias, args...)
	case "chatEndConversation":
		return fmt.Sprintf(t.ChatEndConversation, args...)
	case "endingConversation":
		return fmt.Sprintf(t.EndingConversation, args...)
	case "unknownCommand":
		return fmt.Sprintf(t.UnknownCommand, args...)
	case "noAgentsFound":
		return fmt.Sprintf(t.NoAgentsFound, args...)
	case "noSessionsFound":
		return fmt.Sprintf(t.NoSessionsFound, args...)
	case "noChannelsFound":
		return fmt.Sprintf(t.NoChannelsFound, args...)
	case "noModelsFound":
		return fmt.Sprintf(t.NoModelsFound, args...)
	case "serviceNotAvailable":
		return fmt.Sprintf(t.ServiceNotAvailable, args...)
	case "operationFailed":
		return fmt.Sprintf(t.OperationFailed, args...)
	case "welcome":
		return fmt.Sprintf(t.Welcome, args...)
	case "mode":
		return fmt.Sprintf(t.Mode, args...)
	case "pressCtrlC":
		return fmt.Sprintf(t.PressCtrlC, args...)
	case "statusHeader":
		return fmt.Sprintf(t.StatusHeader, args...)
	case "statusModel":
		return fmt.Sprintf(t.StatusModel, args...)
	case "statusThinkLevel":
		return fmt.Sprintf(t.StatusThinkLevel, args...)
	case "statusFastMode":
		return fmt.Sprintf(t.StatusFastMode, args...)
	case "statusVerboseMode":
		return fmt.Sprintf(t.StatusVerboseMode, args...)
	case "statusAgents":
		return fmt.Sprintf(t.StatusAgents, args...)
	case "statusSessions":
		return fmt.Sprintf(t.StatusSessions, args...)
	case "statusFooter":
		return fmt.Sprintf(t.StatusFooter, args...)
	case "availableModels":
		return fmt.Sprintf(t.AvailableModels, args...)
	case "availableCommands":
		return fmt.Sprintf(t.AvailableCommands, args...)
	case "agentInteraction":
		return fmt.Sprintf(t.AgentInteraction, args...)
	case "sessionManagement":
		return fmt.Sprintf(t.SessionManagement, args...)
	case "modelSettings":
		return fmt.Sprintf(t.ModelSettings, args...)
	case "system":
		return fmt.Sprintf(t.System, args...)
	case "languageChanged":
		return fmt.Sprintf(t.LanguageChanged, args...)
	case "languageNotFound":
		return fmt.Sprintf(t.LanguageNotFound, args...)
	case "languageListHeader":
		return fmt.Sprintf(t.LanguageListHeader, args...)
	case "languageAdded":
		return fmt.Sprintf(t.LanguageAdded, args...)
	case "languageDeleted":
		return fmt.Sprintf(t.LanguageDeleted, args...)
	case "languageCodeRequired":
		return fmt.Sprintf(t.LanguageCodeRequired, args...)
	case "languageNameRequired":
		return fmt.Sprintf(t.LanguageNameRequired, args...)
	case "channelUpdated":
		return fmt.Sprintf(t.ChannelUpdated, args...)
	case "sessionUpdated":
		return fmt.Sprintf(t.SessionUpdated, args...)
	case "sessionDeleted":
		return fmt.Sprintf(t.SessionDeleted, args...)
	case "gatewayUpdated":
		return fmt.Sprintf(t.GatewayUpdated, args...)
	case "noGatewaysFound":
		return fmt.Sprintf(t.NoGatewaysFound, args...)
	case "invalidPort":
		return fmt.Sprintf(t.InvalidPort, args...)
	case "createdViaTUI":
		return fmt.Sprintf(t.CreatedViaTUI, args...)
	case "responseReceived":
		return fmt.Sprintf(t.ResponseReceived, args...)
	case "responseUnderstood":
		return fmt.Sprintf(t.ResponseUnderstood, args...)
	case "responseProcessing":
		return fmt.Sprintf(t.ResponseProcessing, args...)
	case "responseGoodQuestion":
		return fmt.Sprintf(t.ResponseGoodQuestion, args...)
	case "responseProcessingTask":
		return fmt.Sprintf(t.ResponseProcessingTask, args...)
	case "responseAnalyzing":
		return fmt.Sprintf(t.ResponseAnalyzing, args...)
	case "unknownModel":
		return fmt.Sprintf(t.UnknownModel, args...)
	case "modelDefault":
		return fmt.Sprintf(t.ModelDefault, args...)
	case "unknownThinkLevel":
		return fmt.Sprintf(t.UnknownThinkLevel, args...)
	case "availableLevels":
		return fmt.Sprintf(t.AvailableLevels, args...)
	case "helpListAgents":
		return fmt.Sprintf(t.HelpListAgents, args...)
	case "helpGetAgent":
		return fmt.Sprintf(t.HelpGetAgent, args...)
	case "helpChatAgent":
		return fmt.Sprintf(t.HelpChatAgent, args...)
	case "helpListSessions":
		return fmt.Sprintf(t.HelpListSessions, args...)
	case "helpGetSession":
		return fmt.Sprintf(t.HelpGetSession, args...)
	case "helpCreateSession":
		return fmt.Sprintf(t.HelpCreateSession, args...)
	case "helpCloseSession":
		return fmt.Sprintf(t.HelpCloseSession, args...)
	case "helpResetSession":
		return fmt.Sprintf(t.HelpResetSession, args...)
	case "helpAbortTask":
		return fmt.Sprintf(t.HelpAbortTask, args...)
	case "helpListModels":
		return fmt.Sprintf(t.HelpListModels, args...)
	case "helpSetModel":
		return fmt.Sprintf(t.HelpSetModel, args...)
	case "helpSetThinkLevel":
		return fmt.Sprintf(t.HelpSetThinkLevel, args...)
	case "helpSetFastMode":
		return fmt.Sprintf(t.HelpSetFastMode, args...)
	case "helpSetVerboseMode":
		return fmt.Sprintf(t.HelpSetVerboseMode, args...)
	case "helpShowStatus":
		return fmt.Sprintf(t.HelpShowStatus, args...)
	case "helpSetLanguage":
		return fmt.Sprintf(t.HelpSetLanguage, args...)
	case "helpListLanguages":
		return fmt.Sprintf(t.HelpListLanguages, args...)
	case "helpShowHelp":
		return fmt.Sprintf(t.HelpShowHelp, args...)
	case "helpExit":
		return fmt.Sprintf(t.HelpExit, args...)
	case "failedConnectUMB":
		return fmt.Sprintf(t.FailedConnectUMB, args...)
	case "connectedUMB":
		return fmt.Sprintf(t.ConnectedUMB, args...)
	case "requestFailed":
		return fmt.Sprintf(t.RequestFailed, args...)
	case "umbAnyInput":
		return fmt.Sprintf(t.UMBAnyInput, args...)
	case "name":
		return fmt.Sprintf(t.Name, args...)
	case "alias":
		return fmt.Sprintf(t.Alias, args...)
	case "on":
		return fmt.Sprintf(t.On, args...)
	case "off":
		return fmt.Sprintf(t.Off, args...)
	case "response":
		return fmt.Sprintf(t.Response, args...)
	case "gateways":
		return fmt.Sprintf(t.Gateways, args...)
	case "session":
		return fmt.Sprintf(t.Session, args...)
	default:
		return key
	}
}

func AddLanguagePack(lang, name string, strings map[string]string) error {
	mu.Lock()
	defer mu.Unlock()
	
	if _, exists := translations[lang]; exists {
		return fmt.Errorf("language pack already exists: %s", lang)
	}
	
	pack := &LanguagePack{
		Name:    name,
		Code:    lang,
		Strings: make(map[string]interface{}),
	}
	
	for k, v := range strings {
		pack.Strings[k] = v
	}
	
	languagePacks[lang] = pack
	translations[lang] = buildTranslationStruct(lang)
	
	return nil
}

func RemoveLanguagePack(lang string) error {
	mu.Lock()
	defer mu.Unlock()
	
	if lang == "zh" || lang == "en" {
		return fmt.Errorf("cannot remove built-in language pack: %s", lang)
	}
	
	delete(languagePacks, lang)
	delete(translations, lang)
	
	return nil
}

func ReloadLanguagePacks() {
	mu.Lock()
	defer mu.Unlock()
	
	languagePacks = make(map[string]*LanguagePack)
	loadLanguagePacks()
	buildTranslations()
}

func SetLanguageCommand(c interface{}) error {
	return nil
}

func GetLanguageCommand(c interface{}) error {
	return nil
}

func ListLanguagesCommand(c interface{}) error {
	return nil
}