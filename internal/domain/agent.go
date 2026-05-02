package domain

import "strings"

// Agent 智能体实体
type Agent struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Alias       string                 `json:"alias"`
	Description string                 `json:"description"`
	Type        string                 `json:"type"`
	Status      string                 `json:"status"`
	Workspace   string                 `json:"workspace"`
	Model       string                 `json:"model"`
	Soul        *AgentSoul             `json:"soul"`
	Resources   *AgentResources        `json:"resources"`
	Skills      *AgentSkills           `json:"skills"`
	Sandbox     *AgentSandbox          `json:"sandbox"`
	Config      map[string]interface{} `json:"config"`
	CreatedAt   int64                  `json:"created_at"`
	UpdatedAt   int64                  `json:"updated_at"`
	StartedAt   int64                  `json:"started_at"`
}

// AgentResources Agent 资源访问控制配置
type AgentResources struct {
	// 工作空间设置
	WorkspaceDir      string   `json:"workspace_dir"`       // 主工作目录（文件产生保存的目录）
	TempDir           string   `json:"temp_dir"`            // 临时目录
	OutputDir         string   `json:"output_dir"`          // 输出目录
	
	// 目录访问控制（黑白名单）
	AllowedDirs       []string `json:"allowed_dirs"`        // 白名单目录（允许访问）
	BlockedDirs       []string `json:"blocked_dirs"`        // 黑名单目录（禁止访问）
	AllowParentDirs   bool     `json:"allow_parent_dirs"`   // 是否允许访问父目录
	AllowSymlinks     bool     `json:"allow_symlinks"`     // 是否允许符号链接
	
	// 文件操作权限
	AllowRead         bool     `json:"allow_read"`         // 允许读取文件
	AllowWrite        bool     `json:"allow_write"`        // 允许写入文件
	AllowDelete       bool     `json:"allow_delete"`       // 允许删除文件
	AllowExecute      bool     `json:"allow_execute"`      // 允许执行文件
}

// AgentSkills Agent 技能配置
type AgentSkills struct {
	Enabled           bool     `json:"enabled"`             // 是否启用技能系统
	SkillList         []string `json:"skill_list"`         // 普通技能清单
	SecretSkillList   []string `json:"secret_skill_list"`   // 加密技能清单（需要特殊权限）
	AutoLoadSkills    bool     `json:"auto_load_skills"`    // 是否自动加载技能
	SkillTimeout      int      `json:"skill_timeout"`       // 技能执行超时时间（秒）
}

// AgentSandbox Agent 沙盒机制配置
type AgentSandbox struct {
	Enabled           bool     `json:"enabled"`             // 是否启用沙盒
	Mode              string   `json:"mode"`                // 沙盒模式：strict（严格）、relaxed（宽松）、off（关闭）
	
	// 环境隔离设置
	IsolateFilesystem bool     `json:"isolate_filesystem"` // 是否隔离文件系统
	IsolateNetwork    bool     `json:"isolate_network"`    // 是否隔离网络
	IsolateProcess    bool     `json:"isolate_process"`    // 是否隔离进程空间
	
	// 环境变量传递
	PassEnvVars       []string `json:"pass_env_vars"`       // 需要传递的环境变量列表
	PassAllEnvVars    bool     `json:"pass_all_env_vars"`   // 是否传递所有环境变量
	BlockEnvVars      []string `json:"block_env_vars"`      // 需要阻止的环境变量
	
	// 资源限制
	MaxMemoryMB       int      `json:"max_memory_mb"`      // 最大内存限制（MB）
	MaxCPU            float64  `json:"max_cpu"`            // 最大CPU使用率（0.0-1.0）
	MaxFiles          int      `json:"max_files"`          // 最大打开文件数
	MaxProcesses      int      `json:"max_processes"`      // 最大进程数
	
	// 主机同步设置
	SyncTime          bool     `json:"sync_time"`          // 同步主机时间
	SyncLocale        bool     `json:"sync_locale"`        // 同步主机区域设置
	SyncTZ            bool     `json:"sync_tz"`            // 同步主机时区
}

// AgentSoul Agent 的灵魂配置（参考 OpenClaw 的 identity 文件机制）
type AgentSoul struct {
	Name           string `json:"name"`            // 显示名称
	Emoji          string `json:"emoji"`           // 表情符号
	Theme          string `json:"theme"`           // 主题颜色
	Avatar         string `json:"avatar"`          // 头像路径/URL
	
	// 实用配置项（替代 OpenClaw 的感性内容）
	WorkStandard   string `json:"work_standard"`   // 工作标准/规范
	MainDirectory  string `json:"main_directory"`  // 主要工作目录
	Instructions   string `json:"instructions"`    // 预设提示语/指令
	Expertise      string `json:"expertise"`       // 专业领域
	FormatStyle    string `json:"format_style"`    // 输出格式风格
}

// HasValues 检查 soul 是否有实际值
func (s *AgentSoul) HasValues() bool {
	return s.Name != "" ||
		s.Emoji != "" ||
		s.Theme != "" ||
		s.Avatar != "" ||
		s.WorkStandard != "" ||
		s.MainDirectory != "" ||
		s.Instructions != "" ||
		s.Expertise != "" ||
		s.FormatStyle != ""
}

// BuildSystemPrompt 构建系统提示语（参考 OpenClaw 的预设提示语机制）
func (s *AgentSoul) BuildSystemPrompt() string {
	if s == nil {
		return ""
	}
	
	var prompt strings.Builder
	
	// 基本身份信息
	if s.Name != "" {
		prompt.WriteString("你是 ")
		if s.Emoji != "" {
			prompt.WriteString(s.Emoji + " ")
		}
		prompt.WriteString(s.Name + "。")
	}
	
	// 专业领域
	if s.Expertise != "" {
		prompt.WriteString("\n你的专业领域：" + s.Expertise + "。")
	}
	
	// 工作标准
	if s.WorkStandard != "" {
		prompt.WriteString("\n工作标准：" + s.WorkStandard + "。")
	}
	
	// 主要工作目录
	if s.MainDirectory != "" {
		prompt.WriteString("\n主要工作目录：" + s.MainDirectory + "。")
	}
	
	// 输出格式风格
	if s.FormatStyle != "" {
		prompt.WriteString("\n输出格式风格：" + s.FormatStyle + "。")
	}
	
	// 自定义指令
	if s.Instructions != "" {
		prompt.WriteString("\n" + s.Instructions)
	}
	
	return prompt.String()
}

// AgentRepository 智能体存储接口
type AgentRepository interface {
	Create(agent *Agent) error
	Update(agent *Agent) error
	Delete(id string) error
	Get(id string) (*Agent, error)
	GetByAlias(alias string) (*Agent, error)
	List() ([]*Agent, error)
}

// AgentService 智能体服务接口
type AgentService interface {
	CreateAgent(agent *Agent) error
	UpdateAgent(agent *Agent) error
	DeleteAgent(id string) error
	GetAgent(id string) (*Agent, error)
	GetAgentByAlias(alias string) (*Agent, error)
	ResolveAgent(identifier string) (*Agent, error)
	ListAgents() ([]*Agent, error)
	ExecuteTask(agentID string, task map[string]interface{}) (map[string]interface{}, error)
}
