package task

import (
	"context"
	"testing"
	"time"
)

func TestHeartbeatManager_RegisterHeartbeat(t *testing.T) {
	logger := &mockLogger{}
	scheduler := NewScheduler(logger)
	heartbeatManager := NewHeartbeatManager(scheduler, logger)

	// 注册心跳
	heartbeat := &Heartbeat{
		ID:   "test-heartbeat-1",
		Name: "Test Heartbeat",
		Check: func(ctx context.Context) (*HeartbeatResult, error) {
			return &HeartbeatResult{
				Status:    HeartbeatStatusHealthy,
				Message:   "Healthy",
				Timestamp: time.Now(),
				Duration:  10 * time.Millisecond,
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册心跳
	err := heartbeatManager.RegisterHeartbeat(heartbeat)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 验证心跳已注册
	heartbeats := heartbeatManager.ListHeartbeats()
	if len(heartbeats) != 1 {
		t.Errorf("Expected 1 heartbeat, got %d", len(heartbeats))
	}

	if heartbeats[0].ID != "test-heartbeat-1" {
		t.Errorf("Expected heartbeat ID 'test-heartbeat-1', got %s", heartbeats[0].ID)
	}
}

func TestHeartbeatManager_UnregisterHeartbeat(t *testing.T) {
	logger := &mockLogger{}
	scheduler := NewScheduler(logger)
	heartbeatManager := NewHeartbeatManager(scheduler, logger)

	// 注册心跳
	heartbeat := &Heartbeat{
		ID:   "test-heartbeat-1",
		Name: "Test Heartbeat",
		Check: func(ctx context.Context) (*HeartbeatResult, error) {
			return &HeartbeatResult{
				Status:    HeartbeatStatusHealthy,
				Message:   "Healthy",
				Timestamp: time.Now(),
				Duration:  10 * time.Millisecond,
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册心跳
	err := heartbeatManager.RegisterHeartbeat(heartbeat)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 注销心跳
	err = heartbeatManager.UnregisterHeartbeat("test-heartbeat-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 验证心跳已注销
	heartbeats := heartbeatManager.ListHeartbeats()
	if len(heartbeats) != 0 {
		t.Errorf("Expected 0 heartbeats, got %d", len(heartbeats))
	}
}

func TestHeartbeatManager_RunHeartbeat(t *testing.T) {
	logger := &mockLogger{}
	scheduler := NewScheduler(logger)
	heartbeatManager := NewHeartbeatManager(scheduler, logger)

	// 注册心跳
	heartbeat := &Heartbeat{
		ID:   "test-heartbeat-1",
		Name: "Test Heartbeat",
		Check: func(ctx context.Context) (*HeartbeatResult, error) {
			return &HeartbeatResult{
				Status:    HeartbeatStatusHealthy,
				Message:   "Healthy",
				Timestamp: time.Now(),
				Duration:  10 * time.Millisecond,
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册心跳
	err := heartbeatManager.RegisterHeartbeat(heartbeat)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 运行心跳检查
	result, err := heartbeatManager.RunHeartbeat("test-heartbeat-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if result.Status != HeartbeatStatusHealthy {
		t.Errorf("Expected status 'healthy', got %s", result.Status)
	}

	if result.Message != "Healthy" {
		t.Errorf("Expected message 'Healthy', got %s", result.Message)
	}
}

func TestHeartbeatManager_EnableDisable(t *testing.T) {
	logger := &mockLogger{}
	scheduler := NewScheduler(logger)
	heartbeatManager := NewHeartbeatManager(scheduler, logger)

	// 注册心跳
	heartbeat := &Heartbeat{
		ID:   "test-heartbeat-1",
		Name: "Test Heartbeat",
		Check: func(ctx context.Context) (*HeartbeatResult, error) {
			return &HeartbeatResult{
				Status:    HeartbeatStatusHealthy,
				Message:   "Healthy",
				Timestamp: time.Now(),
				Duration:  10 * time.Millisecond,
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册心跳
	err := heartbeatManager.RegisterHeartbeat(heartbeat)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 禁用心跳
	err = heartbeatManager.DisableHeartbeat("test-heartbeat-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 启用心跳
	err = heartbeatManager.EnableHeartbeat("test-heartbeat-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestHeartbeatManager_GetOverallStatus(t *testing.T) {
	logger := &mockLogger{}
	scheduler := NewScheduler(logger)
	heartbeatManager := NewHeartbeatManager(scheduler, logger)

	// 注册健康心跳
	heartbeat1 := &Heartbeat{
		ID:   "test-heartbeat-1",
		Name: "Healthy Heartbeat",
		Check: func(ctx context.Context) (*HeartbeatResult, error) {
			return &HeartbeatResult{
				Status:    HeartbeatStatusHealthy,
				Message:   "Healthy",
				Timestamp: time.Now(),
				Duration:  10 * time.Millisecond,
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册不健康心跳
	heartbeat2 := &Heartbeat{
		ID:   "test-heartbeat-2",
		Name: "Unhealthy Heartbeat",
		Check: func(ctx context.Context) (*HeartbeatResult, error) {
			return &HeartbeatResult{
				Status:    HeartbeatStatusUnhealthy,
				Message:   "Unhealthy",
				Timestamp: time.Now(),
				Duration:  10 * time.Millisecond,
				Metadata:  make(map[string]interface{}),
			}, nil
		},
	}

	// 注册心跳
	err := heartbeatManager.RegisterHeartbeat(heartbeat1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	err = heartbeatManager.RegisterHeartbeat(heartbeat2)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 运行心跳检查
	_, err = heartbeatManager.RunHeartbeat("test-heartbeat-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	_, err = heartbeatManager.RunHeartbeat("test-heartbeat-2")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 获取整体状态
	status := heartbeatManager.GetOverallStatus()
	if status != HeartbeatStatusUnhealthy {
		t.Errorf("Expected status 'unhealthy', got %s", status)
	}
}
