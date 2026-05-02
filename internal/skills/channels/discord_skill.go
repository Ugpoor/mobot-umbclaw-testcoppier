package channels

import (
	"fmt"
	"github.com/openclaw/mobot/internal/infrastructure"
	"github.com/openclaw/mobot/internal/domain"
)

// DiscordSkill Discord渠道技能
type DiscordSkill struct {
	*BaseChannelSkill
}

// NewDiscordSkill 创建Discord渠道技能
func NewDiscordSkill(logger *infrastructure.Logger, channelService domain.ChannelService) *DiscordSkill {
	base := NewBaseChannelSkill(
		"discord",
		"通过消息工具进行 Discord 操作（channel=discord）。",
		logger,
		channelService,
	)
	return &DiscordSkill{BaseChannelSkill: base}
}

// Execute 执行Discord技能
func (s *DiscordSkill) Execute(action string, params map[string]interface{}) (map[string]interface{}, error) {
	s.logger.Info("Executing Discord skill action: %s", action)
	
	switch action {
	case "send":
		return s.send(params)
	case "react":
		return s.react(params)
	case "read":
		return s.read(params)
	case "edit":
		return s.edit(params)
	case "delete":
		return s.delete(params)
	case "poll":
		return s.poll(params)
	case "pin":
		return s.pin(params)
	case "thread-create":
		return s.threadCreate(params)
	case "search":
		return s.search(params)
	case "set-presence":
		return s.setPresence(params)
	default:
		return nil, fmt.Errorf("action not implemented: %s", action)
	}
}

// send 发送消息
func (s *DiscordSkill) send(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["to"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	message, ok := params["message"].(string)
	if !ok {
		return nil, fmt.Errorf("message is required")
	}
	
	// 构建消息
	discordMessage := map[string]interface{}{
		"action": "send",
		"channel": "discord",
		"to": channelID,
		"message": message,
	}
	
	// 添加可选参数
	if silent, ok := params["silent"].(bool); ok {
		discordMessage["silent"] = silent
	}
	
	if media, ok := params["media"].(string); ok {
		discordMessage["media"] = media
	}
	
	if components, ok := params["components"].(string); ok {
		discordMessage["components"] = components
	}
	
	if embeds, ok := params["embeds"].([]interface{}); ok {
		discordMessage["embeds"] = embeds
	}
	
	// 发送消息
	err := s.SendMessage("discord", discordMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// react 对消息做出反应
func (s *DiscordSkill) react(params map[string]interface{}) (map[string]interface{}, error) {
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
		"channel": "discord",
		"channelId": channelID,
		"messageId": messageID,
		"emoji": emoji,
	}
	
	// 发送消息
	err := s.SendMessage("discord", reactMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// read 读取消息
func (s *DiscordSkill) read(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["to"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	limit := 20
	if l, ok := params["limit"].(int); ok {
		limit = l
	}
	
	// 构建读取消息
	readMessage := map[string]interface{}{
		"action": "read",
		"channel": "discord",
		"to": channelID,
		"limit": limit,
	}
	
	// 发送消息
	err := s.SendMessage("discord", readMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// edit 编辑消息
func (s *DiscordSkill) edit(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["channelId"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	messageID, ok := params["messageId"].(string)
	if !ok {
		return nil, fmt.Errorf("message ID is required")
	}
	
	message, ok := params["message"].(string)
	if !ok {
		return nil, fmt.Errorf("message is required")
	}
	
	// 构建编辑消息
	editMessage := map[string]interface{}{
		"action": "edit",
		"channel": "discord",
		"channelId": channelID,
		"messageId": messageID,
		"message": message,
	}
	
	// 发送消息
	err := s.SendMessage("discord", editMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// delete 删除消息
func (s *DiscordSkill) delete(params map[string]interface{}) (map[string]interface{}, error) {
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
		"action": "delete",
		"channel": "discord",
		"channelId": channelID,
		"messageId": messageID,
	}
	
	// 发送消息
	err := s.SendMessage("discord", deleteMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// poll 创建投票
func (s *DiscordSkill) poll(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["to"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	pollQuestion, ok := params["pollQuestion"].(string)
	if !ok {
		return nil, fmt.Errorf("poll question is required")
	}
	
	pollOptions, ok := params["pollOption"].([]string)
	if !ok {
		return nil, fmt.Errorf("poll options are required")
	}
	
	pollMulti := false
	if m, ok := params["pollMulti"].(bool); ok {
		pollMulti = m
	}
	
	pollDurationHours := 24
	if d, ok := params["pollDurationHours"].(int); ok {
		pollDurationHours = d
	}
	
	// 构建投票消息
	pollMessage := map[string]interface{}{
		"action": "poll",
		"channel": "discord",
		"to": channelID,
		"pollQuestion": pollQuestion,
		"pollOption": pollOptions,
		"pollMulti": pollMulti,
		"pollDurationHours": pollDurationHours,
	}
	
	// 发送消息
	err := s.SendMessage("discord", pollMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// pin 置顶消息
func (s *DiscordSkill) pin(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["channelId"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	messageID, ok := params["messageId"].(string)
	if !ok {
		return nil, fmt.Errorf("message ID is required")
	}
	
	// 构建置顶消息
	pinMessage := map[string]interface{}{
		"action": "pin",
		"channel": "discord",
		"channelId": channelID,
		"messageId": messageID,
	}
	
	// 发送消息
	err := s.SendMessage("discord", pinMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// threadCreate 创建线程
func (s *DiscordSkill) threadCreate(params map[string]interface{}) (map[string]interface{}, error) {
	channelID, ok := params["channelId"].(string)
	if !ok {
		return nil, fmt.Errorf("channel ID is required")
	}
	
	messageID, ok := params["messageId"].(string)
	if !ok {
		return nil, fmt.Errorf("message ID is required")
	}
	
	threadName, ok := params["threadName"].(string)
	if !ok {
		return nil, fmt.Errorf("thread name is required")
	}
	
	// 构建创建线程消息
	threadMessage := map[string]interface{}{
		"action": "thread-create",
		"channel": "discord",
		"channelId": channelID,
		"messageId": messageID,
		"threadName": threadName,
	}
	
	// 发送消息
	err := s.SendMessage("discord", threadMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// search 搜索消息
func (s *DiscordSkill) search(params map[string]interface{}) (map[string]interface{}, error) {
	guildID, ok := params["guildId"].(string)
	if !ok {
		return nil, fmt.Errorf("guild ID is required")
	}
	
	query, ok := params["query"].(string)
	if !ok {
		return nil, fmt.Errorf("query is required")
	}
	
	channelIDs, ok := params["channelIds"].([]string)
	if !ok {
		return nil, fmt.Errorf("channel IDs are required")
	}
	
	limit := 10
	if l, ok := params["limit"].(int); ok {
		limit = l
	}
	
	// 构建搜索消息
	searchMessage := map[string]interface{}{
		"action": "search",
		"channel": "discord",
		"guildId": guildID,
		"query": query,
		"channelIds": channelIDs,
		"limit": limit,
	}
	
	// 发送消息
	err := s.SendMessage("discord", searchMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// setPresence 设置状态
func (s *DiscordSkill) setPresence(params map[string]interface{}) (map[string]interface{}, error) {
	activityType, ok := params["activityType"].(string)
	if !ok {
		return nil, fmt.Errorf("activity type is required")
	}
	
	activityName, ok := params["activityName"].(string)
	if !ok {
		return nil, fmt.Errorf("activity name is required")
	}
	
	status, ok := params["status"].(string)
	if !ok {
		return nil, fmt.Errorf("status is required")
	}
	
	// 构建设置状态消息
	presenceMessage := map[string]interface{}{
		"action": "set-presence",
		"channel": "discord",
		"activityType": activityType,
		"activityName": activityName,
		"status": status,
	}
	
	// 发送消息
	err := s.SendMessage("discord", presenceMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}
