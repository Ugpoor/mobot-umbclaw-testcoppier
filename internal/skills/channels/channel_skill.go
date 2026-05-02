package channels

import (
	"fmt"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

// ChannelSkill 渠道技能接口
type ChannelSkill interface {
	Name() string
	Description() string
	Execute(action string, params map[string]interface{}) (map[string]interface{}, error)
}

// BaseChannelSkill 基础渠道技能
type BaseChannelSkill struct {
	name        string
	description string
	logger      *infrastructure.Logger
	channelService domain.ChannelService
}

// NewBaseChannelSkill 创建基础渠道技能
func NewBaseChannelSkill(name, description string, logger *infrastructure.Logger, channelService domain.ChannelService) *BaseChannelSkill {
	return &BaseChannelSkill{
		name:        name,
		description: description,
		logger:      logger,
		channelService: channelService,
	}
}

// Name 获取技能名称
func (s *BaseChannelSkill) Name() string {
	return s.name
}

// Description 获取技能描述
func (s *BaseChannelSkill) Description() string {
	return s.description
}

// Execute 执行技能
func (s *BaseChannelSkill) Execute(action string, params map[string]interface{}) (map[string]interface{}, error) {
	s.logger.Info("Executing channel skill action: %s", action)
	
	// 基础实现，具体渠道技能需要覆盖
	return nil, fmt.Errorf("action not implemented: %s", action)
}

// SendMessage 发送消息
func (s *BaseChannelSkill) SendMessage(channelID string, message map[string]interface{}) error {
	return s.channelService.SendMessage(channelID, message)
}

// ReceiveMessage 接收消息
func (s *BaseChannelSkill) ReceiveMessage(channelID string, message map[string]interface{}) error {
	return s.channelService.ReceiveMessage(channelID, message)
}
