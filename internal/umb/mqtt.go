package umb

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/eclipse/paho.mqtt.golang"
)

// Message UMB 消息结构
type Message struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"` // request, response, event
	Action   string                 `json:"action"`
	Payload  map[string]interface{} `json:"payload"`
	Metadata map[string]string      `json:"metadata"`
}

// Client UMB 客户端
type Client struct {
	mqttClient mqtt.Client
	topicMap   map[string]func(string, Message)
}

// NewClient 创建 UMB 客户端
func NewClient(broker string) (*Client, error) {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(broker)
	opts.SetClientID(fmt.Sprintf("mobot-%d", time.Now().UnixNano()))
	opts.SetCleanSession(true)

	client := &Client{
		mqttClient: mqtt.NewClient(opts),
		topicMap:   make(map[string]func(string, Message)),
	}

	// 连接到 MQTT 代理
	if token := client.mqttClient.Connect(); token.Wait() && token.Error() != nil {
		return nil, token.Error()
	}

	// 设置消息处理
	client.mqttClient.Subscribe("mobot/#", 0, client.handleMessage)

	return client, nil
}

// Close 关闭 UMB 客户端
func (c *Client) Close() {
	c.mqttClient.Disconnect(250)
}

// Publish 发布消息
func (c *Client) Publish(topic string, message Message) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}

	token := c.mqttClient.Publish(topic, 0, false, data)
	token.Wait()
	return token.Error()
}

// Subscribe 订阅消息
func (c *Client) Subscribe(topic string, handler func(string, Message)) {
	c.topicMap[topic] = handler
	c.mqttClient.Subscribe(topic, 0, nil)
}

// Request 发送请求并等待响应
func (c *Client) Request(message Message, timeout int) (Message, error) {
	responseChan := make(chan Message, 1)
	requestTopic := "mobot/request"
	responseTopic := fmt.Sprintf("mobot/response/%s", message.ID)

	// 订阅响应
	c.Subscribe(responseTopic, func(topic string, msg Message) {
		responseChan <- msg
	})

	// 发布请求
	if err := c.Publish(requestTopic, message); err != nil {
		return Message{}, err
	}

	// 等待响应
	select {
	case response := <-responseChan:
		return response, nil
	case <-time.After(time.Duration(timeout) * time.Second):
		return Message{}, fmt.Errorf("request timeout")
	}
}

// handleMessage 处理收到的消息
func (c *Client) handleMessage(client mqtt.Client, msg mqtt.Message) {
	topic := msg.Topic()
	data := msg.Payload()

	var message Message
	if err := json.Unmarshal(data, &message); err != nil {
		fmt.Printf("Error unmarshaling message: %v\n", err)
		return
	}

	// 调用对应的处理函数
	if handler, ok := c.topicMap[topic]; ok {
		handler(topic, message)
	}
}
