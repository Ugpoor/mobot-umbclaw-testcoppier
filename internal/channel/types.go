package channel

import (
	"time"
)

// ChannelID 渠道标识符
type ChannelID string

const (
	ChannelDiscord  ChannelID = "discord"
	ChannelSlack    ChannelID = "slack"
	ChannelTelegram ChannelID = "telegram"
	ChannelWhatsApp ChannelID = "whatsapp"
	ChanneliMessage ChannelID = "imessage"
	ChannelSignal   ChannelID = "signal"
	ChannelBlueBubbles ChannelID = "bluebubbles"
	ChannelWeb      ChannelID = "web"
	ChannelMatrix   ChannelID = "matrix"
	ChannelEmail    ChannelID = "email"
	ChannelSMS      ChannelID = "sms"
)

// ChatType 聊天类型
type ChatType string

const (
	ChatTypeDM      ChatType = "dm"
	ChatTypeGroup   ChatType = "group"
	ChatTypeChannel ChatType = "channel"
)

// ChannelConfig 渠道配置
type ChannelConfig struct {
	ID          ChannelID
	Name        string
	Enabled     bool
	AutoReply   bool
	Allowlist   []string
	Denylist    []string
	Model       string
	Params      map[string]interface{}
	Credentials map[string]string
}

// ChannelAccount 渠道账号
type ChannelAccount struct {
	ID          string
	ChannelID   ChannelID
	AccountID   string
	Name        string
	Status      string
	Credentials map[string]string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ChannelMessage 渠道消息
type ChannelMessage struct {
	ID              string
	ChannelID       ChannelID
	AccountID       string
	ChatID          string
	ChatType        ChatType
	ThreadID        string
	SenderID        string
	SenderName      string
	Text            string
	MediaURLs       []string
	ReplyToID       string
	Mentions        []string
	IsCommand       bool
	CommandName     string
	CommandArgs     []string
	Timestamp       time.Time
	RawPayload      map[string]interface{}
}

// ChannelTarget 渠道目标（用于发送消息）
type ChannelTarget struct {
	ChannelID ChannelID
	AccountID string
	ChatID    string
	ChatType  ChatType
	ThreadID  string
}

// OutboundMessage 出站消息
type OutboundMessage struct {
	Target      *ChannelTarget
	Text        string
	MediaURLs   []string
	ReplyToID   string
	Reactions   []string
	Typing      bool
	Ephemeral   bool
}

// ChannelMatchSource 渠道匹配来源
type ChannelMatchSource string

const (
	ChannelMatchDirect   ChannelMatchSource = "direct"
	ChannelMatchParent   ChannelMatchSource = "parent"
	ChannelMatchWildcard ChannelMatchSource = "wildcard"
)

// ChannelEntryMatch 渠道条目匹配结果
type ChannelEntryMatch[T any] struct {
	Entry         T
	Key           string
	WildcardEntry T
	WildcardKey   string
	ParentEntry   T
	ParentKey     string
	MatchKey      string
	MatchSource   ChannelMatchSource
}

// ChannelPlugin 渠道插件接口
type ChannelPlugin interface {
	GetID() ChannelID
	GetName() string
	GetCapabilities() *ChannelCapabilities
	Initialize(config *ChannelConfig) error
	Start() error
	Stop() error
	SendMessage(msg *OutboundMessage) error
	SetTyping(target *ChannelTarget, typing bool) error
	SetReaction(target *ChannelTarget, messageID string, emoji string) error
	RemoveReaction(target *ChannelTarget, messageID string, emoji string) error
}

// ChannelCapabilities 渠道能力
type ChannelCapabilities struct {
	SupportsText        bool
	SupportsMedia       bool
	SupportsReactions   bool
	SupportsTyping      bool
	SupportsThreads     bool
	SupportsEphemeral   bool
	SupportsDM          bool
	SupportsGroup       bool
	SupportsChannel     bool
	MaxMessageLength    int
	MaxMediaSize        int64
	SupportedMediaTypes []string
}

// ChannelBinding 渠道绑定
type ChannelBinding struct {
	ChannelID   ChannelID
	AccountID   string
	ChatID      string
	AgentID     string
	SessionKey  string
	BoundAt     time.Time
	LastActive  time.Time
	IdleTimeout time.Duration
	MaxAge      time.Duration
}

// ChannelBindingManager 渠道绑定管理器
type ChannelBindingManager interface {
	CreateBinding(binding *ChannelBinding) error
	RemoveBinding(channelID ChannelID, accountID string, chatID string) error
	GetBinding(channelID ChannelID, accountID string, chatID string) (*ChannelBinding, error)
	GetBindingsBySessionKey(sessionKey string) []*ChannelBinding
	SetIdleTimeout(sessionKey string, timeout time.Duration) error
	SetMaxAge(sessionKey string, maxAge time.Duration) error
	CleanupExpired() error
}

// InboundDebouncePolicy 入站防抖策略
type InboundDebouncePolicy struct {
	Enabled         bool
	DebounceMs      int64
	HasMediaSkip    bool
	EmptyTextSkip   bool
	CommandSkip     bool
}

// TypingController 打字状态控制器
type TypingController struct {
	Target            *ChannelTarget
	IsTyping          bool
	StartTime         time.Time
	KeepaliveInterval time.Duration
	MaxDuration       time.Duration
	StopFunc          func() error
}

// TypingCallbacks 打字回调
type TypingCallbacks struct {
	OnReplyStart func() error
	OnIdle       func()
	OnCleanup    func()
}

// StatusReactionEmoji 状态反应表情
type StatusReactionEmoji string

const (
	StatusReactionQueued     StatusReactionEmoji = "👀"
	StatusReactionThinking   StatusReactionEmoji = "🤔"
	StatusReactionTool       StatusReactionEmoji = "🔥"
	StatusReactionCoding     StatusReactionEmoji = "👨‍💻"
	StatusReactionWeb        StatusReactionEmoji = "⚡"
	StatusReactionDone       StatusReactionEmoji = "👍"
	StatusReactionError      StatusReactionEmoji = "😱"
	StatusReactionStallSoft  StatusReactionEmoji = "🥱"
	StatusReactionStallHard  StatusReactionEmoji = "😨"
	StatusReactionCompacting StatusReactionEmoji = "✍"
)

// StatusReactionConfig 状态反应配置
type StatusReactionConfig struct {
	Enabled       bool
	Emojis        map[string]StatusReactionEmoji
	DebounceMs    int64
	StallSoftMs   int64
	StallHardMs   int64
	DoneHoldMs    int64
	ErrorHoldMs   int64
}

// StatusReactionController 状态反应控制器
type StatusReactionController struct {
	Enabled       bool
	Target        *ChannelTarget
	MessageID     string
	CurrentEmoji  StatusReactionEmoji
	Config        *StatusReactionConfig
	SetReaction   func(emoji string) error
	RemoveReaction func(emoji string) error
}

// MessageRouter 消息路由器
type MessageRouter struct {
	ChannelID   ChannelID
	AccountID   string
	ChatID      string
	AgentID     string
	SessionKey  string
	Strategy    RoutingStrategy
}

// RoutingStrategy 路由策略
type RoutingStrategy string

const (
	RoutingStrategyDefault     RoutingStrategy = "default"
	RoutingStrategyBinding     RoutingStrategy = "binding"
	RoutingStrategyMention     RoutingStrategy = "mention"
	RoutingStrategyCommand     RoutingStrategy = "command"
	RoutingStrategyAllowlist   RoutingStrategy = "allowlist"
)

// RoutingResult 路由结果
type RoutingResult struct {
	AgentID     string
	SessionKey  string
	ShouldReply bool
	Reason      string
}

// ConversationBinding 会话绑定
type ConversationBinding struct {
	ID              string
	ChannelID       ChannelID
	AccountID       string
	ChatID          string
	ChatType        ChatType
	SessionKey      string
	AgentID         string
	BoundAt         time.Time
	LastActivityAt  time.Time
	IdleTimeoutMs   int64
	MaxAgeMs        int64
	Metadata        map[string]interface{}
}

// ChannelEvent 渠道事件
type ChannelEvent struct {
	Type      string
	ChannelID ChannelID
	AccountID string
	Payload   map[string]interface{}
	Timestamp time.Time
}

// ChannelEventHandler 渠道事件处理器
type ChannelEventHandler func(event *ChannelEvent) error

// ChannelEventBus 渠道事件总线
type ChannelEventBus struct {
	handlers map[string][]ChannelEventHandler
}

// NewChannelEventBus 创建渠道事件总线
func NewChannelEventBus() *ChannelEventBus {
	return &ChannelEventBus{
		handlers: make(map[string][]ChannelEventHandler),
	}
}

// Subscribe 订阅事件
func (ceb *ChannelEventBus) Subscribe(eventType string, handler ChannelEventHandler) {
	ceb.handlers[eventType] = append(ceb.handlers[eventType], handler)
}

// Publish 发布事件
func (ceb *ChannelEventBus) Publish(event *ChannelEvent) {
	handlers := ceb.handlers[event.Type]
	for _, handler := range handlers {
		go handler(event)
	}
}
