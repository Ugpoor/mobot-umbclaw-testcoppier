package application

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
	"github.com/openclaw/mobot/internal/plugins"
	"github.com/openclaw/mobot/internal/skills/channels"
)

// ChannelPolicy 通道策略类型
type ChannelPolicy string

const (
	ChannelPolicyOpen      ChannelPolicy = "open"
	ChannelPolicyClosed    ChannelPolicy = "closed"
	ChannelPolicyFriends   ChannelPolicy = "friends"
	ChannelPolicyApproval  ChannelPolicy = "approval"
)

// ChannelConfig 通道配置
type ChannelConfig struct {
	Enabled    bool
	DMPolicy   ChannelPolicy
	GroupPolicy ChannelPolicy
	AllowFrom  []string
}

// ChannelService 渠道服务实现
type ChannelService struct {
	repo          domain.ChannelRepository
	mqtt          *infrastructure.MQTTClient
	logger        *infrastructure.Logger
	pluginManager *plugins.Manager
	channelSkills map[string]channels.ChannelSkill
	config        ChannelConfig
}

// NewChannelServiceFromConfig 从配置创建渠道服务实例
func NewChannelServiceFromConfig(repo domain.ChannelRepository, mqtt *infrastructure.MQTTClient, logger *infrastructure.Logger, pluginManager *plugins.Manager, config *infrastructure.Config) *ChannelService {
	channelConfig := loadChannelConfig(config)
	return NewChannelService(repo, mqtt, logger, pluginManager, channelConfig)
}

// loadChannelConfig 加载通道配置
func loadChannelConfig(config *infrastructure.Config) ChannelConfig {
	allowFromStr := config.GetString("channels.allowFrom")
	allowFrom := []string{}
	if allowFromStr != "" {
		for _, item := range strings.Split(allowFromStr, ",") {
			item = strings.TrimSpace(item)
			if item != "" {
				allowFrom = append(allowFrom, item)
			}
		}
	}
	
	return ChannelConfig{
		Enabled:      config.GetBool("channels.enabled"),
		DMPolicy:     ChannelPolicy(config.GetString("channels.dmPolicy")),
		GroupPolicy:  ChannelPolicy(config.GetString("channels.groupPolicy")),
		AllowFrom:    allowFrom,
	}
}

// NewChannelService 创建渠道服务实例
func NewChannelService(repo domain.ChannelRepository, mqtt *infrastructure.MQTTClient, logger *infrastructure.Logger, pluginManager *plugins.Manager, config ChannelConfig) *ChannelService {
	service := &ChannelService{
		repo:          repo,
		mqtt:          mqtt,
		logger:        logger,
		pluginManager: pluginManager,
		channelSkills: make(map[string]channels.ChannelSkill),
		config:        config,
	}
	
	service.registerChannelSkills()
	
	return service
}

// registerChannelSkills 注册渠道技能
func (s *ChannelService) registerChannelSkills() {
	// 注册Discord渠道技能
	discordSkill := channels.NewDiscordSkill(s.logger, s)
	s.channelSkills["discord"] = discordSkill
	
	// 注册Slack渠道技能
	slackSkill := channels.NewSlackSkill(s.logger, s)
	s.channelSkills["slack"] = slackSkill
	
	// 注册QQBot渠道技能
	qqbotSkill := channels.NewQQBotSkill(s.logger, s)
	s.channelSkills["qqbot"] = qqbotSkill
	
	// 注册Feishu渠道技能
	feishuSkill := channels.NewFeishuSkill(s.logger, s)
	s.channelSkills["feishu"] = feishuSkill
	
	s.logger.Info("Registered channel skills: %v", s.listChannelSkills())
}

// listChannelSkills 列出所有渠道技能
func (s *ChannelService) listChannelSkills() []string {
	skills := make([]string, 0, len(s.channelSkills))
	for name := range s.channelSkills {
		skills = append(skills, name)
	}
	return skills
}

// GetChannelSkill 获取渠道技能
func (s *ChannelService) GetChannelSkill(name string) (channels.ChannelSkill, error) {
	skill, ok := s.channelSkills[name]
	if !ok {
		return nil, fmt.Errorf("channel skill not found: %s", name)
	}
	return skill, nil
}

// ExecuteChannelSkill 执行渠道技能
func (s *ChannelService) ExecuteChannelSkill(channelName, action string, params map[string]interface{}) (map[string]interface{}, error) {
	skill, err := s.GetChannelSkill(channelName)
	if err != nil {
		return nil, err
	}
	
	return skill.Execute(action, params)
}

// CreateChannel 创建渠道
func (s *ChannelService) CreateChannel(channel *domain.Channel) error {
	s.logger.Info("Creating channel: %s", channel.Name)
	channel.CreatedAt = time.Now().Unix()
	channel.UpdatedAt = time.Now().Unix()
	channel.Status = "inactive"
	
	// 初始化默认配置
	if channel.Config == nil {
		channel.Config = make(map[string]interface{})
	}
	
	return s.repo.Create(channel)
}

// UpdateChannel 更新渠道
func (s *ChannelService) UpdateChannel(channel *domain.Channel) error {
	s.logger.Info("Updating channel: %s", channel.ID)
	channel.UpdatedAt = time.Now().Unix()
	return s.repo.Update(channel)
}

// DeleteChannel 删除渠道
func (s *ChannelService) DeleteChannel(id string) error {
	s.logger.Info("Deleting channel: %s", id)
	// 先停止渠道
	if err := s.StopChannel(id); err != nil {
		s.logger.Warn("Failed to stop channel before deletion: %v", err)
	}
	return s.repo.Delete(id)
}

// GetChannel 获取渠道
func (s *ChannelService) GetChannel(id string) (*domain.Channel, error) {
	s.logger.Info("Getting channel: %s", id)
	return s.repo.Get(id)
}

// ListChannels 列出所有渠道
func (s *ChannelService) ListChannels() ([]*domain.Channel, error) {
	s.logger.Info("Listing channels")
	return s.repo.List()
}

// StartChannel 启动渠道
func (s *ChannelService) StartChannel(id string) error {
	s.logger.Info("Starting channel: %s", id)
	channel, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	
	// 启动渠道插件
	if err := s.pluginManager.StartChannelPlugin(id); err != nil {
		s.logger.Warn("Failed to start channel plugin: %v", err)
	}
	
	channel.Status = "active"
	channel.StartedAt = time.Now().Unix()
	channel.UpdatedAt = time.Now().Unix()
	return s.repo.Update(channel)
}

// StopChannel 停止渠道
func (s *ChannelService) StopChannel(id string) error {
	s.logger.Info("Stopping channel: %s", id)
	channel, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	
	// 停止渠道插件
	s.pluginManager.StopChannelPlugin(id)
	
	channel.Status = "inactive"
	channel.UpdatedAt = time.Now().Unix()
	return s.repo.Update(channel)
}

// RestartChannel 重启渠道
func (s *ChannelService) RestartChannel(id string) error {
	s.logger.Info("Restarting channel: %s", id)
	if err := s.StopChannel(id); err != nil {
		return err
	}
	// 短暂延迟确保服务完全停止
	time.Sleep(1 * time.Second)
	return s.StartChannel(id)
}

// GetChannelStatus 获取渠道状态
func (s *ChannelService) GetChannelStatus(id string) (string, error) {
	channel, err := s.repo.Get(id)
	if err != nil {
		return "", err
	}
	return channel.Status, nil
}

// UpdateChannelConfig 更新渠道配置
func (s *ChannelService) UpdateChannelConfig(id string, config map[string]interface{}) error {
	s.logger.Info("Updating channel config: %s", id)
	channel, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	
	channel.Config = config
	channel.UpdatedAt = time.Now().Unix()
	return s.repo.Update(channel)
}

// SendMessage 发送消息
func (s *ChannelService) SendMessage(channelID string, message map[string]interface{}) error {
	s.logger.Info("Sending message to channel: %s", channelID)

	// 构建消息
	msg := map[string]interface{}{
		"id":        fmt.Sprintf("msg-%d", time.Now().UnixNano()),
		"type":      "message",
		"timestamp": time.Now().Unix(),
		"payload":   message,
	}

	// 序列化消息
	msgJSON, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	// 发布消息到 MQTT 主题
	topic := fmt.Sprintf("mobot/channel/%s/message", channelID)
	return s.mqtt.Publish(topic, msgJSON)
}

// ReceiveMessage 接收消息
func (s *ChannelService) ReceiveMessage(channelID string, message map[string]interface{}) error {
	s.logger.Info("Receiving message from channel: %s", channelID)
	// 这里可以添加消息处理逻辑
	return nil
}

// GetChannelStats 获取渠道统计信息
func (s *ChannelService) GetChannelStats(id string) (map[string]interface{}, error) {
	s.logger.Info("Getting channel stats: %s", id)
	channel, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	
	// 构建统计信息
	stats := map[string]interface{}{
		"channel_id":    channel.ID,
		"name":          channel.Name,
		"type":          channel.Type,
		"status":        channel.Status,
		"created_at":    channel.CreatedAt,
		"updated_at":    channel.UpdatedAt,
		"started_at":    channel.StartedAt,
		"message_count": channel.MessageCount,
	}
	
	return stats, nil
}

// IncrementMessageCount 增加消息计数
func (s *ChannelService) IncrementMessageCount(id string) error {
	channel, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	
	channel.MessageCount++
	channel.UpdatedAt = time.Now().Unix()
	return s.repo.Update(channel)
}

// PingChannel 检查渠道健康状态
func (s *ChannelService) PingChannel(id string) (bool, error) {
	s.logger.Info("Pinging channel: %s", id)
	
	// 构建ping消息
	pingMsg := map[string]interface{}{
		"id":        fmt.Sprintf("ping-%d", time.Now().UnixNano()),
		"type":      "ping",
		"timestamp": time.Now().Unix(),
	}
	
	// 序列化消息
	pingJSON, err := json.Marshal(pingMsg)
	if err != nil {
		return false, err
	}
	
	// 发布ping消息到MQTT主题
	topic := fmt.Sprintf("mobot/channel/%s/ping", id)
	if err := s.mqtt.Publish(topic, pingJSON); err != nil {
		return false, err
	}
	
	// 这里可以添加ping响应的处理逻辑
	// 例如通过订阅响应主题来获取ping结果
	
	return true, nil
}
