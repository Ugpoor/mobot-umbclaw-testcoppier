package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/openclaw/mobot/internal/domain"
)

// TaskRegistryServiceImpl 任务注册表服务实现
type TaskRegistryServiceImpl struct {
	tasks           map[string]*domain.Task
	deliveryStates  map[string]*domain.TaskDeliveryState
	eventDispatcher domain.EventDispatcher
	logger          Logger
	mu              sync.RWMutex
}

// NewTaskRegistryService 创建任务注册表服务
func NewTaskRegistryService(eventDispatcher domain.EventDispatcher, logger Logger) *TaskRegistryServiceImpl {
	return &TaskRegistryServiceImpl{
		tasks:           make(map[string]*domain.Task),
		deliveryStates:  make(map[string]*domain.TaskDeliveryState),
		eventDispatcher: eventDispatcher,
		logger:          logger,
	}
}

// CreateTask 创建任务
func (s *TaskRegistryServiceImpl) CreateTask(params *domain.CreateTaskParams) (*domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	taskID := uuid.New().String()
	now := domain.Timestamp()

	task := &domain.Task{
		TaskId:           taskID,
		Runtime:          params.Runtime,
		SourceId:         params.SourceID,
		RequesterSessionKey: params.RequesterSessionKey,
		OwnerKey:         params.OwnerKey,
		ScopeKind:        params.ScopeKind,
		ChildSessionKey:  params.ChildSessionKey,
		ParentFlowId:     params.ParentFlowID,
		ParentTaskId:     params.ParentTaskID,
		AgentId:          params.AgentID,
		RunId:            params.RunID,
		Label:            params.Label,
		Task:             params.Task,
		Status:           params.Status,
		DeliveryStatus:   params.DeliveryStatus,
		NotifyPolicy:     params.NotifyPolicy,
		CreatedAt:        now,
		StartedAt:        params.StartedAt,
		LastEventAt:      params.LastEventAt,
		CleanupAfter:     params.CleanupAfter,
		ProgressSummary:  params.ProgressSummary,
		TerminalSummary:  params.TerminalSummary,
		TerminalOutcome:  params.TerminalOutcome,
	}

	if task.Status == "" {
		task.Status = domain.TaskStatusQueued
	}

	if task.DeliveryStatus == "" {
		task.DeliveryStatus = domain.TaskDeliveryStatusPending
	}

	if task.NotifyPolicy == "" {
		task.NotifyPolicy = domain.TaskNotifyPolicyDoneOnly
	}

	s.tasks[taskID] = task

	var requesterOrigin map[string]interface{}
	if params.RequesterSessionKey != "" {
		requesterOrigin = map[string]interface{}{"session": params.RequesterSessionKey}
	}

	deliveryState := &domain.TaskDeliveryState{
		TaskId:        taskID,
		RequesterOrigin: requesterOrigin,
	}
	s.deliveryStates[taskID] = deliveryState

	s.logger.Info("Created task: %s", taskID)

	go s.dispatchEvent("task.created", task)
	return task, nil
}

// UpdateTask 更新任务
func (s *TaskRegistryServiceImpl) UpdateTask(taskID string, patch *domain.TaskPatch) (*domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return nil, fmt.Errorf("task not found")
	}

	previousStatus := task.Status

	if patch.Status != "" {
		task.Status = patch.Status
	}
	if patch.StartedAt != 0 {
		task.StartedAt = patch.StartedAt
	}
	if patch.EndedAt != 0 {
		task.EndedAt = patch.EndedAt
	}
	if patch.LastEventAt != 0 {
		task.LastEventAt = patch.LastEventAt
	}
	if patch.Error != "" {
		task.Error = patch.Error
	}
	if patch.ProgressSummary != "" {
		task.ProgressSummary = patch.ProgressSummary
	}
	if patch.TerminalSummary != "" {
		task.TerminalSummary = patch.TerminalSummary
	}
	if patch.TerminalOutcome != "" {
		task.TerminalOutcome = patch.TerminalOutcome
	}
	if patch.DeliveryStatus != "" {
		task.DeliveryStatus = patch.DeliveryStatus
	}

	s.tasks[taskID] = task

	if task.Status != previousStatus {
		go s.dispatchEvent("task.statusChanged", &domain.TaskEventRecord{
			At:      domain.Timestamp(),
			Kind:    domain.TaskEventKind(task.Status),
			Summary: task.TerminalSummary,
		})
	}

	return task, nil
}

// GetTask 获取任务
func (s *TaskRegistryServiceImpl) GetTask(taskID string) (*domain.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return nil, fmt.Errorf("task not found")
	}

	return task, nil
}

// ListTasks 列出任务
func (s *TaskRegistryServiceImpl) ListTasks(ownerKey string) ([]*domain.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var tasks []*domain.Task
	for _, task := range s.tasks {
		if ownerKey == "" || task.OwnerKey == ownerKey {
			tasks = append(tasks, task)
		}
	}

	return tasks, nil
}

// DeleteTask 删除任务
func (s *TaskRegistryServiceImpl) DeleteTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[taskID]; !exists {
		return fmt.Errorf("task not found")
	}

	delete(s.tasks, taskID)
	delete(s.deliveryStates, taskID)

	s.logger.Info("Deleted task: %s", taskID)
	go s.dispatchEvent("task.deleted", taskID)
	return nil
}

// MarkTaskRunning 标记任务运行中
func (s *TaskRegistryServiceImpl) MarkTaskRunning(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return fmt.Errorf("task not found")
	}

	if task.Status == domain.TaskStatusRunning {
		return nil
	}

	task.Status = domain.TaskStatusRunning
	task.StartedAt = domain.Timestamp()
	task.LastEventAt = domain.Timestamp()

	s.tasks[taskID] = task

	go s.dispatchEvent("task.running", task)
	return nil
}

// MarkTaskTerminal 标记任务终端状态
func (s *TaskRegistryServiceImpl) MarkTaskTerminal(taskID string, status domain.TaskStatus, terminalSummary string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return fmt.Errorf("task not found")
	}

	task.Status = status
	task.EndedAt = domain.Timestamp()
	task.LastEventAt = domain.Timestamp()
	task.TerminalSummary = terminalSummary

	if status == domain.TaskStatusSucceeded {
		task.TerminalOutcome = domain.TaskTerminalOutcomeSucceeded
	} else {
		task.TerminalOutcome = domain.TaskTerminalOutcomeBlocked
	}

	s.tasks[taskID] = task

	go s.maybeDeliverTaskTerminalUpdate(taskID)
	return nil
}

// RecordTaskProgress 记录任务进度
func (s *TaskRegistryServiceImpl) RecordTaskProgress(taskID string, progressSummary string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return fmt.Errorf("task not found")
	}

	task.ProgressSummary = progressSummary
	task.LastEventAt = domain.Timestamp()

	s.tasks[taskID] = task

	go s.dispatchEvent("task.progress", task)
	return nil
}

// DeliverTaskTerminalUpdate 发送任务终端更新
func (s *TaskRegistryServiceImpl) DeliverTaskTerminalUpdate(taskID string) error {
	return s.maybeDeliverTaskTerminalUpdate(taskID)
}

// DeliverTaskStateChangeUpdate 发送任务状态变更更新
func (s *TaskRegistryServiceImpl) DeliverTaskStateChangeUpdate(taskID string, event *domain.TaskEventRecord) error {
	s.mu.RLock()
	task := s.tasks[taskID]
	s.mu.RUnlock()

	if task == nil {
		return fmt.Errorf("task not found")
	}

	go s.dispatchEvent("task.stateChange", map[string]interface{}{
		"task":  task,
		"event": event,
	})
	return nil
}

func (s *TaskRegistryServiceImpl) maybeDeliverTaskTerminalUpdate(taskID string) error {
	s.mu.RLock()
	task := s.tasks[taskID]
	deliveryState := s.deliveryStates[taskID]
	s.mu.RUnlock()

	if task == nil {
		return fmt.Errorf("task not found")
	}

	if deliveryState != nil && deliveryState.LastNotifiedEventAt == 0 {
		deliveryState.LastNotifiedEventAt = domain.Timestamp()
		s.mu.Lock()
		s.deliveryStates[taskID] = deliveryState
		s.mu.Unlock()
	}

	go s.dispatchEvent("task.terminal", task)
	return nil
}

func (s *TaskRegistryServiceImpl) dispatchEvent(eventType string, payload interface{}) {
	if s.eventDispatcher != nil {
		if err := s.eventDispatcher.Dispatch(eventType, payload); err != nil {
			s.logger.Error("Failed to dispatch event %s: %v", eventType, err)
		}
	}
}

// GetSummary 获取任务注册表摘要
func (s *TaskRegistryServiceImpl) GetSummary() *domain.TaskRegistrySummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summary := &domain.TaskRegistrySummary{
		Total:     len(s.tasks),
		ByStatus:  make(map[domain.TaskStatus]int),
		ByRuntime: make(map[domain.TaskRuntime]int),
	}

	for _, task := range s.tasks {
		summary.ByStatus[task.Status]++
		summary.ByRuntime[task.Runtime]++
	}

	return summary
}

// GetTasksByParentFlowID 按父流程ID获取任务
func (s *TaskRegistryServiceImpl) GetTasksByParentFlowID(parentFlowID string) ([]*domain.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var tasks []*domain.Task
	for _, task := range s.tasks {
		if task.ParentFlowId == parentFlowID {
			tasks = append(tasks, task)
		}
	}

	return tasks, nil
}

// EventDispatcherImpl 事件分发器实现
type EventDispatcherImpl struct {
	listeners map[string][]func(payload interface{})
	mu        sync.RWMutex
}

// NewEventDispatcher 创建事件分发器
func NewEventDispatcher() *EventDispatcherImpl {
	return &EventDispatcherImpl{
		listeners: make(map[string][]func(payload interface{})),
	}
}

// Dispatch 分发事件
func (d *EventDispatcherImpl) Dispatch(eventType string, payload interface{}) error {
	d.mu.RLock()
	listeners, exists := d.listeners[eventType]
	d.mu.RUnlock()

	if !exists {
		return nil
	}

	for _, listener := range listeners {
		go listener(payload)
	}

	return nil
}

// RegisterListener 注册监听器
func (d *EventDispatcherImpl) RegisterListener(eventType string, listener func(payload interface{})) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.listeners[eventType] == nil {
		d.listeners[eventType] = make([]func(payload interface{}), 0)
	}

	d.listeners[eventType] = append(d.listeners[eventType], listener)
	return nil
}

// UnregisterListener 取消注册监听器
func (d *EventDispatcherImpl) UnregisterListener(eventType string, listener func(payload interface{})) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	listeners, exists := d.listeners[eventType]
	if !exists {
		return nil
	}

	for i, l := range listeners {
		if &l == &listener {
			d.listeners[eventType] = append(listeners[:i], listeners[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("listener not found")
}

// HeartbeatRunnerImpl 心跳运行器实现
type HeartbeatRunnerImpl struct {
	config      *domain.HeartbeatConfig
	wakeService domain.HeartbeatWakeService
	taskService domain.TaskRegistryService
	eventDispatcher domain.EventDispatcher
	logger      Logger
	running     bool
	ctx         context.Context
	cancel      context.CancelFunc
	ticker      *time.Ticker
}

// NewHeartbeatRunner 创建心跳运行器
func NewHeartbeatRunner(config *domain.HeartbeatConfig, wakeService domain.HeartbeatWakeService, 
	taskService domain.TaskRegistryService, eventDispatcher domain.EventDispatcher, logger Logger) *HeartbeatRunnerImpl {
	
	ctx, cancel := context.WithCancel(context.Background())
	
	runner := &HeartbeatRunnerImpl{
		config:          config,
		wakeService:     wakeService,
		taskService:     taskService,
		eventDispatcher: eventDispatcher,
		logger:          logger,
		running:         false,
		ctx:             ctx,
		cancel:          cancel,
	}

	wakeService.SetHandler(runner.runOnceHandler)
	return runner
}

// Start 启动心跳运行器
func (r *HeartbeatRunnerImpl) Start() error {
	if r.running {
		return nil
	}

	r.running = true
	r.startPeriodicHeartbeat()

	r.logger.Info("Heartbeat runner started")
	return nil
}

// Stop 停止心跳运行器
func (r *HeartbeatRunnerImpl) Stop() error {
	if !r.running {
		return nil
	}

	r.running = false
	r.cancel()

	if r.ticker != nil {
		r.ticker.Stop()
	}

	r.logger.Info("Heartbeat runner stopped")
	return nil
}

// UpdateConfig 更新配置
func (r *HeartbeatRunnerImpl) UpdateConfig(config *domain.HeartbeatConfig) error {
	r.config = config
	
	if r.ticker != nil {
		r.ticker.Stop()
	}
	
	if r.running {
		r.startPeriodicHeartbeat()
	}

	return nil
}

// RunOnce 运行一次心跳
func (r *HeartbeatRunnerImpl) RunOnce(reason string) error {
	opts := &domain.HeartbeatWakeOptions{
		Reason: reason,
	}

	result, err := r.runOnceHandler(opts)
	if err != nil {
		return err
	}

	if result.Status == "skipped" {
		r.logger.Warn("Heartbeat skipped: %s", result.Reason)
	}

	return nil
}

func (r *HeartbeatRunnerImpl) startPeriodicHeartbeat() {
	interval := time.Duration(r.config.EveryMs) * time.Millisecond
	if interval <= 0 {
		interval = 30 * time.Second
	}

	r.ticker = time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-r.ticker.C:
				r.wakeService.RequestHeartbeatNow(&domain.HeartbeatWakeOptions{
					Reason: string(domain.HeartbeatReasonInterval),
				})
			case <-r.ctx.Done():
				return
			}
		}
	}()
}

func (r *HeartbeatRunnerImpl) runOnceHandler(opts *domain.HeartbeatWakeOptions) (*domain.HeartbeatRunResult, error) {
	startTime := domain.Timestamp()
	
	if !r.config.Enabled {
		return &domain.HeartbeatRunResult{
			Status: "skipped",
			Reason: "disabled",
		}, nil
	}

	if !r.isWithinActiveHours() {
		return &domain.HeartbeatRunResult{
			Status: "skipped",
			Reason: "quiet-hours",
		}, nil
	}

	tasks, err := r.taskService.ListTasks("")
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}

	runningCount := 0
	for _, task := range tasks {
		if task.Status == domain.TaskStatusRunning {
			runningCount++
		}
	}

	if runningCount > 0 {
		return &domain.HeartbeatRunResult{
			Status: "skipped",
			Reason: "requests-in-flight",
		}, nil
	}

	hasExecCompletion := r.checkExecCompletionEvents()
	hasCronEvents := r.checkCronEvents()

	if !hasExecCompletion && !hasCronEvents && opts.Reason != string(domain.HeartbeatReasonManual) {
		return &domain.HeartbeatRunResult{
			Status: "skipped",
			Reason: "no-events",
		}, nil
	}

	err = r.processHeartbeat(opts.Reason)
	if err != nil {
		r.logger.Error("Heartbeat processing failed: %v", err)
		return &domain.HeartbeatRunResult{
			Status:     "failed",
			Reason:     err.Error(),
			DurationMs: domain.Timestamp() - startTime,
		}, nil
	}

	duration := domain.Timestamp() - startTime
	r.logger.Info("Heartbeat completed in %dms (reason: %s)", duration, opts.Reason)

	r.eventDispatcher.Dispatch("heartbeat.completed", &domain.HeartbeatEventPayload{
		TS:           startTime,
		Status:       "sent",
		Reason:       opts.Reason,
		DurationMs:   duration,
		IndicatorType: domain.HeartbeatIndicatorOK,
	})

	return &domain.HeartbeatRunResult{
		Status:     "sent",
		DurationMs: duration,
	}, nil
}

func (r *HeartbeatRunnerImpl) isWithinActiveHours() bool {
	if r.config.ActiveHours == nil {
		return true
	}

	now := time.Now()
	location := time.Local
	if r.config.ActiveHours.Timezone != "" {
		loc, err := time.LoadLocation(r.config.ActiveHours.Timezone)
		if err == nil {
			location = loc
		}
	}

	now = now.In(location)

	start, _ := time.Parse("15:04", r.config.ActiveHours.Start)
	end, _ := time.Parse("15:04", r.config.ActiveHours.End)

	nowTime := time.Date(0, 1, 1, now.Hour(), now.Minute(), 0, 0, location)
	startTime := time.Date(0, 1, 1, start.Hour(), start.Minute(), 0, 0, location)
	endTime := time.Date(0, 1, 1, end.Hour(), end.Minute(), 0, 0, location)

	return nowTime.After(startTime) && nowTime.Before(endTime)
}

func (r *HeartbeatRunnerImpl) checkExecCompletionEvents() bool {
	return false
}

func (r *HeartbeatRunnerImpl) checkCronEvents() bool {
	return false
}

func (r *HeartbeatRunnerImpl) processHeartbeat(reason string) error {
	return nil
}