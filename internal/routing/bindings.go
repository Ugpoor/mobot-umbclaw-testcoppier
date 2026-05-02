package routing

import (
	"strings"
)

// Binding 绑定结构
type Binding struct {
	AgentID string         `json:"agentId"`
	Match   BindingMatch   `json:"match"`
}

// BindingMatch 绑定匹配条件
type BindingMatch struct {
	Channel   string   `json:"channel"`
	AccountID string   `json:"accountId"`
	Peer      *Peer    `json:"peer"`
	GuildID   string   `json:"guildId"`
	TeamID    string   `json:"teamId"`
	Roles     []string `json:"roles"`
}

// Peer 对等方结构
type Peer struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// listBindings 列出所有绑定
func listBindings(bindings []Binding) []Binding {
	return bindings
}

// normalizeToken 标准化令牌
func normalizeToken(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// normalizeId 标准化ID
func normalizeId(value string) string {
	return strings.TrimSpace(value)
}

// resolveAccountPatternKey 解析账号模式键
func resolveAccountPatternKey(accountPattern string) string {
	if strings.TrimSpace(accountPattern) == "" {
		return DEFAULT_ACCOUNT_ID
	}
	return strings.ToLower(strings.TrimSpace(accountPattern))
}
