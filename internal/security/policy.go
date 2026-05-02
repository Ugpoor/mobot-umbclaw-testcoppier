package security

import (
	"fmt"
	"sync"
	"time"
)

// PolicyType 策略类型
type PolicyType string

const (
	PolicyTypeExecution  PolicyType = "execution"
	PolicyTypeFile       PolicyType = "file"
	PolicyTypeNetwork    PolicyType = "network"
	PolicyTypeResource   PolicyType = "resource"
	PolicyTypeAuthentication PolicyType = "authentication"
	PolicyTypeApproval   PolicyType = "approval"
)

// PolicyAction 策略动作
type PolicyAction string

const (
	PolicyActionAllow  PolicyAction = "allow"
	PolicyActionDeny   PolicyAction = "deny"
	PolicyActionAudit  PolicyAction = "audit"
	PolicyActionApproval PolicyAction = "approval"
)

// Policy 安全策略
type Policy struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Type        string                 `json:"type"`
	Action      string                 `json:"action"`
	Conditions  map[string]interface{} `json:"conditions"`
	Priority    int                    `json:"priority"`
	Enabled     bool                   `json:"enabled"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// PolicyManager 安全策略管理器
type PolicyManager struct {
	policies map[string]*Policy
	mu       sync.RWMutex
}

// NewPolicyManager 创建安全策略管理器实例
func NewPolicyManager() *PolicyManager {
	return &PolicyManager{
		policies: make(map[string]*Policy),
	}
}

// CreatePolicy 创建安全策略
func (pm *PolicyManager) CreatePolicy(policy *Policy) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if policy.ID == "" {
		return fmt.Errorf("policy ID is required")
	}

	if policy.Name == "" {
		return fmt.Errorf("policy name is required")
	}

	if policy.Type == "" {
		return fmt.Errorf("policy type is required")
	}

	if policy.Action == "" {
		return fmt.Errorf("policy action is required")
	}

	if _, exists := pm.policies[policy.ID]; exists {
		return fmt.Errorf("policy with ID %s already exists", policy.ID)
	}

	now := time.Now()
	policy.CreatedAt = now
	policy.UpdatedAt = now

	pm.policies[policy.ID] = policy
	return nil
}

// UpdatePolicy 更新安全策略
func (pm *PolicyManager) UpdatePolicy(policy *Policy) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if policy.ID == "" {
		return fmt.Errorf("policy ID is required")
	}

	existing, exists := pm.policies[policy.ID]
	if !exists {
		return fmt.Errorf("policy with ID %s not found", policy.ID)
	}

	policy.CreatedAt = existing.CreatedAt
	policy.UpdatedAt = time.Now()

	pm.policies[policy.ID] = policy
	return nil
}

// GetPolicy 获取安全策略
func (pm *PolicyManager) GetPolicy(id string) (*Policy, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	policy, exists := pm.policies[id]
	if !exists {
		return nil, fmt.Errorf("policy with ID %s not found", id)
	}

	return policy, nil
}

// DeletePolicy 删除安全策略
func (pm *PolicyManager) DeletePolicy(id string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.policies[id]; !exists {
		return fmt.Errorf("policy with ID %s not found", id)
	}

	delete(pm.policies, id)
	return nil
}

// ListPolicies 列出所有安全策略
func (pm *PolicyManager) ListPolicies() []*Policy {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	policies := make([]*Policy, 0, len(pm.policies))
	for _, policy := range pm.policies {
		policies = append(policies, policy)
	}

	return policies
}

// ListPoliciesByType 按类型列出安全策略
func (pm *PolicyManager) ListPoliciesByType(policyType string) []*Policy {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	var policies []*Policy
	for _, policy := range pm.policies {
		if policy.Type == policyType {
			policies = append(policies, policy)
		}
	}

	return policies
}

// ListEnabledPolicies 列出启用的安全策略
func (pm *PolicyManager) ListEnabledPolicies() []*Policy {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	var policies []*Policy
	for _, policy := range pm.policies {
		if policy.Enabled {
			policies = append(policies, policy)
		}
	}

	return policies
}

// EnablePolicy 启用安全策略
func (pm *PolicyManager) EnablePolicy(id string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	policy, exists := pm.policies[id]
	if !exists {
		return fmt.Errorf("policy with ID %s not found", id)
	}

	policy.Enabled = true
	policy.UpdatedAt = time.Now()

	return nil
}

// DisablePolicy 禁用安全策略
func (pm *PolicyManager) DisablePolicy(id string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	policy, exists := pm.policies[id]
	if !exists {
		return fmt.Errorf("policy with ID %s not found", id)
	}

	policy.Enabled = false
	policy.UpdatedAt = time.Now()

	return nil
}

// Evaluate 评估安全策略
func (pm *PolicyManager) Evaluate(context map[string]interface{}) (PolicyAction, *Policy, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	// 按优先级排序策略
	var enabledPolicies []*Policy
	for _, policy := range pm.policies {
		if policy.Enabled {
			enabledPolicies = append(enabledPolicies, policy)
		}
	}

	// 按优先级从高到低排序
	for i := 0; i < len(enabledPolicies)-1; i++ {
		for j := i + 1; j < len(enabledPolicies); j++ {
			if enabledPolicies[i].Priority < enabledPolicies[j].Priority {
				enabledPolicies[i], enabledPolicies[j] = enabledPolicies[j], enabledPolicies[i]
			}
		}
	}

	// 评估策略
	for _, policy := range enabledPolicies {
		if pm.matchesConditions(policy, context) {
			return PolicyAction(policy.Action), policy, nil
		}
	}

	// 默认允许
	return PolicyActionAllow, nil, nil
}

// matchesConditions 检查策略条件是否匹配
func (pm *PolicyManager) matchesConditions(policy *Policy, context map[string]interface{}) bool {
	if policy.Conditions == nil {
		return true
	}

	for key, expected := range policy.Conditions {
		actual, exists := context[key]
		if !exists {
			return false
		}

		if actual != expected {
			return false
		}
	}

	return true
}

// GetPolicyByPriority 按优先级获取安全策略
func (pm *PolicyManager) GetPolicyByPriority() []*Policy {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	policies := make([]*Policy, 0, len(pm.policies))
	for _, policy := range pm.policies {
		policies = append(policies, policy)
	}

	// 按优先级从高到低排序
	for i := 0; i < len(policies)-1; i++ {
		for j := i + 1; j < len(policies); j++ {
			if policies[i].Priority < policies[j].Priority {
				policies[i], policies[j] = policies[j], policies[i]
			}
		}
	}

	return policies
}

// CountPoliciesByType 按类型统计安全策略
func (pm *PolicyManager) CountPoliciesByType() map[string]int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	counts := make(map[string]int)
	for _, policy := range pm.policies {
		counts[policy.Type]++
	}

	return counts
}

// CountPoliciesByAction 按动作统计安全策略
func (pm *PolicyManager) CountPoliciesByAction() map[string]int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	counts := make(map[string]int)
	for _, policy := range pm.policies {
		counts[policy.Action]++
	}

	return counts
}

// ValidatePolicy 验证安全策略
func (pm *PolicyManager) ValidatePolicy(policy *Policy) error {
	if policy.ID == "" {
		return fmt.Errorf("policy ID is required")
	}

	if policy.Name == "" {
		return fmt.Errorf("policy name is required")
	}

	if policy.Type == "" {
		return fmt.Errorf("policy type is required")
	}

	if policy.Action == "" {
		return fmt.Errorf("policy action is required")
	}

	// 验证策略类型
	validTypes := map[string]bool{
		string(PolicyTypeExecution):  true,
		string(PolicyTypeFile):       true,
		string(PolicyTypeNetwork):    true,
		string(PolicyTypeResource):   true,
		string(PolicyTypeAuthentication): true,
		string(PolicyTypeApproval):   true,
	}

	if !validTypes[policy.Type] {
		return fmt.Errorf("invalid policy type: %s", policy.Type)
	}

	// 验证策略动作
	validActions := map[string]bool{
		string(PolicyActionAllow):    true,
		string(PolicyActionDeny):     true,
		string(PolicyActionAudit):    true,
		string(PolicyActionApproval): true,
	}

	if !validActions[policy.Action] {
		return fmt.Errorf("invalid policy action: %s", policy.Action)
	}

	return nil
}

// GetPolicyStatistics 获取策略统计信息
func (pm *PolicyManager) GetPolicyStatistics() map[string]interface{} {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	total := len(pm.policies)
	enabled := 0
	disabled := 0

	for _, policy := range pm.policies {
		if policy.Enabled {
			enabled++
		} else {
			disabled++
		}
	}

	return map[string]interface{}{
		"total":    total,
		"enabled":  enabled,
		"disabled": disabled,
		"by_type":  pm.CountPoliciesByType(),
		"by_action": pm.CountPoliciesByAction(),
	}
}
