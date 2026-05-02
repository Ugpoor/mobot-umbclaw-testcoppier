package routing

import (
	"fmt"
	"strings"
	"sync"
)

// ResolveAgentRouteInput 解析智能体路由输入
type ResolveAgentRouteInput struct {
	Bindings     []Binding
	Agents       []string
	Channel      string
	AccountID    string
	Peer         *Peer
	ParentPeer   *Peer
	GuildID      string
	TeamID       string
	MemberRoleIDs []string
}

// ResolvedAgentRoute 解析后的智能体路由
type ResolvedAgentRoute struct {
	AgentID        string
	Channel        string
	AccountID      string
	SessionKey     string
	MainSessionKey string
	LastRoutePolicy string
	MatchedBy      string
}

// BindingMatchState 绑定匹配状态
type BindingMatchState string

const (
	BindingMatchStateNone      BindingMatchState = "none"
	BindingMatchStateInvalid   BindingMatchState = "invalid"
	BindingMatchStateWildcard  BindingMatchState = "wildcard"
	BindingMatchStateValid     BindingMatchState = "valid"
)

// NormalizedPeerConstraint 标准化对等方约束
type NormalizedPeerConstraint struct {
	State BindingMatchState
	Kind  string
	ID    string
}

// NormalizedBindingMatch 标准化绑定匹配
type NormalizedBindingMatch struct {
	AccountPattern string
	Peer           NormalizedPeerConstraint
	GuildID        string
	TeamID         string
	Roles          []string
}

// EvaluatedBinding 评估后的绑定
type EvaluatedBinding struct {
	Binding Binding
	Match   NormalizedBindingMatch
	Order   int
}

// EvaluatedBindingsIndex 评估后的绑定索引
type EvaluatedBindingsIndex struct {
	ByPeer           map[string][]EvaluatedBinding
	ByPeerWildcard   []EvaluatedBinding
	ByGuildWithRoles map[string][]EvaluatedBinding
	ByGuild          map[string][]EvaluatedBinding
	ByTeam           map[string][]EvaluatedBinding
	ByAccount        []EvaluatedBinding
	ByChannel        []EvaluatedBinding
}

// bindingCache 绑定缓存
type bindingCache struct {
	Bindings  []Binding
	ByChannel map[string][]EvaluatedBinding
	ByIndex   map[string]EvaluatedBindingsIndex
}

var (
	bindingCacheMap sync.Map
	routeCacheMap   sync.Map
)

// resolveDefaultAgentId 解析默认智能体ID
func resolveDefaultAgentId(agents []string) string {
	if len(agents) > 0 {
		return agents[0]
	}
	return "default"
}

// pickFirstExistingAgentId 选择第一个存在的智能体ID
func pickFirstExistingAgentId(agents []string, agentId string) string {
	trimmed := strings.TrimSpace(agentId)
	if trimmed == "" {
		return resolveDefaultAgentId(agents)
	}

	normalized := normalizeAgentId(trimmed)
	for _, agent := range agents {
		if normalizeAgentId(agent) == normalized {
			return agent
		}
	}

	return resolveDefaultAgentId(agents)
}

// normalizePeerConstraint 标准化对等方约束
func normalizePeerConstraint(peer *Peer) NormalizedPeerConstraint {
	if peer == nil {
		return NormalizedPeerConstraint{State: BindingMatchStateNone}
	}

	kind := strings.ToLower(strings.TrimSpace(peer.Kind))
	id := strings.TrimSpace(peer.ID)

	if kind == "" || id == "" {
		return NormalizedPeerConstraint{State: BindingMatchStateInvalid}
	}

	if id == "*" {
		return NormalizedPeerConstraint{State: BindingMatchStateWildcard, Kind: kind}
	}

	return NormalizedPeerConstraint{State: BindingMatchStateValid, Kind: kind, ID: id}
}

// normalizeBindingMatch 标准化绑定匹配
func normalizeBindingMatch(match BindingMatch) NormalizedBindingMatch {
	return NormalizedBindingMatch{
		AccountPattern: strings.TrimSpace(match.AccountID),
		Peer:           normalizePeerConstraint(match.Peer),
		GuildID:        strings.TrimSpace(match.GuildID),
		TeamID:         strings.TrimSpace(match.TeamID),
		Roles:          match.Roles,
	}
}

// buildEvaluatedBindings 构建评估后的绑定
func buildEvaluatedBindings(bindings []Binding) []EvaluatedBinding {
	evaluated := make([]EvaluatedBinding, 0, len(bindings))
	for i, binding := range bindings {
		evaluated = append(evaluated, EvaluatedBinding{
			Binding: binding,
			Match:   normalizeBindingMatch(binding.Match),
			Order:   i,
		})
	}
	return evaluated
}

// buildEvaluatedBindingsIndex 构建评估后的绑定索引
func buildEvaluatedBindingsIndex(bindings []EvaluatedBinding) EvaluatedBindingsIndex {
	index := EvaluatedBindingsIndex{
		ByPeer:           make(map[string][]EvaluatedBinding),
		ByGuildWithRoles: make(map[string][]EvaluatedBinding),
		ByGuild:          make(map[string][]EvaluatedBinding),
		ByTeam:           make(map[string][]EvaluatedBinding),
		ByAccount:        []EvaluatedBinding{},
		ByChannel:        []EvaluatedBinding{},
	}

	for _, binding := range bindings {
		if binding.Match.Peer.State == BindingMatchStateValid {
			key := fmt.Sprintf("%s:%s", binding.Match.Peer.Kind, binding.Match.Peer.ID)
			index.ByPeer[key] = append(index.ByPeer[key], binding)
			continue
		}

		if binding.Match.Peer.State == BindingMatchStateWildcard {
			index.ByPeerWildcard = append(index.ByPeerWildcard, binding)
			continue
		}

		if binding.Match.GuildID != "" && len(binding.Match.Roles) > 0 {
			index.ByGuildWithRoles[binding.Match.GuildID] = append(index.ByGuildWithRoles[binding.Match.GuildID], binding)
			continue
		}

		if binding.Match.GuildID != "" {
			index.ByGuild[binding.Match.GuildID] = append(index.ByGuild[binding.Match.GuildID], binding)
			continue
		}

		if binding.Match.TeamID != "" {
			index.ByTeam[binding.Match.TeamID] = append(index.ByTeam[binding.Match.TeamID], binding)
			continue
		}

		if binding.Match.AccountPattern != "*" {
			index.ByAccount = append(index.ByAccount, binding)
			continue
		}

		index.ByChannel = append(index.ByChannel, binding)
	}

	return index
}

// getEvaluatedBindings 获取评估后的绑定
func getEvaluatedBindings(bindings []Binding, channel, accountId string) []EvaluatedBinding {
	cacheKey := fmt.Sprintf("%s:%s", channel, accountId)
	if cached, ok := bindingCacheMap.Load(cacheKey); ok {
		if cache, ok := cached.(bindingCache); ok && equalBindings(cache.Bindings, bindings) {
			return cache.ByChannel[channel]
		}
	}

	evaluated := buildEvaluatedBindings(bindings)
	byChannel := make(map[string][]EvaluatedBinding)
	for _, binding := range evaluated {
		if binding.Match.Peer.State != BindingMatchStateInvalid {
			byChannel[binding.Binding.Match.Channel] = append(byChannel[binding.Binding.Match.Channel], binding)
		}
	}

	cache := bindingCache{
		Bindings:  bindings,
		ByChannel: byChannel,
		ByIndex:   make(map[string]EvaluatedBindingsIndex),
	}
	bindingCacheMap.Store(cacheKey, cache)

	return byChannel[channel]
}

// getEvaluatedBindingsIndex 获取评估后的绑定索引
func getEvaluatedBindingsIndex(bindings []Binding, channel, accountId string) EvaluatedBindingsIndex {
	cacheKey := fmt.Sprintf("%s:%s", channel, accountId)
	if cached, ok := bindingCacheMap.Load(cacheKey); ok {
		if cache, ok := cached.(bindingCache); ok && equalBindings(cache.Bindings, bindings) {
			if index, ok := cache.ByIndex[cacheKey]; ok {
				return index
			}
		}
	}

	evaluated := getEvaluatedBindings(bindings, channel, accountId)
	index := buildEvaluatedBindingsIndex(evaluated)

	if cached, ok := bindingCacheMap.Load(cacheKey); ok {
		if cache, ok := cached.(bindingCache); ok {
			cache.ByIndex[cacheKey] = index
			bindingCacheMap.Store(cacheKey, cache)
		}
	}

	return index
}

// equalBindings 比较两个绑定数组是否相等
func equalBindings(a, b []Binding) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].AgentID != b[i].AgentID {
			return false
		}
	}
	return true
}

// peerLookupKeys 生成对等方查找键
func peerLookupKeys(kind, id string) []string {
	if kind == "group" {
		return []string{fmt.Sprintf("group:%s", id), fmt.Sprintf("channel:%s", id)}
	}
	if kind == "channel" {
		return []string{fmt.Sprintf("channel:%s", id), fmt.Sprintf("group:%s", id)}
	}
	return []string{fmt.Sprintf("%s:%s", kind, id)}
}

// collectPeerIndexedBindings 收集对等方索引的绑定
func collectPeerIndexedBindings(index EvaluatedBindingsIndex, peer *Peer) []EvaluatedBinding {
	if peer == nil {
		return []EvaluatedBinding{}
	}

	out := []EvaluatedBinding{}
	seen := make(map[EvaluatedBinding]bool)

	for _, key := range peerLookupKeys(peer.Kind, peer.ID) {
		if matches, ok := index.ByPeer[key]; ok {
			for _, match := range matches {
				if !seen[match] {
					seen[match] = true
					out = append(out, match)
				}
			}
		}
	}

	return out
}

// peerKindMatches 对等方类型是否匹配
func peerKindMatches(bindingKind, scopeKind string) bool {
	if bindingKind == scopeKind {
		return true
	}
	both := map[string]bool{bindingKind: true, scopeKind: true}
	return both["group"] && both["channel"]
}

// matchesBindingScope 绑定范围是否匹配
func matchesBindingScope(match NormalizedBindingMatch, scope struct {
	Peer          *Peer
	GuildID       string
	TeamID        string
	MemberRoleIDs []string
}) bool {
	if match.Peer.State == BindingMatchStateInvalid {
		return false
	}

	if match.Peer.State == BindingMatchStateValid {
		if scope.Peer == nil || !peerKindMatches(match.Peer.Kind, scope.Peer.Kind) || scope.Peer.ID != match.Peer.ID {
			return false
		}
	}

	if match.Peer.State == BindingMatchStateWildcard {
		if scope.Peer == nil || !peerKindMatches(match.Peer.Kind, scope.Peer.Kind) {
			return false
		}
	}

	if match.GuildID != "" && match.GuildID != scope.GuildID {
		return false
	}

	if match.TeamID != "" && match.TeamID != scope.TeamID {
		return false
	}

	if len(match.Roles) > 0 {
		roleMap := make(map[string]bool)
		for _, role := range scope.MemberRoleIDs {
			roleMap[role] = true
		}
		for _, role := range match.Roles {
			if roleMap[role] {
				return true
			}
		}
		return false
	}

	return true
}

// deriveLastRoutePolicy 推导最后路由策略
func deriveLastRoutePolicy(sessionKey, mainSessionKey string) string {
	if sessionKey == mainSessionKey {
		return "main"
	}
	return "session"
}

// ResolveAgentRoute 解析智能体路由
func ResolveAgentRoute(input ResolveAgentRouteInput) ResolvedAgentRoute {
	channel := normalizeToken(input.Channel)
	accountId := resolveAccountPatternKey(input.AccountID)
	peer := input.Peer
	parentPeer := input.ParentPeer
	guildId := normalizeId(input.GuildID)
	teamId := normalizeId(input.TeamID)
	memberRoleIds := input.MemberRoleIDs

	// 生成缓存键
	cacheKey := fmt.Sprintf("%s:%s:%s:%s:%s:%s:%v", channel, accountId, peerKindId(peer), peerKindId(parentPeer), guildId, teamId, memberRoleIds)

	// 检查缓存
	if cached, ok := routeCacheMap.Load(cacheKey); ok {
		if route, ok := cached.(ResolvedAgentRoute); ok {
			return route
		}
	}

	// 获取评估后的绑定
	bindings := getEvaluatedBindings(input.Bindings, channel, accountId)
	bindingsIndex := getEvaluatedBindingsIndex(input.Bindings, channel, accountId)

	// 选择智能体
	choose := func(agentId, matchedBy string) ResolvedAgentRoute {
		resolvedAgentId := pickFirstExistingAgentId(input.Agents, agentId)
		sessionKey := buildAgentSessionKey(resolvedAgentId, channel, accountId, peerKind(peer), peerId(peer))
		mainSessionKey := buildAgentMainSessionKey(resolvedAgentId)
		lastRoutePolicy := deriveLastRoutePolicy(sessionKey, mainSessionKey)

		route := ResolvedAgentRoute{
			AgentID:        resolvedAgentId,
			Channel:        channel,
			AccountID:      accountId,
			SessionKey:     sessionKey,
			MainSessionKey: mainSessionKey,
			LastRoutePolicy: lastRoutePolicy,
			MatchedBy:      matchedBy,
		}

		// 缓存结果
		routeCacheMap.Store(cacheKey, route)

		return route
	}

	// 匹配优先级
	tiers := []struct {
		MatchedBy   string
		Enabled     bool
		ScopePeer   *Peer
		Candidates  []EvaluatedBinding
		Predicate   func(EvaluatedBinding) bool
	}{
		{
			MatchedBy:   "binding.peer",
			Enabled:     peer != nil,
			ScopePeer:   peer,
			Candidates:  collectPeerIndexedBindings(bindingsIndex, peer),
			Predicate:   func(binding EvaluatedBinding) bool { return binding.Match.Peer.State == BindingMatchStateValid },
		},
		{
			MatchedBy:   "binding.peer.parent",
			Enabled:     parentPeer != nil,
			ScopePeer:   parentPeer,
			Candidates:  collectPeerIndexedBindings(bindingsIndex, parentPeer),
			Predicate:   func(binding EvaluatedBinding) bool { return binding.Match.Peer.State == BindingMatchStateValid },
		},
		{
			MatchedBy:   "binding.peer.wildcard",
			Enabled:     peer != nil,
			ScopePeer:   peer,
			Candidates:  bindingsIndex.ByPeerWildcard,
			Predicate:   func(binding EvaluatedBinding) bool { return binding.Match.Peer.State == BindingMatchStateWildcard },
		},
		{
			MatchedBy:   "binding.guild+roles",
			Enabled:     guildId != "" && len(memberRoleIds) > 0,
			ScopePeer:   peer,
			Candidates:  bindingsIndex.ByGuildWithRoles[guildId],
			Predicate:   func(binding EvaluatedBinding) bool { return binding.Match.GuildID != "" && len(binding.Match.Roles) > 0 },
		},
		{
			MatchedBy:   "binding.guild",
			Enabled:     guildId != "",
			ScopePeer:   peer,
			Candidates:  bindingsIndex.ByGuild[guildId],
			Predicate:   func(binding EvaluatedBinding) bool { return binding.Match.GuildID != "" && len(binding.Match.Roles) == 0 },
		},
		{
			MatchedBy:   "binding.team",
			Enabled:     teamId != "",
			ScopePeer:   peer,
			Candidates:  bindingsIndex.ByTeam[teamId],
			Predicate:   func(binding EvaluatedBinding) bool { return binding.Match.TeamID != "" },
		},
		{
			MatchedBy:   "binding.account",
			Enabled:     true,
			ScopePeer:   peer,
			Candidates:  bindingsIndex.ByAccount,
			Predicate:   func(binding EvaluatedBinding) bool { return binding.Match.AccountPattern != "*" },
		},
		{
			MatchedBy:   "binding.channel",
			Enabled:     true,
			ScopePeer:   peer,
			Candidates:  bindingsIndex.ByChannel,
			Predicate:   func(binding EvaluatedBinding) bool { return binding.Match.AccountPattern == "*" },
		},
	}

	// 遍历匹配优先级
	for _, tier := range tiers {
		if !tier.Enabled {
			continue
		}

		for _, candidate := range tier.Candidates {
			if tier.Predicate(candidate) && matchesBindingScope(candidate.Match, struct {
				Peer          *Peer
				GuildID       string
				TeamID        string
				MemberRoleIDs []string
			}{
				Peer:          tier.ScopePeer,
				GuildID:       guildId,
				TeamID:        teamId,
				MemberRoleIDs: memberRoleIds,
			}) {
				return choose(candidate.Binding.AgentID, tier.MatchedBy)
			}
		}
	}

	// 返回默认智能体
	return choose(resolveDefaultAgentId(input.Agents), "default")
}

// peerKindId 获取对等方类型和ID
func peerKindId(peer *Peer) string {
	if peer == nil {
		return "-"
	}
	return fmt.Sprintf("%s:%s", peer.Kind, peer.ID)
}

// peerKind 获取对等方类型
func peerKind(peer *Peer) string {
	if peer == nil {
		return "direct"
	}
	return peer.Kind
}

// peerId 获取对等方ID
func peerId(peer *Peer) string {
	if peer == nil {
		return ""
	}
	return peer.ID
}
