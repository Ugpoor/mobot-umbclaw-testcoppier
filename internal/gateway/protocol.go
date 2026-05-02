package gateway

import (
	"encoding/json"
	"time"
)

const (
	ProtocolVersion = "1.0"
	DefaultPort     = 18789

	MessageTypeHello    = "hello"
	MessageTypeRequest  = "request"
	MessageTypeResponse = "response"
	MessageTypeEvent    = "event"
	MessageTypeError    = "error"
)

type Message struct {
	Type      string          `json:"type"`
	ID        string          `json:"id,omitempty"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	Error     string          `json:"error,omitempty"`
	Timestamp int64           `json:"timestamp"`
}

type HelloMessage struct {
	Protocol string `json:"protocol"`
	Version  string `json:"version"`
	ClientID string `json:"client_id"`
}

type RequestMessage struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type EventMessage struct {
	Event   string          `json:"event"`
	Payload json.RawMessage `json:"payload"`
}

type AgentInfo struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Type        string                 `json:"type"`
	Status      string                 `json:"status"`
	Config      map[string]interface{} `json:"config"`
	CreatedAt   int64                  `json:"created_at"`
	UpdatedAt   int64                  `json:"updated_at"`
}

type SessionInfo struct {
	ID            string `json:"id"`
	AgentID       string `json:"agent_id"`
	ChannelID     string `json:"channel_id"`
	Status        string `json:"status"`
	MessageCount  int    `json:"message_count"`
	StartedAt     int64  `json:"started_at"`
	EndedAt       int64  `json:"ended_at"`
	LastMessageAt int64  `json:"last_message_at"`
}

type ChannelInfo struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Type        string                 `json:"type"`
	Status      string                 `json:"status"`
	Config      map[string]interface{} `json:"config"`
	CreatedAt   int64                  `json:"created_at"`
	UpdatedAt   int64                  `json:"updated_at"`
}

type AgentService interface {
	ListAgents() ([]*AgentInfo, error)
	GetAgent(id string) (*AgentInfo, error)
}

type SessionService interface {
	ListSessions() ([]*SessionInfo, error)
	CreateSession(agentID, channelID string) (*SessionInfo, error)
}

type ChannelService interface {
	ListChannels() ([]*ChannelInfo, error)
}

func (m *Message) String() string {
	data, _ := json.Marshal(m)
	return string(data)
}

func NewMessage(msgType string, id string, payload interface{}) *Message {
	var rawPayload json.RawMessage
	if payload != nil {
		data, _ := json.Marshal(payload)
		rawPayload = data
	}
	return &Message{
		Type:      msgType,
		ID:        id,
		Payload:   rawPayload,
		Timestamp: time.Now().Unix(),
	}
}