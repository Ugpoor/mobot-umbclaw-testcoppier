package task

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// TaskType 任务类型
type TaskType string

const (
	TaskTypeCron      TaskType = "cron"
	TaskTypeOneShot   TaskType = "one_shot"
	TaskTypeHeartbeat TaskType = "heartbeat"
	TaskTypePeriodic  TaskType = "periodic"
)

// TaskStatus 任务状态
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusRunning    TaskStatus = "running"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
	TaskStatusCancelled  TaskStatus = "cancelled"
)

// Task 任务结构
type Task struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Type        TaskType               `json:"type"`
	Status      TaskStatus             `json:"status"`
	Schedule    string                 `json:"schedule"` // cron 表达式
	Interval    time.Duration          `json:"interval"`
	NextRun     time.Time              `json:"next_run"`
	LastRun     time.Time              `json:"last_run"`
	LastStatus  TaskStatus             `json:"last_status"`
	Error       string                 `json:"error"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// TaskFunc 任务执行函数
type TaskFunc func(ctx context.Context, task *Task) error

// Scheduler 调度器
type Scheduler struct {
	tasks      map[string]*Task
	handlers   map[TaskType]TaskFunc
	mu         sync.RWMutex
	running    bool
	ctx        context.Context
	cancel     context.CancelFunc
	ticker     *time.Ticker
	logger     Logger
	dataDir    string
}

// Logger 日志接口
type Logger interface {
	Info(message string, args ...interface{})
	Error(message string, args ...interface{})
	Warn(message string, args ...interface{})
	Debug(message string, args ...interface{})
}

// NewScheduler 创建调度器实例
func NewScheduler(logger Logger) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())

	scheduler := &Scheduler{
		tasks:    make(map[string]*Task),
		handlers: make(map[TaskType]TaskFunc),
		running:  false,
		ctx:      ctx,
		cancel:   cancel,
		logger:   logger,
		dataDir:  "./data/tasks",
	}

	// 加载持久化的任务
	scheduler.loadTasks()

	return scheduler
}

// loadTasks 从文件加载任务
func (s *Scheduler) loadTasks() {
	os.MkdirAll(s.dataDir, 0755)

	files, err := os.ReadDir(s.dataDir)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		s.logger.Error("Failed to read tasks directory: %v", err)
		return
	}

	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}

		path := filepath.Join(s.dataDir, file.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			s.logger.Warn("Failed to read task file %s: %v", file.Name(), err)
			continue
		}

		var task Task
		if err := json.Unmarshal(data, &task); err != nil {
			s.logger.Warn("Failed to unmarshal task %s: %v", file.Name(), err)
			continue
		}

		s.tasks[task.ID] = &task
		s.logger.Info("Loaded task: %s", task.Name)
	}

	s.logger.Info("Loaded %d tasks from storage", len(s.tasks))
}

// saveTask 保存单个任务到文件
func (s *Scheduler) saveTask(task *Task) error {
	os.MkdirAll(s.dataDir, 0755)

	path := filepath.Join(s.dataDir, task.ID+".json")
	data, err := json.Marshal(task)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// deleteTaskFile 删除任务文件
func (s *Scheduler) deleteTaskFile(taskID string) error {
	path := filepath.Join(s.dataDir, taskID+".json")
	return os.Remove(path)
}

// RegisterTask 注册任务
func (s *Scheduler) RegisterTask(task *Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task.ID == "" {
		return fmt.Errorf("task ID is required")
	}

	if task.Name == "" {
		return fmt.Errorf("task name is required")
	}

	if task.Type == "" {
		return fmt.Errorf("task type is required")
	}

	// 检查任务类型是否有处理器
	if _, ok := s.handlers[task.Type]; !ok {
		return fmt.Errorf("no handler registered for task type: %s", task.Type)
	}

	// 设置默认值
	if task.Status == "" {
		task.Status = TaskStatusPending
	}

	if task.CreatedAt.IsZero() {
		task.CreatedAt = time.Now()
	}

	if task.UpdatedAt.IsZero() {
		task.UpdatedAt = time.Now()
	}

	// 计算下次运行时间
	s.calculateNextRun(task)

	s.tasks[task.ID] = task
	s.logger.Info("Task registered: %s (type: %s)", task.Name, task.Type)

	// 持久化任务
	if err := s.saveTask(task); err != nil {
		s.logger.Error("Failed to save task: %v", err)
	}

	return nil
}

// UnregisterTask 注销任务
func (s *Scheduler) UnregisterTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[taskID]; !exists {
		return fmt.Errorf("task not found: %s", taskID)
	}

	delete(s.tasks, taskID)
	s.logger.Info("Task unregistered: %s", taskID)

	// 删除持久化文件
	if err := s.deleteTaskFile(taskID); err != nil {
		s.logger.Warn("Failed to delete task file: %v", err)
	}

	return nil
}

// Start 启动调度器
func (s *Scheduler) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return nil
	}

	s.running = true
	s.ticker = time.NewTicker(1 * time.Second)

	go s.run()
	s.logger.Info("Scheduler started")

	return nil
}

// Stop 停止调度器
func (s *Scheduler) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return nil
	}

	s.running = false
	s.cancel()

	if s.ticker != nil {
		s.ticker.Stop()
	}

	s.logger.Info("Scheduler stopped")

	return nil
}

// RegisterHandler 注册任务处理器
func (s *Scheduler) RegisterHandler(taskType TaskType, handler TaskFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.handlers[taskType] = handler
	s.logger.Info("Handler registered for task type: %s", taskType)
}

// GetTask 获取任务
func (s *Scheduler) GetTask(taskID string) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}

	return task, nil
}

// ListTasks 列出所有任务
func (s *Scheduler) ListTasks() []*Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]*Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}

	return tasks
}

// ListTasksByType 按类型列出任务
func (s *Scheduler) ListTasksByType(taskType TaskType) []*Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var tasks []*Task
	for _, task := range s.tasks {
		if task.Type == taskType {
			tasks = append(tasks, task)
		}
	}

	return tasks
}

// ListTasksByStatus 按状态列出任务
func (s *Scheduler) ListTasksByStatus(status TaskStatus) []*Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var tasks []*Task
	for _, task := range s.tasks {
		if task.Status == status {
			tasks = append(tasks, task)
		}
	}

	return tasks
}

// run 运行调度器
func (s *Scheduler) run() {
	for {
		select {
		case <-s.ticker.C:
			s.checkTasks()
		case <-s.ctx.Done():
			return
		}
	}
}

// checkTasks 检查任务
func (s *Scheduler) checkTasks() {
	s.mu.RLock()
	tasks := make([]*Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	s.mu.RUnlock()

	for _, task := range tasks {
		if s.shouldRun(task) {
			go s.runTask(task)
		}
	}
}

// shouldRun 检查任务是否应该运行
func (s *Scheduler) shouldRun(task *Task) bool {
	if task.Status == TaskStatusRunning {
		return false
	}

	return time.Now().After(task.NextRun)
}

// runTask 运行任务
func (s *Scheduler) runTask(task *Task) {
	s.mu.Lock()
	task.Status = TaskStatusRunning
	task.UpdatedAt = time.Now()
	s.mu.Unlock()

	s.logger.Info("Running task: %s (ID: %s)", task.Name, task.ID)

	handler, exists := s.handlers[task.Type]
	if !exists {
		s.mu.Lock()
		task.Status = TaskStatusFailed
		task.Error = "no handler registered"
		task.UpdatedAt = time.Now()
		task.LastRun = time.Now()
		task.LastStatus = TaskStatusFailed
		s.mu.Unlock()

		s.logger.Error("Task %s failed: no handler registered", task.ID)
		return
	}

	err := handler(s.ctx, task)

	s.mu.Lock()
	task.LastRun = time.Now()
	task.UpdatedAt = time.Now()

	if err != nil {
		task.Status = TaskStatusFailed
		task.Error = err.Error()
		task.LastStatus = TaskStatusFailed
		s.logger.Error("Task %s failed: %v", task.ID, err)
	} else {
		task.Status = TaskStatusCompleted
		task.Error = ""
		task.LastStatus = TaskStatusCompleted
		s.logger.Info("Task %s completed successfully", task.ID)
	}

	// 计算下次运行时间
	s.calculateNextRun(task)
	s.mu.Unlock()
}

// parseCronExpression 解析 cron 表达式
// 简单实现，支持基本的 cron 格式：分 时 日 月 周
func (s *Scheduler) parseCronExpression(expression string) (time.Time, error) {
	// 这里实现一个简单的 cron 表达式解析
	// 实际生产环境中应该使用更完善的 cron 解析库
	parts := strings.Fields(expression)
	if len(parts) != 5 {
		return time.Time{}, fmt.Errorf("invalid cron expression: %s", expression)
	}

	// 简单实现：假设表达式为 "0 0 * * *" (每天午夜运行)
	// 实际实现应该解析每个字段并计算下次运行时间
	now := time.Now()
	nextRun := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	
	// 如果当前时间已经过了今天的午夜，设置为明天的午夜
	if now.After(nextRun) {
		nextRun = nextRun.Add(24 * time.Hour)
	}

	return nextRun, nil
}

// calculateNextRun 计算下次运行时间
func (s *Scheduler) calculateNextRun(task *Task) {
	switch task.Type {
	case TaskTypeCron:
		// 实现 cron 表达式解析
		if task.Schedule != "" {
			nextRun, err := s.parseCronExpression(task.Schedule)
			if err != nil {
				s.logger.Error("Invalid cron expression: %v", err)
				task.NextRun = time.Now().Add(1 * time.Minute)
			} else {
				task.NextRun = nextRun
			}
		} else {
			task.NextRun = time.Now().Add(1 * time.Minute)
		}
	case TaskTypeOneShot:
		// 一次性任务，不再运行
		task.NextRun = time.Time{}
	case TaskTypeHeartbeat:
		if task.Interval > 0 {
			task.NextRun = time.Now().Add(task.Interval)
		} else {
			task.NextRun = time.Now().Add(30 * time.Second)
		}
	case TaskTypePeriodic:
		if task.Interval > 0 {
			task.NextRun = time.Now().Add(task.Interval)
		} else {
			task.NextRun = time.Now().Add(1 * time.Minute)
		}
	default:
		task.NextRun = time.Now().Add(1 * time.Minute)
	}
}

// UpdateTask 更新任务
func (s *Scheduler) UpdateTask(task *Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, exists := s.tasks[task.ID]
	if !exists {
		return fmt.Errorf("task not found: %s", task.ID)
	}

	task.CreatedAt = existing.CreatedAt
	task.UpdatedAt = time.Now()

	s.calculateNextRun(task)
	s.tasks[task.ID] = task
	s.logger.Info("Task updated: %s", task.ID)

	// 持久化任务
	if err := s.saveTask(task); err != nil {
		s.logger.Error("Failed to save task: %v", err)
	}

	return nil
}

// CancelTask 取消任务
func (s *Scheduler) CancelTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskID]
	if !exists {
		return fmt.Errorf("task not found: %s", taskID)
	}

	task.Status = TaskStatusCancelled
	task.UpdatedAt = time.Now()
	s.tasks[taskID] = task
	s.logger.Info("Task cancelled: %s", taskID)

	// 持久化任务
	if err := s.saveTask(task); err != nil {
		s.logger.Error("Failed to save task: %v", err)
	}

	return nil
}

// GetTaskStats 获取任务统计信息
func (s *Scheduler) GetTaskStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := make(map[string]interface{})
	statusCounts := make(map[string]int)
	typeCounts := make(map[string]int)

	for _, task := range s.tasks {
		statusCounts[string(task.Status)]++
		typeCounts[string(task.Type)]++
	}

	stats["total"] = len(s.tasks)
	stats["status"] = statusCounts
	stats["types"] = typeCounts

	return stats
}

// TriggerTask 手动触发任务
func (s *Scheduler) TriggerTask(taskID string) error {
	task, err := s.GetTask(taskID)
	if err != nil {
		return err
	}

	go s.runTask(task)
	s.logger.Info("Task triggered manually: %s", taskID)

	return nil
}
