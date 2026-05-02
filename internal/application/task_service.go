package application

import (
	"crypto/rand"
	"encoding/hex"
	"time"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

const DEFAULT_TASK_RETENTION_MS = 7 * 24 * 60 * 60 * 1000

// TaskService 任务服务实现
type TaskService struct {
	repo   domain.TaskRepository
	logger *infrastructure.Logger
}

// NewTaskService 创建任务服务实例
func NewTaskService(repo domain.TaskRepository, logger *infrastructure.Logger) *TaskService {
	return &TaskService{
		repo:   repo,
		logger: logger,
	}
}

// generateTaskId 生成任务ID
func generateTaskId() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return time.Now().Format("20060102150405") + hex.EncodeToString([]byte{0})
	}
	return hex.EncodeToString(bytes)
}

// CreateTask 创建任务
func (s *TaskService) CreateTask(task *domain.Task) error {
	s.logger.Info("Creating task: %s", task.Task)
	
	// 生成任务ID
	if task.TaskId == "" {
		task.TaskId = generateTaskId()
	}
	
	// 设置默认值
	task.CreatedAt = time.Now().UnixMilli()
	task.LastEventAt = time.Now().UnixMilli()
	
	if task.Status == "" {
		task.Status = domain.TaskStatusQueued
	}
	
	if task.ScopeKind == "" {
		task.ScopeKind = domain.TaskScopeSystem
	}
	
	if task.Runtime == "" {
		task.Runtime = domain.TaskRuntimeCLI
	}
	
	if task.DeliveryStatus == "" {
		task.DeliveryStatus = domain.TaskDeliveryStatusNotApplicable
	}
	
	if task.NotifyPolicy == "" {
		task.NotifyPolicy = domain.TaskNotifyPolicyDoneOnly
	}
	
	// 初始化默认配置和元数据
	if task.Config == nil {
		task.Config = make(map[string]interface{})
	}
	
	if task.Metadata == nil {
		task.Metadata = make(map[string]interface{})
	}
	
	// 为终端状态设置清理时间
	if s.isTerminalStatus(task.Status) && task.CleanupAfter == 0 {
		task.CleanupAfter = task.LastEventAt + DEFAULT_TASK_RETENTION_MS
	}
	
	return s.repo.Create(task)
}

// UpdateTask 更新任务
func (s *TaskService) UpdateTask(task *domain.Task) error {
	s.logger.Info("Updating task: %s", task.TaskId)
	task.LastEventAt = time.Now().UnixMilli()
	
	// 为终端状态设置清理时间
	if s.isTerminalStatus(task.Status) && task.CleanupAfter == 0 {
		task.CleanupAfter = task.LastEventAt + DEFAULT_TASK_RETENTION_MS
	}
	
	return s.repo.Update(task)
}

// DeleteTask 删除任务
func (s *TaskService) DeleteTask(taskId string) error {
	s.logger.Info("Deleting task: %s", taskId)
	return s.repo.Delete(taskId)
}

// GetTask 获取任务
func (s *TaskService) GetTask(taskId string) (*domain.Task, error) {
	s.logger.Info("Getting task: %s", taskId)
	return s.repo.Get(taskId)
}

// ListTasks 列出所有任务
func (s *TaskService) ListTasks() ([]*domain.Task, error) {
	s.logger.Info("Listing tasks")
	return s.repo.List()
}

// ListTasksByStatus 按状态列出任务
func (s *TaskService) ListTasksByStatus(status domain.TaskStatus) ([]*domain.Task, error) {
	s.logger.Info("Listing tasks by status: %s", status)
	return s.repo.ListByStatus(status)
}

// ListTasksByRunId 按运行ID列出任务
func (s *TaskService) ListTasksByRunId(runId string) ([]*domain.Task, error) {
	s.logger.Info("Listing tasks by runId: %s", runId)
	return s.repo.GetByRunId(runId)
}

// ListTasksByOwnerKey 按所有者密钥列出任务
func (s *TaskService) ListTasksByOwnerKey(ownerKey string) ([]*domain.Task, error) {
	s.logger.Info("Listing tasks by ownerKey: %s", ownerKey)
	return s.repo.GetByOwnerKey(ownerKey)
}

// StartTask 开始任务
func (s *TaskService) StartTask(taskId string) error {
	s.logger.Info("Starting task: %s", taskId)
	task, err := s.repo.Get(taskId)
	if err != nil {
		return err
	}
	
	task.Status = domain.TaskStatusRunning
	task.StartedAt = time.Now().UnixMilli()
	task.LastEventAt = time.Now().UnixMilli()
	
	return s.repo.Update(task)
}

// CompleteTask 完成任务
func (s *TaskService) CompleteTask(taskId string, summary string) error {
	s.logger.Info("Completing task: %s", taskId)
	task, err := s.repo.Get(taskId)
	if err != nil {
		return err
	}
	
	task.Status = domain.TaskStatusSucceeded
	task.EndedAt = time.Now().UnixMilli()
	task.LastEventAt = time.Now().UnixMilli()
	task.TerminalSummary = summary
	task.TerminalOutcome = domain.TaskTerminalOutcomeSucceeded
	task.CleanupAfter = task.LastEventAt + DEFAULT_TASK_RETENTION_MS
	
	return s.repo.Update(task)
}

// FailTask 失败任务
func (s *TaskService) FailTask(taskId string, errorMsg string) error {
	s.logger.Info("Failing task: %s", taskId)
	task, err := s.repo.Get(taskId)
	if err != nil {
		return err
	}
	
	task.Status = domain.TaskStatusFailed
	task.EndedAt = time.Now().UnixMilli()
	task.LastEventAt = time.Now().UnixMilli()
	task.Error = errorMsg
	task.CleanupAfter = task.LastEventAt + DEFAULT_TASK_RETENTION_MS
	
	return s.repo.Update(task)
}

// CancelTask 取消任务
func (s *TaskService) CancelTask(taskId string) error {
	s.logger.Info("Cancelling task: %s", taskId)
	task, err := s.repo.Get(taskId)
	if err != nil {
		return err
	}
	
	task.Status = domain.TaskStatusCancelled
	task.EndedAt = time.Now().UnixMilli()
	task.LastEventAt = time.Now().UnixMilli()
	task.CleanupAfter = task.LastEventAt + DEFAULT_TASK_RETENTION_MS
	
	return s.repo.Update(task)
}

// TimeoutTask 超时任务
func (s *TaskService) TimeoutTask(taskId string) error {
	s.logger.Info("Timing out task: %s", taskId)
	task, err := s.repo.Get(taskId)
	if err != nil {
		return err
	}
	
	task.Status = domain.TaskStatusTimedOut
	task.EndedAt = time.Now().UnixMilli()
	task.LastEventAt = time.Now().UnixMilli()
	task.CleanupAfter = task.LastEventAt + DEFAULT_TASK_RETENTION_MS
	
	return s.repo.Update(task)
}

// MarkTaskLost 标记任务丢失
func (s *TaskService) MarkTaskLost(taskId string, errorMsg string) error {
	s.logger.Info("Marking task as lost: %s", taskId)
	task, err := s.repo.Get(taskId)
	if err != nil {
		return err
	}
	
	task.Status = domain.TaskStatusLost
	task.EndedAt = time.Now().UnixMilli()
	task.LastEventAt = time.Now().UnixMilli()
	task.Error = errorMsg
	task.CleanupAfter = task.LastEventAt + DEFAULT_TASK_RETENTION_MS
	
	return s.repo.Update(task)
}

// UpdateTaskProgress 更新任务进度
func (s *TaskService) UpdateTaskProgress(taskId string, progressSummary string) error {
	s.logger.Info("Updating task progress: %s", taskId)
	task, err := s.repo.Get(taskId)
	if err != nil {
		return err
	}
	
	task.ProgressSummary = progressSummary
	task.LastEventAt = time.Now().UnixMilli()
	
	return s.repo.Update(task)
}

// UpdateTaskConfig 更新任务配置
func (s *TaskService) UpdateTaskConfig(taskId string, config map[string]interface{}) error {
	s.logger.Info("Updating task config: %s", taskId)
	task, err := s.repo.Get(taskId)
	if err != nil {
		return err
	}
	
	task.Config = config
	task.LastEventAt = time.Now().UnixMilli()
	
	return s.repo.Update(task)
}

// UpdateTaskMetadata 更新任务元数据
func (s *TaskService) UpdateTaskMetadata(taskId string, metadata map[string]interface{}) error {
	s.logger.Info("Updating task metadata: %s", taskId)
	task, err := s.repo.Get(taskId)
	if err != nil {
		return err
	}
	
	task.Metadata = metadata
	task.LastEventAt = time.Now().UnixMilli()
	
	return s.repo.Update(task)
}

// GetTaskCount 获取任务总数
func (s *TaskService) GetTaskCount() (int, error) {
	s.logger.Info("Getting task count")
	return s.repo.Count()
}

// CleanupExpiredTasks 清理过期任务
func (s *TaskService) CleanupExpiredTasks() error {
	s.logger.Info("Cleaning up expired tasks")
	return s.repo.CleanupExpired()
}

// GetTaskStats 获取任务统计信息
func (s *TaskService) GetTaskStats() (map[string]interface{}, error) {
	s.logger.Info("Getting task stats")
	
	// 获取总会话数
	total, err := s.repo.Count()
	if err != nil {
		return nil, err
	}
	
	// 获取所有任务
	tasks, err := s.repo.List()
	if err != nil {
		return nil, err
	}
	
	// 统计各状态的任务数
	statusCount := make(map[string]int)
	for _, task := range tasks {
		statusCount[string(task.Status)]++
	}
	
	// 构建统计信息
	stats := map[string]interface{}{
		"total":       total,
		"status_count": statusCount,
		"timestamp":    time.Now().UnixMilli(),
	}
	
	return stats, nil
}

// isTerminalStatus 检查是否为终端状态
func (s *TaskService) isTerminalStatus(status domain.TaskStatus) bool {
	return status == domain.TaskStatusSucceeded ||
		status == domain.TaskStatusFailed ||
		status == domain.TaskStatusTimedOut ||
		status == domain.TaskStatusCancelled ||
		status == domain.TaskStatusLost
}
