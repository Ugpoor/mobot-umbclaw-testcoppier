package infrastructure

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"github.com/openclaw/mobot/internal/domain"
)

// Database 数据库实现
type Database struct {
	dir string
}

// NewDatabase 创建数据库实例
func NewDatabase() *Database {
	dir := "./data"
	os.MkdirAll(dir, 0755)
	os.MkdirAll(filepath.Join(dir, "sessions"), 0755)
	os.MkdirAll(filepath.Join(dir, "agents"), 0755)
	os.MkdirAll(filepath.Join(dir, "tasks"), 0755)
	os.MkdirAll(filepath.Join(dir, "channels"), 0755)
	return &Database{dir: dir}
}

// AgentRepository 智能体存储实现
type AgentRepository struct {
	db *Database
}

// NewAgentRepository 创建智能体存储实例
func (db *Database) NewAgentRepository() *AgentRepository {
	return &AgentRepository{db: db}
}

// Create 创建智能体
func (r *AgentRepository) Create(agent *domain.Agent) error {
	path := filepath.Join(r.db.dir, "agents", agent.ID+(".json"))
	os.MkdirAll(filepath.Dir(path), 0755)
	data, err := json.Marshal(agent)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Update 更新智能体
func (r *AgentRepository) Update(agent *domain.Agent) error {
	return r.Create(agent)
}

// Delete 删除智能体
func (r *AgentRepository) Delete(id string) error {
	path := filepath.Join(r.db.dir, "agents", id+(".json"))
	return os.Remove(path)
}

// Get 获取智能体
func (r *AgentRepository) Get(id string) (*domain.Agent, error) {
	path := filepath.Join(r.db.dir, "agents", id+(".json"))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var agent domain.Agent
	err = json.Unmarshal(data, &agent)
	if err != nil {
		return nil, err
	}
	return &agent, nil
}

// List 列出所有智能体
func (r *AgentRepository) List() ([]*domain.Agent, error) {
	path := filepath.Join(r.db.dir, "agents")
	files, err := os.ReadDir(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []*domain.Agent{}, nil
		}
		return nil, err
	}
	agents := make([]*domain.Agent, 0, len(files))
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}
		id := file.Name()[:len(file.Name())-5]
		agent, err := r.Get(id)
		if err != nil {
			continue
		}
		agents = append(agents, agent)
	}
	return agents, nil
}

// GetByAlias 通过别名获取智能体
func (r *AgentRepository) GetByAlias(alias string) (*domain.Agent, error) {
	agents, err := r.List()
	if err != nil {
		return nil, err
	}
	for _, agent := range agents {
		if strings.EqualFold(agent.Alias, alias) {
			return agent, nil
		}
	}
	return nil, os.ErrNotExist
}

// ChannelRepository 渠道存储实现
type ChannelRepository struct {
	db *Database
}

// NewChannelRepository 创建渠道存储实例
func (db *Database) NewChannelRepository() *ChannelRepository {
	return &ChannelRepository{db: db}
}

// Create 创建渠道
func (r *ChannelRepository) Create(channel *domain.Channel) error {
	path := filepath.Join(r.db.dir, "channels", channel.ID+(".json"))
	os.MkdirAll(filepath.Dir(path), 0755)
	data, err := json.Marshal(channel)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Update 更新渠道
func (r *ChannelRepository) Update(channel *domain.Channel) error {
	return r.Create(channel)
}

// Delete 删除渠道
func (r *ChannelRepository) Delete(id string) error {
	path := filepath.Join(r.db.dir, "channels", id+(".json"))
	return os.Remove(path)
}

// Get 获取渠道
func (r *ChannelRepository) Get(id string) (*domain.Channel, error) {
	path := filepath.Join(r.db.dir, "channels", id+(".json"))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var channel domain.Channel
	err = json.Unmarshal(data, &channel)
	if err != nil {
		return nil, err
	}
	return &channel, nil
}

// List 列出所有渠道
func (r *ChannelRepository) List() ([]*domain.Channel, error) {
	path := filepath.Join(r.db.dir, "channels")
	files, err := os.ReadDir(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []*domain.Channel{}, nil
		}
		return nil, err
	}
	channels := make([]*domain.Channel, 0, len(files))
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}
		id := file.Name()[:len(file.Name())-5]
		channel, err := r.Get(id)
		if err != nil {
			continue
		}
		channels = append(channels, channel)
	}
	return channels, nil
}

// GatewayRepository 网关存储实现
type GatewayRepository struct {
	db *Database
}

// NewGatewayRepository 创建网关存储实例
func (db *Database) NewGatewayRepository() *GatewayRepository {
	return &GatewayRepository{db: db}
}

// Create 创建网关
func (r *GatewayRepository) Create(gateway *domain.Gateway) error {
	path := filepath.Join(r.db.dir, "gateways", gateway.ID+(".json"))
	os.MkdirAll(filepath.Dir(path), 0755)
	data, err := json.Marshal(gateway)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Update 更新网关
func (r *GatewayRepository) Update(gateway *domain.Gateway) error {
	return r.Create(gateway)
}

// Delete 删除网关
func (r *GatewayRepository) Delete(id string) error {
	path := filepath.Join(r.db.dir, "gateways", id+(".json"))
	return os.Remove(path)
}

// Get 获取网关
func (r *GatewayRepository) Get(id string) (*domain.Gateway, error) {
	path := filepath.Join(r.db.dir, "gateways", id+(".json"))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var gateway domain.Gateway
	err = json.Unmarshal(data, &gateway)
	if err != nil {
		return nil, err
	}
	return &gateway, nil
}

// List 列出所有网关
func (r *GatewayRepository) List() ([]*domain.Gateway, error) {
	path := filepath.Join(r.db.dir, "gateways")
	files, err := os.ReadDir(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []*domain.Gateway{}, nil
		}
		return nil, err
	}
	gateways := make([]*domain.Gateway, 0, len(files))
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}
		id := file.Name()[:len(file.Name())-5]
		gateway, err := r.Get(id)
		if err != nil {
			continue
		}
		gateways = append(gateways, gateway)
	}
	return gateways, nil
}

// SessionRepository 会话存储实现
type SessionRepository struct {
	db *Database
}

// NewSessionRepository 创建会话存储实例
func (db *Database) NewSessionRepository() *SessionRepository {
	return &SessionRepository{db: db}
}

// Create 创建会话
func (r *SessionRepository) Create(session *domain.Session) error {
	path := filepath.Join(r.db.dir, "sessions", session.ID+(".json"))
	os.MkdirAll(filepath.Dir(path), 0755)
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Update 更新会话
func (r *SessionRepository) Update(session *domain.Session) error {
	return r.Create(session)
}

// Delete 删除会话
func (r *SessionRepository) Delete(id string) error {
	path := filepath.Join(r.db.dir, "sessions", id+(".json"))
	return os.Remove(path)
}

// Get 获取会话
func (r *SessionRepository) Get(id string) (*domain.Session, error) {
	path := filepath.Join(r.db.dir, "sessions", id+(".json"))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var session domain.Session
	err = json.Unmarshal(data, &session)
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// List 列出所有会话
func (r *SessionRepository) List() ([]*domain.Session, error) {
	path := filepath.Join(r.db.dir, "sessions")
	files, err := os.ReadDir(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []*domain.Session{}, nil
		}
		return nil, err
	}
	sessions := make([]*domain.Session, 0, len(files))
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}
		id := file.Name()[:len(file.Name())-5]
		session, err := r.Get(id)
		if err != nil {
			continue
		}
		sessions = append(sessions, session)
	}
	return sessions, nil
}

// CleanupInactive 清理不活跃的会话
func (r *SessionRepository) CleanupInactive(days int) error {
	// 实现清理逻辑
	return nil
}

// Count 统计会话数量
func (r *SessionRepository) Count() (int, error) {
	// 实现统计逻辑
	return 0, nil
}

// GetBySessionKey 根据会话密钥获取会话
func (r *SessionRepository) GetBySessionKey(sessionKey string) (*domain.Session, error) {
	// 实现查询逻辑
	return nil, nil
}

// ListByAgentID 根据智能体ID列出会话
func (r *SessionRepository) ListByAgentID(agentID string) ([]*domain.Session, error) {
	// 实现查询逻辑
	return []*domain.Session{}, nil
}

// ListByChannelID 根据渠道ID列出会话
func (r *SessionRepository) ListByChannelID(channelID string) ([]*domain.Session, error) {
	// 实现查询逻辑
	return []*domain.Session{}, nil
}

// ListByUserID 根据用户ID列出会话
func (r *SessionRepository) ListByUserID(userID string) ([]*domain.Session, error) {
	// 实现查询逻辑
	return []*domain.Session{}, nil
}

// TaskRepository 任务存储实现
type TaskRepository struct {
	db *Database
}

// NewTaskRepository 创建任务存储实例
func (db *Database) NewTaskRepository() *TaskRepository {
	return &TaskRepository{db: db}
}

// Create 创建任务
func (r *TaskRepository) Create(task *domain.Task) error {
	path := filepath.Join(r.db.dir, "tasks", task.TaskId+(".json"))
	os.MkdirAll(filepath.Dir(path), 0755)
	data, err := json.Marshal(task)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Update 更新任务
func (r *TaskRepository) Update(task *domain.Task) error {
	return r.Create(task)
}

// Delete 删除任务
func (r *TaskRepository) Delete(id string) error {
	path := filepath.Join(r.db.dir, "tasks", id+(".json"))
	return os.Remove(path)
}

// Get 获取任务
func (r *TaskRepository) Get(id string) (*domain.Task, error) {
	path := filepath.Join(r.db.dir, "tasks", id+(".json"))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var task domain.Task
	err = json.Unmarshal(data, &task)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// List 列出所有任务
func (r *TaskRepository) List() ([]*domain.Task, error) {
	path := filepath.Join(r.db.dir, "tasks")
	files, err := os.ReadDir(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []*domain.Task{}, nil
		}
		return nil, err
	}
	tasks := make([]*domain.Task, 0, len(files))
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}
		id := file.Name()[:len(file.Name())-5]
		task, err := r.Get(id)
		if err != nil {
			continue
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

// CleanupExpired 清理过期任务
func (r *TaskRepository) CleanupExpired() error {
	// 实现清理逻辑
	return nil
}

// Count 统计任务数量
func (r *TaskRepository) Count() (int, error) {
	// 实现统计逻辑
	return 0, nil
}

// GetByRunId 根据运行ID获取任务
func (r *TaskRepository) GetByRunId(runId string) ([]*domain.Task, error) {
	// 实现查询逻辑
	return []*domain.Task{}, nil
}

// GetByOwnerKey 根据所有者键获取任务
func (r *TaskRepository) GetByOwnerKey(ownerKey string) ([]*domain.Task, error) {
	// 实现查询逻辑
	return []*domain.Task{}, nil
}

// GetByParentFlowId 根据父流程ID获取任务
func (r *TaskRepository) GetByParentFlowId(parentFlowId string) ([]*domain.Task, error) {
	// 实现查询逻辑
	return []*domain.Task{}, nil
}

// ListByStatus 根据状态列出任务
func (r *TaskRepository) ListByStatus(status domain.TaskStatus) ([]*domain.Task, error) {
	// 实现查询逻辑
	return []*domain.Task{}, nil
}