package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/openclaw/mobot/internal/infrastructure"
	"github.com/openclaw/mobot/internal/scheduler"
	"github.com/openclaw/mobot/internal/task"
	"github.com/openclaw/mobot/internal/umb"
)

// SchedulerService 调度器服务
type SchedulerService struct {
	logger         *infrastructure.Logger
	umbClient      *umb.Client
	scheduler      *scheduler.Scheduler
	taskScheduler  *task.Scheduler
	running        bool
	mu             sync.RWMutex
}

// NewSchedulerService 创建调度器服务
func NewSchedulerService(logger *infrastructure.Logger, umbClient *umb.Client) *SchedulerService {
	s := &SchedulerService{
		logger:    logger,
		umbClient: umbClient,
		running:   false,
	}
	
	// 初始化主调度器
	if umbClient != nil {
		s.scheduler = scheduler.NewScheduler(umbClient)
	}
	
	// 初始化任务调度器
	s.taskScheduler = task.NewScheduler(logger)
	
	// 注册任务处理器
	s.registerTaskHandlers()
	
	return s
}

// registerTaskHandlers 注册任务处理器
func (s *SchedulerService) registerTaskHandlers() {
	s.taskScheduler.RegisterHandler(task.TaskTypeCron, s.handleCronTask)
	s.taskScheduler.RegisterHandler(task.TaskTypeOneShot, s.handleOneShotTask)
	s.taskScheduler.RegisterHandler(task.TaskTypeHeartbeat, s.handleHeartbeatTask)
	s.taskScheduler.RegisterHandler(task.TaskTypePeriodic, s.handlePeriodicTask)
}

// handleCronTask 处理 cron 任务
func (s *SchedulerService) handleCronTask(ctx context.Context, t *task.Task) error {
	s.logger.Info("Executing cron task: %s", t.Name)
	return s.executeTask(t)
}

// handleOneShotTask 处理一次性任务
func (s *SchedulerService) handleOneShotTask(ctx context.Context, t *task.Task) error {
	s.logger.Info("Executing one-shot task: %s", t.Name)
	return s.executeTask(t)
}

// handleHeartbeatTask 处理心跳任务
func (s *SchedulerService) handleHeartbeatTask(ctx context.Context, t *task.Task) error {
	s.logger.Info("Executing heartbeat task: %s", t.Name)
	return s.executeTask(t)
}

// handlePeriodicTask 处理周期性任务
func (s *SchedulerService) handlePeriodicTask(ctx context.Context, t *task.Task) error {
	s.logger.Info("Executing periodic task: %s", t.Name)
	return s.executeTask(t)
}

// executeTask 执行任务
func (s *SchedulerService) executeTask(t *task.Task) error {
	// 获取任务元数据中的执行信息
	action := t.Metadata["action"]
	topic := t.Metadata["topic"]
	
	if action != nil && topic != nil && s.umbClient != nil {
		// 通过 UMB 发布任务执行消息
		message := umb.Message{
			Type:    "task",
			Action:  action.(string),
			Payload: t.Metadata,
		}
		s.umbClient.Publish(topic.(string), message)
	}
	
	s.logger.Info("Task %s executed successfully", t.ID)
	return nil
}

// Start 启动调度器
func (s *SchedulerService) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.running {
		return fmt.Errorf("scheduler already running")
	}
	
	s.logger.Info("Starting scheduler service...")
	
	// 启动主调度器（如果存在）
	if s.scheduler != nil {
		if err := s.scheduler.Start(); err != nil {
			return fmt.Errorf("failed to start main scheduler: %w", err)
		}
	} else {
		s.logger.Info("UMB scheduler not available, skipping...")
	}
	
	// 启动任务调度器
	if err := s.taskScheduler.Start(); err != nil {
		if s.scheduler != nil {
			s.scheduler.Stop()
		}
		return fmt.Errorf("failed to start task scheduler: %w", err)
	}
	
	s.running = true
	s.logger.Info("Scheduler service started successfully")
	
	return nil
}

// Stop 停止调度器
func (s *SchedulerService) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if !s.running {
		return fmt.Errorf("scheduler not running")
	}
	
	s.logger.Info("Stopping scheduler service...")
	
	// 停止任务调度器
	if err := s.taskScheduler.Stop(); err != nil {
		s.logger.Error("Error stopping task scheduler: %v", err)
	}
	
	// 停止主调度器（如果存在）
	if s.scheduler != nil {
		s.scheduler.Stop()
	}
	
	s.running = false
	s.logger.Info("Scheduler service stopped successfully")
	
	return nil
}

// Status 获取调度器状态
func (s *SchedulerService) Status() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// 获取任务调度器统计
	taskStats := s.taskScheduler.GetTaskStats()
	
	// 获取作业数量（如果调度器存在）
	jobsCount := 0
	if s.scheduler != nil {
		jobsCount = len(s.scheduler.ListJobs(true))
	}
	
	return map[string]interface{}{
		"running":    s.running,
		"uptime":     time.Since(time.Now()).String(), // 简化实现
		"task_stats": taskStats,
		"jobs_count": jobsCount,
	}
}

// AddTask 添加任务
func (s *SchedulerService) AddTask(t *task.Task) error {
	return s.taskScheduler.RegisterTask(t)
}

// RemoveTask 删除任务
func (s *SchedulerService) RemoveTask(taskID string) error {
	return s.taskScheduler.UnregisterTask(taskID)
}

// GetTask 获取任务
func (s *SchedulerService) GetTask(taskID string) (*task.Task, error) {
	return s.taskScheduler.GetTask(taskID)
}

// ListTasks 列出任务
func (s *SchedulerService) ListTasks() []*task.Task {
	return s.taskScheduler.ListTasks()
}

// ListTasksByType 按类型列出任务
func (s *SchedulerService) ListTasksByType(taskType task.TaskType) []*task.Task {
	return s.taskScheduler.ListTasksByType(taskType)
}

// ListTasksByStatus 按状态列出任务
func (s *SchedulerService) ListTasksByStatus(status task.TaskStatus) []*task.Task {
	return s.taskScheduler.ListTasksByStatus(status)
}

// UpdateTask 更新任务
func (s *SchedulerService) UpdateTask(t *task.Task) error {
	return s.taskScheduler.UpdateTask(t)
}

// CancelTask 取消任务
func (s *SchedulerService) CancelTask(taskID string) error {
	return s.taskScheduler.CancelTask(taskID)
}

// TriggerTask 手动触发任务
func (s *SchedulerService) TriggerTask(taskID string) error {
	return s.taskScheduler.TriggerTask(taskID)
}

// AddJob 添加定时任务
func (s *SchedulerService) AddJob(job *scheduler.Job) error {
	if s.scheduler == nil {
		return fmt.Errorf("UMB scheduler not initialized")
	}
	return s.scheduler.AddJob(job)
}

// RemoveJob 删除定时任务
func (s *SchedulerService) RemoveJob(jobID string) error {
	if s.scheduler == nil {
		return fmt.Errorf("UMB scheduler not initialized")
	}
	return s.scheduler.RemoveJob(jobID)
}

// UpdateJob 更新定时任务
func (s *SchedulerService) UpdateJob(jobID string, patch map[string]interface{}) error {
	if s.scheduler == nil {
		return fmt.Errorf("UMB scheduler not initialized")
	}
	return s.scheduler.UpdateJob(jobID, patch)
}

// GetJob 获取定时任务
func (s *SchedulerService) GetJob(jobID string) (*scheduler.Job, error) {
	if s.scheduler == nil {
		return nil, fmt.Errorf("UMB scheduler not initialized")
	}
	return s.scheduler.GetJob(jobID)
}

// ListJobs 列出定时任务
func (s *SchedulerService) ListJobs(includeDisabled bool) []scheduler.Job {
	if s.scheduler == nil {
		return nil
	}
	return s.scheduler.ListJobs(includeDisabled)
}

// RunJob 运行定时任务
func (s *SchedulerService) RunJob(jobID string, mode string) error {
	if s.scheduler == nil {
		return fmt.Errorf("UMB scheduler not initialized")
	}
	return s.scheduler.RunJob(jobID, mode)
}