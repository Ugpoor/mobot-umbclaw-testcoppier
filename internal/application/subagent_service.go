package application

import (
	"fmt"
	"sync"
	"time"

	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

type SubagentService struct {
	registry       domain.SubagentRegistry
	logger         *infrastructure.Logger
	config         *infrastructure.Config
	agentService   *AgentService
	sessionService *SessionService
	depthTracker   *DepthTracker
	maxDepth       int
	announceQueue  *AnnounceQueue
	mu             sync.RWMutex
}

type DepthTracker struct {
	depths    map[string]int
	maxDepth  int
	mu        sync.RWMutex
}

type AnnounceQueue struct {
	queue []domain.SubagentAnnounce
	mu    sync.Mutex
}

func NewDepthTracker(maxDepth int) *DepthTracker {
	return &DepthTracker{
		depths:   make(map[string]int),
		maxDepth: maxDepth,
	}
}

func (d *DepthTracker) GetDepth(sessionKey string) (int, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.depths[sessionKey], nil
}

func (d *DepthTracker) IncrementDepth(sessionKey string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.depths[sessionKey]++
	return nil
}

func (d *DepthTracker) DecrementDepth(sessionKey string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.depths[sessionKey] > 0 {
		d.depths[sessionKey]--
	}
	return nil
}

func (d *DepthTracker) ResetDepth(sessionKey string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.depths, sessionKey)
	return nil
}

func (d *DepthTracker) SetMaxDepth(maxDepth int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.maxDepth = maxDepth
}

func NewAnnounceQueue() *AnnounceQueue {
	return &AnnounceQueue{
		queue: make([]domain.SubagentAnnounce, 0),
	}
}

func (q *AnnounceQueue) Enqueue(announce domain.SubagentAnnounce) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.queue = append(q.queue, announce)
}

func (q *AnnounceQueue) Dequeue() (domain.SubagentAnnounce, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.queue) == 0 {
		return domain.SubagentAnnounce{}, false
	}
	announce := q.queue[0]
	q.queue = q.queue[1:]
	return announce, true
}

func (q *AnnounceQueue) Size() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.queue)
}

func NewSubagentService(registry domain.SubagentRegistry, logger *infrastructure.Logger, config *infrastructure.Config, agentService *AgentService, sessionService *SessionService) *SubagentService {
	maxDepth := config.GetInt("agents.subagent.max_depth")
	if maxDepth <= 0 {
		maxDepth = domain.DEFAULT_SUBAGENT_MAX_SPAWN_DEPTH
	}

	return &SubagentService{
		registry:       registry,
		logger:         logger,
		config:         config,
		agentService:   agentService,
		sessionService: sessionService,
		depthTracker:   NewDepthTracker(maxDepth),
		maxDepth:       maxDepth,
		announceQueue:  NewAnnounceQueue(),
	}
}

func (s *SubagentService) SpawnSubagent(params domain.SubagentSpawnParams, parentSessionKey string) (*domain.SubagentRunRecord, error) {
	s.logger.Info("Spawning subagent for session: %s, task: %s", parentSessionKey, params.Task)

	depth, err := s.depthTracker.GetDepth(parentSessionKey)
	if err != nil {
		return nil, err
	}

	if depth >= s.maxDepth {
		return nil, fmt.Errorf("subagent spawn depth %d exceeds maximum allowed depth %d", depth, s.maxDepth)
	}

	if params.AgentID == "" {
		params.AgentID = "default"
	}

	if params.Mode == "" {
		params.Mode = "session"
	}

	if params.RunTimeoutSeconds <= 0 {
		params.RunTimeoutSeconds = 300
	}

	record, err := s.registry.RegisterRun(params, parentSessionKey, depth)
	if err != nil {
		return nil, err
	}

	s.depthTracker.IncrementDepth(parentSessionKey)

	go s.executeSubagent(record)

	return record, nil
}

func (s *SubagentService) executeSubagent(record *domain.SubagentRunRecord) {
	s.logger.Info("Executing subagent run: %s", record.RunID)

	if err := s.registry.UpdateRunStatus(record.RunID, domain.SUBAGENT_STATUS_ACTIVE); err != nil {
		s.logger.Error("Failed to update run status: %v", err)
		return
	}

	result, err := s.executeAgentTask(record.AgentID, record.Task, record.Metadata)

	endReason := domain.SUBAGENT_ENDED_REASON_COMPLETE
	if err != nil {
		endReason = domain.SUBAGENT_ENDED_REASON_ERROR
	}

	if err := s.registry.RecordRunEnd(record.RunID, endReason, result, err); err != nil {
		s.logger.Error("Failed to record run end: %v", err)
	}

	s.depthTracker.DecrementDepth(record.ParentSessionKey)

	if err := s.sendAnnounce(record, result); err != nil {
		s.logger.Error("Failed to send announce: %v", err)
	}
}

func (s *SubagentService) executeAgentTask(agentID, task string, metadata map[string]interface{}) (map[string]interface{}, error) {
	s.logger.Info("Executing task on agent %s: %s", agentID, task)

	agent, err := s.agentService.GetAgent(agentID)
	if err != nil {
		return nil, fmt.Errorf("agent %s not found: %v", agentID, err)
	}

	if agent.Status != "active" {
		if err := s.agentService.StartAgent(agentID); err != nil {
			return nil, fmt.Errorf("failed to start agent %s: %v", agentID, err)
		}
		time.Sleep(1 * time.Second)
	}

	return s.agentService.ExecuteTask(agentID, map[string]interface{}{
		"task":     task,
		"metadata": metadata,
	})
}

func (s *SubagentService) sendAnnounce(record *domain.SubagentRunRecord, result map[string]interface{}) error {
	output := ""
	if result != nil {
		if out, ok := result["output"].(string); ok {
			output = out
		}
	}

	announce := domain.SubagentAnnounce{
		RunID:      record.RunID,
		Status:     record.Status,
		Output:     output,
		Attachments: []domain.SubagentAttachment{},
		Metadata:   record.Metadata,
		Timestamp:  time.Now().Unix(),
	}

	s.announceQueue.Enqueue(announce)

	s.logger.Info("Announced subagent completion: %s", record.RunID)

	return nil
}

func (s *SubagentService) HandleAnnounce(parentSessionKey string) ([]domain.SubagentAnnounce, error) {
	var announcements []domain.SubagentAnnounce

	for {
		announce, ok := s.announceQueue.Dequeue()
		if !ok {
			break
		}

		runs, err := s.registry.GetRunsByParentSession(parentSessionKey)
		if err != nil {
			return nil, err
		}

		found := false
		for _, run := range runs {
			if run.RunID == announce.RunID {
				found = true
				break
			}
		}

		if found {
			announcements = append(announcements, announce)
		}
	}

	return announcements, nil
}

func (s *SubagentService) GetRun(runID string) (*domain.SubagentRunRecord, error) {
	return s.registry.GetRun(runID)
}

func (s *SubagentService) GetChildSessionRuns(childSessionKey string) ([]*domain.SubagentRunRecord, error) {
	return s.registry.GetRunsByChildSession(childSessionKey)
}

func (s *SubagentService) GetActiveRuns() ([]*domain.SubagentRunRecord, error) {
	return s.registry.ListActiveRuns()
}

func (s *SubagentService) KillRun(runID string) error {
	s.logger.Info("Killing subagent run: %s", runID)

	record, err := s.registry.GetRun(runID)
	if err != nil {
		return err
	}

	if err := s.registry.RecordRunEnd(runID, domain.SUBAGENT_ENDED_REASON_KILLED, nil, nil); err != nil {
		return err
	}

	s.depthTracker.DecrementDepth(record.ParentSessionKey)

	return nil
}

func (s *SubagentService) CleanupOldRuns(maxAgeDays int) error {
	s.logger.Info("Cleaning up subagent runs older than %d days", maxAgeDays)
	return s.registry.CleanupCompletedRuns(maxAgeDays)
}

func (s *SubagentService) GetCapabilities(agentID string) (*domain.SubagentCapabilities, error) {
	agent, err := s.agentService.GetAgent(agentID)
	if err != nil {
		return nil, err
	}

	capabilities := &domain.SubagentCapabilities{
		Enabled:             true,
		CanSpawnSubagents:   true,
		CanAccessFilesystem: agent.Resources != nil && agent.Resources.AllowRead,
		CanAccessNetwork:    true,
		CanExecuteCode:      agent.Resources != nil && agent.Resources.AllowExecute,
		CanUseSecrets:       agent.Skills != nil && len(agent.Skills.SecretSkillList) > 0,
		MaxSpawnDepth:       s.maxDepth,
		MaxConcurrentRuns:   10,
		AllowedAgentIDs:     []string{},
	}

	return capabilities, nil
}

func (s *SubagentService) CheckSpawnAllowed(agentID, parentSessionKey string) (bool, error) {
	capabilities, err := s.GetCapabilities(agentID)
	if err != nil {
		return false, err
	}

	if !capabilities.Enabled || !capabilities.CanSpawnSubagents {
		return false, fmt.Errorf("agent %s cannot spawn subagents", agentID)
	}

	depth, err := s.depthTracker.GetDepth(parentSessionKey)
	if err != nil {
		return false, err
	}

	if depth >= capabilities.MaxSpawnDepth {
		return false, fmt.Errorf("depth %d exceeds maximum %d", depth, capabilities.MaxSpawnDepth)
	}

	activeCount, err := s.registry.CountActiveRunsForSession(parentSessionKey)
	if err != nil {
		return false, err
	}

	if activeCount >= capabilities.MaxConcurrentRuns {
		return false, fmt.Errorf("active runs %d exceeds maximum %d", activeCount, capabilities.MaxConcurrentRuns)
	}

	return true, nil
}
