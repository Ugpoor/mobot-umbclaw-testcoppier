package agent

import (
	"time"
)

type AgentID string

const DefaultAgentID AgentID = "main"

type AgentModelConfig struct {
	Primary   string
	Fallbacks []string
}

type AgentSandboxConfig struct {
	Mode                  string
	Backend               string
	WorkspaceAccess       string
	SessionToolsVisibility string
	Scope                 string
	PerSession            bool
	WorkspaceRoot         string
	Docker                map[string]interface{}
	SSH                   map[string]interface{}
	Browser               map[string]interface{}
	Prune                 map[string]interface{}
}

type AgentMemorySearchConfig struct {
	Enabled        bool
	CollectionName string
	TopK           int
	MinScore       float64
}

type AgentIdentityConfig struct {
	Name   string
	Theme  string
	Emoji  string
	Avatar string
}

type AgentHumanDelayConfig struct {
	MinMs int64
	MaxMs int64
}

type AgentHeartbeatConfig struct {
	Enabled      bool
	IntervalMs   int64
	TimeoutMs    int64
	WarningAfter int64
	ErrorAfter   int64
}

type AgentGroupChatConfig struct {
	Enabled      bool
	AnnounceJoin bool
	AnnounceLeave bool
}

type AgentSubagentsConfig struct {
	AllowAgents    []string
	Model          *AgentModelConfig
	RequireAgentId bool
}

type AgentToolsConfig struct {
	Enabled  bool
	AllowList []string
	DenyList  []string
}

type AgentRuntimeType string

const (
	AgentRuntimeEmbedded AgentRuntimeType = "embedded"
	AgentRuntimeACP      AgentRuntimeType = "acp"
)

type AgentRuntimeAcpConfig struct {
	Agent   string
	Backend string
	Mode    string
	Cwd     string
}

type AgentRuntimeConfig struct {
	Type AgentRuntimeType
	ACP  *AgentRuntimeAcpConfig
}

type AgentThinkingLevel string

const (
	AgentThinkingOff     AgentThinkingLevel = "off"
	AgentThinkingMinimal AgentThinkingLevel = "minimal"
	AgentThinkingLow     AgentThinkingLevel = "low"
	AgentThinkingMedium  AgentThinkingLevel = "medium"
	AgentThinkingHigh    AgentThinkingLevel = "high"
	AgentThinkingXHigh   AgentThinkingLevel = "xhigh"
	AgentThinkingAdaptive AgentThinkingLevel = "adaptive"
)

type AgentReasoningVisibility string

const (
	AgentReasoningOn    AgentReasoningVisibility = "on"
	AgentReasoningOff   AgentReasoningVisibility = "off"
	AgentReasoningStream AgentReasoningVisibility = "stream"
)

type AgentBindingType string

const (
	AgentBindingRoute AgentBindingType = "route"
	AgentBindingACP   AgentBindingType = "acp"
)

type AgentBindingMatch struct {
	Channel   string
	AccountId string
	PeerKind  string
	PeerId    string
	GuildId   string
	TeamId    string
	Roles     []string
}

type AgentRouteBinding struct {
	Type    AgentBindingType
	AgentId AgentID
	Comment string
	Match   *AgentBindingMatch
}

type AgentAcpBinding struct {
	Type    AgentBindingType
	AgentId AgentID
	Comment string
	Match   *AgentBindingMatch
	ACP     map[string]interface{}
}

func (b *AgentRouteBinding) GetType() AgentBindingType {
	return b.Type
}

func (b *AgentRouteBinding) GetAgentId() AgentID {
	return b.AgentId
}

func (b *AgentAcpBinding) GetType() AgentBindingType {
	return b.Type
}

func (b *AgentAcpBinding) GetAgentId() AgentID {
	return b.AgentId
}

type AgentBinding interface {
	GetType() AgentBindingType
	GetAgentId() AgentID
}

type AgentConfig struct {
	Id                 AgentID
	IsDefault          bool
	Name               string
	Workspace          string
	AgentDir           string
	Model              *AgentModelConfig
	ThinkingDefault    AgentThinkingLevel
	ReasoningDefault   AgentReasoningVisibility
	FastModeDefault    bool
	Skills             []string
	MemorySearch       *AgentMemorySearchConfig
	HumanDelay         *AgentHumanDelayConfig
	Heartbeat          *AgentHeartbeatConfig
	Identity           *AgentIdentityConfig
	GroupChat          *AgentGroupChatConfig
	Subagents          *AgentSubagentsConfig
	Sandbox            *AgentSandboxConfig
	Params             map[string]interface{}
	Tools              *AgentToolsConfig
	Runtime            *AgentRuntimeConfig
}

type Agent struct {
	Config     *AgentConfig
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Status     string
	LastActive time.Time
}

type AgentScopeKind string

const (
	AgentScopeKindSession AgentScopeKind = "session"
	AgentScopeKindAgent   AgentScopeKind = "agent"
	AgentScopeKindShared  AgentScopeKind = "shared"
)

type AgentScope struct {
	Kind           AgentScopeKind
	AgentId        AgentID
	SessionId      string
	WorkspaceRoot  string
	WorkspaceAccess string
}

type AgentPermission string

const (
	AgentPermissionReadWorkspace  AgentPermission = "read_workspace"
	AgentPermissionWriteWorkspace AgentPermission = "write_workspace"
	AgentPermissionExecuteTools   AgentPermission = "execute_tools"
	AgentPermissionSpawnSubagent  AgentPermission = "spawn_subagent"
	AgentPermissionAccessMemory   AgentPermission = "access_memory"
)

type AgentPermissions struct {
	AgentId       AgentID
	Permissions   []AgentPermission
	Scope         *AgentScope
	GrantedAt     time.Time
	GrantedBy     string
}

type AgentDefaultsConfig struct {
	Model           *AgentModelConfig
	ThinkingDefault AgentThinkingLevel
	Heartbeat       *AgentHeartbeatConfig
	Sandbox         *AgentSandboxConfig
}

type AgentsConfig struct {
	Defaults *AgentDefaultsConfig
	List     []*AgentConfig
}
