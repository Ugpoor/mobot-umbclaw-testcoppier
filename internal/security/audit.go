package security

import (
	"fmt"
	"sync"
	"time"
)

// AuditEvent 审计事件结构
type AuditEvent struct {
	ID        string                 `json:"id"`
	Timestamp int64                  `json:"timestamp"`
	EventType string                 `json:"event_type"`
	User      string                 `json:"user"`
	Action    string                 `json:"action"`
	Resource  string                 `json:"resource"`
	Status    string                 `json:"status"`
	Details   map[string]interface{} `json:"details"`
	IP        string                 `json:"ip"`
	Agent     string                 `json:"agent"`
}

// AuditLevel 审计级别
type AuditLevel string

const (
	AuditLevelInfo    AuditLevel = "info"
	AuditLevelWarning AuditLevel = "warning"
	AuditLevelError   AuditLevel = "error"
	AuditLevelCritical AuditLevel = "critical"
)

// AuditEventType 审计事件类型
type AuditEventType string

const (
	AuditEventTypeAuth     AuditEventType = "auth"
	AuditEventTypeAccess   AuditEventType = "access"
	AuditEventTypeModification AuditEventType = "modification"
	AuditEventTypeDeletion AuditEventType = "deletion"
	AuditEventTypeExecution AuditEventType = "execution"
	AuditEventTypeError    AuditEventType = "error"
	AuditEventTypeWarning  AuditEventType = "warning"
)

// Auditor 审计器
type Auditor struct {
	events []AuditEvent
	mu     sync.RWMutex
	limit  int
}

// NewAuditor 创建审计器
func NewAuditor(limit int) *Auditor {
	if limit <= 0 {
		limit = 10000
	}
	return &Auditor{
		events: make([]AuditEvent, 0, limit),
		limit:  limit,
	}
}

// Log 记录审计事件
func (a *Auditor) Log(eventType AuditEventType, user, action, resource, status, ip, agent string, details map[string]interface{}) {
	a.mu.Lock()
	defer a.mu.Unlock()

	event := AuditEvent{
		ID:        fmt.Sprintf("audit-%d", time.Now().UnixNano()),
		Timestamp: time.Now().Unix(),
		EventType: string(eventType),
		User:      user,
		Action:    action,
		Resource:  resource,
		Status:    status,
		Details:   details,
		IP:        ip,
		Agent:     agent,
	}

	a.events = append(a.events, event)

	// 限制事件数量
	if len(a.events) > a.limit {
		a.events = a.events[len(a.events)-a.limit:]
	}
}

// LogAuth 记录认证事件
func (a *Auditor) LogAuth(user, action, status, ip, agent string, details map[string]interface{}) {
	a.Log(AuditEventTypeAuth, user, action, "auth", status, ip, agent, details)
}

// LogAccess 记录访问事件
func (a *Auditor) LogAccess(user, action, resource, status, ip, agent string, details map[string]interface{}) {
	a.Log(AuditEventTypeAccess, user, action, resource, status, ip, agent, details)
}

// LogModification 记录修改事件
func (a *Auditor) LogModification(user, action, resource, status, ip, agent string, details map[string]interface{}) {
	a.Log(AuditEventTypeModification, user, action, resource, status, ip, agent, details)
}

// LogDeletion 记录删除事件
func (a *Auditor) LogDeletion(user, action, resource, status, ip, agent string, details map[string]interface{}) {
	a.Log(AuditEventTypeDeletion, user, action, resource, status, ip, agent, details)
}

// LogExecution 记录执行事件
func (a *Auditor) LogExecution(user, action, resource, status, ip, agent string, details map[string]interface{}) {
	a.Log(AuditEventTypeExecution, user, action, resource, status, ip, agent, details)
}

// LogError 记录错误事件
func (a *Auditor) LogError(user, action, resource, status, ip, agent string, details map[string]interface{}) {
	a.Log(AuditEventTypeError, user, action, resource, status, ip, agent, details)
}

// LogWarning 记录警告事件
func (a *Auditor) LogWarning(user, action, resource, status, ip, agent string, details map[string]interface{}) {
	a.Log(AuditEventTypeWarning, user, action, resource, status, ip, agent, details)
}

// GetEvents 获取审计事件
func (a *Auditor) GetEvents(limit int) []AuditEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()

	events := make([]AuditEvent, 0, len(a.events))
	for _, event := range a.events {
		events = append(events, event)
	}

	// 限制返回数量
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}

	return events
}

// GetEventsByType 获取指定类型的审计事件
func (a *Auditor) GetEventsByType(eventType AuditEventType, limit int) []AuditEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()

	events := make([]AuditEvent, 0, len(a.events))
	for _, event := range a.events {
		if event.EventType == string(eventType) {
			events = append(events, event)
		}
	}

	// 限制返回数量
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}

	return events
}

// GetEventsByUser 获取指定用户的审计事件
func (a *Auditor) GetEventsByUser(user string, limit int) []AuditEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()

	events := make([]AuditEvent, 0, len(a.events))
	for _, event := range a.events {
		if event.User == user {
			events = append(events, event)
		}
	}

	// 限制返回数量
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}

	return events
}

// GetEventsByResource 获取指定资源的审计事件
func (a *Auditor) GetEventsByResource(resource string, limit int) []AuditEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()

	events := make([]AuditEvent, 0, len(a.events))
	for _, event := range a.events {
		if event.Resource == resource {
			events = append(events, event)
		}
	}

	// 限制返回数量
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}

	return events
}

// GetEventsByTimeRange 获取指定时间范围内的审计事件
func (a *Auditor) GetEventsByTimeRange(startTime, endTime int64, limit int) []AuditEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()

	events := make([]AuditEvent, 0, len(a.events))
	for _, event := range a.events {
		if event.Timestamp >= startTime && event.Timestamp <= endTime {
			events = append(events, event)
		}
	}

	// 限制返回数量
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}

	return events
}

// Clear 清空审计事件
func (a *Auditor) Clear() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.events = make([]AuditEvent, 0, a.limit)
}

// Count 获取审计事件数量
func (a *Auditor) Count() int {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return len(a.events)
}
