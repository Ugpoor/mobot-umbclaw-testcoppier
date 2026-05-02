package channels

import (
	"fmt"
	"github.com/openclaw/mobot/internal/infrastructure"
	"github.com/openclaw/mobot/internal/domain"
)

// SlackSkill Slack渠道技能
type SlackSkill struct {
	*BaseChannelSkill
}

// NewSlackSkill 创建Slack渠道技能
func NewSlackSkill(logger *infrastructure.Logger, channelService domain.ChannelService) *SlackSkill {
	base := NewBaseChannelSkill(
		"slack",
		"当你需要通过 slack 工具从 mobot 控制 Slack 时使用，包括对消息做出反应或在 Slack 频道或 DM 中固定/取消固定项目。",
		logger,
		channelService,
	)
	return &SlackSkill{BaseChannelSkill: base}
}

// Execute 执行Slack技能
func (s *SlackSkill) Execute(action string, params map[string]interface{}) (map[string]interface{}, error) {
	s.logger.Info("Executing Slack skill action: %s", action)
	
	switch action {
	case "react":
		return s.react(params)
	case "reactions":
		return s.reactions(params)
	case "sendMessage":
		return s.sendMessage(params)
	case "editMessage":
		return s.editMessage(params)
	case "deleteMessage":
		return s.deleteMessage(params)
	case "readMessages":
		return s.readMessages(params)
	case "pinMessage":
		return s.pinMessage(params)
	case "unpinMessage":
		return s.unpinMessage(params)
	case "listPins":
		return s.listPins(params)
	case "memberInfo":
		return s.memberInfo(params)
	case "emojiList":
		return s.emojiList(params)
	default:
		return nil, fmt.Errorf("action not implemented: %s", action)
	}
}

// react 对消息做出反应
func (s *SlackSkill) react(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["channelId"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	messageID, ok := params["messageId"].(string)
	if !ok {
		return nil, fmt.Errorf("message ID is required")
	}
	
	emoji, ok := params["emoji"].(string)
	if !ok {
		return nil, fmt.Errorf("emoji is required")
	}
	
	// 构建反应消息
	reactMessage := map[string]interface{}{
		"action": "react",
		"channel": "slack",
		"channelId": channelID,
		"messageId": messageID,
		"emoji": emoji,
	}
	
	// 发送消息
	err := s.SendMessage("slack", reactMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// reactions 列出反应
func (s *SlackSkill) reactions(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["channelId"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	messageID, ok := params["messageId"].(string)
	if !ok {
		return nil, fmt.Errorf("message ID is required")
	}
	
	// 构建列出反应消息
	reactionsMessage := map[string]interface{}{
		"action": "reactions",
		"channel": "slack",
		"channelId": channelID,
		"messageId": messageID,
	}
	
	// 发送消息
	err := s.SendMessage("slack", reactionsMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// sendMessage 发送消息
func (s *SlackSkill) sendMessage(params map[string]interface{}) (map[string]interface{}, error) {
	target, ok := params["to"].(string)
	if !ok {
		return nil, fmt.Errorf("target is required")
	}
	
	content, ok := params["content"].(string)
	if !ok {
		return nil, fmt.Errorf("content is required")
	}
	
	// 构建发送消息
	sendMessage := map[string]interface{}{
		"action": "sendMessage",
		"channel": "slack",
		"to": target,
		"content": content,
	}
	
	// 发送消息
	err := s.SendMessage("slack", sendMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// editMessage 编辑消息
func (s *SlackSkill) editMessage(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["channelId"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	messageID, ok := params["messageId"].(string)
	if !ok {
		return nil, fmt.Errorf("message ID is required")
	}
	
	content, ok := params["content"].(string)
	if !ok {
		return nil, fmt.Errorf("content is required")
	}
	
	// 构建编辑消息
	editMessage := map[string]interface{}{
		"action": "editMessage",
		"channel": "slack",
		"channelId": channelID,
		"messageId": messageID,
		"content": content,
	}
	
	// 发送消息
	err := s.SendMessage("slack", editMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// deleteMessage 删除消息
func (s *SlackSkill) deleteMessage(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["channelId"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	messageID, ok := params["messageId"].(string)
	if !ok {
		return nil, fmt.Errorf("message ID is required")
	}
	
	// 构建删除消息
	deleteMessage := map[string]interface{}{
		"action": "deleteMessage",
		"channel": "slack",
		"channelId": channelID,
		"messageId": messageID,
	}
	
	// 发送消息
	err := s.SendMessage("slack", deleteMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// readMessages 读取最近消息
func (s *SlackSkill) readMessages(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["channelId"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	limit := 20
	if l, ok := params["limit"].(int); ok {
		limit = l
	}
	
	// 构建读取消息
	readMessage := map[string]interface{}{
		"action": "readMessages",
		"channel": "slack",
		"channelId": channelID,
		"limit": limit,
	}
	
	// 发送消息
	err := s.SendMessage("slack", readMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// pinMessage 固定消息
func (s *SlackSkill) pinMessage(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["channelId"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	messageID, ok := params["messageId"].(string)
	if !ok {
		return nil, fmt.Errorf("message ID is required")
	}
	
	// 构建固定消息
	pinMessage := map[string]interface{}{
		"action": "pinMessage",
		"channel": "slack",
		"channelId": channelID,
		"messageId": messageID,
	}
	
	// 发送消息
	err := s.SendMessage("slack", pinMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// unpinMessage 取消固定消息
func (s *SlackSkill) unpinMessage(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["channelId"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	messageID, ok := params["messageId"].(string)
	if !ok {
		return nil, fmt.Errorf("message ID is required")
	}
	
	// 构建取消固定消息
	unpinMessage := map[string]interface{}{
		"action": "unpinMessage",
		"channel": "slack",
		"channelId": channelID,
		"messageId": messageID,
	}
	
	// 发送消息
	err := s.SendMessage("slack", unpinMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// listPins 列出固定项目
func (s *SlackSkill) listPins(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["channelId"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	// 构建列出固定项目消息
	listPinsMessage := map[string]interface{}{
		"action": "listPins",
		"channel": "slack",
		"channelId": channelID,
	}
	
	// 发送消息
	err := s.SendMessage("slack", listPinsMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// memberInfo 成员信息
func (s *SlackSkill) memberInfo(params map[string]interface{}) (map[string]interface{}, error) {
	userID, ok := params["userId"].(string)
	if !ok {
		return nil, fmt.Errorf("user ID is required")
	}
	
	// 构建成员信息消息
	memberInfoMessage := map[string]interface{}{
		"action": "memberInfo",
		"channel": "slack",
		"userId": userID,
	}
	
	// 发送消息
	err := s.SendMessage("slack", memberInfoMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// emojiList 表情列表
func (s *SlackSkill) emojiList(params map[string]interface{}) (map[string]interface{}, error) {
	// 构建表情列表消息
	emojiListMessage := map[string]interface{}{
		"action": "emojiList",
		"channel": "slack",
	}
	
	// 发送消息
	err := s.SendMessage("slack", emojiListMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}
