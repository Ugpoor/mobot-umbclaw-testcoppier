package domain

// TaskStatus 任务状态类型
type TaskStatus string

const (
	TaskStatusQueued     TaskStatus = "queued"
	TaskStatusRunning    TaskStatus = "running"
	TaskStatusSucceeded  TaskStatus = "succeeded"
	TaskStatusFailed     TaskStatus = "failed"
	TaskStatusTimedOut   TaskStatus = "timed_out"
	TaskStatusCancelled  TaskStatus = "cancelled"
	TaskStatusLost       TaskStatus = "lost"
)

// TaskScopeKind 任务作用域类型
type TaskScopeKind string

const (
	TaskScopeSystem  TaskScopeKind = "system"
	TaskScopeSession TaskScopeKind = "session"
)

// TaskRuntime 任务运行时类型
type TaskRuntime string

const (
	TaskRuntimeCLI      TaskRuntime = "cli"
	TaskRuntimeACP      TaskRuntime = "acp"
	TaskRuntimeSubagent TaskRuntime = "subagent"
)

// TaskDeliveryStatus 任务交付状态类型
type TaskDeliveryStatus string

const (
	TaskDeliveryStatusPending       TaskDeliveryStatus = "pending"
	TaskDeliveryStatusDelivered     TaskDeliveryStatus = "delivered"
	TaskDeliveryStatusFailed        TaskDeliveryStatus = "failed"
	TaskDeliveryStatusNotApplicable TaskDeliveryStatus = "not_applicable"
	TaskDeliveryStatusParentMissing TaskDeliveryStatus = "parent_missing"
	TaskDeliveryStatusSessionQueued TaskDeliveryStatus = "session_queued"
)

// TaskNotifyPolicy 任务通知策略类型
type TaskNotifyPolicy string

const (
	TaskNotifyPolicySilent    TaskNotifyPolicy = "silent"
	TaskNotifyPolicyDoneOnly  TaskNotifyPolicy = "done_only"
	TaskNotifyPolicyAllEvents TaskNotifyPolicy = "all_events"
)

// TaskTerminalOutcome 任务终端结果类型
type TaskTerminalOutcome string

const (
	TaskTerminalOutcomeSucceeded TaskTerminalOutcome = "succeeded"
	TaskTerminalOutcomeBlocked   TaskTerminalOutcome = "blocked"
)

// TaskEventKind 任务事件类型
type TaskEventKind string

const (
	TaskEventKindQueued     TaskEventKind = "queued"
	TaskEventKindRunning    TaskEventKind = "running"
	TaskEventKindSucceeded  TaskEventKind = "succeeded"
	TaskEventKindFailed     TaskEventKind = "failed"
	TaskEventKindTimedOut   TaskEventKind = "timed_out"
	TaskEventKindCancelled  TaskEventKind = "cancelled"
	TaskEventKindLost       TaskEventKind = "lost"
	TaskEventKindProgress   TaskEventKind = "progress"
)

// TaskEventRecord 任务事件记录
type TaskEventRecord struct {
	At      int64         `json:"at"`
	Kind    TaskEventKind `json:"kind"`
	Summary string        `json:"summary,omitempty"`
}

// TaskDeliveryState 任务交付状态
type TaskDeliveryState struct {
	TaskId               string                 `json:"task_id"`
	RequesterOrigin      map[string]interface{} `json:"requester_origin,omitempty"`
	LastNotifiedEventAt  int64                  `json:"last_notified_event_at,omitempty"`
}

// Task 任务模型
type Task struct {
	TaskId           string                 `json:"task_id"`
	Runtime          TaskRuntime            `json:"runtime"`
	SourceId         string                 `json:"source_id,omitempty"`
	RequesterSessionKey string               `json:"requester_session_key,omitempty"`
	OwnerKey         string                 `json:"owner_key"`
	ScopeKind        TaskScopeKind          `json:"scope_kind"`
	ChildSessionKey  string                 `json:"child_session_key,omitempty"`
	ParentFlowId     string                 `json:"parent_flow_id,omitempty"`
	ParentTaskId     string                 `json:"parent_task_id,omitempty"`
	AgentId          string                 `json:"agent_id,omitempty"`
	RunId            string                 `json:"run_id,omitempty"`
	Label            string                 `json:"label,omitempty"`
	Task             string                 `json:"task"`
	Status           TaskStatus             `json:"status"`
	DeliveryStatus   TaskDeliveryStatus     `json:"delivery_status"`
	NotifyPolicy     TaskNotifyPolicy       `json:"notify_policy"`
	CreatedAt        int64                  `json:"created_at"`
	StartedAt        int64                  `json:"started_at,omitempty"`
	EndedAt          int64                  `json:"ended_at,omitempty"`
	LastEventAt      int64                  `json:"last_event_at"`
	CleanupAfter     int64                  `json:"cleanup_after,omitempty"`
	ProgressSummary  string                 `json:"progress_summary,omitempty"`
	TerminalSummary  string                 `json:"terminal_summary,omitempty"`
	TerminalOutcome  TaskTerminalOutcome    `json:"terminal_outcome,omitempty"`
	Error            string                 `json:"error,omitempty"`
	Config           map[string]interface{} `json:"config,omitempty"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
}

// TaskRepository 任务仓库接口
type TaskRepository interface {
	Create(task *Task) error
	Update(task *Task) error
	Delete(taskId string) error
	Get(taskId string) (*Task, error)
	GetByRunId(runId string) ([]*Task, error)
	GetByOwnerKey(ownerKey string) ([]*Task, error)
	GetByParentFlowId(parentFlowId string) ([]*Task, error)
	List() ([]*Task, error)
	ListByStatus(status TaskStatus) ([]*Task, error)
	Count() (int, error)
	CleanupExpired() error
}
