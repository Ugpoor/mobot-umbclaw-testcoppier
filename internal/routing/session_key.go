package routing

import (
	"fmt"
	"strings"
)

const (
	DEFAULT_ACCOUNT_ID = "default"
	DEFAULT_MAIN_KEY   = "main"
)

// normalizeAgentId 标准化智能体ID
func normalizeAgentId(agentId string) string {
	return strings.ToLower(strings.TrimSpace(agentId))
}

// sanitizeAgentId 清理智能体ID
func sanitizeAgentId(agentId string) string {
	return strings.TrimSpace(agentId)
}

// buildAgentMainSessionKey 构建智能体主会话键
func buildAgentMainSessionKey(agentId string) string {
	return fmt.Sprintf("%s:%s", normalizeAgentId(agentId), DEFAULT_MAIN_KEY)
}

// buildAgentPeerSessionKey 构建智能体对等方会话键
func buildAgentPeerSessionKey(agentId, channel, accountId, peerKind, peerId string) string {
	normalizedAgentId := normalizeAgentId(agentId)
	normalizedChannel := strings.ToLower(strings.TrimSpace(channel))
	normalizedAccountId := strings.ToLower(strings.TrimSpace(accountId))
	normalizedPeerKind := strings.ToLower(strings.TrimSpace(peerKind))
	normalizedPeerId := strings.TrimSpace(peerId)

	if normalizedChannel == "" {
		normalizedChannel = "unknown"
	}
	if normalizedAccountId == "" {
		normalizedAccountId = DEFAULT_ACCOUNT_ID
	}
	if normalizedPeerKind == "" {
		normalizedPeerKind = "direct"
	}

	if normalizedPeerId == "" {
		return fmt.Sprintf("%s:%s:%s", normalizedAgentId, normalizedChannel, normalizedAccountId)
	}

	return fmt.Sprintf("%s:%s:%s:%s:%s", normalizedAgentId, normalizedChannel, normalizedAccountId, normalizedPeerKind, normalizedPeerId)
}

// buildAgentSessionKey 构建智能体会话键
func buildAgentSessionKey(agentId, channel, accountId, peerKind, peerId string) string {
	return buildAgentPeerSessionKey(agentId, channel, accountId, peerKind, peerId)
}
