package agent

import (
	"fmt"
	"sync"

	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/memory"
	"github.com/openclaw/mobot/internal/tools"
)

type AgentContext struct {
	AgentID   string
	Session   AgentSession
	Memory    *memory.MemoryIndexManager
	Workspace string
	Tools     *tools.ToolManager
}

type AgentContextManager struct {
	contexts   map[string]*AgentContext
	agentStore AgentStore
	mu         sync.RWMutex
}

type AgentStore interface {
	Get(agentID string) (*domain.Agent, error)
	List() ([]*domain.Agent, error)
}

func NewAgentContextManager(agentStore AgentStore) *AgentContextManager {
	return &AgentContextManager{
		contexts:   make(map[string]*AgentContext),
		agentStore: agentStore,
	}
}

func (acm *AgentContextManager) GetContext(agentID string) (*AgentContext, error) {
	acm.mu.RLock()
	ctx, ok := acm.contexts[agentID]
	acm.mu.RUnlock()

	if ok && ctx != nil {
		return ctx, nil
	}

	return acm.createContext(agentID)
}

func (acm *AgentContextManager) createContext(agentID string) (*AgentContext, error) {
	acm.mu.Lock()
	defer acm.mu.Unlock()

	if ctx, ok := acm.contexts[agentID]; ok && ctx != nil {
		return ctx, nil
	}

	var agent *domain.Agent
	var err error

	if acm.agentStore != nil {
		agent, err = acm.agentStore.Get(agentID)
		if err != nil {
			return nil, fmt.Errorf("failed to get agent %s: %w", agentID, err)
		}
	} else {
		agent = &domain.Agent{
			ID:        agentID,
			Name:      agentID,
			Workspace: fmt.Sprintf("./workspace/%s", agentID),
		}
	}

	workspace := agent.Workspace
	if workspace == "" {
		workspace = fmt.Sprintf("./workspace/%s", agentID)
	}

	toolProvider := tools.NewToolProvider("openai")
	toolManager := tools.NewToolManager(toolProvider)

	ctx := &AgentContext{
		AgentID:   agentID,
		Workspace: workspace,
		Tools:     toolManager,
	}

	acm.contexts[agentID] = ctx
	return ctx, nil
}

func (acm *AgentContextManager) SwitchAgent(agentID string) (*AgentContext, error) {
	return acm.GetContext(agentID)
}

func (acm *AgentContextManager) CloseContext(agentID string) error {
	acm.mu.Lock()
	defer acm.mu.Unlock()

	ctx, ok := acm.contexts[agentID]
	if !ok {
		return nil
	}

	if ctx.Session != nil {
		ctx.Session.Close()
	}

	delete(acm.contexts, agentID)
	return nil
}

func (acm *AgentContextManager) ListAgents() ([]string, error) {
	var agentIDs []string

	if acm.agentStore != nil {
		agents, err := acm.agentStore.List()
		if err != nil {
			return nil, err
		}
		for _, agent := range agents {
			agentIDs = append(agentIDs, agent.ID)
		}
	} else {
		acm.mu.RLock()
		for id := range acm.contexts {
			agentIDs = append(agentIDs, id)
		}
		acm.mu.RUnlock()
	}

	return agentIDs, nil
}

func (acm *AgentContextManager) GetActiveAgentID() string {
	acm.mu.RLock()
	defer acm.mu.RUnlock()

	if len(acm.contexts) == 0 {
		return ""
	}

	for id := range acm.contexts {
		return id
	}
	return ""
}
