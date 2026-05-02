package application

import (
	"github.com/openclaw/mobot/internal/infrastructure"
)

type MemoryManager struct {
	sessionService     *SessionService
	compactionService  *CompactionService
	searchService      *MemorySearchService
	logger             *infrastructure.Logger
	config             *infrastructure.Config
}

func NewMemoryManager(sessionService *SessionService, compactionService *CompactionService, searchService *MemorySearchService, logger *infrastructure.Logger, config *infrastructure.Config) *MemoryManager {
	return &MemoryManager{
		sessionService:    sessionService,
		compactionService: compactionService,
		searchService:     searchService,
		logger:            logger,
		config:            config,
	}
}

func (m *MemoryManager) AddMemory(sessionID string, role, content string) error {
	m.logger.Info("Adding memory to session %s", sessionID)
	
	return m.sessionService.RecordMessage(sessionID, map[string]interface{}{
		"role":    role,
		"content": content,
		"time":    0,
	})
}

func (m *MemoryManager) SearchMemory(query string, agentID string) ([]SearchResult, error) {
	return m.searchService.Search(query, agentID)
}

func (m *MemoryManager) SearchInSession(sessionID, query string) ([]SearchResult, error) {
	return m.searchService.SearchBySession(sessionID, query)
}

func (m *MemoryManager) CompactIfNeeded(sessionID string) (CompactionResult, error) {
	shouldCompact, err := m.compactionService.ShouldCompact(sessionID)
	if err != nil {
		return CompactionResult{}, err
	}

	if !shouldCompact {
		return CompactionResult{
			Success: false,
			SessionID: sessionID,
			Reason: "no compaction needed",
		}, nil
	}

	return m.compactionService.CompactSession(sessionID)
}

func (m *MemoryManager) CompactAllSessions() ([]CompactionResult, error) {
	return m.compactionService.CompactAllSessions()
}

func (m *MemoryManager) GetRecentMemories(hours int) ([]SearchResult, error) {
	return m.searchService.GetRecentMemories(hours)
}

func (m *MemoryManager) GetMemoryStats() (map[string]interface{}, error) {
	return m.searchService.GetMemoryStats()
}

func (m *MemoryManager) CleanupOldMemories(days int) error {
	m.logger.Info("Cleaning up memories older than %d days", days)
	return m.sessionService.CleanupInactiveSessions(days)
}

func (m *MemoryManager) PruneSessionHistory(sessionID string, maxMessages int) error {
	m.logger.Info("Pruning session %s to max %d messages", sessionID, maxMessages)
	
	session, err := m.sessionService.GetSession(sessionID)
	if err != nil {
		return err
	}

	if len(session.Messages) <= maxMessages {
		return nil
	}

	session.Messages = session.Messages[len(session.Messages)-maxMessages:]
	session.MessageCount = len(session.Messages)
	session.UpdatedAt = 0
	
	return m.sessionService.UpdateSession(session)
}
