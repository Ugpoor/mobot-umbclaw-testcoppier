package agent

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrAgentNotFound      = errors.New("agent not found")
	ErrAgentAlreadyExists = errors.New("agent already exists")
	ErrInvalidAgentID     = errors.New("invalid agent id")
)

type AgentManager struct {
	mu        sync.RWMutex
	agents    map[AgentID]*Agent
	config    *AgentsConfig
	bindings  []AgentBinding
}

func NewAgentManager(config *AgentsConfig) *AgentManager {
	if config == nil {
		config = &AgentsConfig{
			List: []*AgentConfig{},
		}
	}

	am := &AgentManager{
		agents:   make(map[AgentID]*Agent),
		config:   config,
		bindings: []AgentBinding{},
	}

	am.initDefaultAgent()
	am.loadFromConfig()

	return am
}

func (am *AgentManager) initDefaultAgent() {
	defaultAgent := &Agent{
		Config: &AgentConfig{
			Id:        DefaultAgentID,
			IsDefault: true,
			Name:      "Main",
		},
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		Status:     "active",
		LastActive: time.Now(),
	}
	am.agents[DefaultAgentID] = defaultAgent
}

func (am *AgentManager) loadFromConfig() {
	if am.config.List == nil {
		return
	}

	for _, cfg := range am.config.List {
		agent := &Agent{
			Config:     cfg,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
			Status:     "active",
			LastActive: time.Now(),
		}
		am.agents[cfg.Id] = agent
	}
}

func (am *AgentManager) ListAgents() []*Agent {
	am.mu.RLock()
	defer am.mu.RUnlock()

	agents := make([]*Agent, 0, len(am.agents))
	for _, agent := range am.agents {
		agents = append(agents, agent)
	}
	return agents
}

func (am *AgentManager) GetAgent(id AgentID) (*Agent, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	agent, exists := am.agents[id]
	if !exists {
		return nil, ErrAgentNotFound
	}
	return agent, nil
}

func (am *AgentManager) AddAgent(config *AgentConfig) (*Agent, error) {
	if config == nil {
		return nil, ErrInvalidAgentID
	}

	if config.Id == "" {
		return nil, ErrInvalidAgentID
	}

	am.mu.Lock()
	defer am.mu.Unlock()

	if _, exists := am.agents[config.Id]; exists {
		return nil, ErrAgentAlreadyExists
	}

	agent := &Agent{
		Config:     config,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		Status:     "active",
		LastActive: time.Now(),
	}
	am.agents[config.Id] = agent

	return agent, nil
}

func (am *AgentManager) UpdateAgent(id AgentID, config *AgentConfig) (*Agent, error) {
	if config == nil {
		return nil, ErrInvalidAgentID
	}

	am.mu.Lock()
	defer am.mu.Unlock()

	agent, exists := am.agents[id]
	if !exists {
		return nil, ErrAgentNotFound
	}

	agent.Config = config
	agent.UpdatedAt = time.Now()
	agent.LastActive = time.Now()

	return agent, nil
}

func (am *AgentManager) DeleteAgent(id AgentID) error {
	if id == DefaultAgentID {
		return errors.New("cannot delete default agent")
	}

	am.mu.Lock()
	defer am.mu.Unlock()

	if _, exists := am.agents[id]; !exists {
		return ErrAgentNotFound
	}

	delete(am.agents, id)
	return nil
}

func (am *AgentManager) SetAgentStatus(id AgentID, status string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	agent, exists := am.agents[id]
	if !exists {
		return ErrAgentNotFound
	}

	agent.Status = status
	agent.UpdatedAt = time.Now()
	return nil
}

func (am *AgentManager) GetDefaultAgent() *Agent {
	am.mu.RLock()
	defer am.mu.RUnlock()

	for _, agent := range am.agents {
		if agent.Config.IsDefault {
			return agent
		}
	}

	return am.agents[DefaultAgentID]
}

func (am *AgentManager) ListAgentIds() []AgentID {
	am.mu.RLock()
	defer am.mu.RUnlock()

	ids := make([]AgentID, 0, len(am.agents))
	for id := range am.agents {
		ids = append(ids, id)
	}
	return ids
}

func (am *AgentManager) GetAgentScope(agentId AgentID, sessionId string) *AgentScope {
	agent, err := am.GetAgent(agentId)
	if err != nil {
		return &AgentScope{
			Kind:           AgentScopeKindSession,
			AgentId:        agentId,
			SessionId:      sessionId,
			WorkspaceRoot:  "",
			WorkspaceAccess: "rw",
		}
	}

	scopeKind := AgentScopeKindSession
	workspaceRoot := ""
	workspaceAccess := "rw"

	if agent.Config.Sandbox != nil {
		if agent.Config.Sandbox.Scope != "" {
			scopeKind = AgentScopeKind(agent.Config.Sandbox.Scope)
		} else if agent.Config.Sandbox.PerSession {
			scopeKind = AgentScopeKindSession
		}
		if agent.Config.Sandbox.WorkspaceRoot != "" {
			workspaceRoot = agent.Config.Sandbox.WorkspaceRoot
		}
		if agent.Config.Sandbox.WorkspaceAccess != "" {
			workspaceAccess = agent.Config.Sandbox.WorkspaceAccess
		}
	}

	return &AgentScope{
		Kind:           scopeKind,
		AgentId:        agentId,
		SessionId:      sessionId,
		WorkspaceRoot:  workspaceRoot,
		WorkspaceAccess: workspaceAccess,
	}
}

func (am *AgentManager) AddBinding(binding AgentBinding) {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.bindings = append(am.bindings, binding)
}

func (am *AgentManager) GetBindings() []AgentBinding {
	am.mu.RLock()
	defer am.mu.RUnlock()

	bindings := make([]AgentBinding, len(am.bindings))
	copy(bindings, am.bindings)
	return bindings
}

func (am *AgentManager) ResolveAgentForMatch(match *AgentBindingMatch) (AgentID, bool) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	for _, binding := range am.bindings {
		if routeBinding, ok := binding.(*AgentRouteBinding); ok {
			if routeBinding.Match != nil && am.matchBinding(routeBinding.Match, match) {
				return routeBinding.AgentId, true
			}
		}
		if acpBinding, ok := binding.(*AgentAcpBinding); ok {
			if acpBinding.Match != nil && am.matchBinding(acpBinding.Match, match) {
				return acpBinding.AgentId, true
			}
		}
	}

	return "", false
}

func (am *AgentManager) matchBinding(bindingMatch, targetMatch *AgentBindingMatch) bool {
	if bindingMatch.Channel != "" && bindingMatch.Channel != targetMatch.Channel {
		return false
	}
	if bindingMatch.AccountId != "" && bindingMatch.AccountId != targetMatch.AccountId {
		return false
	}
	if bindingMatch.GuildId != "" && bindingMatch.GuildId != targetMatch.GuildId {
		return false
	}
	if bindingMatch.TeamId != "" && bindingMatch.TeamId != targetMatch.TeamId {
		return false
	}
	return true
}

func (am *AgentManager) UpdateLastActive(agentId AgentID) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	agent, exists := am.agents[agentId]
	if !exists {
		return ErrAgentNotFound
	}

	agent.LastActive = time.Now()
	return nil
}

func (am *AgentManager) GetAgentModel(agentId AgentID) *AgentModelConfig {
	agent, err := am.GetAgent(agentId)
	if err != nil {
		if am.config.Defaults != nil {
			return am.config.Defaults.Model
		}
		return nil
	}

	if agent.Config.Model != nil {
		return agent.Config.Model
	}

	if am.config.Defaults != nil {
		return am.config.Defaults.Model
	}

	return nil
}

func (am *AgentManager) GetAgentThinkingLevel(agentId AgentID) AgentThinkingLevel {
	agent, err := am.GetAgent(agentId)
	if err != nil {
		if am.config.Defaults != nil {
			return am.config.Defaults.ThinkingDefault
		}
		return AgentThinkingMedium
	}

	if agent.Config.ThinkingDefault != "" {
		return agent.Config.ThinkingDefault
	}

	if am.config.Defaults != nil {
		return am.config.Defaults.ThinkingDefault
	}

	return AgentThinkingMedium
}
