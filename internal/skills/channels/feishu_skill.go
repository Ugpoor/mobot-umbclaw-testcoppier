package channels

import (
	"fmt"
	"github.com/openclaw/mobot/internal/infrastructure"
	"github.com/openclaw/mobot/internal/domain"
)

// FeishuSkill Feishu渠道技能
type FeishuSkill struct {
	*BaseChannelSkill
}

// NewFeishuSkill 创建Feishu渠道技能
func NewFeishuSkill(logger *infrastructure.Logger, channelService domain.ChannelService) *FeishuSkill {
	base := NewBaseChannelSkill(
		"feishu",
		"Feishu（飞书）渠道管理技能。支持文档、Wiki、云盘和权限管理等操作。",
		logger,
		channelService,
	)
	return &FeishuSkill{BaseChannelSkill: base}
}

// Execute 执行Feishu技能
func (s *FeishuSkill) Execute(action string, params map[string]interface{}) (map[string]interface{}, error) {
	s.logger.Info("Executing Feishu skill action: %s", action)
	
	switch action {
	case "doc":
		return s.doc(params)
	case "wiki":
		return s.wiki(params)
	case "drive":
		return s.drive(params)
	case "perm":
		return s.perm(params)
	default:
		return nil, fmt.Errorf("action not implemented: %s", action)
	}
}

// doc 执行Feishu文档操作
func (s *FeishuSkill) doc(params map[string]interface{}) (map[string]interface{}, error) {
	action, ok := params["action"].(string)
	if !ok {
		return nil, fmt.Errorf("doc action is required")
	}
	
	// 构建文档操作消息
	docMessage := map[string]interface{}{
		"action": "doc",
		"channel": "feishu",
		"docAction": action,
	}
	
	// 添加其他参数
	for key, value := range params {
		if key != "action" {
			docMessage[key] = value
		}
	}
	
	// 发送消息
	err := s.SendMessage("feishu", docMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// wiki 执行Feishu Wiki操作
func (s *FeishuSkill) wiki(params map[string]interface{}) (map[string]interface{}, error) {
	action, ok := params["action"].(string)
	if !ok {
		return nil, fmt.Errorf("wiki action is required")
	}
	
	// 构建Wiki操作消息
	wikiMessage := map[string]interface{}{
		"action": "wiki",
		"channel": "feishu",
		"wikiAction": action,
	}
	
	// 添加其他参数
	for key, value := range params {
		if key != "action" {
			wikiMessage[key] = value
		}
	}
	
	// 发送消息
	err := s.SendMessage("feishu", wikiMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// drive 执行Feishu云盘操作
func (s *FeishuSkill) drive(params map[string]interface{}) (map[string]interface{}, error) {
	action, ok := params["action"].(string)
	if !ok {
		return nil, fmt.Errorf("drive action is required")
	}
	
	// 构建云盘操作消息
	driveMessage := map[string]interface{}{
		"action": "drive",
		"channel": "feishu",
		"driveAction": action,
	}
	
	// 添加其他参数
	for key, value := range params {
		if key != "action" {
			driveMessage[key] = value
		}
	}
	
	// 发送消息
	err := s.SendMessage("feishu", driveMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}

// perm 执行Feishu权限管理操作
func (s *FeishuSkill) perm(params map[string]interface{}) (map[string]interface{}, error) {
	action, ok := params["action"].(string)
	if !ok {
		return nil, fmt.Errorf("perm action is required")
	}
	
	// 构建权限管理操作消息
	permMessage := map[string]interface{}{
		"action": "perm",
		"channel": "feishu",
		"permAction": action,
	}
	
	// 添加其他参数
	for key, value := range params {
		if key != "action" {
			permMessage[key] = value
		}
	}
	
	// 发送消息
	err := s.SendMessage("feishu", permMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}
