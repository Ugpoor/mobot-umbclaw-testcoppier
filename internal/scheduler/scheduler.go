package scheduler

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/openclaw/mobot/internal/umb"
)

// Job 定时任务结构
type Job struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Schedule    string                 `json:"schedule"` // cron 表达式
	Enabled     bool                   `json:"enabled"`
	LastRun     int64                  `json:"last_run,omitempty"`
	NextRun     int64                  `json:"next_run,omitempty"`
	Status      string                 `json:"status"` // idle, running, completed, failed
	Error       string                 `json:"error,omitempty"`
	Payload     map[string]interface{} `json:"payload"`
	Metadata    map[string]string      `json:"metadata"`
	CreatedAt   int64                  `json:"created_at"`
	UpdatedAt   int64                  `json:"updated_at"`
}

// JobEvent 任务事件
type JobEvent struct {
	JobID     string    `json:"job_id"`
	EventType string    `json:"event_type"`
	Message   string    `json:"message"`
	Timestamp int64     `json:"timestamp"`
	Payload   map[string]interface{} `json:"payload,omitempty"`
}

// Scheduler 调度器
type Scheduler struct {
	umbClient       *umb.Client
	commandHandlers map[string]func(umb.Message) umb.Message
	jobs            map[string]*Job
	events          []JobEvent
	timers          map[string]*time.Timer
	mu              sync.RWMutex
	running         bool
}

// NewScheduler 创建调度器
func NewScheduler(umbClient *umb.Client) *Scheduler {
	scheduler := &Scheduler{
		umbClient:       umbClient,
		commandHandlers: make(map[string]func(umb.Message) umb.Message),
		jobs:            make(map[string]*Job),
		events:          []JobEvent{},
		timers:          make(map[string]*time.Timer),
		running:         false,
	}

	// 注册命令处理函数
	scheduler.registerCommandHandlers()

	// 订阅请求消息
	umbClient.Subscribe("mobot/request", scheduler.handleRequest)

	return scheduler
}

// Start 启动调度器
func (s *Scheduler) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.running {
		return fmt.Errorf("scheduler already running")
	}
	
	s.running = true
	s.addEvent("scheduler", "started", "Scheduler started")
	
	// 启动所有启用的任务
	for id, job := range s.jobs {
		if job.Enabled {
			s.scheduleJob(id)
		}
	}
	
	return nil
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if !s.running {
		return
	}
	
	// 停止所有定时器
	for id, timer := range s.timers {
		timer.Stop()
		delete(s.timers, id)
	}
	
	s.running = false
	s.addEvent("scheduler", "stopped", "Scheduler stopped")
}

// AddJob 添加任务
func (s *Scheduler) AddJob(job *Job) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if _, exists := s.jobs[job.ID]; exists {
		return fmt.Errorf("job already exists: %s", job.ID)
	}
	
	// 设置默认值
	if job.CreatedAt == 0 {
		job.CreatedAt = time.Now().Unix()
	}
	if job.UpdatedAt == 0 {
		job.UpdatedAt = time.Now().Unix()
	}
	if job.Status == "" {
		job.Status = "idle"
	}
	if job.Metadata == nil {
		job.Metadata = make(map[string]string)
	}
	if job.Payload == nil {
		job.Payload = make(map[string]interface{})
	}
	
	s.jobs[job.ID] = job
	s.addEvent(job.ID, "created", "Job created")
	
	// 如果调度器正在运行且任务已启用，调度任务
	if s.running && job.Enabled {
		s.scheduleJob(job.ID)
	}
	
	return nil
}

// UpdateJob 更新任务
func (s *Scheduler) UpdateJob(id string, patch map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	job, ok := s.jobs[id]
	if !ok {
		return fmt.Errorf("job not found: %s", id)
	}
	
	// 应用更新
	if name, ok := patch["name"].(string); ok {
		job.Name = name
	}
	if description, ok := patch["description"].(string); ok {
		job.Description = description
	}
	if schedule, ok := patch["schedule"].(string); ok {
		job.Schedule = schedule
	}
	if enabled, ok := patch["enabled"].(bool); ok {
		job.Enabled = enabled
	}
	if payload, ok := patch["payload"].(map[string]interface{}); ok {
		job.Payload = payload
	}
	if metadata, ok := patch["metadata"].(map[string]string); ok {
		job.Metadata = metadata
	}
	
	job.UpdatedAt = time.Now().Unix()
	s.addEvent(id, "updated", "Job updated")
	
	// 重新调度任务
	if s.running {
		if timer, exists := s.timers[id]; exists {
			timer.Stop()
			delete(s.timers, id)
		}
		if job.Enabled {
			s.scheduleJob(id)
		}
	}
	
	return nil
}

// RemoveJob 删除任务
func (s *Scheduler) RemoveJob(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	_, ok := s.jobs[id]
	if !ok {
		return fmt.Errorf("job not found: %s", id)
	}
	
	// 停止定时器
	if timer, exists := s.timers[id]; exists {
		timer.Stop()
		delete(s.timers, id)
	}
	
	delete(s.jobs, id)
	s.addEvent(id, "deleted", "Job deleted")
	
	return nil
}

// ListJobs 列出所有任务
func (s *Scheduler) ListJobs(includeDisabled bool) []Job {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	jobs := []Job{}
	for _, job := range s.jobs {
		if includeDisabled || job.Enabled {
			jobs = append(jobs, *job)
		}
	}
	return jobs
}

// GetJob 获取任务
func (s *Scheduler) GetJob(id string) (*Job, error) {
	s.mu.RLock()
	job, ok := s.jobs[id]
	s.mu.RUnlock()
	
	if !ok {
		return nil, fmt.Errorf("job not found: %s", id)
	}
	return job, nil
}

// RunJob 运行任务
func (s *Scheduler) RunJob(id string, mode string) error {
	s.mu.Lock()
	job, ok := s.jobs[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("job not found: %s", id)
	}
	
	// 更新任务状态
	job.Status = "running"
	job.LastRun = time.Now().Unix()
	s.addEvent(id, "started", "Job started")
	s.mu.Unlock()
	
	// 异步执行任务
	go func() {
		err := s.executeJob(job)
		
		s.mu.Lock()
		defer s.mu.Unlock()
		
		if err != nil {
			job.Status = "failed"
			job.Error = err.Error()
			s.addEvent(id, "failed", fmt.Sprintf("Job failed: %v", err))
		} else {
			job.Status = "completed"
			s.addEvent(id, "completed", "Job completed")
		}
		
		// 重新调度任务
		if s.running && job.Enabled {
			s.scheduleJob(id)
		}
	}()
	
	return nil
}

// scheduleJob 调度任务
func (s *Scheduler) scheduleJob(id string) {
	job, ok := s.jobs[id]
	if !ok || !job.Enabled {
		return
	}
	
	// 计算下次运行时间
	nextRun := s.calculateNextRun(job.Schedule)
	if nextRun == 0 {
		s.addEvent(id, "error", "Invalid schedule format")
		return
	}
	
	job.NextRun = nextRun
	
	// 设置定时器
	duration := time.Until(time.Unix(nextRun, 0))
	if duration < 0 {
		// 如果下次运行时间已过，立即执行
		s.RunJob(id, "due")
		return
	}
	
	timer := time.AfterFunc(duration, func() {
		s.RunJob(id, "due")
	})
	
	// 停止旧定时器（如果存在）
	if oldTimer, exists := s.timers[id]; exists {
		oldTimer.Stop()
	}
	
	s.timers[id] = timer
	s.addEvent(id, "scheduled", fmt.Sprintf("Job scheduled for %s", time.Unix(nextRun, 0).Format(time.RFC3339)))
}

// calculateNextRun 计算下次运行时间
func (s *Scheduler) calculateNextRun(schedule string) int64 {
	// 解析 cron 表达式
	nextRun, err := s.parseCronExpression(schedule)
	if err != nil {
		s.addEvent("scheduler", "error", fmt.Sprintf("Invalid cron expression: %s", schedule))
		return time.Now().Add(time.Minute).Unix()
	}
	return nextRun.Unix()
}

// parseCronExpression 解析 cron 表达式
// 支持标准 cron 格式：分 时 日 月 周
func (s *Scheduler) parseCronExpression(expression string) (time.Time, error) {
	parts := strings.Fields(expression)
	if len(parts) != 5 {
		return time.Time{}, fmt.Errorf("invalid cron expression: expected 5 fields, got %d", len(parts))
	}

	now := time.Now()
	nextRun := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// 解析分钟
	minute, err := parseCronField(parts[0], 0, 59)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid minute field: %v", err)
	}

	// 解析小时
	hour, err := parseCronField(parts[1], 0, 23)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid hour field: %v", err)
	}

	// 解析日期（简化实现）
	_ = parseDayOfMonth(parts[2])

	// 解析月份（简化实现）
	_ = parseMonth(parts[3])

	// 解析星期（简化实现）
	_ = parts[4] // 星期字段暂不处理

	// 设置时间
	nextRun = nextRun.Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)

	// 如果今天已经过了这个时间，设置为明天
	if nextRun.Before(now) {
		nextRun = nextRun.Add(24 * time.Hour)
	}

	return nextRun, nil
}

func parseCronField(field string, min, max int) (int, error) {
	if field == "*" {
		return min, nil
	}

	// 尝试解析数字
	var value int
	_, err := fmt.Sscanf(field, "%d", &value)
	if err != nil {
		return 0, fmt.Errorf("invalid field value: %s", field)
	}

	if value < min || value > max {
		return 0, fmt.Errorf("value %d out of range [%d, %d]", value, min, max)
	}

	return value, nil
}

func parseDayOfMonth(field string) int {
	if field == "*" {
		return 0
	}
	var day int
	fmt.Sscanf(field, "%d", &day)
	return day
}

func parseMonth(field string) int {
	if field == "*" {
		return 0
	}
	var month int
	fmt.Sscanf(field, "%d", &month)
	return month
}

// executeJob 执行任务
func (s *Scheduler) executeJob(job *Job) error {
	// 这里实现任务执行逻辑
	// 可以根据任务类型执行不同的操作
	
	// 示例：发送消息到指定主题
	topic := job.Metadata["topic"]
	if topic != "" {
		message := umb.Message{
			ID:       fmt.Sprintf("job-%s-%d", job.ID, time.Now().UnixNano()),
			Type:     "job",
			Action:   job.Metadata["action"],
			Payload:  job.Payload,
			Metadata: job.Metadata,
		}
		s.umbClient.Publish(topic, message)
	}
	
	// 模拟任务执行时间
	time.Sleep(1 * time.Second)
	
	return nil
}

// registerCommandHandlers 注册命令处理函数
func (s *Scheduler) registerCommandHandlers() {
	s.commandHandlers["echo"] = s.handleEcho
	s.commandHandlers["system_info"] = s.handleSystemInfo
	s.commandHandlers["list_jobs"] = s.handleListJobs
	s.commandHandlers["add_job"] = s.handleAddJob
	s.commandHandlers["update_job"] = s.handleUpdateJob
	s.commandHandlers["remove_job"] = s.handleRemoveJob
	s.commandHandlers["run_job"] = s.handleRunJob
}

// handleRequest 处理请求消息
func (s *Scheduler) handleRequest(topic string, message umb.Message) {
	action := message.Action

	// 查找命令处理函数
	handler, ok := s.commandHandlers[action]
	if !ok {
		// 处理未知命令
		response := umb.Message{
			ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
			Type:     "response",
			Action:   "error",
			Payload: map[string]interface{}{
				"error": "Unknown command",
			},
			Metadata: map[string]string{
				"request_id": message.ID,
			},
		}

		s.umbClient.Publish(fmt.Sprintf("mobot/response/%s", message.ID), response)
		return
	}

	// 处理命令
	response := handler(message)

	// 发送响应
	s.umbClient.Publish(fmt.Sprintf("mobot/response/%s", message.ID), response)
}

// handleEcho 处理 echo 命令
func (s *Scheduler) handleEcho(message umb.Message) umb.Message {
	payload := message.Payload

	return umb.Message{
		ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
		Type:     "response",
		Action:   "echo",
		Payload: map[string]interface{}{
			"message": payload["message"],
		},
		Metadata: map[string]string{
			"request_id": message.ID,
		},
	}
}

// handleSystemInfo 处理 system_info 命令
func (s *Scheduler) handleSystemInfo(message umb.Message) umb.Message {
	return umb.Message{
		ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
		Type:     "response",
		Action:   "system_info",
		Payload: map[string]interface{}{
			"version": "1.0.0",
			"status":  "ok",
			"time":    time.Now().Format(time.RFC3339),
			"jobs":    len(s.jobs),
			"running": s.running,
		},
		Metadata: map[string]string{
			"request_id": message.ID,
		},
	}
}

// handleListJobs 处理 list_jobs 命令
func (s *Scheduler) handleListJobs(message umb.Message) umb.Message {
	includeDisabled := message.Payload["include_disabled"].(bool)
	jobs := s.ListJobs(includeDisabled)

	return umb.Message{
		ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
		Type:     "response",
		Action:   "list_jobs",
		Payload: map[string]interface{}{
			"jobs": jobs,
		},
		Metadata: map[string]string{
			"request_id": message.ID,
		},
	}
}

// handleAddJob 处理 add_job 命令
func (s *Scheduler) handleAddJob(message umb.Message) umb.Message {
	payload := message.Payload
	jobData, ok := payload["job"].(map[string]interface{})
	if !ok {
		return umb.Message{
			ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
			Type:     "response",
			Action:   "error",
			Payload: map[string]interface{}{
				"error": "Invalid job data",
			},
			Metadata: map[string]string{
				"request_id": message.ID,
			},
		}
	}

	job := &Job{
		ID:          jobData["id"].(string),
		Name:        jobData["name"].(string),
		Description: jobData["description"].(string),
		Schedule:    jobData["schedule"].(string),
		Enabled:     jobData["enabled"].(bool),
		Payload:     jobData["payload"].(map[string]interface{}),
		Metadata:    jobData["metadata"].(map[string]string),
	}

	err := s.AddJob(job)
	if err != nil {
		return umb.Message{
			ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
			Type:     "response",
			Action:   "error",
			Payload: map[string]interface{}{
				"error": err.Error(),
			},
			Metadata: map[string]string{
				"request_id": message.ID,
			},
		}
	}

	return umb.Message{
		ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
		Type:     "response",
		Action:   "add_job",
		Payload: map[string]interface{}{
			"job": job,
		},
		Metadata: map[string]string{
			"request_id": message.ID,
		},
	}
}

// handleUpdateJob 处理 update_job 命令
func (s *Scheduler) handleUpdateJob(message umb.Message) umb.Message {
	payload := message.Payload
	id := payload["id"].(string)
	patch := payload["patch"].(map[string]interface{})

	err := s.UpdateJob(id, patch)
	if err != nil {
		return umb.Message{
			ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
			Type:     "response",
			Action:   "error",
			Payload: map[string]interface{}{
				"error": err.Error(),
			},
			Metadata: map[string]string{
				"request_id": message.ID,
			},
		}
	}

	job, _ := s.GetJob(id)
	return umb.Message{
		ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
		Type:     "response",
		Action:   "update_job",
		Payload: map[string]interface{}{
			"job": job,
		},
		Metadata: map[string]string{
			"request_id": message.ID,
		},
	}
}

// handleRemoveJob 处理 remove_job 命令
func (s *Scheduler) handleRemoveJob(message umb.Message) umb.Message {
	payload := message.Payload
	id := payload["id"].(string)

	err := s.RemoveJob(id)
	if err != nil {
		return umb.Message{
			ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
			Type:     "response",
			Action:   "error",
			Payload: map[string]interface{}{
				"error": err.Error(),
			},
			Metadata: map[string]string{
				"request_id": message.ID,
			},
		}
	}

	return umb.Message{
		ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
		Type:     "response",
		Action:   "remove_job",
		Payload: map[string]interface{}{
			"success": true,
		},
		Metadata: map[string]string{
			"request_id": message.ID,
		},
	}
}

// handleRunJob 处理 run_job 命令
func (s *Scheduler) handleRunJob(message umb.Message) umb.Message {
	payload := message.Payload
	id := payload["id"].(string)
	mode := payload["mode"].(string)

	err := s.RunJob(id, mode)
	if err != nil {
		return umb.Message{
			ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
			Type:     "response",
			Action:   "error",
			Payload: map[string]interface{}{
				"error": err.Error(),
			},
			Metadata: map[string]string{
				"request_id": message.ID,
			},
		}
	}

	return umb.Message{
		ID:       fmt.Sprintf("response-%d", time.Now().UnixNano()),
		Type:     "response",
		Action:   "run_job",
		Payload: map[string]interface{}{
			"success": true,
		},
		Metadata: map[string]string{
			"request_id": message.ID,
		},
	}
}

// addEvent 添加任务事件
func (s *Scheduler) addEvent(jobID, eventType, message string) {
	event := JobEvent{
		JobID:     jobID,
		EventType: eventType,
		Message:   message,
		Timestamp: time.Now().Unix(),
		Payload:   make(map[string]interface{}),
	}
	s.events = append(s.events, event)
	
	// 限制事件数量
	if len(s.events) > 1000 {
		s.events = s.events[len(s.events)-1000:]
	}
}

// GetJobEvents 获取任务事件
func (s *Scheduler) GetJobEvents(jobID string, limit int) []JobEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	events := []JobEvent{}
	for _, event := range s.events {
		if event.JobID == jobID {
			events = append(events, event)
		}
	}
	
	// 限制返回数量
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	
	return events
}

// GetSchedulerEvents 获取调度器事件
func (s *Scheduler) GetSchedulerEvents(limit int) []JobEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	events := []JobEvent{}
	for _, event := range s.events {
		if event.JobID == "scheduler" {
			events = append(events, event)
		}
	}
	
	// 限制返回数量
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	
	return events
}

// Run 启动调度器（保持运行）
func (s *Scheduler) Run() {
	// 保持运行
	select {}
}
