package infrastructure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/openclaw/mobot/internal/domain"
)

type InMemorySubagentRegistry struct {
	runs      map[string]*domain.SubagentRunRecord
	parentIdx map[string][]*domain.SubagentRunRecord
	childIdx  map[string][]*domain.SubagentRunRecord
	mu        sync.RWMutex
	logger    *Logger
	maxDepth  int
}

func NewInMemorySubagentRegistry(logger *Logger, maxDepth int) *InMemorySubagentRegistry {
	return &InMemorySubagentRegistry{
		runs:      make(map[string]*domain.SubagentRunRecord),
		parentIdx: make(map[string][]*domain.SubagentRunRecord),
		childIdx:  make(map[string][]*domain.SubagentRunRecord),
		logger:    logger,
		maxDepth:  maxDepth,
	}
}

func (r *InMemorySubagentRegistry) RegisterRun(params domain.SubagentSpawnParams, parentSessionKey string, depth int) (*domain.SubagentRunRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if depth > r.maxDepth {
		return nil, fmt.Errorf("subagent spawn depth %d exceeds maximum allowed depth %d", depth, r.maxDepth)
	}

	runID := uuid.New().String()
	childSessionKey := fmt.Sprintf("%s:%s", parentSessionKey, runID[:8])

	record := &domain.SubagentRunRecord{
		RunID:            runID,
		ParentSessionKey: parentSessionKey,
		ChildSessionKey:  childSessionKey,
		AgentID:          params.AgentID,
		Status:           domain.SUBAGENT_STATUS_PENDING,
		StartedAt:        time.Now().Unix(),
		EndedAt:          0,
		EndReason:        "",
		Task:             params.Task,
		Label:            params.Label,
		Mode:             params.Mode,
		RunTimeoutSeconds: params.RunTimeoutSeconds,
		Depth:            depth,
		Metadata:         params.Metadata,
		Result:           nil,
		Error:            "",
	}

	r.runs[runID] = record
	r.parentIdx[parentSessionKey] = append(r.parentIdx[parentSessionKey], record)
	r.childIdx[childSessionKey] = append(r.childIdx[childSessionKey], record)

	r.logger.Info("Registered subagent run: %s (parent: %s, depth: %d)", runID, parentSessionKey, depth)

	return record, nil
}

func (r *InMemorySubagentRegistry) UpdateRunStatus(runID string, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	record, exists := r.runs[runID]
	if !exists {
		return fmt.Errorf("run %s not found", runID)
	}

	record.Status = status
	if status == domain.SUBAGENT_STATUS_ACTIVE && record.StartedAt == 0 {
		record.StartedAt = time.Now().Unix()
	}

	r.logger.Info("Updated subagent run %s status to %s", runID, status)

	return nil
}

func (r *InMemorySubagentRegistry) RecordRunEnd(runID string, endReason string, result map[string]interface{}, err error) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	record, exists := r.runs[runID]
	if !exists {
		return fmt.Errorf("run %s not found", runID)
	}

	record.Status = map[string]string{
		domain.SUBAGENT_ENDED_REASON_COMPLETE: domain.SUBAGENT_STATUS_COMPLETE,
		domain.SUBAGENT_ENDED_REASON_ERROR:    domain.SUBAGENT_STATUS_ERROR,
		domain.SUBAGENT_ENDED_REASON_KILLED:   domain.SUBAGENT_STATUS_KILLED,
	}[endReason]
	if record.Status == "" {
		record.Status = domain.SUBAGENT_STATUS_COMPLETE
	}

	record.EndedAt = time.Now().Unix()
	record.EndReason = endReason
	record.Result = result
	if err != nil {
		record.Error = err.Error()
	}

	r.logger.Info("Subagent run %s ended: %s (reason: %s)", runID, record.Status, endReason)

	return nil
}

func (r *InMemorySubagentRegistry) GetRun(runID string) (*domain.SubagentRunRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	record, exists := r.runs[runID]
	if !exists {
		return nil, fmt.Errorf("run %s not found", runID)
	}

	return record, nil
}

func (r *InMemorySubagentRegistry) GetRunsByParentSession(parentSessionKey string) ([]*domain.SubagentRunRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	runs, exists := r.parentIdx[parentSessionKey]
	if !exists {
		return []*domain.SubagentRunRecord{}, nil
	}

	return runs, nil
}

func (r *InMemorySubagentRegistry) GetRunsByChildSession(childSessionKey string) ([]*domain.SubagentRunRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	runs, exists := r.childIdx[childSessionKey]
	if !exists {
		return []*domain.SubagentRunRecord{}, nil
	}

	return runs, nil
}

func (r *InMemorySubagentRegistry) ListActiveRuns() ([]*domain.SubagentRunRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var active []*domain.SubagentRunRecord
	for _, record := range r.runs {
		if record.IsActive() {
			active = append(active, record)
		}
	}

	return active, nil
}

func (r *InMemorySubagentRegistry) CountActiveRunsForSession(sessionKey string) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	runs, exists := r.parentIdx[sessionKey]
	if !exists {
		return 0, nil
	}

	count := 0
	for _, run := range runs {
		if run.IsActive() {
			count++
		}
	}

	return count, nil
}

func (r *InMemorySubagentRegistry) CountActiveDescendantRuns(sessionKey string) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.countDescendantRuns(sessionKey), nil
}

func (r *InMemorySubagentRegistry) countDescendantRuns(sessionKey string) int {
	count := 0
	runs, exists := r.parentIdx[sessionKey]
	if exists {
		for _, run := range runs {
			if run.IsActive() {
				count++
				count += r.countDescendantRuns(run.ChildSessionKey)
			}
		}
	}
	return count
}

func (r *InMemorySubagentRegistry) DeleteRun(runID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	record, exists := r.runs[runID]
	if !exists {
		return fmt.Errorf("run %s not found", runID)
	}

	delete(r.runs, runID)

	parentKey := record.ParentSessionKey
	if runs, exists := r.parentIdx[parentKey]; exists {
		for i, run := range runs {
			if run.RunID == runID {
				r.parentIdx[parentKey] = append(runs[:i], runs[i+1:]...)
				break
			}
		}
	}

	childKey := record.ChildSessionKey
	if runs, exists := r.childIdx[childKey]; exists {
		for i, run := range runs {
			if run.RunID == runID {
				r.childIdx[childKey] = append(runs[:i], runs[i+1:]...)
				break
			}
		}
	}

	r.logger.Info("Deleted subagent run: %s", runID)

	return nil
}

func (r *InMemorySubagentRegistry) CleanupCompletedRuns(maxAgeDays int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	threshold := time.Now().Unix() - int64(maxAgeDays)*24*60*60
	deletedCount := 0

	for runID, record := range r.runs {
		if record.HasEnded() && record.EndedAt > 0 && record.EndedAt < threshold {
			delete(r.runs, runID)
			deletedCount++
		}
	}

	r.logger.Info("Cleaned up %d completed subagent runs older than %d days", deletedCount, maxAgeDays)

	return nil
}

func (r *InMemorySubagentRegistry) PersistToDisk(path string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data := make([]*domain.SubagentRunRecord, 0, len(r.runs))
	for _, record := range r.runs {
		data = append(data, record)
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func (r *InMemorySubagentRegistry) RestoreFromDisk(path string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	var data []*domain.SubagentRunRecord
	if err := json.NewDecoder(file).Decode(&data); err != nil {
		return err
	}

	for _, record := range data {
		r.runs[record.RunID] = record
		r.parentIdx[record.ParentSessionKey] = append(r.parentIdx[record.ParentSessionKey], record)
		r.childIdx[record.ChildSessionKey] = append(r.childIdx[record.ChildSessionKey], record)
	}

	r.logger.Info("Restored %d subagent runs from disk", len(data))

	return nil
}

func (r *InMemorySubagentRegistry) GetRunCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.runs)
}
