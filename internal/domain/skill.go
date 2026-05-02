package domain

// Skill 技能实体
type Skill struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Version     string                 `json:"version"`
	Path        string                 `json:"path"`
	Type        string                 `json:"type"`
	Status      string                 `json:"status"`
	Config      map[string]interface{} `json:"config"`
}

// SkillRepository 技能存储接口
type SkillRepository interface {
	Create(skill *Skill) error
	Update(skill *Skill) error
	Delete(id string) error
	Get(id string) (*Skill, error)
	List() ([]*Skill, error)
}

// SkillService 技能服务接口
type SkillService interface {
	CreateSkill(skill *Skill) error
	UpdateSkill(skill *Skill) error
	DeleteSkill(id string) error
	GetSkill(id string) (*Skill, error)
	ListSkills() ([]*Skill, error)
	ExecuteSkill(id string, params map[string]interface{}) (map[string]interface{}, error)
}

// ToolDefinition 工具定义
type ToolDefinition struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Parameters  ToolParameterSchema `json:"parameters"`
	Required    []string           `json:"required,omitempty"`
}

// ToolCall 工具调用
type ToolCall struct {
	Name       string                 `json:"name"`
	Parameters map[string]interface{} `json:"parameters"`
	RetryCount int                    `json:"retry_count,omitempty"`
	CallId     string                 `json:"call_id,omitempty"`
}
