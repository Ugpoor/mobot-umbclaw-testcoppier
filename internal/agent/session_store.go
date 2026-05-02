package agent

import (
	"fmt"
	"sync"
	"time"

	"github.com/openclaw/mobot/internal/domain"
)

type SessionStore interface {
	Save(session AgentSession) error
	Load(sessionID string) (AgentSession, error)
	Delete(sessionID string) error
	List(agentID string) ([]AgentSession, error)
	Count(agentID string) (int, error)
}

type MemorySessionStore struct {
	sessions map[string]AgentSession
	mu       sync.RWMutex
}

func NewMemorySessionStore() *MemorySessionStore {
	return &MemorySessionStore{
		sessions: make(map[string]AgentSession),
	}
}

func (s *MemorySessionStore) Save(session AgentSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.ID()] = session
	return nil
}

func (s *MemorySessionStore) Load(sessionID string) (AgentSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[sessionID]
	if !ok {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}
	return session, nil
}

func (s *MemorySessionStore) Delete(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, sessionID)
	return nil
}

func (s *MemorySessionStore) List(agentID string) ([]AgentSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var sessions []AgentSession
	for _, session := range s.sessions {
		if session.AgentID() == agentID {
			sessions = append(sessions, session)
		}
	}
	return sessions, nil
}

func (s *MemorySessionStore) Count(agentID string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, session := range s.sessions {
		if session.AgentID() == agentID {
			count++
		}
	}
	return count, nil
}

type ToolCallStrategy interface {
	ShouldCallTool(context string, tools []domain.ToolDefinition) (bool, error)
	SelectTool(tools []domain.ToolDefinition, context string) (*domain.ToolDefinition, error)
}

type DefaultToolCallStrategy struct{}

func NewDefaultToolCallStrategy() *DefaultToolCallStrategy {
	return &DefaultToolCallStrategy{}
}

func (s *DefaultToolCallStrategy) ShouldCallTool(context string, tools []domain.ToolDefinition) (bool, error) {
	if len(tools) == 0 {
		return false, nil
	}

	if context == "" {
		return false, nil
	}

	return true, nil
}

func (s *DefaultToolCallStrategy) SelectTool(tools []domain.ToolDefinition, context string) (*domain.ToolDefinition, error) {
	if len(tools) == 0 {
		return nil, fmt.Errorf("no tools available")
	}

	return &tools[0], nil
}

type CodingAgentConfig struct {
	MaxToolCalls       int           `json:"max_tool_calls"`
	DefaultModel       string        `json:"default_model"`
	Timeout            time.Duration `json:"timeout"`
	EnableAutoToolCall bool          `json:"enable_auto_tool_call"`
}

func DefaultCodingAgentConfig() CodingAgentConfig {
	return CodingAgentConfig{
		MaxToolCalls:       5,
		DefaultModel:       "gpt-4o",
		Timeout:            300 * time.Second,
		EnableAutoToolCall: true,
	}
}
