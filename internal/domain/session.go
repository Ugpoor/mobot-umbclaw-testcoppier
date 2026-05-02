package domain

// Session 会话模型
type Session struct {
	ID            string                 `json:"id"`
	SessionKey    string                 `json:"session_key"`
	AgentID       string                 `json:"agent_id"`
	ChannelID     string                 `json:"channel_id"`
	ChannelType   string                 `json:"channel_type"`
	UserID        string                 `json:"user_id"`
	UserName      string                 `json:"user_name"`
	Title         string                 `json:"title"`
	Status        string                 `json:"status"` // active, inactive, closed
	StartedAt     int64                  `json:"started_at"`
	EndedAt       int64                  `json:"ended_at"`
	LastMessageAt int64                  `json:"last_message_at"`
	MessageCount  int                    `json:"message_count"`
	Messages      []SessionMessage       `json:"messages"`
	Config        map[string]interface{} `json:"config"`
	Metadata      map[string]interface{} `json:"metadata"`
	CreatedAt     int64                  `json:"created_at"`
	UpdatedAt     int64                  `json:"updated_at"`
}

// SessionMessage 会话消息
type SessionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Time    int64  `json:"time"`
}

// SessionRepository 会话仓库接口
type SessionRepository interface {
	Create(session *Session) error
	Update(session *Session) error
	Delete(id string) error
	Get(id string) (*Session, error)
	GetBySessionKey(sessionKey string) (*Session, error)
	List() ([]*Session, error)
	ListByAgentID(agentID string) ([]*Session, error)
	ListByChannelID(channelID string) ([]*Session, error)
	ListByUserID(userID string) ([]*Session, error)
	Count() (int, error)
	CleanupInactive(days int) error
}
