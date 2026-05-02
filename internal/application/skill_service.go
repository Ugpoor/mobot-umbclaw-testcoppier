package application

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

// SkillConfig 技能配置
type SkillConfig struct {
	Enabled    bool
	Path       string
	Allowlist  []string
	Concurrency int
	Timeout    int
}

// SkillService 技能服务实现
type SkillService struct {
	repo    domain.SkillRepository
	mqtt    *infrastructure.MQTTClient
	logger  *infrastructure.Logger
	config  SkillConfig
}

// NewSkillServiceFromConfig 从配置创建技能服务实例
func NewSkillServiceFromConfig(repo domain.SkillRepository, mqtt *infrastructure.MQTTClient, logger *infrastructure.Logger, config *infrastructure.Config) *SkillService {
	skillConfig := loadSkillConfig(config)
	return NewSkillService(repo, mqtt, logger, skillConfig)
}

// loadSkillConfig 加载技能配置
func loadSkillConfig(config *infrastructure.Config) SkillConfig {
	allowlistStr := config.GetString("skills.allowlist")
	allowlist := []string{}
	if allowlistStr != "" {
		for _, item := range strings.Split(allowlistStr, ",") {
			item = strings.TrimSpace(item)
			if item != "" {
				allowlist = append(allowlist, item)
			}
		}
	}

	return SkillConfig{
		Enabled:    config.GetBool("skills.enabled"),
		Path:       config.GetString("skills.path"),
		Allowlist:  allowlist,
		Concurrency: config.GetInt("skills.concurrency"),
		Timeout:    config.GetInt("skills.timeout"),
	}
}

// NewSkillService 创建技能服务实例
func NewSkillService(repo domain.SkillRepository, mqtt *infrastructure.MQTTClient, logger *infrastructure.Logger, config SkillConfig) *SkillService {
	return &SkillService{
		repo:   repo,
		mqtt:   mqtt,
		logger: logger,
		config: config,
	}
}

// CreateSkill 创建技能
func (s *SkillService) CreateSkill(skill *domain.Skill) error {
	s.logger.Info("Creating skill: %s", skill.Name)
	return s.repo.Create(skill)
}

// UpdateSkill 更新技能
func (s *SkillService) UpdateSkill(skill *domain.Skill) error {
	s.logger.Info("Updating skill: %s", skill.ID)
	return s.repo.Update(skill)
}

// DeleteSkill 删除技能
func (s *SkillService) DeleteSkill(id string) error {
	s.logger.Info("Deleting skill: %s", id)
	return s.repo.Delete(id)
}

// GetSkill 获取技能
func (s *SkillService) GetSkill(id string) (*domain.Skill, error) {
	s.logger.Info("Getting skill: %s", id)
	return s.repo.Get(id)
}

// ListSkills 列出所有技能
func (s *SkillService) ListSkills() ([]*domain.Skill, error) {
	s.logger.Info("Listing skills")
	if s.repo == nil {
		return []*domain.Skill{}, nil
	}
	return s.repo.List()
}

// ExecuteSkill 执行技能
func (s *SkillService) ExecuteSkill(id string, params map[string]interface{}) (map[string]interface{}, error) {
	s.logger.Info("Executing skill: %s", id)

	// 构建技能执行消息
	skillMsg := map[string]interface{}{
		"id":        fmt.Sprintf("skill-%d", time.Now().UnixNano()),
		"type":      "execute",
		"timestamp": time.Now().Unix(),
		"payload": map[string]interface{}{
			"skill_id":   id,
			"parameters": params,
		},
	}

	// 序列化技能执行消息
	skillJSON, err := json.Marshal(skillMsg)
	if err != nil {
		return nil, err
	}

	// 发布技能执行消息到 MQTT 主题
	topic := "mobot/skill/execute"
	if err := s.mqtt.Publish(topic, skillJSON); err != nil {
		return nil, err
	}

	// 这里可以添加技能执行结果的处理逻辑
	// 例如通过订阅结果主题来获取执行结果

	return map[string]interface{}{"status": "skill_executed", "skill_id": id}, nil
}
