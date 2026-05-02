package health

import (
	"context"
	"testing"
	"time"
)

// mockLogger 是一个模拟的日志接口实现
type mockLogger struct{}

func (m *mockLogger) Info(format string, args ...interface{}) {}
func (m *mockLogger) Error(format string, args ...interface{}) {}
func (m *mockLogger) Warn(format string, args ...interface{}) {}
func (m *mockLogger) Debug(format string, args ...interface{}) {}

func TestCheckManager_RegisterCheck(t *testing.T) {
	logger := &mockLogger{}
	checkManager := NewCheckManager(logger)

	// 注册健康检查
	check := &HealthCheck{
		ID:   "test-check-1",
		Name: "Test Check",
		Type: HealthCheckTypeSystem,
		Check: func(ctx context.Context) (*HealthCheckResult, error) {
			return &HealthCheckResult{
				Type:      HealthCheckTypeSystem,
				Name:      "Test Check",
				Status:    HealthStatusHealthy,
				Message:   "Healthy",
				Duration:  10 * time.Millisecond,
				Timestamp: time.Now(),
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册检查
	err := checkManager.RegisterCheck(check)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 验证检查已注册
	checks := checkManager.ListChecks()
	if len(checks) != 1 {
		t.Errorf("Expected 1 check, got %d", len(checks))
	}

	if checks[0].ID != "test-check-1" {
		t.Errorf("Expected check ID 'test-check-1', got %s", checks[0].ID)
	}

	if checks[0].Type != HealthCheckTypeSystem {
		t.Errorf("Expected check type 'system', got %s", checks[0].Type)
	}
}

func TestCheckManager_UnregisterCheck(t *testing.T) {
	logger := &mockLogger{}
	checkManager := NewCheckManager(logger)

	// 注册健康检查
	check := &HealthCheck{
		ID:   "test-check-1",
		Name: "Test Check",
		Type: HealthCheckTypeSystem,
		Check: func(ctx context.Context) (*HealthCheckResult, error) {
			return &HealthCheckResult{
				Type:      HealthCheckTypeSystem,
				Name:      "Test Check",
				Status:    HealthStatusHealthy,
				Message:   "Healthy",
				Duration:  10 * time.Millisecond,
				Timestamp: time.Now(),
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册检查
	err := checkManager.RegisterCheck(check)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 注销检查
	err = checkManager.UnregisterCheck("test-check-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 验证检查已注销
	checks := checkManager.ListChecks()
	if len(checks) != 0 {
		t.Errorf("Expected 0 checks, got %d", len(checks))
	}
}

func TestCheckManager_RunCheck(t *testing.T) {
	logger := &mockLogger{}
	checkManager := NewCheckManager(logger)

	// 注册健康检查
	check := &HealthCheck{
		ID:   "test-check-1",
		Name: "Test Check",
		Type: HealthCheckTypeSystem,
		Check: func(ctx context.Context) (*HealthCheckResult, error) {
			return &HealthCheckResult{
				Type:      HealthCheckTypeSystem,
				Name:      "Test Check",
				Status:    HealthStatusHealthy,
				Message:   "Healthy",
				Duration:  10 * time.Millisecond,
				Timestamp: time.Now(),
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册检查
	err := checkManager.RegisterCheck(check)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 运行检查
	result, err := checkManager.RunCheck("test-check-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if result.Status != HealthStatusHealthy {
		t.Errorf("Expected status 'healthy', got %s", result.Status)
	}

	if result.Message != "Healthy" {
		t.Errorf("Expected message 'Healthy', got %s", result.Message)
	}
}

func TestCheckManager_RunAllChecks(t *testing.T) {
	logger := &mockLogger{}
	checkManager := NewCheckManager(logger)

	// 注册健康检查
	check1 := &HealthCheck{
		ID:   "test-check-1",
		Name: "Test Check 1",
		Type: HealthCheckTypeSystem,
		Check: func(ctx context.Context) (*HealthCheckResult, error) {
			return &HealthCheckResult{
				Type:      HealthCheckTypeSystem,
				Name:      "Test Check 1",
				Status:    HealthStatusHealthy,
				Message:   "Healthy",
				Duration:  10 * time.Millisecond,
				Timestamp: time.Now(),
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	check2 := &HealthCheck{
		ID:   "test-check-2",
		Name: "Test Check 2",
		Type: HealthCheckTypeService,
		Check: func(ctx context.Context) (*HealthCheckResult, error) {
			return &HealthCheckResult{
				Type:      HealthCheckTypeService,
				Name:      "Test Check 2",
				Status:    HealthStatusHealthy,
				Message:   "Healthy",
				Duration:  10 * time.Millisecond,
				Timestamp: time.Now(),
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册检查
	err := checkManager.RegisterCheck(check1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	err = checkManager.RegisterCheck(check2)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 运行所有检查
	results := checkManager.RunAllChecks()
	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	if _, ok := results["test-check-1"]; !ok {
		t.Error("Expected result for test-check-1")
	}

	if _, ok := results["test-check-2"]; !ok {
		t.Error("Expected result for test-check-2")
	}
}

func TestCheckManager_GetOverallHealth(t *testing.T) {
	logger := &mockLogger{}
	checkManager := NewCheckManager(logger)

	// 注册健康检查
	check1 := &HealthCheck{
		ID:   "test-check-1",
		Name: "Healthy Check",
		Type: HealthCheckTypeSystem,
		Check: func(ctx context.Context) (*HealthCheckResult, error) {
			return &HealthCheckResult{
				Type:      HealthCheckTypeSystem,
				Name:      "Healthy Check",
				Status:    HealthStatusHealthy,
				Message:   "Healthy",
				Duration:  10 * time.Millisecond,
				Timestamp: time.Now(),
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	check2 := &HealthCheck{
		ID:   "test-check-2",
		Name: "Unhealthy Check",
		Type: HealthCheckTypeService,
		Check: func(ctx context.Context) (*HealthCheckResult, error) {
			return &HealthCheckResult{
				Type:      HealthCheckTypeService,
				Name:      "Unhealthy Check",
				Status:    HealthStatusUnhealthy,
				Message:   "Unhealthy",
				Duration:  10 * time.Millisecond,
				Timestamp: time.Now(),
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册检查
	err := checkManager.RegisterCheck(check1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	err = checkManager.RegisterCheck(check2)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 运行检查
	_, err = checkManager.RunCheck("test-check-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	_, err = checkManager.RunCheck("test-check-2")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 获取整体健康状态
	status := checkManager.GetOverallHealth()
	if status != HealthStatusUnhealthy {
		t.Errorf("Expected status 'unhealthy', got %s", status)
	}
}

func TestCheckManager_EnableDisable(t *testing.T) {
	logger := &mockLogger{}
	checkManager := NewCheckManager(logger)

	// 注册健康检查
	check := &HealthCheck{
		ID:   "test-check-1",
		Name: "Test Check",
		Type: HealthCheckTypeSystem,
		Check: func(ctx context.Context) (*HealthCheckResult, error) {
			return &HealthCheckResult{
				Type:      HealthCheckTypeSystem,
				Name:      "Test Check",
				Status:    HealthStatusHealthy,
				Message:   "Healthy",
				Duration:  10 * time.Millisecond,
				Timestamp: time.Now(),
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册检查
	err := checkManager.RegisterCheck(check)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 禁用检查
	err = checkManager.DisableCheck("test-check-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 启用检查
	err = checkManager.EnableCheck("test-check-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}
