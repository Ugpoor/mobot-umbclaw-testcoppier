package application

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
	"github.com/openclaw/mobot/internal/skills"
)

// AgentService 智能体服务实现
type AgentService struct {
	repo         domain.AgentRepository
	mqttClient   *infrastructure.MQTTClient
	logger       *infrastructure.Logger
	skillManager *skills.Manager
	config       *infrastructure.Config
}

// NewAgentService 创建智能体服务实例
func NewAgentService(repo domain.AgentRepository, mqttClient *infrastructure.MQTTClient, logger *infrastructure.Logger, skillManager *skills.Manager, config *infrastructure.Config) *AgentService {
	return &AgentService{
		repo:         repo,
		mqttClient:   mqttClient,
		logger:       logger,
		skillManager: skillManager,
		config:       config,
	}
}

// NewAgentServiceFromConfig 从配置创建智能体服务实例
func NewAgentServiceFromConfig(repo domain.AgentRepository, mqttClient *infrastructure.MQTTClient, logger *infrastructure.Logger, skillManager *skills.Manager, config *infrastructure.Config) *AgentService {
	return NewAgentService(repo, mqttClient, logger, skillManager, config)
}

// CreateAgent 创建智能体
func (s *AgentService) CreateAgent(agent *domain.Agent) error {
	s.logger.Info("Creating agent: %s", agent.ID)
	if agent.ID == "" {
		agent.ID = uuid.New().String()
	}
	if agent.Type == "" {
		agent.Type = "default"
	}
	if agent.Status == "" {
		agent.Status = "inactive"
	}
	agent.CreatedAt = time.Now().Unix()
	agent.UpdatedAt = time.Now().Unix()
	
	if agent.Config == nil {
		agent.Config = make(map[string]interface{})
	}
	
	return s.repo.Create(agent)
}

// UpdateAgent 更新智能体
func (s *AgentService) UpdateAgent(agent *domain.Agent) error {
	s.logger.Info("Updating agent: %s", agent.ID)
	agent.UpdatedAt = time.Now().Unix()
	return s.repo.Update(agent)
}

// DeleteAgent 删除智能体
func (s *AgentService) DeleteAgent(id string) error {
	s.logger.Info("Deleting agent: %s", id)
	return s.repo.Delete(id)
}

// GetAgent 获取智能体
func (s *AgentService) GetAgent(id string) (*domain.Agent, error) {
	s.logger.Info("Getting agent: %s", id)
	return s.repo.Get(id)
}

// GetAgentByAlias 通过别名获取智能体
func (s *AgentService) GetAgentByAlias(alias string) (*domain.Agent, error) {
	s.logger.Info("Getting agent by alias: %s", alias)
	return s.repo.GetByAlias(alias)
}

// ResolveAgent 解析智能体（通过 ID 或别名）
func (s *AgentService) ResolveAgent(identifier string) (*domain.Agent, error) {
	s.logger.Info("Resolving agent: %s", identifier)
	
	agent, err := s.GetAgent(identifier)
	if err == nil {
		return agent, nil
	}
	
	agent, err = s.GetAgentByAlias(identifier)
	if err == nil {
		return agent, nil
	}
	
	return nil, fmt.Errorf("agent not found: %s", identifier)
}

// ListAgents 列出所有智能体
func (s *AgentService) ListAgents() ([]*domain.Agent, error) {
	s.logger.Info("Listing agents")
	return s.repo.List()
}

// StartAgent 启动智能体
func (s *AgentService) StartAgent(id string) error {
	s.logger.Info("Starting agent: %s", id)
	agent, err := s.repo.Get(id)
	if err != nil {
		return err
	}

	// 首先停止所有其他 active 的 agents
	allAgents, err := s.repo.List()
	if err == nil {
		for _, a := range allAgents {
			if a.ID != id && a.Status == "active" {
				s.logger.Info("Stopping previously active agent: %s", a.ID)
				stopErr := s.StopAgent(a.ID)
				if stopErr != nil {
					s.logger.Warn("Failed to stop agent %s: %v", a.ID, stopErr)
				}
			}
		}
	}

	// 启动相关服务
	if s.skillManager != nil {
		if err := s.skillManager.StartAgentSkills(id); err != nil {
			s.logger.Warn("Failed to start agent skills: %v", err)
		}
	}

	agent.Status = "active"
	agent.StartedAt = time.Now().Unix()
	agent.UpdatedAt = time.Now().Unix()
	return s.repo.Update(agent)
}

// StopAgent 停止智能体
func (s *AgentService) StopAgent(id string) error {
	s.logger.Info("Stopping agent: %s", id)
	agent, err := s.repo.Get(id)
	if err != nil {
		return err
	}

	// 停止相关服务
	if s.skillManager != nil {
		s.skillManager.StopAgentSkills(id)
	}

	agent.Status = "inactive"
	agent.UpdatedAt = time.Now().Unix()
	return s.repo.Update(agent)
}

// GetActiveAgent 获取当前 active 的 agent
func (s *AgentService) GetActiveAgent() (*domain.Agent, error) {
	s.logger.Info("Getting active agent")
	allAgents, err := s.repo.List()
	if err != nil {
		return nil, err
	}
	for _, a := range allAgents {
		if a.Status == "active" {
			return a, nil
		}
	}
	return nil, fmt.Errorf("no active agent found")
}

// ExecuteTask 执行任务
func (s *AgentService) ExecuteTask(agentID string, task map[string]interface{}) (map[string]interface{}, error) {
	s.logger.Info("Executing task for agent: %s", agentID)
	// 这里可以添加实际的任务执行逻辑
	return map[string]interface{}{
		"status":  "success",
		"message": "Task executed",
	}, nil
}
