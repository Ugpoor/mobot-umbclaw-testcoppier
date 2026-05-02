package flows

import (
	"fmt"
	"sync"
)

// FlowStatus 工作流状态
type FlowStatus string

const (
	FlowStatusIdle      FlowStatus = "idle"
	FlowStatusRunning   FlowStatus = "running"
	FlowStatusCompleted FlowStatus = "completed"
	FlowStatusFailed    FlowStatus = "failed"
	FlowStatusPaused    FlowStatus = "paused"
)

// NodeType 节点类型
type NodeType string

const (
	NodeTypeAction    NodeType = "action"
	NodeTypeDecision  NodeType = "decision"
	NodeTypeParallel  NodeType = "parallel"
	NodeTypeLoop      NodeType = "loop"
	NodeTypeSubflow   NodeType = "subflow"
)

// Node 节点
type Node struct {
	ID          string                 `json:"id"`
	Type        NodeType               `json:"type"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Properties  map[string]interface{} `json:"properties"`
	Next        []string               `json:"next"`
}

// Flow 工作流
type Flow struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Nodes       map[string]Node        `json:"nodes"`
	StartNode   string                 `json:"start_node"`
	Variables   map[string]interface{} `json:"variables"`
	Status      FlowStatus             `json:"status"`
	CreatedAt   int64                  `json:"created_at"`
	UpdatedAt   int64                  `json:"updated_at"`
}

// FlowInstance 工作流实例
type FlowInstance struct {
	ID        string                 `json:"id"`
	FlowID    string                 `json:"flow_id"`
	Status    FlowStatus             `json:"status"`
	Variables map[string]interface{} `json:"variables"`
	CurrentNode string               `json:"current_node"`
	CreatedAt int64                  `json:"created_at"`
	UpdatedAt int64                  `json:"updated_at"`
}

// FlowExecutor 工作流执行器接口
type FlowExecutor interface {
	Execute(flow Flow, variables map[string]interface{}) (*FlowInstance, error)
	Resume(instanceID string) error
	Pause(instanceID string) error
	Cancel(instanceID string) error
	GetInstance(instanceID string) (*FlowInstance, error)
}

// Manager 工作流管理器
type Manager struct {
	flows      map[string]Flow
	instances  map[string]*FlowInstance
	executor   FlowExecutor
	mu         sync.RWMutex
}

// NewManager 创建工作流管理器
func NewManager(executor FlowExecutor) *Manager {
	return &Manager{
		flows:      make(map[string]Flow),
		instances:  make(map[string]*FlowInstance),
		executor:   executor,
	}
}

// CreateFlow 创建工作流
func (m *Manager) CreateFlow(flow Flow) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.flows[flow.ID]; ok {
		return fmt.Errorf("flow already exists: %s", flow.ID)
	}

	flow.Status = FlowStatusIdle
	flow.CreatedAt = 0
	flow.UpdatedAt = 0

	m.flows[flow.ID] = flow
	return nil
}

// UpdateFlow 更新工作流
func (m *Manager) UpdateFlow(flow Flow) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.flows[flow.ID]; !ok {
		return fmt.Errorf("flow not found: %s", flow.ID)
	}

	flow.UpdatedAt = 0
	m.flows[flow.ID] = flow
	return nil
}

// DeleteFlow 删除工作流
func (m *Manager) DeleteFlow(flowID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.flows[flowID]; !ok {
		return fmt.Errorf("flow not found: %s", flowID)
	}

	// 检查是否有正在运行的实例
	for _, instance := range m.instances {
		if instance.FlowID == flowID && instance.Status == FlowStatusRunning {
			return fmt.Errorf("flow has running instances: %s", flowID)
		}
	}

	delete(m.flows, flowID)
	return nil
}

// GetFlow 获取工作流
func (m *Manager) GetFlow(flowID string) (Flow, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	flow, ok := m.flows[flowID]
	if !ok {
		return Flow{}, fmt.Errorf("flow not found: %s", flowID)
	}
	return flow, nil
}

// ListFlows 列出所有工作流
func (m *Manager) ListFlows() []Flow {
	m.mu.RLock()
	defer m.mu.RUnlock()

	flows := make([]Flow, 0, len(m.flows))
	for _, flow := range m.flows {
		flows = append(flows, flow)
	}
	return flows
}

// StartFlow 启动工作流
func (m *Manager) StartFlow(flowID string, variables map[string]interface{}) (*FlowInstance, error) {
	m.mu.Lock()
	flow, ok := m.flows[flowID]
	m.mu.Unlock()

	if !ok {
		return nil, fmt.Errorf("flow not found: %s", flowID)
	}

	if m.executor == nil {
		return nil, fmt.Errorf("no executor set")
	}

	instance, err := m.executor.Execute(flow, variables)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	m.instances[instance.ID] = instance
	m.mu.Unlock()

	return instance, nil
}

// GetInstance 获取工作流实例
func (m *Manager) GetInstance(instanceID string) (*FlowInstance, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	instance, ok := m.instances[instanceID]
	if !ok {
		return nil, fmt.Errorf("instance not found: %s", instanceID)
	}
	return instance, nil
}

// ListInstances 列出所有工作流实例
func (m *Manager) ListInstances(flowID string) []*FlowInstance {
	m.mu.RLock()
	defer m.mu.RUnlock()

	instances := []*FlowInstance{}
	for _, instance := range m.instances {
		if flowID == "" || instance.FlowID == flowID {
			instances = append(instances, instance)
		}
	}
	return instances
}

// ResumeInstance 恢复工作流实例
func (m *Manager) ResumeInstance(instanceID string) error {
	m.mu.Lock()
	instance, ok := m.instances[instanceID]
	m.mu.Unlock()

	if !ok {
		return fmt.Errorf("instance not found: %s", instanceID)
	}

	if m.executor == nil {
		return fmt.Errorf("no executor set")
	}

	if err := m.executor.Resume(instanceID); err != nil {
		return err
	}

	m.mu.Lock()
	instance.Status = FlowStatusRunning
	instance.UpdatedAt = 0
	m.mu.Unlock()

	return nil
}

// PauseInstance 暂停工作流实例
func (m *Manager) PauseInstance(instanceID string) error {
	m.mu.Lock()
	instance, ok := m.instances[instanceID]
	m.mu.Unlock()

	if !ok {
		return fmt.Errorf("instance not found: %s", instanceID)
	}

	if m.executor == nil {
		return fmt.Errorf("no executor set")
	}

	if err := m.executor.Pause(instanceID); err != nil {
		return err
	}

	m.mu.Lock()
	instance.Status = FlowStatusPaused
	instance.UpdatedAt = 0
	m.mu.Unlock()

	return nil
}

// CancelInstance 取消工作流实例
func (m *Manager) CancelInstance(instanceID string) error {
	m.mu.Lock()
	instance, ok := m.instances[instanceID]
	m.mu.Unlock()

	if !ok {
		return fmt.Errorf("instance not found: %s", instanceID)
	}

	if m.executor == nil {
		return fmt.Errorf("no executor set")
	}

	if err := m.executor.Cancel(instanceID); err != nil {
		return err
	}

	m.mu.Lock()
	instance.Status = FlowStatusFailed
	instance.UpdatedAt = 0
	m.mu.Unlock()

	return nil
}
