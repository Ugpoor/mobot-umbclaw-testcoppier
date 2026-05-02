package tools

import (
	"fmt"
	"sync"

	"github.com/openclaw/mobot/internal/domain"
)

type ToolManager struct {
	executors   map[string]domain.ToolExecutor
	policies    map[string]domain.ToolPolicy
	provider    domain.ToolProvider
	mu          sync.RWMutex
	maxToolCalls int
}

func NewToolManager(provider domain.ToolProvider) *ToolManager {
	return &ToolManager{
		executors:    make(map[string]domain.ToolExecutor),
		policies:     make(map[string]domain.ToolPolicy),
		provider:     provider,
		maxToolCalls: 5,
	}
}

func (tm *ToolManager) RegisterExecutor(name string, executor domain.ToolExecutor) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.executors[name] = executor
}

func (tm *ToolManager) SetPolicy(agentID string, policy domain.ToolPolicy) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.policies[agentID] = policy
}

func (tm *ToolManager) GetPolicy(agentID string) domain.ToolPolicy {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	if policy, ok := tm.policies[agentID]; ok {
		return policy
	}
	return domain.ToolPolicy{AllowAll: true}
}

func (tm *ToolManager) IsToolAllowed(agentID, toolName string) bool {
	policy := tm.GetPolicy(agentID)

	if policy.DenyAll {
		return false
	}

	if policy.AllowAll {
		return true
	}

	if len(policy.Deny) > 0 {
		for _, denied := range policy.Deny {
			if denied == toolName {
				return false
			}
		}
	}

	if len(policy.Allow) > 0 {
		for _, allowed := range policy.Allow {
			if allowed == toolName {
				return true
			}
		}
		return false
	}

	return true
}

func (tm *ToolManager) ListAllTools() []domain.ToolDefinition {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	var allTools []domain.ToolDefinition
	for _, executor := range tm.executors {
		tools := executor.ListTools()
		allTools = append(allTools, tools...)
	}
	return allTools
}

func (tm *ToolManager) GetToolDefinition(toolName string) (*domain.ToolDefinition, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	for _, executor := range tm.executors {
		def, err := executor.GetToolDefinition(toolName)
		if err == nil {
			return def, nil
		}
	}

	return nil, fmt.Errorf("tool not found: %s", toolName)
}

func (tm *ToolManager) ExecuteTool(agentID string, toolCall domain.ToolCall) (domain.ToolCallResult, error) {
	if !tm.IsToolAllowed(agentID, toolCall.Name) {
		return domain.ToolCallResult{
			ToolName:  toolCall.Name,
			CallId:    toolCall.CallId,
			Error:     fmt.Sprintf("tool %s is not allowed for agent %s", toolCall.Name, agentID),
			Success:   false,
			Timestamp: 0,
		}, nil
	}

	tm.mu.RLock()
	defer tm.mu.RUnlock()

	for _, executor := range tm.executors {
		_, err := executor.GetToolDefinition(toolCall.Name)
		if err == nil {
			return executor.Execute(toolCall)
		}
	}

	return domain.ToolCallResult{
		ToolName:  toolCall.Name,
		CallId:    toolCall.CallId,
		Error:     fmt.Sprintf("tool not found: %s", toolCall.Name),
		Success:   false,
		Timestamp: 0,
	}, fmt.Errorf("tool not found: %s", toolCall.Name)
}

func (tm *ToolManager) FormatToolsForProvider() interface{} {
	if tm.provider == nil {
		return tm.ListAllTools()
	}
	return tm.provider.FormatToolDefinitions(tm.ListAllTools())
}

func (tm *ToolManager) ParseToolCall(response string) ([]domain.ToolCall, error) {
	if tm.provider != nil && tm.provider.SupportsToolCalls() {
		return tm.provider.ParseToolCall(response)
	}
	return domain.ParseToolCallsFromResponse(response)
}

func (tm *ToolManager) SetMaxToolCalls(max int) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.maxToolCalls = max
}

func (tm *ToolManager) GetMaxToolCalls() int {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tm.maxToolCalls
}
