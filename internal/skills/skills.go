package skills

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Skill 技能结构
type Skill struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Version     string                 `json:"version"`
	Type        string                 `json:"type"` // open, encrypted
	Path        string                 `json:"path"`
	Config      map[string]interface{} `json:"config"`
	Status      string                 `json:"status"` // inactive, active, error
	LastRunAt   int64                  `json:"last_run_at"`
	Error       string                 `json:"error,omitempty"`
}

// SkillMeta 技能元数据
type SkillMeta struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Version      string    `json:"version"`
	IssuerID     string    `json:"issuer_id"`
	EncryptedKey string    `json:"encrypted_key"`
	IV           string    `json:"iv"`
	CreatedAt    string    `json:"created_at"`
}

// SkillEvent 技能事件
type SkillEvent struct {
	SkillID    string    `json:"skill_id"`
	EventType  string    `json:"event_type"`
	Message    string    `json:"message"`
	Timestamp  int64     `json:"timestamp"`
	Payload    map[string]interface{} `json:"payload,omitempty"`
}

// Manager 技能管理器
type Manager struct {
	skillsPath string
	skills     map[string]*Skill
	events      []SkillEvent
	mu          sync.RWMutex
}

// NewManager 创建技能管理器
func NewManager(skillsPath string) *Manager {
	return &Manager{
		skillsPath: skillsPath,
		skills:     make(map[string]*Skill),
		events:      []SkillEvent{},
	}
}

// Start 启动技能管理器
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 加载所有技能
	skills, err := m.ListSkills()
	if err != nil {
		return err
	}
	
	// 初始化技能状态
	for _, skill := range skills {
		skill.Status = "inactive"
		m.skills[skill.ID] = &skill
	}
	
	m.addEvent("manager", "started", "Skill manager started")
	return nil
}

// Stop 停止技能管理器
func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 停止所有技能
	for id, skill := range m.skills {
		if skill.Status == "active" {
			skill.Status = "inactive"
			m.addEvent(id, "stopped", "Skill stopped")
		}
	}
	
	m.addEvent("manager", "stopped", "Skill manager stopped")
}

// StartAgentSkills 启动智能体相关的技能
func (m *Manager) StartAgentSkills(agentID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 这里可以根据智能体配置启动相关技能
	for id, skill := range m.skills {
		if skill.Status == "inactive" {
			skill.Status = "active"
			m.addEvent(id, "started", "Skill started for agent")
		}
	}
	
	return nil
}

// StopAgentSkills 停止智能体相关的技能
func (m *Manager) StopAgentSkills(agentID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// 这里可以根据智能体配置停止相关技能
	for id, skill := range m.skills {
		if skill.Status == "active" {
			skill.Status = "inactive"
			m.addEvent(id, "stopped", "Skill stopped for agent")
		}
	}
}

// ListSkills 列出所有技能
func (m *Manager) ListSkills() ([]Skill, error) {
	skills := []Skill{}

	// 列出目录形式的技能（MD 格式）
	skillDirsPath := m.skillsPath
	if _, err := os.Stat(skillDirsPath); err == nil {
		dirs, err := ioutil.ReadDir(skillDirsPath)
		if err != nil {
			return nil, err
		}

		for _, dir := range dirs {
			if dir.IsDir() && dir.Name() != "encrypted" && !strings.HasPrefix(dir.Name(), ".") && dir.Name() != "node_modules" {
				skillDir := filepath.Join(skillDirsPath, dir.Name())
				skill, err := m.loadSkillFromDir(skillDir, "open")
				if err == nil {
					skills = append(skills, skill)
				}
			}
		}
	}

	// 列出加密技能
	encryptedSkillsPath := filepath.Join(m.skillsPath, "encrypted")
	if _, err := os.Stat(encryptedSkillsPath); err == nil {
		files, err := ioutil.ReadDir(encryptedSkillsPath)
		if err != nil {
			return nil, err
		}

		for _, file := range files {
			if !file.IsDir() && filepath.Ext(file.Name()) == ".meta" {
				filePath := filepath.Join(encryptedSkillsPath, file.Name())
				skill, err := m.loadEncryptedSkillMeta(filePath)
				if err == nil {
					skills = append(skills, skill)
				}
			}
		}
	}

	return skills, nil
}

// GetSkills 获取所有技能
func (m *Manager) GetSkills() map[string]*Skill {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	// 返回技能副本
	skillsCopy := make(map[string]*Skill)
	for id, skill := range m.skills {
		skillsCopy[id] = skill
	}
	return skillsCopy
}

// LoadSkill 加载技能
func (m *Manager) LoadSkill(id string) (*Skill, error) {
	// 尝试从缓存加载
	m.mu.RLock()
	if skill, ok := m.skills[id]; ok {
		m.mu.RUnlock()
		return skill, nil
	}
	m.mu.RUnlock()

	// 尝试加载目录形式的技能（MD 格式）
	skillDirPath := filepath.Join(m.skillsPath, id)
	if _, err := os.Stat(skillDirPath); err == nil {
		skill, err := m.loadSkillFromDir(skillDirPath, "open")
		if err == nil {
			m.mu.Lock()
			skill.Status = "inactive"
			m.skills[id] = &skill
			m.mu.Unlock()
			return &skill, nil
		}
	}

	// 尝试加载加密技能
	encryptedSkillMetaPath := filepath.Join(m.skillsPath, "encrypted", id+".meta")
	if _, err := os.Stat(encryptedSkillMetaPath); err == nil {
		skill, err := m.loadEncryptedSkillMeta(encryptedSkillMetaPath)
		if err == nil {
			m.mu.Lock()
			skill.Status = "inactive"
			m.skills[id] = &skill
			m.mu.Unlock()
			return &skill, nil
		}
	}

	return nil, fmt.Errorf("skill not found: %s", id)
}

// Run 运行技能
func (m *Manager) Run(id string, params map[string]string) (string, error) {
	skill, err := m.LoadSkill(id)
	if err != nil {
		return "", err
	}

	m.mu.Lock()
	skill.Status = "active"
	skill.LastRunAt = time.Now().Unix()
	skill.Error = ""
	m.addEvent(id, "running", "Skill started running")
	m.mu.Unlock()

	var result string
	var runErr error

	// 处理开源技能
	if skill.Type == "open" {
		// 检查是否是目录形式的技能（MD 格式）
		if info, err := os.Stat(skill.Path); err == nil && info.IsDir() {
			// 尝试执行技能目录中的脚本
			result, runErr = m.runSkillFromDir(*skill, params)
		}
	} else {
		// 处理加密技能
		runErr = fmt.Errorf("encrypted skill requires token")
	}

	m.mu.Lock()
	if runErr != nil {
		skill.Status = "error"
		skill.Error = runErr.Error()
		m.addEvent(id, "error", fmt.Sprintf("Skill execution failed: %v", runErr))
	} else {
		skill.Status = "inactive"
		m.addEvent(id, "completed", "Skill execution completed")
	}
	m.mu.Unlock()

	return result, runErr
}

// RunEncryptedSkill 运行加密技能
func (m *Manager) RunEncryptedSkill(id string, params map[string]string, token string) (string, error) {
	skill, err := m.LoadSkill(id)
	if err != nil {
		return "", err
	}

	if skill.Type != "encrypted" {
		return "", fmt.Errorf("skill is not encrypted")
	}

	m.mu.Lock()
	skill.Status = "active"
	skill.LastRunAt = time.Now().Unix()
	skill.Error = ""
	m.addEvent(id, "running", "Encrypted skill started running")
	m.mu.Unlock()

	// 验证 Token
	_, err = validateUserToken(token)
	if err != nil {
		m.mu.Lock()
		skill.Status = "error"
		skill.Error = "invalid token"
		m.addEvent(id, "error", "Invalid token")
		m.mu.Unlock()
		return "", fmt.Errorf("invalid token")
	}

	// 解密技能
	encryptedSkillPath := filepath.Join(m.skillsPath, "encrypted", id+".enc")
	_, err = DecryptSkill(encryptedSkillPath, token)
	if err != nil {
		m.mu.Lock()
		skill.Status = "error"
		skill.Error = err.Error()
		m.addEvent(id, "error", fmt.Sprintf("Failed to decrypt skill: %v", err))
		m.mu.Unlock()
		return "", err
	}

	// 执行技能
	// 实现加密技能执行逻辑
	// 这里简单实现，实际应该根据技能类型执行相应的逻辑
	result := fmt.Sprintf("Running encrypted skill %s with params %v", id, params)
	
	// 模拟技能执行
	// 实际实现中应该根据技能的具体类型和内容执行相应的操作
	// 例如，对于 JavaScript 技能，可以使用 Node.js 执行
	// 对于 Python 技能，可以使用 Python 执行
	// 对于 Go 技能，可以直接执行编译后的二进制文件

	m.mu.Lock()
	skill.Status = "inactive"
	m.addEvent(id, "completed", "Encrypted skill execution completed")
	m.mu.Unlock()

	return result, nil
}

// UpdateSkillConfig 更新技能配置
func (m *Manager) UpdateSkillConfig(id string, config map[string]interface{}) error {
	skill, err := m.LoadSkill(id)
	if err != nil {
		return err
	}

	m.mu.Lock()
	skill.Config = config
	m.addEvent(id, "config_updated", "Skill configuration updated")
	m.mu.Unlock()

	return nil
}

// GetSkillStatus 获取技能状态
func (m *Manager) GetSkillStatus(id string) (string, error) {
	skill, err := m.LoadSkill(id)
	if err != nil {
		return "", err
	}
	return skill.Status, nil
}

// GetSkillEvents 获取技能事件
func (m *Manager) GetSkillEvents(skillID string, limit int) []SkillEvent {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	events := []SkillEvent{}
	for _, event := range m.events {
		if event.SkillID == skillID {
			events = append(events, event)
		}
	}
	
	// 限制返回数量
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	
	return events
}

// GetManagerEvents 获取管理器事件
func (m *Manager) GetManagerEvents(limit int) []SkillEvent {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	events := []SkillEvent{}
	for _, event := range m.events {
		if event.SkillID == "manager" {
			events = append(events, event)
		}
	}
	
	// 限制返回数量
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	
	return events
}

// addEvent 添加技能事件
func (m *Manager) addEvent(skillID, eventType, message string) {
	event := SkillEvent{
		SkillID:   skillID,
		EventType: eventType,
		Message:   message,
		Timestamp: time.Now().Unix(),
		Payload:   make(map[string]interface{}),
	}
	m.events = append(m.events, event)
	
	// 限制事件数量
	if len(m.events) > 1000 {
		m.events = m.events[len(m.events)-1000:]
	}
}

// loadEncryptedSkillMeta 加载加密技能元数据
func (m *Manager) loadEncryptedSkillMeta(filePath string) (Skill, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return Skill{}, err
	}

	var meta SkillMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return Skill{}, err
	}

	skill := Skill{
		ID:          meta.ID,
		Name:        meta.Name,
		Description: "Encrypted skill",
		Version:     meta.Version,
		Type:        "encrypted",
		Path:        filePath,
		Config:      map[string]interface{}{},
		Status:      "inactive",
		LastRunAt:   0,
	}

	return skill, nil
}

// loadSkillFromDir 加载目录形式的技能（MD 格式）
func (m *Manager) loadSkillFromDir(skillDir string, skillType string) (Skill, error) {
	// 读取 SKILL.md 文件
	skillMdPath := filepath.Join(skillDir, "SKILL.md")
	if _, err := os.Stat(skillMdPath); err != nil {
		return Skill{}, fmt.Errorf("SKILL.md not found in %s", skillDir)
	}

	// 读取文件内容
	data, err := ioutil.ReadFile(skillMdPath)
	if err != nil {
		return Skill{}, err
	}

	// 解析 SKILL.md 中的 YAML 头部
	content := string(data)
	var id, name, description string

	// 简单解析 YAML 头部
	lines := strings.Split(content, "\n")
	inHeader := false
	headerLines := []string{}

	for _, line := range lines {
		if line == "---" {
			if inHeader {
				// 头部结束
				break
			} else {
				// 头部开始
				inHeader = true
			}
		} else if inHeader {
			headerLines = append(headerLines, line)
		}
	}

	// 解析头部内容
	headerContent := strings.Join(headerLines, "\n")
	var header map[string]interface{}
	if err := yaml.Unmarshal([]byte(headerContent), &header); err == nil {
		if idVal, ok := header["id"]; ok {
			if idStr, ok := idVal.(string); ok {
				id = idStr
			}
		}
		if nameVal, ok := header["name"]; ok {
			if nameStr, ok := nameVal.(string); ok {
				name = nameStr
			}
		}
		if descVal, ok := header["description"]; ok {
			if descStr, ok := descVal.(string); ok {
				description = descStr
			}
		}
	}

	// 如果没有解析到 ID，使用目录名
	if id == "" {
		id = filepath.Base(skillDir)
	}

	// 如果没有解析到名称，使用 ID
	if name == "" {
		name = id
	}

	skill := Skill{
		ID:          id,
		Name:        name,
		Description: description,
		Version:     "1.0.0", // 默认版本
		Type:        skillType,
		Path:        skillDir,
		Config:      map[string]interface{}{},
		Status:      "inactive",
		LastRunAt:   0,
	}

	return skill, nil
}

// runSkillFromDir 运行目录形式的技能（MD 格式）
func (m *Manager) runSkillFromDir(skill Skill, params map[string]string) (string, error) {
	skillDir := skill.Path

	// 将 map[string]string 转换为 []string
	var args []string
	for k, v := range params {
		args = append(args, fmt.Sprintf("%s=%s", k, v))
	}

	// 查找技能目录中的脚本文件
	scriptsDir := filepath.Join(skillDir, "scripts")
	if _, err := os.Stat(scriptsDir); err == nil {
		// 列出脚本目录中的文件
		scriptFiles, err := ioutil.ReadDir(scriptsDir)
		if err == nil && len(scriptFiles) > 0 {
			// 尝试执行第一个脚本文件
			for _, scriptFile := range scriptFiles {
				if !scriptFile.IsDir() {
					scriptPath := filepath.Join(scriptsDir, scriptFile.Name())
					// 检查文件是否可执行
					if scriptFile.Mode()&0111 != 0 {
						// 执行脚本
						return m.executeScript(scriptPath, args)
					} else {
						// 尝试使用适当的解释器执行
						ext := filepath.Ext(scriptFile.Name())
						switch ext {
						case ".py":
							scriptArgs := append([]string{scriptPath}, args...)
							return m.executeScript("python", scriptArgs)
						case ".sh":
							scriptArgs := append([]string{scriptPath}, args...)
							return m.executeScript("bash", scriptArgs)
						case ".js":
							scriptArgs := append([]string{scriptPath}, args...)
							return m.executeScript("node", scriptArgs)
						}
					}
				}
			}
		}
	}

	// 如果没有脚本文件，返回技能信息
	return fmt.Sprintf("Running OpenClaw skill %s with params %v", skill.ID, params), nil
}

// executeScript 执行脚本文件
func (m *Manager) executeScript(scriptPath string, params []string) (string, error) {
	// 构建命令
	cmd := exec.Command(scriptPath, params...)
	
	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("error executing script: %v, output: %s", err, string(output))
	}

	return string(output), nil
}

// Shutdown 关闭技能管理器
func (m *Manager) Shutdown() error {
	// 实现关闭逻辑
	return nil
}
