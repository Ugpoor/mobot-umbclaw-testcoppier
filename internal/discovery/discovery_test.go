package discovery

import (
	"testing"
	"time"
)

// mockLogger 是一个模拟的日志接口实现
type mockLogger struct{}

func (m *mockLogger) Info(format string, args ...interface{}) {}
func (m *mockLogger) Error(format string, args ...interface{}) {}
func (m *mockLogger) Warn(format string, args ...interface{}) {}
func (m *mockLogger) Debug(format string, args ...interface{}) {}

func TestRegistry_Register(t *testing.T) {
	logger := &mockLogger{}
	registry := NewRegistry(logger)

	// 创建服务
	service := &Service{
		ID:      "test-service-1",
		Name:    "Test Service",
		Type:    ServiceTypeAPI,
		Address: "localhost",
		Port:    8080,
	}

	// 注册服务
	err := registry.Register(service)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 验证服务已注册
	services := registry.ListServices()
	if len(services) != 1 {
		t.Errorf("Expected 1 service, got %d", len(services))
	}

	if services[0].ID != "test-service-1" {
		t.Errorf("Expected service ID 'test-service-1', got %s", services[0].ID)
	}

	if services[0].Type != ServiceTypeAPI {
		t.Errorf("Expected service type 'api', got %s", services[0].Type)
	}
}

func TestRegistry_Unregister(t *testing.T) {
	logger := &mockLogger{}
	registry := NewRegistry(logger)

	// 创建服务
	service := &Service{
		ID:      "test-service-1",
		Name:    "Test Service",
		Type:    ServiceTypeAPI,
		Address: "localhost",
		Port:    8080,
	}

	// 注册服务
	err := registry.Register(service)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 注销服务
	err = registry.Unregister("test-service-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 验证服务已注销
	services := registry.ListServices()
	if len(services) != 0 {
		t.Errorf("Expected 0 services, got %d", len(services))
	}
}

func TestRegistry_ListServicesByType(t *testing.T) {
	logger := &mockLogger{}
	registry := NewRegistry(logger)

	// 创建服务
	service1 := &Service{
		ID:      "test-service-1",
		Name:    "Test Service 1",
		Type:    ServiceTypeAPI,
		Address: "localhost",
		Port:    8080,
	}
	service2 := &Service{
		ID:      "test-service-2",
		Name:    "Test Service 2",
		Type:    ServiceTypeAgent,
		Address: "localhost",
		Port:    8081,
	}

	// 注册服务
	err := registry.Register(service1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	err = registry.Register(service2)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 按类型列出服务
	apiServices := registry.ListServicesByType(ServiceTypeAPI)
	if len(apiServices) != 1 {
		t.Errorf("Expected 1 API service, got %d", len(apiServices))
	}

	agentServices := registry.ListServicesByType(ServiceTypeAgent)
	if len(agentServices) != 1 {
		t.Errorf("Expected 1 Agent service, got %d", len(agentServices))
	}
}

func TestRegistry_UpdateServiceStatus(t *testing.T) {
	logger := &mockLogger{}
	registry := NewRegistry(logger)

	// 创建服务
	service := &Service{
		ID:      "test-service-1",
		Name:    "Test Service",
		Type:    ServiceTypeAPI,
		Address: "localhost",
		Port:    8080,
	}

	// 注册服务
	err := registry.Register(service)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 更新服务状态
	err = registry.UpdateServiceStatus("test-service-1", ServiceStatusOnline)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 获取服务并验证状态
	updatedService, err := registry.GetService("test-service-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if updatedService.Status != ServiceStatusOnline {
		t.Errorf("Expected status 'online', got %s", updatedService.Status)
	}
}

func TestRegistry_UpdateServiceHealth(t *testing.T) {
	logger := &mockLogger{}
	registry := NewRegistry(logger)

	// 创建服务
	service := &Service{
		ID:      "test-service-1",
		Name:    "Test Service",
		Type:    ServiceTypeAPI,
		Address: "localhost",
		Port:    8080,
	}

	// 注册服务
	err := registry.Register(service)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 更新服务健康状态
	err = registry.UpdateServiceHealth("test-service-1", true)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 获取服务并验证健康状态
	updatedService, err := registry.GetService("test-service-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !updatedService.Healthy {
		t.Error("Expected service to be healthy")
	}
}

func TestRegistry_CleanupStaleServices(t *testing.T) {
	logger := &mockLogger{}
	registry := NewRegistry(logger)

	// 创建服务
	service := &Service{
		ID:      "test-service-1",
		Name:    "Test Service",
		Type:    ServiceTypeAPI,
		Address: "localhost",
		Port:    8080,
	}

	// 注册服务
	err := registry.Register(service)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 等待一段时间，使服务变为过期
	time.Sleep(100 * time.Millisecond)

	// 清理过期服务
	staleCount := registry.CleanupStaleServices(50 * time.Millisecond)
	if staleCount != 1 {
		t.Errorf("Expected 1 stale service, got %d", staleCount)
	}

	// 验证服务已清理
	services := registry.ListServices()
	if len(services) != 0 {
		t.Errorf("Expected 0 services, got %d", len(services))
	}
}
