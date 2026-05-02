package channels

import (
	"fmt"
	"github.com/openclaw/mobot/internal/infrastructure"
	"github.com/openclaw/mobot/internal/domain"
)

// QQBotSkill QQBot渠道技能
type QQBotSkill struct {
	*BaseChannelSkill
}

// NewQQBotSkill 创建QQBot渠道技能
func NewQQBotSkill(logger *infrastructure.Logger, channelService domain.ChannelService) *QQBotSkill {
	base := NewBaseChannelSkill(
		"qqbot",
		"QQ 频道管理技能。查询频道列表、子频道、成员、发帖、公告、日程等操作。使用 qqbot_channel_api 工具代理 QQ 开放平台 HTTP 接口，自动处理 Token 鉴权。",
		logger,
		channelService,
	)
	return &QQBotSkill{BaseChannelSkill: base}
}

// Execute 执行QQBot技能
func (s *QQBotSkill) Execute(action string, params map[string]interface{}) (map[string]interface{}, error) {
	s.logger.Info("Executing QQBot skill action: %s", action)
	
	switch action {
	case "api":
		return s.api(params)
	default:
		return nil, fmt.Errorf("action not implemented: %s", action)
	}
}

// api 执行QQBot API请求
func (s *QQBotSkill) api(params map[string]interface{}) (map[string]interface{}, error) {
	method, ok := params["method"].(string)
	if !ok {
		return nil, fmt.Errorf("method is required")
	}
	
	path, ok := params["path"].(string)
	if !ok {
		return nil, fmt.Errorf("path is required")
	}
	
	// 构建API请求消息
	apiMessage := map[string]interface{}{
		"action": "api",
		"channel": "qqbot",
		"method": method,
		"path": path,
	}
	
	// 添加可选参数
	if body, ok := params["body"].(map[string]interface{}); ok {
		apiMessage["body"] = body
	}
	
	if query, ok := params["query"].(map[string]interface{}); ok {
		apiMessage["query"] = query
	}
	
	// 发送消息
	err := s.SendMessage("qqbot", apiMessage)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{"success": true}, nil
}
