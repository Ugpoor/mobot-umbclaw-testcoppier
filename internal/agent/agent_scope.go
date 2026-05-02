package agent

import (
	"path/filepath"
	"strings"
)

const DEFAULT_AGENT_ID = "main"

// ResolvedAgentConfig 解析后的 agent 配置
type ResolvedAgentConfig struct {
	Name      string
	Workspace string
}

// normalizeAgentId 规范化 agent ID
func normalizeAgentId(agentId string) string {
	if agentId == "" {
		return DEFAULT_AGENT_ID
	}
	return strings.ToLower(strings.TrimSpace(agentId))
}

// ListAgentIds 获取可用的 agent ID 列表
func ListAgentIds(cfg interface{}) []string {
	// 简化版本，返回默认 agent
	return []string{DEFAULT_AGENT_ID}
}

// ResolveDefaultAgentId 解析默认 agent ID
func ResolveDefaultAgentId(cfg interface{}) string {
	return DEFAULT_AGENT_ID
}

// ResolveAgentConfig 解析 agent 配置
func ResolveAgentConfig(cfg interface{}, agentId string) *ResolvedAgentConfig {
	id := normalizeAgentId(agentId)
	return &ResolvedAgentConfig{
		Name:      id,
		Workspace: "",
	}
}

// ResolveAgentWorkspaceDir 解析 agent 工作空间目录
func ResolveAgentWorkspaceDir(cfg interface{}, agentId string) string {
	id := normalizeAgentId(agentId)
	if id == DEFAULT_AGENT_ID {
		return "./workspace"
	}
	return "./workspace/" + id
}

// ResolveAgentDir 解析 agent 目录
func ResolveAgentDir(cfg interface{}, agentId string) string {
	id := normalizeAgentId(agentId)
	return "./data/agents/" + id
}

// ResolveSessionAgentId 从会话中解析 agent ID
func ResolveSessionAgentId(sessionKey, agentId string, cfg interface{}) string {
	if agentId != "" {
		return normalizeAgentId(agentId)
	}

	if sessionKey != "" {
		parsed := ParseAgentSessionKey(sessionKey)
		if parsed != nil {
			return normalizeAgentId(parsed.AgentId)
		}
	}

	return ResolveDefaultAgentId(cfg)
}

// ParsedSessionKey 解析后的会话键
type ParsedSessionKey struct {
	AgentId string
	Channel string
	UserId  string
}

// ParseAgentSessionKey 解析会话键
func ParseAgentSessionKey(sessionKey string) *ParsedSessionKey {
	parts := strings.Split(sessionKey, ":")
	if len(parts) >= 2 {
		return &ParsedSessionKey{
			AgentId: parts[0],
			Channel: parts[1],
		}
	}
	return nil
}

// ResolveAgentIdFromSessionKey 从会话键解析 agent ID
func ResolveAgentIdFromSessionKey(sessionKey string) string {
	parsed := ParseAgentSessionKey(sessionKey)
	if parsed != nil {
		return parsed.AgentId
	}
	return DEFAULT_AGENT_ID
}

// resolveDefaultAgentWorkspaceDir 获取默认 agent 工作空间
func resolveDefaultAgentWorkspaceDir() string {
	return "./workspace"
}

// resolveUserPath 解析用户路径（简化版本）
func resolveUserPath(path string) string {
	return filepath.Clean(path)
}
