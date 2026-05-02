package application

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/openclaw/mobot/internal/domain"
)

// TaskFlowService 任务流服务实现
type TaskFlowService struct {
	flowStore   domain.TaskFlowRepository
	taskService domain.TaskRegistryService
	logger      Logger
	mu          sync.RWMutex
}

// Logger 日志接口
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
}

// NewTaskFlowService 创建任务流服务
func NewTaskFlowService(flowStore domain.TaskFlowRepository, taskService domain.TaskRegistryService, logger Logger) *TaskFlowService {
	return &TaskFlowService{
		flowStore:   flowStore,
		taskService: taskService,
		logger:      logger,
	}
}

// CreateManagedFlow 创建托管任务流
func (s *TaskFlowService) CreateManagedFlow(ownerKey, controllerID, goal string) (*domain.TaskFlowRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := domain.Timestamp()
	flow := &domain.TaskFlowRecord{
		FlowID:          uuid.New().String(),
		OwnerKey:        ownerKey,
		ControllerID:    controllerID,
		SyncMode:        domain.TaskFlowSyncModeManaged,
		Status:          domain.TaskFlowStatusQueued,
		Goal:            goal,
		Revision:        1,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.flowStore.Create(flow); err != nil {
		return nil, fmt.Errorf("failed to create flow: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("Created managed task flow: %s", flow.FlowID)
	}
	return flow, nil
}

// GetFlow 获取任务流
func (s *TaskFlowService) GetFlow(flowID string) (*domain.TaskFlowRecord, error) {
	return s.flowStore.Get(flowID)
}

// ListFlows 列出任务流
func (s *TaskFlowService) ListFlows(ownerKey string) ([]*domain.TaskFlowRecord, error) {
	if ownerKey == "" {
		return s.flowStore.List()
	}
	return s.flowStore.GetByOwnerKey(ownerKey)
}

// SetWaiting 设置等待状态
func (s *TaskFlowService) SetWaiting(flowID string, currentStep string, stateJSON, waitJSON map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	flow, err := s.flowStore.Get(flowID)
	if err != nil {
		return fmt.Errorf("flow not found: %w", err)
	}

	if flow.SyncMode != domain.TaskFlowSyncModeManaged {
		return fmt.Errorf("flow is not managed")
	}

	flow.Status = domain.TaskFlowStatusWaiting
	flow.CurrentStep = currentStep
	flow.StateJSON = stateJSON
	flow.WaitJSON = waitJSON
	flow.Revision++
	flow.UpdatedAt = domain.Timestamp()

	if err := s.flowStore.Update(flow); err != nil {
		return fmt.Errorf("failed to update flow: %w", err)
	}

	s.logger.Info("Flow %s set to waiting: %s", flowID, currentStep)
	return nil
}

// ResumeFlow 恢复流程
func (s *TaskFlowService) ResumeFlow(flowID string, currentStep string, stateJSON map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	flow, err := s.flowStore.Get(flowID)
	if err != nil {
		return fmt.Errorf("flow not found: %w", err)
	}

	if flow.SyncMode != domain.TaskFlowSyncModeManaged {
		return fmt.Errorf("flow is not managed")
	}

	flow.Status = domain.TaskFlowStatusRunning
	flow.CurrentStep = currentStep
	flow.StateJSON = stateJSON
	flow.WaitJSON = nil
	flow.BlockedTaskID = ""
	flow.BlockedSummary = ""
	flow.Revision++
	flow.UpdatedAt = domain.Timestamp()

	if err := s.flowStore.Update(flow); err != nil {
		return fmt.Errorf("failed to update flow: %w", err)
	}

	s.logger.Info("Flow %s resumed: %s", flowID, currentStep)
	return nil
}

// FinishFlow 完成流程
func (s *TaskFlowService) FinishFlow(flowID string, stateJSON map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	flow, err := s.flowStore.Get(flowID)
	if err != nil {
		return fmt.Errorf("flow not found: %w", err)
	}

	if flow.SyncMode != domain.TaskFlowSyncModeManaged {
		return fmt.Errorf("flow is not managed")
	}

	flow.Status = domain.TaskFlowStatusSucceeded
	flow.StateJSON = stateJSON
	flow.WaitJSON = nil
	flow.BlockedTaskID = ""
	flow.BlockedSummary = ""
	flow.Revision++
	flow.UpdatedAt = domain.Timestamp()
	flow.EndedAt = domain.Timestamp()

	if err := s.flowStore.Update(flow); err != nil {
		return fmt.Errorf("failed to update flow: %w", err)
	}

	s.logger.Info("Flow %s finished successfully", flowID)
	return nil
}

// FailFlow 失败流程
func (s *TaskFlowService) FailFlow(flowID string, blockedTaskID, blockedSummary string, stateJSON map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	flow, err := s.flowStore.Get(flowID)
	if err != nil {
		return fmt.Errorf("flow not found: %w", err)
	}

	if flow.SyncMode != domain.TaskFlowSyncModeManaged {
		return fmt.Errorf("flow is not managed")
	}

	flow.Status = domain.TaskFlowStatusFailed
	flow.StateJSON = stateJSON
	flow.BlockedTaskID = blockedTaskID
	flow.BlockedSummary = blockedSummary
	flow.Revision++
	flow.UpdatedAt = domain.Timestamp()
	flow.EndedAt = domain.Timestamp()

	if err := s.flowStore.Update(flow); err != nil {
		return fmt.Errorf("failed to update flow: %w", err)
	}

	s.logger.Info("Flow %s failed: %s", flowID, blockedSummary)
	return nil
}

// RequestCancel 请求取消
func (s *TaskFlowService) RequestCancel(flowID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	flow, err := s.flowStore.Get(flowID)
	if err != nil {
		return fmt.Errorf("flow not found: %w", err)
	}

	if flow.CancelRequestedAt != 0 {
		return nil
	}

	flow.CancelRequestedAt = domain.Timestamp()
	flow.Revision++
	flow.UpdatedAt = domain.Timestamp()

	if err := s.flowStore.Update(flow); err != nil {
		return fmt.Errorf("failed to update flow: %w", err)
	}

	s.logger.Info("Cancel requested for flow: %s", flowID)
	return nil
}

// CancelFlow 取消流程
func (s *TaskFlowService) CancelFlow(flowID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	flow, err := s.flowStore.Get(flowID)
	if err != nil {
		return fmt.Errorf("flow not found: %w", err)
	}

	terminalStatuses := []domain.TaskFlowStatus{
		domain.TaskFlowStatusSucceeded,
		domain.TaskFlowStatusFailed,
		domain.TaskFlowStatusCancelled,
		domain.TaskFlowStatusLost,
	}

	for _, status := range terminalStatuses {
		if flow.Status == status {
			return fmt.Errorf("flow is already %s", status)
		}
	}

	flow.Status = domain.TaskFlowStatusCancelled
	flow.CancelRequestedAt = domain.Timestamp()
	flow.WaitJSON = nil
	flow.BlockedTaskID = ""
	flow.BlockedSummary = ""
	flow.Revision++
	flow.UpdatedAt = domain.Timestamp()
	flow.EndedAt = domain.Timestamp()

	if err := s.flowStore.Update(flow); err != nil {
		return fmt.Errorf("failed to update flow: %w", err)
	}

	s.logger.Info("Flow %s cancelled", flowID)
	return nil
}

// RunTaskInFlow 在流程中运行任务
func (s *TaskFlowService) RunTaskInFlow(flowID string, task *domain.Task) (*domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	flow, err := s.flowStore.Get(flowID)
	if err != nil {
		return nil, fmt.Errorf("flow not found: %w", err)
	}

	if flow.SyncMode != domain.TaskFlowSyncModeManaged {
		return nil, fmt.Errorf("flow does not accept managed child tasks")
	}

	if flow.CancelRequestedAt != 0 {
		return nil, fmt.Errorf("flow cancellation has already been requested")
	}

	terminalStatuses := []domain.TaskFlowStatus{
		domain.TaskFlowStatusSucceeded,
		domain.TaskFlowStatusFailed,
		domain.TaskFlowStatusCancelled,
		domain.TaskFlowStatusLost,
	}

	for _, status := range terminalStatuses {
		if flow.Status == status {
			return nil, fmt.Errorf("flow is already %s", status)
		}
	}

	task.ParentFlowId = flowID
	task.OwnerKey = flow.OwnerKey
	task.ScopeKind = domain.TaskScopeSession

	createdTask, err := s.taskService.CreateTask(&domain.CreateTaskParams{
		Runtime:          task.Runtime,
		SourceID:         task.SourceId,
		RequesterSessionKey: task.RequesterSessionKey,
		OwnerKey:         task.OwnerKey,
		ScopeKind:        task.ScopeKind,
		ChildSessionKey:  task.ChildSessionKey,
		ParentFlowID:     task.ParentFlowId,
		ParentTaskID:     task.ParentTaskId,
		AgentID:          task.AgentId,
		RunID:            task.RunId,
		Label:            task.Label,
		Task:             task.Task,
		PreferMetadata:   false,
		Status:           task.Status,
		DeliveryStatus:   task.DeliveryStatus,
		NotifyPolicy:     task.NotifyPolicy,
		StartedAt:        task.StartedAt,
		LastEventAt:      task.LastEventAt,
		CleanupAfter:     task.CleanupAfter,
		ProgressSummary:  task.ProgressSummary,
		TerminalSummary:  task.TerminalSummary,
		TerminalOutcome:  task.TerminalOutcome,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	s.logger.Info("Task %s created in flow %s", createdTask.TaskId, flowID)
	return createdTask, nil
}

// UpdateFlow 更新流程
func (s *TaskFlowService) UpdateFlow(flow *domain.TaskFlowRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, err := s.flowStore.Get(flow.FlowID)
	if err != nil {
		return fmt.Errorf("flow not found: %w", err)
	}

	flow.CreatedAt = existing.CreatedAt
	flow.Revision = existing.Revision + 1
	flow.UpdatedAt = domain.Timestamp()

	if err := s.flowStore.Update(flow); err != nil {
		return fmt.Errorf("failed to update flow: %w", err)
	}

	return nil
}

// DeleteFlow 删除流程
func (s *TaskFlowService) DeleteFlow(flowID string) error {
	return s.flowStore.Delete(flowID)
}

// GetFlowSummary 获取流程摘要
func (s *TaskFlowService) GetFlowSummary(flowID string) (*domain.TaskRegistrySummary, error) {
	tasks, err := s.taskService.ListTasks(flowID)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}

	summary := &domain.TaskRegistrySummary{
		Total:     len(tasks),
		ByStatus:  make(map[domain.TaskStatus]int),
		ByRuntime: make(map[domain.TaskRuntime]int),
	}

	for _, task := range tasks {
		summary.ByStatus[task.Status]++
		summary.ByRuntime[task.Runtime]++
	}

	return summary, nil
}

// TaskFlowMemoryStore 任务流内存存储实现
type TaskFlowMemoryStore struct {
	flows map[string]*domain.TaskFlowRecord
	mu    sync.RWMutex
}

// NewTaskFlowMemoryStore 创建内存存储
func NewTaskFlowMemoryStore() *TaskFlowMemoryStore {
	return &TaskFlowMemoryStore{
		flows: make(map[string]*domain.TaskFlowRecord),
	}
}

// Create 创建流程
func (s *TaskFlowMemoryStore) Create(flow *domain.TaskFlowRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.flows[flow.FlowID]; exists {
		return fmt.Errorf("flow already exists")
	}

	s.flows[flow.FlowID] = flow
	return nil
}

// Update 更新流程
func (s *TaskFlowMemoryStore) Update(flow *domain.TaskFlowRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.flows[flow.FlowID]; !exists {
		return fmt.Errorf("flow not found")
	}

	s.flows[flow.FlowID] = flow
	return nil
}

// Delete 删除流程
func (s *TaskFlowMemoryStore) Delete(flowID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.flows[flowID]; !exists {
		return fmt.Errorf("flow not found")
	}

	delete(s.flows, flowID)
	return nil
}

// Get 获取流程
func (s *TaskFlowMemoryStore) Get(flowID string) (*domain.TaskFlowRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	flow, exists := s.flows[flowID]
	if !exists {
		return nil, fmt.Errorf("flow not found")
	}

	return flow, nil
}

// GetByOwnerKey 按所有者获取流程
func (s *TaskFlowMemoryStore) GetByOwnerKey(ownerKey string) ([]*domain.TaskFlowRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var flows []*domain.TaskFlowRecord
	for _, flow := range s.flows {
		if flow.OwnerKey == ownerKey {
			flows = append(flows, flow)
		}
	}

	return flows, nil
}

// List 列出所有流程
func (s *TaskFlowMemoryStore) List() ([]*domain.TaskFlowRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	flows := make([]*domain.TaskFlowRecord, 0, len(s.flows))
	for _, flow := range s.flows {
		flows = append(flows, flow)
	}

	return flows, nil
}

// ListByStatus 按状态列出流程
func (s *TaskFlowMemoryStore) ListByStatus(status domain.TaskFlowStatus) ([]*domain.TaskFlowRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var flows []*domain.TaskFlowRecord
	for _, flow := range s.flows {
		if flow.Status == status {
			flows = append(flows, flow)
		}
	}

	return flows, nil
}

// HeartbeatWakeServiceImpl 心跳唤醒服务实现
type HeartbeatWakeServiceImpl struct {
	handler              domain.HeartbeatWakeHandler
	handlerGeneration    int64
	pendingWakes         map[string]*pendingWakeReason
	scheduled            bool
	running              bool
	timer                *time.Timer
	timerDueAt           int64
	timerKind            string
	mu                   sync.RWMutex
}

type pendingWakeReason struct {
	Reason       string
	Priority     int
	RequestedAt  int64
	AgentID      string
	SessionKey   string
}

const (
	defaultCoalesceMs = 250
	defaultRetryMs    = 1000
)

var reasonPriority = map[string]int{
	"retry":       0,
	"interval":    1,
	"default":     2,
	"manual":      3,
	"exec-event":  3,
	"hook":        3,
}

// NewHeartbeatWakeService 创建心跳唤醒服务
func NewHeartbeatWakeService() *HeartbeatWakeServiceImpl {
	return &HeartbeatWakeServiceImpl{
		pendingWakes: make(map[string]*pendingWakeReason),
	}
}

// SetHandler 设置处理器
func (s *HeartbeatWakeServiceImpl) SetHandler(handler domain.HeartbeatWakeHandler) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.handlerGeneration++
	s.handler = handler

	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}

	s.timerDueAt = 0
	s.timerKind = ""
	s.running = false
	s.scheduled = false

	if s.handler != nil && len(s.pendingWakes) > 0 {
		s.schedule(defaultCoalesceMs, "normal")
	}

	return nil
}

// RequestHeartbeatNow 请求立即心跳
func (s *HeartbeatWakeServiceImpl) RequestHeartbeatNow(opts *domain.HeartbeatWakeOptions) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := s.getWakeTargetKey(opts)
	now := domain.Timestamp()

	next := &pendingWakeReason{
		Reason:       opts.Reason,
		Priority:     s.resolveReasonPriority(opts.Reason),
		RequestedAt:  now,
		AgentID:      opts.AgentID,
		SessionKey:   opts.SessionKey,
	}

	if previous, exists := s.pendingWakes[key]; exists {
		if next.Priority > previous.Priority {
			s.pendingWakes[key] = next
		} else if next.Priority == previous.Priority && next.RequestedAt >= previous.RequestedAt {
			s.pendingWakes[key] = next
		}
	} else {
		s.pendingWakes[key] = next
	}

	s.schedule(defaultCoalesceMs, "normal")
	return nil
}

// AreHeartbeatsEnabled 检查心跳是否启用
func (s *HeartbeatWakeServiceImpl) AreHeartbeatsEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.handler != nil
}

// SetHeartbeatsEnabled 设置心跳启用状态
func (s *HeartbeatWakeServiceImpl) SetHeartbeatsEnabled(enabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if enabled && s.handler == nil {
		return fmt.Errorf("no handler set")
	}

	if !enabled && s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}

	return nil
}

func (s *HeartbeatWakeServiceImpl) getWakeTargetKey(opts *domain.HeartbeatWakeOptions) string {
	return fmt.Sprintf("%s::%s", opts.AgentID, opts.SessionKey)
}

func (s *HeartbeatWakeServiceImpl) resolveReasonPriority(reason string) int {
	if priority, exists := reasonPriority[reason]; exists {
		return priority
	}
	if len(reason) > 0 && (reason[:4] == "cron:" || reason[:5] == "hook:" || reason[:10] == "acp:spawn:") {
		return 3
	}
	return reasonPriority["default"]
}

func (s *HeartbeatWakeServiceImpl) schedule(coalesceMs int, kind string) {
	if s.timerKind == "retry" {
		return
	}

	if s.timer != nil && s.timerDueAt > 0 && s.timerDueAt <= domain.Timestamp()+int64(coalesceMs) {
		return
	}

	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}

	s.timerDueAt = domain.Timestamp() + int64(coalesceMs)
	s.timerKind = kind
	s.timer = time.AfterFunc(time.Duration(coalesceMs)*time.Millisecond, func() {
		s.executePendingWakes()
	})
}

func (s *HeartbeatWakeServiceImpl) executePendingWakes() {
	s.mu.Lock()
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	s.timerDueAt = 0
	s.timerKind = ""
	s.scheduled = false

	activeHandler := s.handler
	if activeHandler == nil {
		s.mu.Unlock()
		return
	}

	if s.running {
		s.scheduled = true
		s.mu.Unlock()
		return
	}

	pendingBatch := make([]*pendingWakeReason, 0, len(s.pendingWakes))
	for _, reason := range s.pendingWakes {
		pendingBatch = append(pendingBatch, reason)
	}
	s.pendingWakes = make(map[string]*pendingWakeReason)
	s.running = true
	s.mu.Unlock()

	for _, pendingWake := range pendingBatch {
		opts := &domain.HeartbeatWakeOptions{
			Reason:     pendingWake.Reason,
			AgentID:    pendingWake.AgentID,
			SessionKey: pendingWake.SessionKey,
		}

		result, err := activeHandler(opts)
		if err != nil {
			continue
		}

		if result.Status == "skipped" && result.Reason == "requests-in-flight" {
			s.mu.Lock()
			s.pendingWakes[s.getWakeTargetKey(opts)] = pendingWake
			s.schedule(defaultRetryMs, "retry")
			s.mu.Unlock()
		}
	}

	s.mu.Lock()
	s.running = false
	if len(s.pendingWakes) > 0 || s.scheduled {
		s.schedule(defaultCoalesceMs, "normal")
	}
	s.mu.Unlock()
}