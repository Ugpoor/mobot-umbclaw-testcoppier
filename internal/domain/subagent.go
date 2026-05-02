package domain

import "time"

const (
	SUBAGENT_STATUS_PENDING  = "pending"
	SUBAGENT_STATUS_ACTIVE   = "active"
	SUBAGENT_STATUS_COMPLETE = "complete"
	SUBAGENT_STATUS_ERROR    = "error"
	SUBAGENT_STATUS_KILLED   = "killed"

	SUBAGENT_ENDED_REASON_COMPLETE = "complete"
	SUBAGENT_ENDED_REASON_ERROR    = "error"
	SUBAGENT_ENDED_REASON_KILLED   = "killed"

	DEFAULT_SUBAGENT_MAX_SPAWN_DEPTH = 3
)

type SubagentRunRecord struct {
	RunID            string                 `json:"run_id"`
	ParentSessionKey string                 `json:"parent_session_key"`
	ChildSessionKey  string                 `json:"child_session_key"`
	AgentID          string                 `json:"agent_id"`
	Status           string                 `json:"status"`
	StartedAt        int64                  `json:"started_at"`
	EndedAt          int64                  `json:"ended_at"`
	EndReason        string                 `json:"end_reason"`
	Task             string                 `json:"task"`
	Label            string                 `json:"label"`
	Mode             string                 `json:"mode"`
	RunTimeoutSeconds int                   `json:"run_timeout_seconds"`
	Depth            int                    `json:"depth"`
	Metadata         map[string]interface{} `json:"metadata"`
	Result           map[string]interface{} `json:"result"`
	Error            string                 `json:"error"`
}

type SubagentCapabilities struct {
	Enabled             bool     `json:"enabled"`
	CanSpawnSubagents   bool     `json:"can_spawn_subagents"`
	CanAccessFilesystem bool     `json:"can_access_filesystem"`
	CanAccessNetwork    bool     `json:"can_access_network"`
	CanExecuteCode      bool     `json:"can_execute_code"`
	CanUseSecrets       bool     `json:"can_use_secrets"`
	MaxSpawnDepth       int      `json:"max_spawn_depth"`
	MaxConcurrentRuns   int      `json:"max_concurrent_runs"`
	AllowedAgentIDs     []string `json:"allowed_agent_ids"`
}

type SubagentSpawnParams struct {
	Task             string                 `json:"task"`
	Label            string                 `json:"label"`
	AgentID          string                 `json:"agent_id"`
	Model            string                 `json:"model"`
	Thinking         string                 `json:"thinking"`
	RunTimeoutSeconds int                   `json:"run_timeout_seconds"`
	Thread           bool                   `json:"thread"`
	Mode             string                 `json:"mode"`
	Sandbox          string                 `json:"sandbox"`
	Attachments      []SubagentAttachment   `json:"attachments"`
	Metadata         map[string]interface{} `json:"metadata"`
}

type SubagentAttachment struct {
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Content     []byte `json:"content"`
}

type SubagentAnnounce struct {
	RunID      string                 `json:"run_id"`
	Status     string                 `json:"status"`
	Output     string                 `json:"output"`
	Attachments []SubagentAttachment `json:"attachments"`
	Metadata   map[string]interface{} `json:"metadata"`
	Timestamp  int64                  `json:"timestamp"`
}

type SubagentRegistry interface {
	RegisterRun(params SubagentSpawnParams, parentSessionKey string, depth int) (*SubagentRunRecord, error)
	UpdateRunStatus(runID string, status string) error
	RecordRunEnd(runID string, endReason string, result map[string]interface{}, err error) error
	GetRun(runID string) (*SubagentRunRecord, error)
	GetRunsByParentSession(parentSessionKey string) ([]*SubagentRunRecord, error)
	GetRunsByChildSession(childSessionKey string) ([]*SubagentRunRecord, error)
	ListActiveRuns() ([]*SubagentRunRecord, error)
	CountActiveRunsForSession(sessionKey string) (int, error)
	CountActiveDescendantRuns(sessionKey string) (int, error)
	DeleteRun(runID string) error
	CleanupCompletedRuns(maxAgeDays int) error
	PersistToDisk(path string) error
	RestoreFromDisk(path string) error
}

type SubagentDepthTracker interface {
	GetDepth(sessionKey string) (int, error)
	IncrementDepth(sessionKey string) error
	DecrementDepth(sessionKey string) error
	ResetDepth(sessionKey string) error
	SetMaxDepth(maxDepth int)
}

func (r *SubagentRunRecord) IsActive() bool {
	return r.Status == SUBAGENT_STATUS_PENDING || r.Status == SUBAGENT_STATUS_ACTIVE
}

func (r *SubagentRunRecord) HasEnded() bool {
	return r.Status == SUBAGENT_STATUS_COMPLETE ||
		r.Status == SUBAGENT_STATUS_ERROR ||
		r.Status == SUBAGENT_STATUS_KILLED
}

func (r *SubagentRunRecord) GetDuration() int64 {
	if r.EndedAt > 0 && r.StartedAt > 0 {
		return r.EndedAt - r.StartedAt
	}
	return time.Now().Unix() - r.StartedAt
}

func (r *SubagentRunRecord) IsTimedOut() bool {
	if r.RunTimeoutSeconds <= 0 {
		return false
	}
	return r.GetDuration() > int64(r.RunTimeoutSeconds)
}
