package health

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// HealthStatus 健康状态
type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusDegraded  HealthStatus = "degraded"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
)

// HealthCheckType 健康检查类型
type HealthCheckType string

const (
	HealthCheckTypeSystem  HealthCheckType = "system"
	HealthCheckTypeService HealthCheckType = "service"
	HealthCheckTypePlugin  HealthCheckType = "plugin"
	HealthCheckTypeAgent   HealthCheckType = "agent"
	HealthCheckTypeMCP     HealthCheckType = "mcp"
	HealthCheckTypeChannel HealthCheckType = "channel"
)

// HealthCheckResult 健康检查结果
type HealthCheckResult struct {
	Type        HealthCheckType `json:"type"`
	Name        string          `json:"name"`
	Status      HealthStatus    `json:"status"`
	Message     string          `json:"message"`
	Duration    time.Duration   `json:"duration"`
	Timestamp   time.Time       `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// HealthCheckFunc 健康检查函数
type HealthCheckFunc func(ctx context.Context) (*HealthCheckResult, error)

// HealthCheck 健康检查结构
type HealthCheck struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Type        HealthCheckType `json:"type"`
	Check       HealthCheckFunc `json:"check"`
	Interval    time.Duration   `json:"interval"`
	Timeout     time.Duration   `json:"timeout"`
	LastResult  *HealthCheckResult `json:"last_result"`
	LastCheck   time.Time       `json:"last_check"`
	Enabled     bool            `json:"enabled"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// CheckManager 健康检查管理器
type CheckManager struct {
	checks     map[string]*HealthCheck
	mu         sync.RWMutex
	logger     Logger
}

// Logger 日志接口
type Logger interface {
	Info(format string, args ...interface{})
	Error(format string, args ...interface{})
	Warn(format string, args ...interface{})
	Debug(format string, args ...interface{})
}

// NewCheckManager 创建健康检查管理器实例
func NewCheckManager(logger Logger) *CheckManager {
	return &CheckManager{
		checks: make(map[string]*HealthCheck),
		logger: logger,
	}
}

// RegisterCheck 注册健康检查
func (cm *CheckManager) RegisterCheck(check *HealthCheck) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if check.ID == "" {
		return fmt.Errorf("check ID is required")
	}

	if check.Name == "" {
		return fmt.Errorf("check name is required")
	}

	if check.Type == "" {
		return fmt.Errorf("check type is required")
	}

	if check.Check == nil {
		return fmt.Errorf("check function is required")
	}

	// 设置默认值
	if check.Interval <= 0 {
		check.Interval = 30 * time.Second
	}

	if check.Timeout <= 0 {
		check.Timeout = 10 * time.Second
	}

	if check.Enabled == false {
		check.Enabled = true
	}

	if check.CreatedAt.IsZero() {
		check.CreatedAt = time.Now()
	}

	check.UpdatedAt = time.Now()

	cm.checks[check.ID] = check
	cm.logger.Info("Health check registered: %s (type: %s, interval: %v)", 
		check.Name, check.Type, check.Interval)

	return nil
}

// UnregisterCheck 注销健康检查
func (cm *CheckManager) UnregisterCheck(checkID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	check, exists := cm.checks[checkID]
	if !exists {
		return fmt.Errorf("check not found: %s", checkID)
	}

	delete(cm.checks, checkID)
	cm.logger.Info("Health check unregistered: %s (type: %s)", check.Name, check.Type)

	return nil
}

// GetCheck 获取健康检查
func (cm *CheckManager) GetCheck(checkID string) (*HealthCheck, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	check, exists := cm.checks[checkID]
	if !exists {
		return nil, fmt.Errorf("check not found: %s", checkID)
	}

	return check, nil
}

// ListChecks 列出所有健康检查
func (cm *CheckManager) ListChecks() []*HealthCheck {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	checks := make([]*HealthCheck, 0, len(cm.checks))
	for _, check := range cm.checks {
		checks = append(checks, check)
	}

	return checks
}

// ListChecksByType 按类型列出健康检查
func (cm *CheckManager) ListChecksByType(checkType HealthCheckType) []*HealthCheck {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var checks []*HealthCheck
	for _, check := range cm.checks {
		if check.Type == checkType {
			checks = append(checks, check)
		}
	}

	return checks
}

// RunCheck 运行健康检查
func (cm *CheckManager) RunCheck(checkID string) (*HealthCheckResult, error) {
	cm.mu.RLock()
	check, exists := cm.checks[checkID]
	cm.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("check not found: %s", checkID)
	}

	if !check.Enabled {
		return nil, fmt.Errorf("check is disabled: %s", checkID)
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), check.Timeout)
	defer cancel()

	result, err := check.Check(ctx)
	if err != nil {
		result = &HealthCheckResult{
			Type:      check.Type,
			Name:      check.Name,
			Status:    HealthStatusUnhealthy,
			Message:   fmt.Sprintf("Check failed: %v", err),
			Duration:  time.Since(start),
			Timestamp: time.Now(),
			Metadata:  make(map[string]interface{}),
		}
	}

	// 更新检查状态
	cm.mu.Lock()
	check.LastResult = result
	check.LastCheck = time.Now()
	check.UpdatedAt = time.Now()
	cm.mu.Unlock()

	cm.logger.Info("Health check completed: %s (status: %s, duration: %v)", 
		check.Name, result.Status, result.Duration)

	return result, nil
}

// RunAllChecks 运行所有健康检查
func (cm *CheckManager) RunAllChecks() map[string]*HealthCheckResult {
	cm.mu.RLock()
	checks := make([]*HealthCheck, 0, len(cm.checks))
	for _, check := range cm.checks {
		checks = append(checks, check)
	}
	cm.mu.RUnlock()

	results := make(map[string]*HealthCheckResult)

	for _, check := range checks {
		if check.Enabled {
			result, err := cm.RunCheck(check.ID)
			if err != nil {
				cm.logger.Error("Failed to run health check %s: %v", check.ID, err)
			} else {
				results[check.ID] = result
			}
		}
	}

	return results
}

// GetCheckStats 获取健康检查统计信息
func (cm *CheckManager) GetCheckStats() map[string]interface{} {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	stats := make(map[string]interface{})
	typeCounts := make(map[string]int)
	statusCounts := make(map[string]int)
	total := 0
	enabled := 0

	for _, check := range cm.checks {
		total++
		typeCounts[string(check.Type)]++

		if check.Enabled {
			enabled++
		}

		if check.LastResult != nil {
			statusCounts[string(check.LastResult.Status)]++
		}
	}

	stats["total"] = total
	stats["enabled"] = enabled
	stats["types"] = typeCounts
	stats["status"] = statusCounts

	return stats
}

// GetOverallHealth 获取整体健康状态
func (cm *CheckManager) GetOverallHealth() HealthStatus {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if len(cm.checks) == 0 {
		return HealthStatusHealthy
	}

	hasUnhealthy := false
	hasDegraded := false

	for _, check := range cm.checks {
		if check.Enabled && check.LastResult != nil {
			switch check.LastResult.Status {
			case HealthStatusUnhealthy:
				hasUnhealthy = true
			case HealthStatusDegraded:
				hasDegraded = true
			}
		}
	}

	if hasUnhealthy {
		return HealthStatusUnhealthy
	}

	if hasDegraded {
		return HealthStatusDegraded
	}

	return HealthStatusHealthy
}

// EnableCheck 启用健康检查
func (cm *CheckManager) EnableCheck(checkID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	check, exists := cm.checks[checkID]
	if !exists {
		return fmt.Errorf("check not found: %s", checkID)
	}

	check.Enabled = true
	check.UpdatedAt = time.Now()

	cm.logger.Info("Health check enabled: %s", check.Name)
	return nil
}

// DisableCheck 禁用健康检查
func (cm *CheckManager) DisableCheck(checkID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	check, exists := cm.checks[checkID]
	if !exists {
		return fmt.Errorf("check not found: %s", checkID)
	}

	check.Enabled = false
	check.UpdatedAt = time.Now()

	cm.logger.Info("Health check disabled: %s", check.Name)
	return nil
}

// UpdateCheck 更新健康检查
func (cm *CheckManager) UpdateCheck(check *HealthCheck) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	existing, exists := cm.checks[check.ID]
	if !exists {
		return fmt.Errorf("check not found: %s", check.ID)
	}

	check.CreatedAt = existing.CreatedAt
	check.UpdatedAt = time.Now()

	cm.checks[check.ID] = check
	cm.logger.Info("Health check updated: %s", check.Name)

	return nil
}

// GetHealthCheckResults 获取健康检查结果
func (cm *CheckManager) GetHealthCheckResults() map[string]*HealthCheckResult {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	results := make(map[string]*HealthCheckResult)

	for id, check := range cm.checks {
		if check.LastResult != nil {
			results[id] = check.LastResult
		}
	}

	return results
}

// GetHealthyChecks 获取健康的检查
func (cm *CheckManager) GetHealthyChecks() []*HealthCheck {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var checks []*HealthCheck
	for _, check := range cm.checks {
		if check.Enabled && check.LastResult != nil && check.LastResult.Status == HealthStatusHealthy {
			checks = append(checks, check)
		}
	}

	return checks
}

// GetUnhealthyChecks 获取不健康的检查
func (cm *CheckManager) GetUnhealthyChecks() []*HealthCheck {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var checks []*HealthCheck
	for _, check := range cm.checks {
		if check.Enabled && check.LastResult != nil && check.LastResult.Status == HealthStatusUnhealthy {
			checks = append(checks, check)
		}
	}

	return checks
}

// GetDegradedChecks 获取降级的检查
func (cm *CheckManager) GetDegradedChecks() []*HealthCheck {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var checks []*HealthCheck
	for _, check := range cm.checks {
		if check.Enabled && check.LastResult != nil && check.LastResult.Status == HealthStatusDegraded {
			checks = append(checks, check)
		}
	}

	return checks
}
