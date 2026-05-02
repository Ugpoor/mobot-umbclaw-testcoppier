package domain

import "time"

// TaskFlowStatus 任务流状态类型
type TaskFlowStatus string

const (
	TaskFlowStatusQueued    TaskFlowStatus = "queued"
	TaskFlowStatusRunning   TaskFlowStatus = "running"
	TaskFlowStatusWaiting   TaskFlowStatus = "waiting"
	TaskFlowStatusBlocked   TaskFlowStatus = "blocked"
	TaskFlowStatusSucceeded TaskFlowStatus = "succeeded"
	TaskFlowStatusFailed    TaskFlowStatus = "failed"
	TaskFlowStatusCancelled TaskFlowStatus = "cancelled"
	TaskFlowStatusLost      TaskFlowStatus = "lost"
)

// TaskFlowSyncMode 任务流同步模式
type TaskFlowSyncMode string

const (
	TaskFlowSyncModeManaged TaskFlowSyncMode = "managed"
	TaskFlowSyncModeNone    TaskFlowSyncMode = "none"
)

// TaskFlowRecord 任务流记录
type TaskFlowRecord struct {
	FlowID          string                 `json:"flow_id"`
	OwnerKey        string                 `json:"owner_key"`
	ControllerID    string                 `json:"controller_id"`
	SyncMode        TaskFlowSyncMode       `json:"sync_mode"`
	Status          TaskFlowStatus         `json:"status"`
	Goal            string                 `json:"goal"`
	CurrentStep     string                 `json:"current_step,omitempty"`
	StateJSON       map[string]interface{} `json:"state_json,omitempty"`
	WaitJSON        map[string]interface{} `json:"wait_json,omitempty"`
	BlockedTaskID   string                 `json:"blocked_task_id,omitempty"`
	BlockedSummary  string                 `json:"blocked_summary,omitempty"`
	CancelRequestedAt int64                `json:"cancel_requested_at,omitempty"`
	RequesterOrigin map[string]interface{} `json:"requester_origin,omitempty"`
	Revision        int64                  `json:"revision"`
	CreatedAt       int64                  `json:"created_at"`
	UpdatedAt       int64                  `json:"updated_at"`
	EndedAt         int64                  `json:"ended_at,omitempty"`
}

// TaskFlowRepository 任务流仓库接口
type TaskFlowRepository interface {
	Create(flow *TaskFlowRecord) error
	Update(flow *TaskFlowRecord) error
	Delete(flowID string) error
	Get(flowID string) (*TaskFlowRecord, error)
	GetByOwnerKey(ownerKey string) ([]*TaskFlowRecord, error)
	List() ([]*TaskFlowRecord, error)
	ListByStatus(status TaskFlowStatus) ([]*TaskFlowRecord, error)
}

// TaskFlowService 任务流服务接口
type TaskFlowService interface {
	CreateManagedFlow(ownerKey, controllerID, goal string) (*TaskFlowRecord, error)
	GetFlow(flowID string) (*TaskFlowRecord, error)
	ListFlows(ownerKey string) ([]*TaskFlowRecord, error)
	SetWaiting(flowID string, currentStep string, stateJSON, waitJSON map[string]interface{}) error
	ResumeFlow(flowID string, currentStep string, stateJSON map[string]interface{}) error
	FinishFlow(flowID string, stateJSON map[string]interface{}) error
	FailFlow(flowID string, blockedTaskID, blockedSummary string, stateJSON map[string]interface{}) error
	RequestCancel(flowID string) error
	CancelFlow(flowID string) error
	RunTaskInFlow(flowID string, task *Task) (*Task, error)
}

// HeartbeatReasonKind 心跳原因类型
type HeartbeatReasonKind string

const (
	HeartbeatReasonRetry      HeartbeatReasonKind = "retry"
	HeartbeatReasonInterval   HeartbeatReasonKind = "interval"
	HeartbeatReasonManual     HeartbeatReasonKind = "manual"
	HeartbeatReasonExecEvent  HeartbeatReasonKind = "exec-event"
	HeartbeatReasonWake       HeartbeatReasonKind = "wake"
	HeartbeatReasonCron       HeartbeatReasonKind = "cron"
	HeartbeatReasonHook       HeartbeatReasonKind = "hook"
	HeartbeatReasonOther      HeartbeatReasonKind = "other"
)

// HeartbeatEventPayload 心跳事件负载
type HeartbeatEventPayload struct {
	TS           int64                       `json:"ts"`
	Status       string                      `json:"status"`
	To           string                      `json:"to,omitempty"`
	AccountID    string                      `json:"account_id,omitempty"`
	Preview      string                      `json:"preview,omitempty"`
	DurationMs   int64                       `json:"duration_ms,omitempty"`
	HasMedia     bool                        `json:"has_media,omitempty"`
	Reason       string                      `json:"reason,omitempty"`
	Channel      string                      `json:"channel,omitempty"`
	Silent       bool                        `json:"silent,omitempty"`
	IndicatorType HeartbeatIndicatorType     `json:"indicator_type,omitempty"`
}

// HeartbeatIndicatorType 心跳指示器类型
type HeartbeatIndicatorType string

const (
	HeartbeatIndicatorOK    HeartbeatIndicatorType = "ok"
	HeartbeatIndicatorAlert HeartbeatIndicatorType = "alert"
	HeartbeatIndicatorError HeartbeatIndicatorType = "error"
)

// HeartbeatConfig 心跳配置
type HeartbeatConfig struct {
	Enabled        bool   `json:"enabled"`
	Every          string `json:"every"`
	EveryMs        int64  `json:"every_ms"`
	Prompt         string `json:"prompt"`
	Target         string `json:"target"`
	Model          string `json:"model,omitempty"`
	AckMaxChars    int    `json:"ack_max_chars"`
	ActiveHours    *ActiveHoursConfig `json:"active_hours,omitempty"`
	IsolatedSession bool   `json:"isolated_session"`
	IncludeReasoning bool  `json:"include_reasoning"`
}

// ActiveHoursConfig 活跃时间配置
type ActiveHoursConfig struct {
	Start     string `json:"start"`
	End       string `json:"end"`
	Timezone  string `json:"timezone"`
}

// HeartbeatSummary 心跳摘要
type HeartbeatSummary struct {
	Enabled    bool   `json:"enabled"`
	Every      string `json:"every"`
	EveryMs    int64  `json:"every_ms"`
	Prompt     string `json:"prompt"`
	Target     string `json:"target"`
	Model      string `json:"model,omitempty"`
	AckMaxChars int    `json:"ack_max_chars"`
}

// HeartbeatRunner 心跳运行器接口
type HeartbeatRunner interface {
	Start() error
	Stop() error
	UpdateConfig(config *HeartbeatConfig) error
	RunOnce(reason string) error
}

// SystemEvent 系统事件
type SystemEvent struct {
	ID             string                 `json:"id"`
	SessionKey     string                 `json:"session_key"`
	ContextKey     string                 `json:"context_key"`
	Text           string                 `json:"text"`
	DeliveryContext map[string]interface{} `json:"delivery_context,omitempty"`
	CreatedAt      int64                  `json:"created_at"`
}

// SystemEventRepository 系统事件仓库接口
type SystemEventRepository interface {
	Enqueue(event *SystemEvent) error
	Dequeue(sessionKey string) (*SystemEvent, error)
	Peek(sessionKey string) ([]*SystemEvent, error)
	Delete(eventID string) error
	List(sessionKey string) ([]*SystemEvent, error)
}

// EventDispatcher 事件分发器接口
type EventDispatcher interface {
	Dispatch(eventType string, payload interface{}) error
	RegisterListener(eventType string, listener func(payload interface{})) error
	UnregisterListener(eventType string, listener func(payload interface{})) error
}

// AgentEvent Agent事件
type AgentEvent struct {
	TS        int64                  `json:"ts"`
	RunID     string                 `json:"run_id"`
	SessionKey string                `json:"session_key"`
	Stream    string                 `json:"stream"`
	Data      map[string]interface{} `json:"data"`
}

// TaskRegistryObserverEvent 任务注册表观察者事件
type TaskRegistryObserverEvent struct {
	Kind     string `json:"kind"`
	Task     *Task  `json:"task,omitempty"`
	Previous *Task  `json:"previous,omitempty"`
	Tasks    []*Task `json:"tasks,omitempty"`
}

// HeartbeatWakeHandler 心跳唤醒处理器
type HeartbeatWakeHandler func(opts *HeartbeatWakeOptions) (*HeartbeatRunResult, error)

// HeartbeatWakeOptions 心跳唤醒选项
type HeartbeatWakeOptions struct {
	Reason     string `json:"reason,omitempty"`
	AgentID    string `json:"agent_id,omitempty"`
	SessionKey string `json:"session_key,omitempty"`
}

// HeartbeatRunResult 心跳运行结果
type HeartbeatRunResult struct {
	Status     string `json:"status"`
	Reason     string `json:"reason,omitempty"`
	DurationMs int64  `json:"duration_ms,omitempty"`
}

// HeartbeatWakeService 心跳唤醒服务接口
type HeartbeatWakeService interface {
	SetHandler(handler HeartbeatWakeHandler) error
	RequestHeartbeatNow(opts *HeartbeatWakeOptions) error
	AreHeartbeatsEnabled() bool
	SetHeartbeatsEnabled(enabled bool) error
}

// TaskRegistryService 任务注册表服务接口
type TaskRegistryService interface {
	CreateTask(params *CreateTaskParams) (*Task, error)
	UpdateTask(taskID string, patch *TaskPatch) (*Task, error)
	GetTask(taskID string) (*Task, error)
	ListTasks(ownerKey string) ([]*Task, error)
	DeleteTask(taskID string) error
	MarkTaskRunning(taskID string) error
	MarkTaskTerminal(taskID string, status TaskStatus, terminalSummary string) error
	RecordTaskProgress(taskID string, progressSummary string) error
	DeliverTaskTerminalUpdate(taskID string) error
	DeliverTaskStateChangeUpdate(taskID string, event *TaskEventRecord) error
}

// CreateTaskParams 创建任务参数
type CreateTaskParams struct {
	Runtime          TaskRuntime
	SourceID         string
	RequesterSessionKey string
	OwnerKey         string
	ScopeKind        TaskScopeKind
	ChildSessionKey  string
	ParentFlowID     string
	ParentTaskID     string
	AgentID          string
	RunID            string
	Label            string
	Task             string
	PreferMetadata   bool
	Status           TaskStatus
	DeliveryStatus   TaskDeliveryStatus
	NotifyPolicy     TaskNotifyPolicy
	StartedAt        int64
	LastEventAt      int64
	CleanupAfter     int64
	ProgressSummary  string
	TerminalSummary  string
	TerminalOutcome  TaskTerminalOutcome
}

// TaskPatch 任务更新补丁
type TaskPatch struct {
	Status           TaskStatus
	StartedAt        int64
	EndedAt          int64
	LastEventAt      int64
	Error            string
	ProgressSummary  string
	TerminalSummary  string
	TerminalOutcome  TaskTerminalOutcome
	DeliveryStatus   TaskDeliveryStatus
}

// TaskRegistrySummary 任务注册表摘要
type TaskRegistrySummary struct {
	Total       int                 `json:"total"`
	ByStatus    map[TaskStatus]int  `json:"by_status"`
	ByRuntime   map[TaskRuntime]int `json:"by_runtime"`
}

// RetryBlockedFlowResult 重试阻塞流结果
type RetryBlockedFlowResult struct {
	Found        bool    `json:"found"`
	Retried      bool    `json:"retried"`
	Reason       string  `json:"reason,omitempty"`
	PreviousTask *Task   `json:"previous_task,omitempty"`
	Task         *Task   `json:"task,omitempty"`
}

// CancelFlowResult 取消流结果
type CancelFlowResult struct {
	Found     bool              `json:"found"`
	Cancelled bool              `json:"cancelled"`
	Reason    string            `json:"reason,omitempty"`
	Flow      *TaskFlowRecord   `json:"flow,omitempty"`
	Tasks     []*Task           `json:"tasks,omitempty"`
}

// RunTaskInFlowResult 在流中运行任务结果
type RunTaskInFlowResult struct {
	Found   bool            `json:"found"`
	Created bool            `json:"created"`
	Reason  string          `json:"reason,omitempty"`
	Flow    *TaskFlowRecord `json:"flow,omitempty"`
	Task    *Task           `json:"task,omitempty"`
}

// ManagedTaskFlowMutationResult 托管任务流变更结果
type ManagedTaskFlowMutationResult struct {
	Applied bool              `json:"applied"`
	Code    string            `json:"code,omitempty"`
	Flow    *TaskFlowRecord   `json:"flow,omitempty"`
	Current *TaskFlowRecord   `json:"current,omitempty"`
}

// BoundTaskFlowTaskRunResult 绑定任务流任务运行结果
type BoundTaskFlowTaskRunResult struct {
	Created bool            `json:"created"`
	Flow    *TaskFlowRecord `json:"flow,omitempty"`
	Task    *Task           `json:"task,omitempty"`
	Reason  string          `json:"reason,omitempty"`
	Found   bool            `json:"found"`
}

// ManagedTaskFlowMutationErrorCode 托管任务流变更错误码
type ManagedTaskFlowMutationErrorCode string

const (
	ManagedTaskFlowMutationErrorCodeNotFound       ManagedTaskFlowMutationErrorCode = "not_found"
	ManagedTaskFlowMutationErrorCodeNotManaged    ManagedTaskFlowMutationErrorCode = "not_managed"
	ManagedTaskFlowMutationErrorCodeRevisionConflict ManagedTaskFlowMutationErrorCode = "revision_conflict"
)

// TaskRegistrySnapshot 任务注册表快照
type TaskRegistrySnapshot struct {
	Tasks          map[string]*Task           `json:"tasks"`
	DeliveryStates map[string]*TaskDeliveryState `json:"delivery_states"`
}

// TaskRegistryStore 任务注册表存储接口
type TaskRegistryStore interface {
	SaveSnapshot(snapshot *TaskRegistrySnapshot) error
	LoadSnapshot() (*TaskRegistrySnapshot, error)
	UpsertTask(task *Task) error
	DeleteTask(taskID string) error
	UpsertTaskWithDeliveryState(task *Task, deliveryState *TaskDeliveryState) error
	DeleteTaskWithDeliveryState(taskID string) error
	UpsertDeliveryState(state *TaskDeliveryState) error
	DeleteDeliveryState(taskID string) error
}

// Timestamp 时间戳辅助函数
func Timestamp() int64 {
	return time.Now().UnixMilli()
}

// TimestampSeconds 秒级时间戳
func TimestampSeconds() int64 {
	return time.Now().Unix()
}