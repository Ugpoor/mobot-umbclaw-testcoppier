package task

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// HeartbeatStatus 心跳状态
type HeartbeatStatus string

const (
	HeartbeatStatusHealthy   HeartbeatStatus = "healthy"
	HeartbeatStatusDegraded  HeartbeatStatus = "degraded"
	HeartbeatStatusUnhealthy HeartbeatStatus = "unhealthy"
)

// HeartbeatResult 心跳结果
type HeartbeatResult struct {
	Status      HeartbeatStatus `json:"status"`
	Message     string          `json:"message"`
	Timestamp   time.Time       `json:"timestamp"`
	Duration    time.Duration   `json:"duration"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// HeartbeatCheckFunc 心跳检查函数
type HeartbeatCheckFunc func(ctx context.Context) (*HeartbeatResult, error)

// Heartbeat 心跳结构
type Heartbeat struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	Interval  time.Duration    `json:"interval"`
	Timeout   time.Duration    `json:"timeout"`
	Check     HeartbeatCheckFunc `json:"check"`
	Status    HeartbeatStatus  `json:"status"`
	LastCheck time.Time        `json:"last_check"`
	LastResult *HeartbeatResult `json:"last_result"`
	Enabled   bool             `json:"enabled"`
	Metadata  map[string]interface{} `json:"metadata"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

// HeartbeatManager 心跳管理器
type HeartbeatManager struct {
	heartbeats map[string]*Heartbeat
	scheduler  *Scheduler
	mu         sync.RWMutex
	logger     Logger
}

// NewHeartbeatManager 创建心跳管理器实例
func NewHeartbeatManager(scheduler *Scheduler, logger Logger) *HeartbeatManager {
	return &HeartbeatManager{
		heartbeats: make(map[string]*Heartbeat),
		scheduler:  scheduler,
		logger:     logger,
	}
}

// RegisterHeartbeat 注册心跳
func (hm *HeartbeatManager) RegisterHeartbeat(heartbeat *Heartbeat) error {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	if heartbeat.ID == "" {
		return fmt.Errorf("heartbeat ID is required")
	}

	if heartbeat.Name == "" {
		return fmt.Errorf("heartbeat name is required")
	}

	if heartbeat.Check == nil {
		return fmt.Errorf("heartbeat check function is required")
	}

	// 设置默认值
	if heartbeat.Interval <= 0 {
		heartbeat.Interval = 30 * time.Second
	}

	if heartbeat.Timeout <= 0 {
		heartbeat.Timeout = 10 * time.Second
	}

	if heartbeat.Status == "" {
		heartbeat.Status = HeartbeatStatusHealthy
	}

	if heartbeat.Enabled == false {
		heartbeat.Enabled = true
	}

	if heartbeat.CreatedAt.IsZero() {
		heartbeat.CreatedAt = time.Now()
	}

	if heartbeat.UpdatedAt.IsZero() {
		heartbeat.UpdatedAt = time.Now()
	}

	// 注册到调度器
	task := &Task{
		ID:        fmt.Sprintf("heartbeat-%s", heartbeat.ID),
		Name:      fmt.Sprintf("Heartbeat: %s", heartbeat.Name),
		Type:      TaskTypeHeartbeat,
		Status:    TaskStatusPending,
		Interval:  heartbeat.Interval,
		Metadata:  heartbeat.Metadata,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := hm.scheduler.RegisterTask(task); err != nil {
		return fmt.Errorf("failed to register heartbeat task: %w", err)
	}

	hm.heartbeats[heartbeat.ID] = heartbeat
	hm.logger.Info("Heartbeat registered: %s (interval: %v)", heartbeat.Name, heartbeat.Interval)

	return nil
}

// UnregisterHeartbeat 注销心跳
func (hm *HeartbeatManager) UnregisterHeartbeat(heartbeatID string) error {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	heartbeat, exists := hm.heartbeats[heartbeatID]
	if !exists {
		return fmt.Errorf("heartbeat not found: %s", heartbeatID)
	}

	// 从调度器注销
	taskID := fmt.Sprintf("heartbeat-%s", heartbeatID)
	if err := hm.scheduler.UnregisterTask(taskID); err != nil {
		hm.logger.Error("Failed to unregister heartbeat task: %v", err)
	}

	delete(hm.heartbeats, heartbeatID)
	hm.logger.Info("Heartbeat unregistered: %s", heartbeat.Name)

	return nil
}

// GetHeartbeat 获取心跳
func (hm *HeartbeatManager) GetHeartbeat(heartbeatID string) (*Heartbeat, error) {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	heartbeat, exists := hm.heartbeats[heartbeatID]
	if !exists {
		return nil, fmt.Errorf("heartbeat not found: %s", heartbeatID)
	}

	return heartbeat, nil
}

// ListHeartbeats 列出所有心跳
func (hm *HeartbeatManager) ListHeartbeats() []*Heartbeat {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	heartbeats := make([]*Heartbeat, 0, len(hm.heartbeats))
	for _, heartbeat := range hm.heartbeats {
		heartbeats = append(heartbeats, heartbeat)
	}

	return heartbeats
}

// ListHeartbeatsByStatus 按状态列出心跳
func (hm *HeartbeatManager) ListHeartbeatsByStatus(status HeartbeatStatus) []*Heartbeat {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	var heartbeats []*Heartbeat
	for _, heartbeat := range hm.heartbeats {
		if heartbeat.Status == status {
			heartbeats = append(heartbeats, heartbeat)
		}
	}

	return heartbeats
}

// EnableHeartbeat 启用心跳
func (hm *HeartbeatManager) EnableHeartbeat(heartbeatID string) error {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	heartbeat, exists := hm.heartbeats[heartbeatID]
	if !exists {
		return fmt.Errorf("heartbeat not found: %s", heartbeatID)
	}

	heartbeat.Enabled = true
	heartbeat.UpdatedAt = time.Now()

	// 重新注册到调度器
	taskID := fmt.Sprintf("heartbeat-%s", heartbeatID)
	task := &Task{
		ID:        taskID,
		Name:      fmt.Sprintf("Heartbeat: %s", heartbeat.Name),
		Type:      TaskTypeHeartbeat,
		Status:    TaskStatusPending,
		Interval:  heartbeat.Interval,
		Metadata:  heartbeat.Metadata,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := hm.scheduler.RegisterTask(task); err != nil {
		return fmt.Errorf("failed to register heartbeat task: %w", err)
	}

	hm.logger.Info("Heartbeat enabled: %s", heartbeat.Name)
	return nil
}

// DisableHeartbeat 禁用心跳
func (hm *HeartbeatManager) DisableHeartbeat(heartbeatID string) error {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	heartbeat, exists := hm.heartbeats[heartbeatID]
	if !exists {
		return fmt.Errorf("heartbeat not found: %s", heartbeatID)
	}

	heartbeat.Enabled = false
	heartbeat.UpdatedAt = time.Now()

	// 从调度器注销
	taskID := fmt.Sprintf("heartbeat-%s", heartbeatID)
	if err := hm.scheduler.UnregisterTask(taskID); err != nil {
		hm.logger.Error("Failed to unregister heartbeat task: %v", err)
	}

	hm.logger.Info("Heartbeat disabled: %s", heartbeat.Name)
	return nil
}

// UpdateHeartbeat 更新心跳
func (hm *HeartbeatManager) UpdateHeartbeat(heartbeat *Heartbeat) error {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	existing, exists := hm.heartbeats[heartbeat.ID]
	if !exists {
		return fmt.Errorf("heartbeat not found: %s", heartbeat.ID)
	}

	heartbeat.CreatedAt = existing.CreatedAt
	heartbeat.UpdatedAt = time.Now()

	// 更新调度器任务
	taskID := fmt.Sprintf("heartbeat-%s", heartbeat.ID)
	task := &Task{
		ID:        taskID,
		Name:      fmt.Sprintf("Heartbeat: %s", heartbeat.Name),
		Type:      TaskTypeHeartbeat,
		Status:    TaskStatusPending,
		Interval:  heartbeat.Interval,
		Metadata:  heartbeat.Metadata,
		CreatedAt: existing.CreatedAt,
		UpdatedAt: time.Now(),
	}

	if err := hm.scheduler.UpdateTask(task); err != nil {
		return fmt.Errorf("failed to update heartbeat task: %w", err)
	}

	hm.heartbeats[heartbeat.ID] = heartbeat
	hm.logger.Info("Heartbeat updated: %s", heartbeat.Name)

	return nil
}

// RunHeartbeat 运行心跳检查
func (hm *HeartbeatManager) RunHeartbeat(heartbeatID string) (*HeartbeatResult, error) {
	hm.mu.RLock()
	heartbeat, exists := hm.heartbeats[heartbeatID]
	hm.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("heartbeat not found: %s", heartbeatID)
	}

	if !heartbeat.Enabled {
		return nil, fmt.Errorf("heartbeat is disabled: %s", heartbeatID)
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), heartbeat.Timeout)
	defer cancel()

	result, err := heartbeat.Check(ctx)
	if err != nil {
		result = &HeartbeatResult{
			Status:    HeartbeatStatusUnhealthy,
			Message:   fmt.Sprintf("Check failed: %v", err),
			Timestamp: time.Now(),
			Duration:  time.Since(start),
			Metadata:  make(map[string]interface{}),
		}
	}

	// 更新心跳状态
	hm.mu.Lock()
	heartbeat.Status = result.Status
	heartbeat.LastCheck = time.Now()
	heartbeat.LastResult = result
	heartbeat.UpdatedAt = time.Now()
	hm.mu.Unlock()

	hm.logger.Info("Heartbeat check completed: %s (status: %s, duration: %v)", 
		heartbeat.Name, result.Status, result.Duration)

	return result, nil
}

// GetHeartbeatStats 获取心跳统计信息
func (hm *HeartbeatManager) GetHeartbeatStats() map[string]interface{} {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	stats := make(map[string]interface{})
	statusCounts := make(map[string]int)
	total := 0
	enabled := 0

	for _, heartbeat := range hm.heartbeats {
		total++
		if heartbeat.Enabled {
			enabled++
		}
		statusCounts[string(heartbeat.Status)]++
	}

	stats["total"] = total
	stats["enabled"] = enabled
	stats["status"] = statusCounts

	return stats
}

// GetOverallStatus 获取整体状态
func (hm *HeartbeatManager) GetOverallStatus() HeartbeatStatus {
	hm.mu.RLock()
	defer hm.mu.RUnlock()

	if len(hm.heartbeats) == 0 {
		return HeartbeatStatusHealthy
	}

	hasUnhealthy := false
	hasDegraded := false

	for _, heartbeat := range hm.heartbeats {
		if heartbeat.Enabled {
			switch heartbeat.Status {
			case HeartbeatStatusUnhealthy:
				hasUnhealthy = true
			case HeartbeatStatusDegraded:
				hasDegraded = true
			}
		}
	}

	if hasUnhealthy {
		return HeartbeatStatusUnhealthy
	}

	if hasDegraded {
		return HeartbeatStatusDegraded
	}

	return HeartbeatStatusHealthy
}

// Start 启动心跳管理器
func (hm *HeartbeatManager) Start() error {
	// 注册心跳任务处理器
	hm.scheduler.RegisterHandler(TaskTypeHeartbeat, func(ctx context.Context, task *Task) error {
		// 从任务 ID 提取心跳 ID
		heartbeatID := task.ID[len("heartbeat-"):]
		_, err := hm.RunHeartbeat(heartbeatID)
		return err
	})

	hm.logger.Info("Heartbeat manager started")
	return nil
}

// Stop 停止心跳管理器
func (hm *HeartbeatManager) Stop() error {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	// 注销所有心跳任务
	for id := range hm.heartbeats {
		taskID := fmt.Sprintf("heartbeat-%s", id)
		if err := hm.scheduler.UnregisterTask(taskID); err != nil {
			hm.logger.Error("Failed to unregister heartbeat task: %v", err)
		}
	}

	hm.logger.Info("Heartbeat manager stopped")
	return nil
}
