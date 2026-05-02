package domain

// Gateway 网关实体
type Gateway struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Status      string                 `json:"status"`
	URL         string                 `json:"url"`
	Config      map[string]interface{} `json:"config"`
	DefaultPort int                    `json:"default_port"`
	CreatedAt   int64                  `json:"created_at"`
	UpdatedAt   int64                  `json:"updated_at"`
	StartedAt   int64                  `json:"started_at"`
}

// GatewayRepository 网关存储接口
type GatewayRepository interface {
	Create(gateway *Gateway) error
	Update(gateway *Gateway) error
	Delete(id string) error
	Get(id string) (*Gateway, error)
	List() ([]*Gateway, error)
}

// GatewayService 网关服务接口
type GatewayService interface {
	CreateGateway(gateway *Gateway) error
	UpdateGateway(gateway *Gateway) error
	DeleteGateway(id string) error
	GetGateway(id string) (*Gateway, error)
	ListGateways() ([]*Gateway, error)
	StartGateway(id string) error
	StopGateway(id string) error
	RestartGateway(id string) error
}
