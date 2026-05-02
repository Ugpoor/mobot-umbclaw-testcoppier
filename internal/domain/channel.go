package domain

// Channel 渠道实体
type Channel struct {
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	Type          string                 `json:"type"`
	Status        string                 `json:"status"`
	Config        map[string]interface{} `json:"config"`
	CreatedAt     int64                  `json:"created_at"`
	UpdatedAt     int64                  `json:"updated_at"`
	StartedAt     int64                  `json:"started_at"`
	MessageCount  int64                  `json:"message_count"`
}

// ChannelRepository 渠道存储接口
type ChannelRepository interface {
	Create(channel *Channel) error
	Update(channel *Channel) error
	Delete(id string) error
	Get(id string) (*Channel, error)
	List() ([]*Channel, error)
}

// ChannelService 渠道服务接口
type ChannelService interface {
	CreateChannel(channel *Channel) error
	UpdateChannel(channel *Channel) error
	DeleteChannel(id string) error
	GetChannel(id string) (*Channel, error)
	ListChannels() ([]*Channel, error)
	SendMessage(channelID string, message map[string]interface{}) error
	ReceiveMessage(channelID string, message map[string]interface{}) error
}
