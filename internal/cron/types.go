package cron

import (
	"time"
)

type CronJobID string

type CronScheduleKind string

const (
	CronScheduleKindAt    CronScheduleKind = "at"
	CronScheduleKindEvery CronScheduleKind = "every"
	CronScheduleKindCron  CronScheduleKind = "cron"
)

type CronSchedule struct {
	Kind      CronScheduleKind
	At        string
	EveryMs   int64
	AnchorMs  int64
	Expr      string
	Timezone  string
	StaggerMs int64
}

type CronSessionTarget string

const (
	CronSessionTargetMain     CronSessionTarget = "main"
	CronSessionTargetIsolated CronSessionTarget = "isolated"
	CronSessionTargetCurrent  CronSessionTarget = "current"
)

func NewSessionTarget(sessionKey string) CronSessionTarget {
	return CronSessionTarget("session:" + sessionKey)
}

type CronWakeMode string

const (
	CronWakeModeNextHeartbeat CronWakeMode = "next-heartbeat"
	CronWakeModeNow           CronWakeMode = "now"
)

type CronDeliveryMode string

const (
	CronDeliveryModeNone     CronDeliveryMode = "none"
	CronDeliveryModeAnnounce CronDeliveryMode = "announce"
	CronDeliveryModeWebhook  CronDeliveryMode = "webhook"
)

type CronMessageChannel string

const (
	CronMessageChannelLast CronMessageChannel = "last"
)

type CronDelivery struct {
	Mode               CronDeliveryMode
	Channel            CronMessageChannel
	To                 string
	ThreadId           string
	AccountId          string
	BestEffort         bool
	FailureDestination *CronFailureDestination
}

type CronFailureDestination struct {
	Channel   CronMessageChannel
	To        string
	AccountId string
	Mode      CronDeliveryMode
}

type CronRunStatus string

const (
	CronRunStatusOk      CronRunStatus = "ok"
	CronRunStatusError   CronRunStatus = "error"
	CronRunStatusSkipped CronRunStatus = "skipped"
)

type CronDeliveryStatus string

const (
	CronDeliveryStatusDelivered    CronDeliveryStatus = "delivered"
	CronDeliveryStatusNotDelivered CronDeliveryStatus = "not-delivered"
	CronDeliveryStatusUnknown      CronDeliveryStatus = "unknown"
	CronDeliveryStatusNotRequested CronDeliveryStatus = "not-requested"
)

type CronUsageSummary struct {
	InputTokens        int64
	OutputTokens       int64
	TotalTokens        int64
	CacheReadTokens    int64
	CacheWriteTokens   int64
}

type CronRunTelemetry struct {
	Model    string
	Provider string
	Usage    *CronUsageSummary
}

type CronRunOutcome struct {
	Status      CronRunStatus
	Error       string
	ErrorKind   string
	Summary     string
	SessionId   string
	SessionKey  string
}

type CronFailureAlert struct {
	After       int64
	Channel     CronMessageChannel
	To          string
	CooldownMs  int64
	Mode        CronDeliveryMode
	AccountId   string
}

type CronPayloadKind string

const (
	CronPayloadKindSystemEvent CronPayloadKind = "systemEvent"
	CronPayloadKindAgentTurn   CronPayloadKind = "agentTurn"
)

type CronAgentTurnPayload struct {
	Message                    string
	Model                      string
	Fallbacks                  []string
	Thinking                   string
	TimeoutSeconds             int
	AllowUnsafeExternalContent bool
	ExternalContentSource      map[string]interface{}
	LightContext               bool
	ToolsAllow                 []string
}

type CronPayload struct {
	Kind CronPayloadKind
	Text string
	AgentTurn *CronAgentTurnPayload
}

type CronJobState struct {
	NextRunAtMs         int64
	RunningAtMs         int64
	LastRunAtMs         int64
	LastRunStatus       CronRunStatus
	LastError           string
	LastErrorReason     string
	LastDurationMs      int64
	ConsecutiveErrors   int
	LastFailureAlertAtMs int64
	ScheduleErrorCount  int
	LastDeliveryStatus  CronDeliveryStatus
	LastDeliveryError   string
	LastDelivered       bool
}

type CronJob struct {
	Id              CronJobID
	Name            string
	Description     string
	Enabled         bool
	Schedule        *CronSchedule
	SessionTarget   CronSessionTarget
	WakeMode        CronWakeMode
	Payload         *CronPayload
	Delivery        *CronDelivery
	FailureAlert    *CronFailureAlert
	State           *CronJobState
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type CronJobCreate struct {
	Name            string
	Description     string
	Enabled         bool
	Schedule        *CronSchedule
	SessionTarget   CronSessionTarget
	WakeMode        CronWakeMode
	Payload         *CronPayload
	Delivery        *CronDelivery
	FailureAlert    *CronFailureAlert
}

type CronJobPatch struct {
	Name            *string
	Description     *string
	Enabled         *bool
	Schedule        *CronSchedule
	SessionTarget   *CronSessionTarget
	WakeMode        *CronWakeMode
	Payload         *CronPayload
	Delivery        *CronDelivery
	FailureAlert    *CronFailureAlert
}

type CronEventKind string

const (
	CronEventKindJobAdded    CronEventKind = "job_added"
	CronEventKindJobUpdated  CronEventKind = "job_updated"
	CronEventKindJobRemoved  CronEventKind = "job_removed"
	CronEventKindJobRun      CronEventKind = "job_run"
	CronEventKindJobSkipped  CronEventKind = "job_skipped"
	CronEventKindJobFailed   CronEventKind = "job_failed"
	CronEventKindJobSucceeded CronEventKind = "job_succeeded"
)

type CronEvent struct {
	Kind    CronEventKind
	JobId   CronJobID
	Job     *CronJob
	Time    time.Time
	Error   string
	Outcome *CronRunOutcome
}

type CronEventListener func(event *CronEvent)

type CronServiceStatus struct {
	Running       bool
	JobCount      int
	NextRunAt     time.Time
	LastRunAt     time.Time
	ActiveJobs    []CronJobID
}

type CronListOptions struct {
	IncludeDisabled bool
	Limit           int
	Offset          int
}

type CronListResult struct {
	Jobs       []*CronJob
	TotalCount int
	HasMore    bool
}
