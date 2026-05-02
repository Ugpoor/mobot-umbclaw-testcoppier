package agent

import (
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func getNow() time.Time {
	return time.Now()
}

type AgentScopeManager struct {
	mu          sync.RWMutex
	permissions map[AgentID]*AgentPermissions
}

func NewAgentScopeManager() *AgentScopeManager {
	return &AgentScopeManager{
		permissions: make(map[AgentID]*AgentPermissions),
	}
}

func (asm *AgentScopeManager) GrantPermissions(agentId AgentID, permissions []AgentPermission, scope *AgentScope, grantedBy string) *AgentPermissions {
	asm.mu.Lock()
	defer asm.mu.Unlock()

	perm := &AgentPermissions{
		AgentId:     agentId,
		Permissions: permissions,
		Scope:       scope,
		GrantedAt:   getNow(),
		GrantedBy:   grantedBy,
	}
	asm.permissions[agentId] = perm

	return perm
}

func (asm *AgentScopeManager) GetPermissions(agentId AgentID) (*AgentPermissions, bool) {
	asm.mu.RLock()
	defer asm.mu.RUnlock()

	perm, exists := asm.permissions[agentId]
	return perm, exists
}

func (asm *AgentScopeManager) HasPermission(agentId AgentID, permission AgentPermission) bool {
	perm, exists := asm.GetPermissions(agentId)
	if !exists {
		return false
	}

	for _, p := range perm.Permissions {
		if p == permission {
			return true
		}
	}

	return false
}

func (asm *AgentScopeManager) RevokePermissions(agentId AgentID) {
	asm.mu.Lock()
	defer asm.mu.Unlock()

	delete(asm.permissions, agentId)
}

func (asm *AgentScopeManager) ListAllPermissions() map[AgentID]*AgentPermissions {
	asm.mu.RLock()
	defer asm.mu.RUnlock()

	result := make(map[AgentID]*AgentPermissions)
	for id, perm := range asm.permissions {
		result[id] = perm
	}

	return result
}

type PathPolicy struct {
	AllowedPatterns []string
	DeniedPatterns  []string
	ReadOnlyPatterns []string
}

func NewPathPolicy() *PathPolicy {
	return &PathPolicy{
		AllowedPatterns:  []string{},
		DeniedPatterns:   []string{},
		ReadOnlyPatterns: []string{},
	}
}

func (pp *PathPolicy) AddAllowedPattern(pattern string) {
	pp.AllowedPatterns = append(pp.AllowedPatterns, pattern)
}

func (pp *PathPolicy) AddDeniedPattern(pattern string) {
	pp.DeniedPatterns = append(pp.DeniedPatterns, pattern)
}

func (pp *PathPolicy) AddReadOnlyPattern(pattern string) {
	pp.ReadOnlyPatterns = append(pp.ReadOnlyPatterns, pattern)
}

func (pp *PathPolicy) IsPathAllowed(path string) bool {
	for _, pattern := range pp.DeniedPatterns {
		if matchesPattern(path, pattern) {
			return false
		}
	}

	for _, pattern := range pp.AllowedPatterns {
		if matchesPattern(path, pattern) {
			return true
		}
	}

	return len(pp.AllowedPatterns) == 0
}

func (pp *PathPolicy) IsPathReadOnly(path string) bool {
	for _, pattern := range pp.ReadOnlyPatterns {
		if matchesPattern(path, pattern) {
			return true
		}
	}

	return false
}

func matchesPattern(path, pattern string) bool {
	if pattern == "*" {
		return true
	}

	if strings.HasPrefix(pattern, "**") {
		suffix := pattern[2:]
		return strings.HasSuffix(path, suffix)
	}

	if strings.HasSuffix(pattern, "**") {
		prefix := pattern[:len(pattern)-2]
		return strings.HasPrefix(path, prefix)
	}

	matched, _ := filepath.Match(pattern, path)
	return matched
}

type AgentWorkspacePolicy struct {
	AgentId      AgentID
	WorkspaceRoot string
	PathPolicy   *PathPolicy
}

func NewAgentWorkspacePolicy(agentId AgentID, workspaceRoot string) *AgentWorkspacePolicy {
	return &AgentWorkspacePolicy{
		AgentId:       agentId,
		WorkspaceRoot: workspaceRoot,
		PathPolicy:    NewPathPolicy(),
	}
}

func (awp *AgentWorkspacePolicy) ResolvePath(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(awp.WorkspaceRoot, path)
}

func (awp *AgentWorkspacePolicy) CanRead(path string) bool {
	resolvedPath := awp.ResolvePath(path)
	return awp.PathPolicy.IsPathAllowed(resolvedPath)
}

func (awp *AgentWorkspacePolicy) CanWrite(path string) bool {
	resolvedPath := awp.ResolvePath(path)
	if !awp.PathPolicy.IsPathAllowed(resolvedPath) {
		return false
	}
	if awp.PathPolicy.IsPathReadOnly(resolvedPath) {
		return false
	}
	return true
}

func (awp *AgentWorkspacePolicy) CanExecute(path string) bool {
	resolvedPath := awp.ResolvePath(path)
	return awp.PathPolicy.IsPathAllowed(resolvedPath)
}

type AgentSubagentPolicy struct {
	AllowAgents   []AgentID
	RequireAgentId bool
}

func NewAgentSubagentPolicy() *AgentSubagentPolicy {
	return &AgentSubagentPolicy{
		AllowAgents:    []AgentID{},
		RequireAgentId: false,
	}
}

func (asp *AgentSubagentPolicy) AllowAllAgents() {
	asp.AllowAgents = []AgentID{"*"}
}

func (asp *AgentSubagentPolicy) CanSpawnAgent(agentId AgentID) bool {
	if len(asp.AllowAgents) == 0 {
		return false
	}

	for _, allowed := range asp.AllowAgents {
		if allowed == "*" {
			return true
		}
		if allowed == agentId {
			return true
		}
	}

	return false
}

type AgentSkillPolicy struct {
	AllowList []string
	DenyList  []string
}

func NewAgentSkillPolicy() *AgentSkillPolicy {
	return &AgentSkillPolicy{
		AllowList: []string{},
		DenyList:  []string{},
	}
}

func (asp *AgentSkillPolicy) AllowAllSkills() {
	asp.AllowList = []string{"*"}
}

func (asp *AgentSkillPolicy) IsSkillAllowed(skillId string) bool {
	for _, denied := range asp.DenyList {
		if matchesSkillPattern(skillId, denied) {
			return false
		}
	}

	for _, allowed := range asp.AllowList {
		if allowed == "*" {
			return true
		}
		if matchesSkillPattern(skillId, allowed) {
			return true
		}
	}

	return len(asp.AllowList) == 0
}

func matchesSkillPattern(skillId, pattern string) bool {
	if pattern == "*" {
		return true
	}

	if strings.HasSuffix(pattern, "*") {
		prefix := pattern[:len(pattern)-1]
		return strings.HasPrefix(skillId, prefix)
	}

	return skillId == pattern
}

type AgentSandboxPolicy struct {
	Mode                  string
	WorkspaceAccess       string
	SessionToolsVisibility string
	Scope                 string
}

func NewAgentSandboxPolicy() *AgentSandboxPolicy {
	return &AgentSandboxPolicy{
		Mode:                  "off",
		WorkspaceAccess:       "rw",
		SessionToolsVisibility: "spawned",
		Scope:                 "session",
	}
}

func (asp *AgentSandboxPolicy) IsSandboxEnabled() bool {
	return asp.Mode != "off"
}

func (asp *AgentSandboxPolicy) IsSessionAccessible(sessionId string, spawnedFromSession string) bool {
	if asp.SessionToolsVisibility == "all" {
		return true
	}
	return sessionId == spawnedFromSession
}

func (asp *AgentSandboxPolicy) GetWorkspaceAccessLevel() string {
	return asp.WorkspaceAccess
}

func (asp *AgentSandboxPolicy) CanAccessWorkspace() bool {
	return asp.WorkspaceAccess != "none"
}

func (asp *AgentSandboxPolicy) CanWriteWorkspace() bool {
	return asp.WorkspaceAccess == "rw"
}
