package discovery

import (
	"fmt"
	"sync"
	"time"
)

// ServiceType 服务类型
type ServiceType string

const (
	ServiceTypeAPI      ServiceType = "api"
	ServiceTypeAgent    ServiceType = "agent"
	ServiceTypePlugin   ServiceType = "plugin"
	ServiceTypeMCP      ServiceType = "mcp"
	ServiceTypeChannel  ServiceType = "channel"
	ServiceTypeTool     ServiceType = "tool"
	ServiceTypeWeb      ServiceType = "web"
)

// ServiceStatus 服务状态
type ServiceStatus string

const (
	ServiceStatusOnline   ServiceStatus = "online"
	ServiceStatusOffline  ServiceStatus = "offline"
	ServiceStatusStarting ServiceStatus = "starting"
	ServiceStatusStopping ServiceStatus = "stopping"
	ServiceStatusError    ServiceStatus = "error"
)

// Service 服务结构
type Service struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Type        ServiceType    `json:"type"`
	Address     string         `json:"address"`
	Port        int            `json:"port"`
	Status      ServiceStatus  `json:"status"`
	Version     string         `json:"version"`
	Healthy     bool           `json:"healthy"`
	Metadata    map[string]interface{} `json:"metadata"`
	LastSeen    time.Time      `json:"last_seen"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// ServiceFilter 服务过滤条件
type ServiceFilter struct {
	Type     ServiceType   `json:"type"`
	Status   ServiceStatus `json:"status"`
	Healthy  *bool         `json:"healthy"`
	Version  string        `json:"version"`
	Metadata map[string]interface{} `json:"metadata"`
}

// ServiceEvent 服务事件
type ServiceEvent struct {
	Event   string    `json:"event"`
	Service *Service  `json:"service"`
	Time    time.Time `json:"time"`
}

// EventListener 事件监听器
 type EventListener func(event ServiceEvent)

// Registry 服务注册中心
type Registry struct {
	services  map[string]*Service
	listeners []EventListener
	mu        sync.RWMutex
	logger    Logger
}

// Logger 日志接口
type Logger interface {
	Info(format string, args ...interface{})
	Error(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Debug(format string, args ...interface{})
}

// NewRegistry 创建服务注册中心实例
func NewRegistry(logger Logger) *Registry {
	return &Registry{
		services:  make(map[string]*Service),
		listeners: make([]EventListener, 0),
		logger:    logger,
	}
}

// RegisterEventListener 注册事件监听器
func (r *Registry) RegisterEventListener(listener EventListener) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.listeners = append(r.listeners, listener)
	r.logger.Info("Event listener registered")
}

// Register 注册服务
func (r *Registry) Register(service *Service) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if service.ID == "" {
		return fmt.Errorf("service ID is required")
	}

	if service.Name == "" {
		return fmt.Errorf("service name is required")
	}

	if service.Type == "" {
		return fmt.Errorf("service type is required")
	}

	if service.Address == "" {
		return fmt.Errorf("service address is required")
	}

	// 设置默认值
	if service.Status == "" {
		service.Status = ServiceStatusStarting
	}

	if service.CreatedAt.IsZero() {
		service.CreatedAt = time.Now()
	}

	service.UpdatedAt = time.Now()
	service.LastSeen = time.Now()

	// 检查是否已存在
	if existing, exists := r.services[service.ID]; exists {
		// 更新现有服务
		service.CreatedAt = existing.CreatedAt
		r.services[service.ID] = service
		r.logger.Info("Service updated: %s (type: %s, address: %s:%d)", 
			service.Name, service.Type, service.Address, service.Port)
	} else {
		// 添加新服务
		r.services[service.ID] = service
		r.logger.Info("Service registered: %s (type: %s, address: %s:%d)", 
			service.Name, service.Type, service.Address, service.Port)
	}

	return nil
}

// Unregister 注销服务
func (r *Registry) Unregister(serviceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, exists := r.services[serviceID]
	if !exists {
		return fmt.Errorf("service not found: %s", serviceID)
	}

	delete(r.services, serviceID)
	r.logger.Info("Service unregistered: %s (type: %s)", service.Name, service.Type)

	return nil
}

// GetService 获取服务
func (r *Registry) GetService(serviceID string) (*Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	service, exists := r.services[serviceID]
	if !exists {
		return nil, fmt.Errorf("service not found: %s", serviceID)
	}

	return service, nil
}

// ListServices 列出所有服务
func (r *Registry) ListServices() []*Service {
	r.mu.RLock()
	defer r.mu.RUnlock()

	services := make([]*Service, 0, len(r.services))
	for _, service := range r.services {
		services = append(services, service)
	}

	return services
}

// ListServicesByType 按类型列出服务
func (r *Registry) ListServicesByType(serviceType ServiceType) []*Service {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var services []*Service
	for _, service := range r.services {
		if service.Type == serviceType {
			services = append(services, service)
		}
	}

	return services
}

// ListServicesByStatus 按状态列出服务
func (r *Registry) ListServicesByStatus(status ServiceStatus) []*Service {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var services []*Service
	for _, service := range r.services {
		if service.Status == status {
			services = append(services, service)
		}
	}

	return services
}

// ListHealthyServices 列出健康的服务
func (r *Registry) ListHealthyServices() []*Service {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var services []*Service
	for _, service := range r.services {
		if service.Healthy {
			services = append(services, service)
		}
	}

	return services
}

// FilterServices 按条件过滤服务
func (r *Registry) FilterServices(filter ServiceFilter) []*Service {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var services []*Service
	for _, service := range r.services {
		if filter.Type != "" && service.Type != filter.Type {
			continue
		}

		if filter.Status != "" && service.Status != filter.Status {
			continue
		}

		if filter.Healthy != nil && service.Healthy != *filter.Healthy {
			continue
		}

		if filter.Version != "" && service.Version != filter.Version {
			continue
		}

		if len(filter.Metadata) > 0 {
			match := true
			for key, value := range filter.Metadata {
				if service.Metadata == nil || service.Metadata[key] != value {
					match = false
					break
				}
			}
			if !match {
				continue
			}
		}

		services = append(services, service)
	}

	return services
}

// UpdateServiceStatus 更新服务状态
func (r *Registry) UpdateServiceStatus(serviceID string, status ServiceStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, exists := r.services[serviceID]
	if !exists {
		return fmt.Errorf("service not found: %s", serviceID)
	}

	service.Status = status
	service.UpdatedAt = time.Now()
	service.LastSeen = time.Now()

	r.logger.Info("Service status updated: %s (status: %s)", service.Name, status)

	return nil
}

// UpdateServiceHealth 更新服务健康状态
func (r *Registry) UpdateServiceHealth(serviceID string, healthy bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, exists := r.services[serviceID]
	if !exists {
		return fmt.Errorf("service not found: %s", serviceID)
	}

	service.Healthy = healthy
	service.UpdatedAt = time.Now()
	service.LastSeen = time.Now()

	status := "healthy"
	if !healthy {
		status = "unhealthy"
	}
	r.logger.Info("Service health updated: %s (status: %s)", service.Name, status)

	return nil
}

// UpdateServiceMetadata 更新服务元数据
func (r *Registry) UpdateServiceMetadata(serviceID string, metadata map[string]interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, exists := r.services[serviceID]
	if !exists {
		return fmt.Errorf("service not found: %s", serviceID)
	}

	if service.Metadata == nil {
		service.Metadata = make(map[string]interface{})
	}

	for key, value := range metadata {
		service.Metadata[key] = value
	}

	service.UpdatedAt = time.Now()
	service.LastSeen = time.Now()

	r.logger.Info("Service metadata updated: %s", service.Name)

	return nil
}

// RefreshService 刷新服务
func (r *Registry) RefreshService(serviceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	service, exists := r.services[serviceID]
	if !exists {
		return fmt.Errorf("service not found: %s", serviceID)
	}

	service.LastSeen = time.Now()
	service.UpdatedAt = time.Now()

	return nil
}

// GetServiceStats 获取服务统计信息
func (r *Registry) GetServiceStats() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stats := make(map[string]interface{})
	typeCounts := make(map[string]int)
	statusCounts := make(map[string]int)
	healthyCount := 0
	totalCount := 0

	for _, service := range r.services {
		totalCount++
		typeCounts[string(service.Type)]++
		statusCounts[string(service.Status)]++
		if service.Healthy {
			healthyCount++
		}
	}

	stats["total"] = totalCount
	stats["healthy"] = healthyCount
	stats["types"] = typeCounts
	stats["status"] = statusCounts

	return stats
}

// CleanupStaleServices 清理过期服务
func (r *Registry) CleanupStaleServices(maxAge time.Duration) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	staleCount := 0

	for id, service := range r.services {
		if now.Sub(service.LastSeen) > maxAge {
			r.logger.Info("Cleaning up stale service: %s (last seen: %v)", 
				service.Name, service.LastSeen)
			delete(r.services, id)
			staleCount++
		}
	}

	if staleCount > 0 {
		r.logger.Info("Cleaned up %d stale services", staleCount)
	}

	return staleCount
}

// GetServiceByAddress 通过地址获取服务
func (r *Registry) GetServiceByAddress(address string, port int) (*Service, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, service := range r.services {
		if service.Address == address && service.Port == port {
			return service, nil
		}
	}

	return nil, fmt.Errorf("service not found for address: %s:%d", address, port)
}

// GetServicesByMetadata 通过元数据获取服务
func (r *Registry) GetServicesByMetadata(key string, value interface{}) []*Service {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var services []*Service
	for _, service := range r.services {
		if service.Metadata != nil && service.Metadata[key] == value {
			services = append(services, service)
		}
	}

	return services
}

// BroadcastServiceEvent 广播服务事件
func (r *Registry) BroadcastServiceEvent(event string, service *Service) {
	r.logger.Info("Service event: %s for %s (type: %s, status: %s)", 
		event, service.Name, service.Type, service.Status)

	// 创建事件对象
	serviceEvent := ServiceEvent{
		Event:   event,
		Service: service,
		Time:    time.Now(),
	}

	// 广播事件给所有监听器
	r.mu.RLock()
	listeners := make([]EventListener, len(r.listeners))
	copy(listeners, r.listeners)
	r.mu.RUnlock()

	for _, listener := range listeners {
		go listener(serviceEvent)
	}
}
