package task

import (
	"context"
	"testing"
	"time"
)

// mockLogger 是一个模拟的日志接口实现
type mockLogger struct{}

func (m *mockLogger) Info(format string, args ...interface{}) {}
func (m *mockLogger) Error(format string, args ...interface{}) {}
func (m *mockLogger) Warn(format string, args ...interface{}) {}
func (m *mockLogger) Debug(format string, args ...interface{}) {}

func TestScheduler_RegisterTask(t *testing.T) {
	logger := &mockLogger{}
	scheduler := NewScheduler(logger)

	// 注册任务处理器
	scheduler.RegisterHandler(TaskTypeCron, func(ctx context.Context, task *Task) error {
		return nil
	})

	// 创建任务
	task := &Task{
		ID:   "test-task-1",
		Name: "Test Task",
		Type: TaskTypeCron,
	}

	// 注册任务
	err := scheduler.RegisterTask(task)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 验证任务已注册
	tasks := scheduler.ListTasks()
	if len(tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(tasks))
	}

	if tasks[0].ID != "test-task-1" {
		t.Errorf("Expected task ID 'test-task-1', got %s", tasks[0].ID)
	}
}

func TestScheduler_UnregisterTask(t *testing.T) {
	logger := &mockLogger{}
	scheduler := NewScheduler(logger)

	// 注册任务处理器
	scheduler.RegisterHandler(TaskTypeCron, func(ctx context.Context, task *Task) error {
		return nil
	})

	// 创建任务
	task := &Task{
		ID:   "test-task-1",
		Name: "Test Task",
		Type: TaskTypeCron,
	}

	// 注册任务
	err := scheduler.RegisterTask(task)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 注销任务
	err = scheduler.UnregisterTask("test-task-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 验证任务已注销
	tasks := scheduler.ListTasks()
	if len(tasks) != 0 {
		t.Errorf("Expected 0 tasks, got %d", len(tasks))
	}
}

func TestScheduler_StartStop(t *testing.T) {
	logger := &mockLogger{}
	scheduler := NewScheduler(logger)

	// 注册任务处理器
	scheduler.RegisterHandler(TaskTypeCron, func(ctx context.Context, task *Task) error {
		return nil
	})

	// 启动调度器
	err := scheduler.Start()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 停止调度器
	err = scheduler.Stop()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestScheduler_TriggerTask(t *testing.T) {
	logger := &mockLogger{}
	scheduler := NewScheduler(logger)

	// 注册任务处理器
	executed := false
	scheduler.RegisterHandler(TaskTypeCron, func(ctx context.Context, task *Task) error {
		executed = true
		return nil
	})

	// 创建任务
	task := &Task{
		ID:   "test-task-1",
		Name: "Test Task",
		Type: TaskTypeCron,
	}

	// 注册任务
	err := scheduler.RegisterTask(task)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 触发任务
	err = scheduler.TriggerTask("test-task-1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 等待任务执行
	time.Sleep(100 * time.Millisecond)

	if !executed {
		t.Error("Expected task to be executed")
	}
}

func TestScheduler_ListTasksByType(t *testing.T) {
	logger := &mockLogger{}
	scheduler := NewScheduler(logger)

	// 注册任务处理器
	scheduler.RegisterHandler(TaskTypeCron, func(ctx context.Context, task *Task) error {
		return nil
	})
	scheduler.RegisterHandler(TaskTypeOneShot, func(ctx context.Context, task *Task) error {
		return nil
	})

	// 创建任务
	task1 := &Task{
		ID:   "test-task-1",
		Name: "Test Task 1",
		Type: TaskTypeCron,
	}
	task2 := &Task{
		ID:   "test-task-2",
		Name: "Test Task 2",
		Type: TaskTypeOneShot,
	}

	// 注册任务
	err := scheduler.RegisterTask(task1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	err = scheduler.RegisterTask(task2)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// 按类型列出任务
	cronTasks := scheduler.ListTasksByType(TaskTypeCron)
	if len(cronTasks) != 1 {
		t.Errorf("Expected 1 cron task, got %d", len(cronTasks))
	}

	oneShotTasks := scheduler.ListTasksByType(TaskTypeOneShot)
	if len(oneShotTasks) != 1 {
		t.Errorf("Expected 1 one-shot task, got %d", len(oneShotTasks))
	}
}
