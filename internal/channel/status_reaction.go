package channel

import (
	"strings"
	"sync"
	"time"
)

// DefaultStatusReactionConfig 默认状态反应配置
var DefaultStatusReactionConfig = &StatusReactionConfig{
	Enabled: true,
	Emojis: map[string]StatusReactionEmoji{
		"queued":     StatusReactionQueued,
		"thinking":   StatusReactionThinking,
		"tool":       StatusReactionTool,
		"coding":     StatusReactionCoding,
		"web":        StatusReactionWeb,
		"done":       StatusReactionDone,
		"error":      StatusReactionError,
		"stallSoft":  StatusReactionStallSoft,
		"stallHard":  StatusReactionStallHard,
		"compacting": StatusReactionCompacting,
	},
	DebounceMs:  700,
	StallSoftMs: 10000,
	StallHardMs: 30000,
	DoneHoldMs:  1500,
	ErrorHoldMs: 2500,
}

// StatusReactionManager 状态反应管理器
type StatusReactionManager struct {
	mu          sync.RWMutex
	controllers map[string]*StatusReactionController
	config      *StatusReactionConfig
}

// NewStatusReactionManager 创建状态反应管理器
func NewStatusReactionManager(config *StatusReactionConfig) *StatusReactionManager {
	if config == nil {
		config = DefaultStatusReactionConfig
	}

	return &StatusReactionManager{
		controllers: make(map[string]*StatusReactionController),
		config:      config,
	}
}

// CreateController 创建状态反应控制器
func (srm *StatusReactionManager) CreateController(
	target *ChannelTarget,
	messageID string,
	setReaction func(emoji string) error,
	removeReaction func(emoji string) error,
) *StatusReactionController {
	srm.mu.Lock()
	defer srm.mu.Unlock()

	key := srm.buildControllerKey(target, messageID)

	controller := &StatusReactionController{
		Enabled:        srm.config.Enabled,
		Target:         target,
		MessageID:      messageID,
		CurrentEmoji:   "",
		Config:         srm.config,
		SetReaction:    setReaction,
		RemoveReaction: removeReaction,
	}

	srm.controllers[key] = controller
	return controller
}

// GetController 获取状态反应控制器
func (srm *StatusReactionManager) GetController(target *ChannelTarget, messageID string) (*StatusReactionController, bool) {
	srm.mu.RLock()
	defer srm.mu.RUnlock()

	key := srm.buildControllerKey(target, messageID)
	controller, exists := srm.controllers[key]
	return controller, exists
}

// RemoveController 移除状态反应控制器
func (srm *StatusReactionManager) RemoveController(target *ChannelTarget, messageID string) {
	srm.mu.Lock()
	defer srm.mu.Unlock()

	key := srm.buildControllerKey(target, messageID)
	delete(srm.controllers, key)
}

// buildControllerKey 构建控制器键
func (srm *StatusReactionManager) buildControllerKey(target *ChannelTarget, messageID string) string {
	return string(target.ChannelID) + ":" + target.AccountID + ":" + target.ChatID + ":" + messageID
}

// SetQueued 设置排队状态
func (src *StatusReactionController) SetQueued() error {
	if !src.Enabled {
		return nil
	}

	emoji := string(src.Config.Emojis["queued"])
	return src.setReactionWithDebounce(emoji)
}

// SetThinking 设置思考状态
func (src *StatusReactionController) SetThinking() error {
	if !src.Enabled {
		return nil
	}

	emoji := string(src.Config.Emojis["thinking"])
	return src.setReactionWithDebounce(emoji)
}

// SetTool 设置工具使用状态
func (src *StatusReactionController) SetTool(toolName string) error {
	if !src.Enabled {
		return nil
	}

	emoji := string(src.resolveToolEmoji(toolName))
	return src.setReactionWithDebounce(string(emoji))
}

// SetCompacting 设置压缩状态
func (src *StatusReactionController) SetCompacting() error {
	if !src.Enabled {
		return nil
	}

	emoji := string(src.Config.Emojis["compacting"])
	return src.setReactionWithDebounce(emoji)
}

// SetDone 设置完成状态
func (src *StatusReactionController) SetDone() error {
	if !src.Enabled {
		return nil
	}

	emoji := string(src.Config.Emojis["done"])
	if err := src.setReactionImmediate(emoji); err != nil {
		return err
	}

	// 延迟后清除
	time.AfterFunc(time.Duration(src.Config.DoneHoldMs)*time.Millisecond, func() {
		src.Clear()
	})

	return nil
}

// SetError 设置错误状态
func (src *StatusReactionController) SetError() error {
	if !src.Enabled {
		return nil
	}

	emoji := string(src.Config.Emojis["error"])
	if err := src.setReactionImmediate(emoji); err != nil {
		return err
	}

	// 延迟后清除
	time.AfterFunc(time.Duration(src.Config.ErrorHoldMs)*time.Millisecond, func() {
		src.Clear()
	})

	return nil
}

// Clear 清除反应
func (src *StatusReactionController) Clear() error {
	if !src.Enabled || src.CurrentEmoji == "" {
		return nil
	}

	if src.RemoveReaction != nil {
		if err := src.RemoveReaction(string(src.CurrentEmoji)); err != nil {
			return err
		}
	}

	src.CurrentEmoji = ""
	return nil
}

// setReactionWithDebounce 防抖设置反应
func (src *StatusReactionController) setReactionWithDebounce(emoji string) error {
	if src.CurrentEmoji == emoji {
		return nil
	}

	// 防抖延迟
	time.Sleep(time.Duration(src.Config.DebounceMs) * time.Millisecond)

	return src.setReactionImmediate(emoji)
}

// setReactionImmediate 立即设置反应
func (src *StatusReactionController) setReactionImmediate(emoji string) error {
	if src.CurrentEmoji == emoji {
		return nil
	}

	// 移除旧反应
	if src.CurrentEmoji != "" && src.RemoveReaction != nil {
		if err := src.RemoveReaction(string(src.CurrentEmoji)); err != nil {
			// 忽略错误，继续设置新反应
		}
	}

	// 设置新反应
	if err := src.SetReaction(emoji); err != nil {
		return err
	}

	src.CurrentEmoji = StatusReactionEmoji(emoji)
	return nil
}

// resolveToolEmoji 解析工具对应的表情
func (src *StatusReactionController) resolveToolEmoji(toolName string) StatusReactionEmoji {
	if toolName == "" {
		return src.Config.Emojis["tool"]
	}

	normalized := strings.ToLower(strings.TrimSpace(toolName))

	// Web 工具
	webTokens := []string{"web_search", "web-search", "web_fetch", "web-fetch", "browser"}
	for _, token := range webTokens {
		if strings.Contains(normalized, token) {
			return src.Config.Emojis["web"]
		}
	}

	// 代码工具
	codingTokens := []string{"exec", "process", "read", "write", "edit", "session_status", "bash"}
	for _, token := range codingTokens {
		if strings.Contains(normalized, token) {
			return src.Config.Emojis["coding"]
		}
	}

	return src.Config.Emojis["tool"]
}

// TypingManager 打字状态管理器
type TypingManager struct {
	mu          sync.RWMutex
	controllers map[string]*TypingController
}

// NewTypingManager 创建打字状态管理器
func NewTypingManager() *TypingManager {
	return &TypingManager{
		controllers: make(map[string]*TypingController),
	}
}

// StartTyping 开始打字
func (tm *TypingManager) StartTyping(
	target *ChannelTarget,
	channel ChannelPlugin,
	keepaliveInterval time.Duration,
	maxDuration time.Duration,
) (*TypingController, error) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	key := tm.buildControllerKey(target)

	// 停止现有的
	if existing, exists := tm.controllers[key]; exists {
		existing.Stop()
	}

	// 开始新的打字状态
	if err := channel.SetTyping(target, true); err != nil {
		return nil, err
	}

	controller := &TypingController{
		Target:            target,
		IsTyping:          true,
		StartTime:         time.Now(),
		KeepaliveInterval: keepaliveInterval,
		MaxDuration:       maxDuration,
		StopFunc: func() error {
			return channel.SetTyping(target, false)
		},
	}

	tm.controllers[key] = controller

	// 启动保活循环
	go tm.keepaliveLoop(controller, channel)

	// 启动最大持续时间定时器
	if maxDuration > 0 {
		go tm.maxDurationTimer(controller)
	}

	return controller, nil
}

// StopTyping 停止打字
func (tm *TypingManager) StopTyping(target *ChannelTarget) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	key := tm.buildControllerKey(target)
	controller, exists := tm.controllers[key]
	if !exists {
		return nil
	}

	controller.Stop()
	delete(tm.controllers, key)

	return nil
}

// GetController 获取打字控制器
func (tm *TypingManager) GetController(target *ChannelTarget) (*TypingController, bool) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	key := tm.buildControllerKey(target)
	controller, exists := tm.controllers[key]
	return controller, exists
}

// buildControllerKey 构建控制器键
func (tm *TypingManager) buildControllerKey(target *ChannelTarget) string {
	return string(target.ChannelID) + ":" + target.AccountID + ":" + target.ChatID
}

// keepaliveLoop 保活循环
func (tm *TypingManager) keepaliveLoop(controller *TypingController, channel ChannelPlugin) {
	ticker := time.NewTicker(controller.KeepaliveInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			tm.mu.RLock()
			if !controller.IsTyping {
				tm.mu.RUnlock()
				return
			}
			tm.mu.RUnlock()

			// 刷新打字状态
			if err := channel.SetTyping(controller.Target, true); err != nil {
				// 错误处理
				return
			}
		}
	}
}

// maxDurationTimer 最大持续时间定时器
func (tm *TypingManager) maxDurationTimer(controller *TypingController) {
	time.Sleep(controller.MaxDuration)

	tm.mu.Lock()
	defer tm.mu.Unlock()

	if controller.IsTyping {
		controller.Stop()
	}
}

// Stop 停止打字
func (tc *TypingController) Stop() error {
	if !tc.IsTyping {
		return nil
	}

	tc.IsTyping = false
	if tc.StopFunc != nil {
		return tc.StopFunc()
	}

	return nil
}

// InboundDebouncer 入站防抖器
type InboundDebouncer struct {
	mu         sync.Mutex
	timers     map[string]*time.Timer
	debounceMs int64
	callback   func(msg *ChannelMessage)
}

// NewInboundDebouncer 创建入站防抖器
func NewInboundDebouncer(debounceMs int64, callback func(msg *ChannelMessage)) *InboundDebouncer {
	return &InboundDebouncer{
		timers:     make(map[string]*time.Timer),
		debounceMs: debounceMs,
		callback:   callback,
	}
}

// Debounce 防抖处理消息
func (id *InboundDebouncer) Debounce(msg *ChannelMessage) {
	id.mu.Lock()
	defer id.mu.Unlock()

	key := msg.ChannelID + ":" + msg.AccountID + ":" + msg.ChatID

	// 取消现有的定时器
	if timer, exists := id.timers[key]; exists {
		timer.Stop()
	}

	// 创建新的定时器
	id.timers[key] = time.AfterFunc(time.Duration(id.debounceMs)*time.Millisecond, func() {
		id.callback(msg)
		id.mu.Lock()
		delete(id.timers, key)
		id.mu.Unlock()
	})
}

// ShouldDebounce 检查是否应该防抖
func ShouldDebounce(msg *ChannelMessage, policy *InboundDebouncePolicy) bool {
	if !policy.Enabled {
		return false
	}

	// 有媒体时跳过防抖
	if policy.HasMediaSkip && len(msg.MediaURLs) > 0 {
		return false
	}

	// 空文本时跳过防抖
	if policy.EmptyTextSkip && strings.TrimSpace(msg.Text) == "" {
		return false
	}

	// 命令时跳过防抖
	if policy.CommandSkip && msg.IsCommand {
		return false
	}

	return true
}
