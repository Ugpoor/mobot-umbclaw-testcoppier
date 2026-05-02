package security

import (
	"fmt"
	"sync"
	"time"
)

// ApprovalStatus 审批状态
type ApprovalStatus string

const (
	ApprovalStatusPending   ApprovalStatus = "pending"
	ApprovalStatusApproved  ApprovalStatus = "approved"
	ApprovalStatusRejected  ApprovalStatus = "rejected"
	ApprovalStatusExpired   ApprovalStatus = "expired"
	ApprovalStatusCancelled ApprovalStatus = "cancelled"
)

// ExecApproval 执行审批
type ExecApproval struct {
	ID          string         `json:"id"`
	Command     string         `json:"command"`
	Args        []string       `json:"args"`
	User        string         `json:"user"`
	Reason      string         `json:"reason"`
	Status      ApprovalStatus `json:"status"`
	Approver    string         `json:"approver"`
	ApprovalReason string       `json:"approval_reason"`
	ExpiresAt   time.Time      `json:"expires_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// ExecApprovalManager 执行审批管理器
type ExecApprovalManager struct {
	approvals map[string]*ExecApproval
	mu        sync.RWMutex
	expiryDuration time.Duration
}

// NewExecApprovalManager 创建执行审批管理器实例
func NewExecApprovalManager(expiryDuration time.Duration) *ExecApprovalManager {
	if expiryDuration == 0 {
		expiryDuration = 24 * time.Hour
	}

	manager := &ExecApprovalManager{
		approvals:      make(map[string]*ExecApproval),
		expiryDuration: expiryDuration,
	}

	// 启动过期检查
	go manager.cleanupExpired()

	return manager
}

// CreateApproval 创建执行审批
func (eam *ExecApprovalManager) CreateApproval(approval *ExecApproval) error {
	eam.mu.Lock()
	defer eam.mu.Unlock()

	if approval.ID == "" {
		return fmt.Errorf("approval ID is required")
	}

	if approval.Command == "" {
		return fmt.Errorf("command is required")
	}

	if approval.User == "" {
		return fmt.Errorf("user is required")
	}

	if _, exists := eam.approvals[approval.ID]; exists {
		return fmt.Errorf("approval with ID %s already exists", approval.ID)
	}

	now := time.Now()
	approval.CreatedAt = now
	approval.UpdatedAt = now
	approval.Status = ApprovalStatusPending
	approval.ExpiresAt = now.Add(eam.expiryDuration)

	eam.approvals[approval.ID] = approval
	return nil
}

// GetApproval 获取执行审批
func (eam *ExecApprovalManager) GetApproval(id string) (*ExecApproval, error) {
	eam.mu.RLock()
	defer eam.mu.RUnlock()

	approval, exists := eam.approvals[id]
	if !exists {
		return nil, fmt.Errorf("approval with ID %s not found", id)
	}

	// 检查是否过期
	if approval.Status == ApprovalStatusPending && time.Now().After(approval.ExpiresAt) {
		approval.Status = ApprovalStatusExpired
		approval.UpdatedAt = time.Now()
	}

	return approval, nil
}

// UpdateApproval 更新执行审批
func (eam *ExecApprovalManager) UpdateApproval(approval *ExecApproval) error {
	eam.mu.Lock()
	defer eam.mu.Unlock()

	if approval.ID == "" {
		return fmt.Errorf("approval ID is required")
	}

	existing, exists := eam.approvals[approval.ID]
	if !exists {
		return fmt.Errorf("approval with ID %s not found", approval.ID)
	}

	approval.CreatedAt = existing.CreatedAt
	approval.UpdatedAt = time.Now()

	eam.approvals[approval.ID] = approval
	return nil
}

// DeleteApproval 删除执行审批
func (eam *ExecApprovalManager) DeleteApproval(id string) error {
	eam.mu.Lock()
	defer eam.mu.Unlock()

	if _, exists := eam.approvals[id]; !exists {
		return fmt.Errorf("approval with ID %s not found", id)
	}

	delete(eam.approvals, id)
	return nil
}

// ListApprovals 列出所有执行审批
func (eam *ExecApprovalManager) ListApprovals() []*ExecApproval {
	eam.mu.RLock()
	defer eam.mu.RUnlock()

	approvals := make([]*ExecApproval, 0, len(eam.approvals))
	for _, approval := range eam.approvals {
		approvals = append(approvals, approval)
	}

	return approvals
}

// ListApprovalsByStatus 按状态列出执行审批
func (eam *ExecApprovalManager) ListApprovalsByStatus(status ApprovalStatus) []*ExecApproval {
	eam.mu.RLock()
	defer eam.mu.RUnlock()

	var approvals []*ExecApproval
	for _, approval := range eam.approvals {
		if approval.Status == status {
			approvals = append(approvals, approval)
		}
	}

	return approvals
}

// Approve 批准执行审批
func (eam *ExecApprovalManager) Approve(id string, approver string, reason string) error {
	eam.mu.Lock()
	defer eam.mu.Unlock()

	approval, exists := eam.approvals[id]
	if !exists {
		return fmt.Errorf("approval with ID %s not found", id)
	}

	if approval.Status != ApprovalStatusPending {
		return fmt.Errorf("approval is not in pending status: %s", approval.Status)
	}

	approval.Status = ApprovalStatusApproved
	approval.Approver = approver
	approval.ApprovalReason = reason
	approval.UpdatedAt = time.Now()

	return nil
}

// Reject 拒绝执行审批
func (eam *ExecApprovalManager) Reject(id string, approver string, reason string) error {
	eam.mu.Lock()
	defer eam.mu.Unlock()

	approval, exists := eam.approvals[id]
	if !exists {
		return fmt.Errorf("approval with ID %s not found", id)
	}

	if approval.Status != ApprovalStatusPending {
		return fmt.Errorf("approval is not in pending status: %s", approval.Status)
	}

	approval.Status = ApprovalStatusRejected
	approval.Approver = approver
	approval.ApprovalReason = reason
	approval.UpdatedAt = time.Now()

	return nil
}

// Cancel 取消执行审批
func (eam *ExecApprovalManager) Cancel(id string, user string, reason string) error {
	eam.mu.Lock()
	defer eam.mu.Unlock()

	approval, exists := eam.approvals[id]
	if !exists {
		return fmt.Errorf("approval with ID %s not found", id)
	}

	if approval.Status != ApprovalStatusPending {
		return fmt.Errorf("approval is not in pending status: %s", approval.Status)
	}

	approval.Status = ApprovalStatusCancelled
	approval.Approver = user
	approval.ApprovalReason = reason
	approval.UpdatedAt = time.Now()

	return nil
}

// IsApproved 检查执行审批是否已批准
func (eam *ExecApprovalManager) IsApproved(id string) (bool, error) {
	approval, err := eam.GetApproval(id)
	if err != nil {
		return false, err
	}

	return approval.Status == ApprovalStatusApproved, nil
}

// GetPendingApprovals 获取待处理的执行审批
func (eam *ExecApprovalManager) GetPendingApprovals() []*ExecApproval {
	return eam.ListApprovalsByStatus(ApprovalStatusPending)
}

// GetExpiredApprovals 获取已过期的执行审批
func (eam *ExecApprovalManager) GetExpiredApprovals() []*ExecApproval {
	return eam.ListApprovalsByStatus(ApprovalStatusExpired)
}

// GetApprovedApprovals 获取已批准的执行审批
func (eam *ExecApprovalManager) GetApprovedApprovals() []*ExecApproval {
	return eam.ListApprovalsByStatus(ApprovalStatusApproved)
}

// GetRejectedApprovals 获取已拒绝的执行审批
func (eam *ExecApprovalManager) GetRejectedApprovals() []*ExecApproval {
	return eam.ListApprovalsByStatus(ApprovalStatusRejected)
}

// cleanupExpired 清理过期的执行审批
func (eam *ExecApprovalManager) cleanupExpired() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		<-ticker.C
		eam.mu.Lock()
		now := time.Now()

		for id, approval := range eam.approvals {
			if approval.Status == ApprovalStatusPending && now.After(approval.ExpiresAt) {
				approval.Status = ApprovalStatusExpired
				approval.UpdatedAt = now
			}
			// 清理过期超过7天的审批
			if now.Sub(approval.ExpiresAt) > 7*24*time.Hour {
				delete(eam.approvals, id)
			}
		}

		eam.mu.Unlock()
	}
}

// SetExpiryDuration 设置过期时间
func (eam *ExecApprovalManager) SetExpiryDuration(duration time.Duration) {
	eam.mu.Lock()
	defer eam.mu.Unlock()

	eam.expiryDuration = duration
}

// GetExpiryDuration 获取过期时间
func (eam *ExecApprovalManager) GetExpiryDuration() time.Duration {
	eam.mu.RLock()
	defer eam.mu.RUnlock()

	return eam.expiryDuration
}

// CountApprovalsByStatus 按状态统计执行审批
func (eam *ExecApprovalManager) CountApprovalsByStatus() map[ApprovalStatus]int {
	eam.mu.RLock()
	defer eam.mu.RUnlock()

	counts := make(map[ApprovalStatus]int)
	for _, approval := range eam.approvals {
		counts[approval.Status]++
	}

	return counts
}
