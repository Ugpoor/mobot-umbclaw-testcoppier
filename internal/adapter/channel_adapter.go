package adapter

import (
	"encoding/json"
	"fmt"
	"time"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

// ChannelAdapter 渠道适配器
type ChannelAdapter struct {
	mqtt    *infrastructure.MQTTClient
	logger  *infrastructure.Logger
	channels map[string]*domain.Channel
}

// NewChannelAdapter 创建渠道适配器实例
func NewChannelAdapter(mqtt *infrastructure.MQTTClient, logger *infrastructure.Logger) *ChannelAdapter {
	adapter := &ChannelAdapter{
		mqtt:    mqtt,
		logger:  logger,
		channels: make(map[string]*domain.Channel),
	}

	// 注册渠道消息回调
	adapter.mqtt.RegisterCallback("mobot/channel/+/message", adapter.handleChannelMessage)
	adapter.mqtt.RegisterCallback("mobot/channel/+/status", adapter.handleChannelStatus)

	return adapter
}

// RegisterChannel 注册渠道
func (a *ChannelAdapter) RegisterChannel(channel *domain.Channel) error {
	a.logger.Info("Registering channel: %s", channel.ID)
	a.channels[channel.ID] = channel

	// 订阅渠道消息
	topic := fmt.Sprintf("mobot/channel/%s/message", channel.ID)
	return a.mqtt.Subscribe(topic)
}

// UnregisterChannel 注销渠道
func (a *ChannelAdapter) UnregisterChannel(channelID string) error {
	a.logger.Info("Unregistering channel: %s", channelID)
	delete(a.channels, channelID)

	// 取消订阅渠道消息
	topic := fmt.Sprintf("mobot/channel/%s/message", channelID)
	return a.mqtt.Unsubscribe(topic)
}

// SendMessage 发送消息到渠道
func (a *ChannelAdapter) SendMessage(channelID string, message map[string]interface{}) error {
	a.logger.Info("Sending message to channel: %s", channelID)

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
	return a.mqtt.Publish(topic, msgJSON)
}

// handleChannelMessage 处理渠道消息
func (a *ChannelAdapter) handleChannelMessage(topic string, message map[string]interface{}) {
	// 提取渠道 ID
	channelID := topic[len("mobot/channel/") : len(topic)-len("/message")]
	a.logger.Info("Received message from channel: %s", channelID)

	// 处理消息
	// 这里可以添加消息处理逻辑，例如路由到相应的处理函数
}

// handleChannelStatus 处理渠道状态
func (a *ChannelAdapter) handleChannelStatus(topic string, message map[string]interface{}) {
	// 提取渠道 ID
	channelID := topic[len("mobot/channel/") : len(topic)-len("/status")]
	a.logger.Info("Received status update from channel: %s", channelID)

	// 处理状态更新
	// 这里可以添加状态更新逻辑，例如更新渠道状态
}

// ListChannels 列出所有渠道
func (a *ChannelAdapter) ListChannels() []*domain.Channel {
	channels := make([]*domain.Channel, 0, len(a.channels))
	for _, channel := range a.channels {
		channels = append(channels, channel)
	}
	return channels
}

// GetChannel 获取渠道
func (a *ChannelAdapter) GetChannel(channelID string) (*domain.Channel, bool) {
	channel, ok := a.channels[channelID]
	return channel, ok
}
