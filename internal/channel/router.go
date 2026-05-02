package channel

import (
	"errors"
	"strings"
	"sync"
	"time"
)

var (
	ErrNoRouteFound = errors.New("no route found for message")
	ErrChannelNotFound = errors.New("channel not found")
)

// Router 消息路由器
type Router struct {
	mu          sync.RWMutex
	channels    map[ChannelID]ChannelPlugin
	bindings    map[string]*ConversationBinding
	allowlists  map[ChannelID][]string
	defaultAgent string
}

// NewRouter 创建消息路由器
func NewRouter(defaultAgent string) *Router {
	return &Router{
		channels:     make(map[ChannelID]ChannelPlugin),
		bindings:     make(map[string]*ConversationBinding),
		allowlists:   make(map[ChannelID][]string),
		defaultAgent: defaultAgent,
	}
}

// RegisterChannel 注册渠道
func (r *Router) RegisterChannel(plugin ChannelPlugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.channels[plugin.GetID()]; exists {
		return errors.New("channel already registered: " + string(plugin.GetID()))
	}

	r.channels[plugin.GetID()] = plugin
	return nil
}

// UnregisterChannel 注销渠道
func (r *Router) UnregisterChannel(channelID ChannelID) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.channels, channelID)
}

// GetChannel 获取渠道
func (r *Router) GetChannel(channelID ChannelID) (ChannelPlugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	channel, exists := r.channels[channelID]
	if !exists {
		return nil, ErrChannelNotFound
	}

	return channel, nil
}

// RouteMessage 路由消息
func (r *Router) RouteMessage(msg *ChannelMessage) (*RoutingResult, error) {
	// 1. 检查命令
	if msg.IsCommand {
		return r.routeByCommand(msg)
	}

	// 2. 检查会话绑定
	binding, exists := r.getBinding(msg.ChannelID, msg.AccountID, msg.ChatID)
	if exists {
		return r.routeByBinding(msg, binding)
	}

	// 3. 检查提及
	if len(msg.Mentions) > 0 {
		return r.routeByMention(msg)
	}

	// 4. 检查白名单
	if r.isInAllowlist(msg.ChannelID, msg.SenderID) {
		return r.routeByAllowlist(msg)
	}

	// 5. 默认路由
	return r.routeDefault(msg)
}

// routeByCommand 命令路由
func (r *Router) routeByCommand(msg *ChannelMessage) (*RoutingResult, error) {
	sessionKey := r.buildSessionKey(msg.ChannelID, msg.AccountID, msg.ChatID)

	return &RoutingResult{
		AgentID:     r.defaultAgent,
		SessionKey:  sessionKey,
		ShouldReply: true,
		Reason:      "command",
	}, nil
}

// routeByBinding 绑定路由
func (r *Router) routeByBinding(msg *ChannelMessage, binding *ConversationBinding) (*RoutingResult, error) {
	// 更新最后活动时间
	binding.LastActivityAt = time.Now()

	return &RoutingResult{
		AgentID:     binding.AgentID,
		SessionKey:  binding.SessionKey,
		ShouldReply: true,
		Reason:      "binding",
	}, nil
}

// routeByMention 提及路由
func (r *Router) routeByMention(msg *ChannelMessage) (*RoutingResult, error) {
	sessionKey := r.buildSessionKey(msg.ChannelID, msg.AccountID, msg.ChatID)

	return &RoutingResult{
		AgentID:     r.defaultAgent,
		SessionKey:  sessionKey,
		ShouldReply: true,
		Reason:      "mention",
	}, nil
}

// routeByAllowlist 白名单路由
func (r *Router) routeByAllowlist(msg *ChannelMessage) (*RoutingResult, error) {
	sessionKey := r.buildSessionKey(msg.ChannelID, msg.AccountID, msg.ChatID)

	return &RoutingResult{
		AgentID:     r.defaultAgent,
		SessionKey:  sessionKey,
		ShouldReply: true,
		Reason:      "allowlist",
	}, nil
}

// routeDefault 默认路由
func (r *Router) routeDefault(msg *ChannelMessage) (*RoutingResult, error) {
	sessionKey := r.buildSessionKey(msg.ChannelID, msg.AccountID, msg.ChatID)

	return &RoutingResult{
		AgentID:     r.defaultAgent,
		SessionKey:  sessionKey,
		ShouldReply: true,
		Reason:      "default",
	}, nil
}

// CreateBinding 创建会话绑定
func (r *Router) CreateBinding(binding *ConversationBinding) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := r.buildBindingKey(binding.ChannelID, binding.AccountID, binding.ChatID)
	r.bindings[key] = binding

	return nil
}

// RemoveBinding 移除会话绑定
func (r *Router) RemoveBinding(channelID ChannelID, accountID, chatID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := r.buildBindingKey(channelID, accountID, chatID)
	delete(r.bindings, key)

	return nil
}

// GetBinding 获取会话绑定
func (r *Router) GetBinding(channelID ChannelID, accountID, chatID string) (*ConversationBinding, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.getBinding(channelID, accountID, chatID)
}

// getBinding 内部获取绑定（不加锁）
func (r *Router) getBinding(channelID ChannelID, accountID, chatID string) (*ConversationBinding, bool) {
	key := r.buildBindingKey(channelID, accountID, chatID)
	binding, exists := r.bindings[key]
	return binding, exists
}

// GetBindingsBySessionKey 通过会话键获取绑定
func (r *Router) GetBindingsBySessionKey(sessionKey string) []*ConversationBinding {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*ConversationBinding
	for _, binding := range r.bindings {
		if binding.SessionKey == sessionKey {
			result = append(result, binding)
		}
	}

	return result
}

// CleanupExpiredBindings 清理过期绑定
func (r *Router) CleanupExpiredBindings() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	removed := 0

	for key, binding := range r.bindings {
		// 检查空闲超时
		if binding.IdleTimeoutMs > 0 {
			idleDuration := now.Sub(binding.LastActivityAt)
			if idleDuration.Milliseconds() > binding.IdleTimeoutMs {
				delete(r.bindings, key)
				removed++
				continue
			}
		}

		// 检查最大年龄
		if binding.MaxAgeMs > 0 {
			age := now.Sub(binding.BoundAt)
			if age.Milliseconds() > binding.MaxAgeMs {
				delete(r.bindings, key)
				removed++
			}
		}
	}

	return removed
}

// SetAllowlist 设置渠道白名单
func (r *Router) SetAllowlist(channelID ChannelID, allowlist []string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.allowlists[channelID] = allowlist
}

// isInAllowlist 检查是否在白名单中
func (r *Router) isInAllowlist(channelID ChannelID, senderID string) bool {
	allowlist, exists := r.allowlists[channelID]
	if !exists || len(allowlist) == 0 {
		return false
	}

	for _, id := range allowlist {
		if id == senderID || id == "*" {
			return true
		}
	}

	return false
}

// buildSessionKey 构建会话键
func (r *Router) buildSessionKey(channelID ChannelID, accountID, chatID string) string {
	return string(channelID) + ":" + accountID + ":" + chatID
}

// buildBindingKey 构建绑定键
func (r *Router) buildBindingKey(channelID ChannelID, accountID, chatID string) string {
	return string(channelID) + ":" + accountID + ":" + chatID
}

// ResolveChannelEntryMatch 解析渠道条目匹配
func ResolveChannelEntryMatch[T any](entries map[string]T, keys []string, wildcardKey string) *ChannelEntryMatch[T] {
	match := &ChannelEntryMatch[T]{}

	// 直接匹配
	for _, key := range keys {
		if entry, exists := entries[key]; exists {
			match.Entry = entry
			match.Key = key
			match.MatchKey = key
			match.MatchSource = ChannelMatchDirect
			break
		}
	}

	// 通配符匹配
	if wildcardKey != "" {
		if entry, exists := entries[wildcardKey]; exists {
			match.WildcardEntry = entry
			match.WildcardKey = wildcardKey
			if match.Entry == nil {
				match.Entry = entry
				match.Key = wildcardKey
				match.MatchKey = wildcardKey
				match.MatchSource = ChannelMatchWildcard
			}
		}
	}

	return match
}

// NormalizeChannelSlug 规范化渠道标识
func NormalizeChannelSlug(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ToLower(value)
	value = strings.TrimPrefix(value, "#")

	// 替换非字母数字字符为连字符
	var result strings.Builder
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			result.WriteRune(r)
		} else {
			result.WriteRune('-')
		}
	}

	slug := result.String()
	slug = strings.Trim(slug, "-")

	return slug
}

// BuildChannelKeyCandidates 构建渠道键候选
func BuildChannelKeyCandidates(keys ...string) []string {
	seen := make(map[string]bool)
	candidates := []string{}

	for _, key := range keys {
		if key == "" {
			continue
		}
		key = strings.TrimSpace(key)
		if seen[key] {
			continue
		}
		seen[key] = true
		candidates = append(candidates, key)
	}

	return candidates
}

// ChannelRegistry 渠道注册表
type ChannelRegistry struct {
	mu       sync.RWMutex
	channels map[ChannelID]ChannelPlugin
}

// NewChannelRegistry 创建渠道注册表
func NewChannelRegistry() *ChannelRegistry {
	return &ChannelRegistry{
		channels: make(map[ChannelID]ChannelPlugin),
	}
}

// Register 注册渠道
func (cr *ChannelRegistry) Register(plugin ChannelPlugin) error {
	cr.mu.Lock()
	defer cr.mu.Unlock()

	if _, exists := cr.channels[plugin.GetID()]; exists {
		return errors.New("channel already registered: " + string(plugin.GetID()))
	}

	cr.channels[plugin.GetID()] = plugin
	return nil
}

// Unregister 注销渠道
func (cr *ChannelRegistry) Unregister(channelID ChannelID) {
	cr.mu.Lock()
	defer cr.mu.Unlock()

	delete(cr.channels, channelID)
}

// Get 获取渠道
func (cr *ChannelRegistry) Get(channelID ChannelID) (ChannelPlugin, bool) {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	plugin, exists := cr.channels[channelID]
	return plugin, exists
}

// List 列出所有渠道
func (cr *ChannelRegistry) List() []ChannelPlugin {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	plugins := make([]ChannelPlugin, 0, len(cr.channels))
	for _, plugin := range cr.channels {
		plugins = append(plugins, plugin)
	}

	return plugins
}

// ListIDs 列出所有渠道ID
func (cr *ChannelRegistry) ListIDs() []ChannelID {
	cr.mu.RLock()
	defer cr.mu.RUnlock()

	ids := make([]ChannelID, 0, len(cr.channels))
	for id := range cr.channels {
		ids = append(ids, id)
	}

	return ids
}
