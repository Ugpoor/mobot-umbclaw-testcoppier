package infrastructure

import (
	"github.com/eclipse/paho.mqtt.golang"
	"time"
)

// MQTTClient MQTT 客户端结构
type MQTTClient struct {
	client   mqtt.Client
	config   *Config
	logger   *Logger
	callbacks map[string]func(string, []byte)
}

// NewMQTTClient 创建 MQTT 客户端实例
func NewMQTTClient(config *Config, logger *Logger) *MQTTClient {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(config.GetString("mqtt.broker"))
	opts.SetClientID(config.GetString("mqtt.client_id"))
	opts.SetCleanSession(true)
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(time.Second * 5)

	client := mqtt.NewClient(opts)

	mqttClient := &MQTTClient{
		client:   client,
		config:   config,
		logger:   logger,
		callbacks: make(map[string]func(string, []byte)),
	}

	// 设置回调函数
	opts.SetOnConnectHandler(func(client mqtt.Client) {
		mqttClient.logger.Info("MQTT connected")
		// 重新订阅所有主题
		for topic := range mqttClient.callbacks {
			mqttClient.Subscribe(topic)
		}
	})

	opts.SetConnectionLostHandler(func(client mqtt.Client, err error) {
		mqttClient.logger.Error("MQTT connection lost: %v", err)
	})

	opts.SetDefaultPublishHandler(func(client mqtt.Client, msg mqtt.Message) {
		topic := msg.Topic()
		payload := msg.Payload()
		if callback, ok := mqttClient.callbacks[topic]; ok {
			callback(topic, payload)
		}
	})

	return mqttClient
}

// Connect 连接到 MQTT  broker
func (c *MQTTClient) Connect() error {
	if token := c.client.Connect(); token.Wait() && token.Error() != nil {
		return token.Error()
	}
	c.logger.Info("MQTT connected successfully")
	return nil
}

// Disconnect 断开 MQTT 连接
func (c *MQTTClient) Disconnect() {
	c.client.Disconnect(250)
	c.logger.Info("MQTT disconnected")
}

// Publish 发布消息到 MQTT 主题
func (c *MQTTClient) Publish(topic string, payload interface{}) error {
	token := c.client.Publish(topic, 1, false, payload)
	if token.Wait() && token.Error() != nil {
		return token.Error()
	}
	return nil
}

// Subscribe 订阅 MQTT 主题
func (c *MQTTClient) Subscribe(topic string) error {
	token := c.client.Subscribe(topic, 1, nil)
	if token.Wait() && token.Error() != nil {
		return token.Error()
	}
	c.logger.Info("Subscribed to topic: %s", topic)
	return nil
}

// Unsubscribe 取消订阅 MQTT 主题
func (c *MQTTClient) Unsubscribe(topic string) error {
	token := c.client.Unsubscribe(topic)
	if token.Wait() && token.Error() != nil {
		return token.Error()
	}
	c.logger.Info("Unsubscribed from topic: %s", topic)
	return nil
}

// RegisterCallback 注册主题回调函数
func (c *MQTTClient) RegisterCallback(topic string, callback func(string, []byte)) {
	c.callbacks[topic] = callback
	c.Subscribe(topic)
}

// UnregisterCallback 取消注册主题回调函数
func (c *MQTTClient) UnregisterCallback(topic string) {
	delete(c.callbacks, topic)
	c.Unsubscribe(topic)
}
