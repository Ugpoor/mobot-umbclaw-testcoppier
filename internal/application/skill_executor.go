package application

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
	"gopkg.in/yaml.v3"
)

// SkillExecutor 技能执行器
type SkillExecutor struct {
	repo    domain.SkillRepository
	mqtt    *infrastructure.MQTTClient
	logger  *infrastructure.Logger
	skillsDir string
	results    map[string]chan map[string]interface{}
	resultsMu  sync.Mutex
}

// NewSkillExecutor 创建技能执行器实例
func NewSkillExecutor(repo domain.SkillRepository, mqtt *infrastructure.MQTTClient, logger *infrastructure.Logger, skillsDir string) *SkillExecutor {
	return &SkillExecutor{
		repo:    repo,
		mqtt:    mqtt,
		logger:  logger,
		skillsDir: skillsDir,
		results:    make(map[string]chan map[string]interface{}),
	}
}

// ExecuteSkill 执行技能
func (se *SkillExecutor) ExecuteSkill(skillID string, params map[string]interface{}) (map[string]interface{}, error) {
	se.logger.Info("Executing skill: %s", skillID)

	// 获取技能信息
	_, err := se.repo.Get(skillID)
	if err != nil {
		return nil, fmt.Errorf("skill not found: %w", err)
	}

	// 生成执行 ID
	executionID := fmt.Sprintf("exec-%d", time.Now().UnixNano())

	// 创建结果通道
	resultChan := make(chan map[string]interface{}, 1)
	se.resultsMu.Lock()
	se.results[executionID] = resultChan
	se.resultsMu.Unlock()

	// 延迟清理结果通道
	go func() {
		time.Sleep(5 * time.Minute)
		se.resultsMu.Lock()
		delete(se.results, executionID)
		se.resultsMu.Unlock()
		close(resultChan)
	}()

	// 构建技能执行消息
	skillMsg := map[string]interface{}{
		"id":        executionID,
		"type":      "execute",
		"timestamp": time.Now().Unix(),
		"payload": map[string]interface{}{
			"skill_id":   skillID,
			"parameters": params,
			"execution_id": executionID,
		},
	}

	// 序列化技能执行消息
	skillJSON, err := json.Marshal(skillMsg)
	if err != nil {
		return nil, err
	}

	// 发布技能执行消息到 MQTT 主题
	topic := "mobot/skill/execute"
	if err := se.mqtt.Publish(topic, skillJSON); err != nil {
		return nil, err
	}

	// 等待结果
	select {
	case result := <-resultChan:
		return result, nil
	case <-time.After(2 * time.Minute):
		return nil, fmt.Errorf("skill execution timeout after 2 minutes")
	}
}

// ExecuteSkillLocal 本地执行技能
func (se *SkillExecutor) ExecuteSkillLocal(skillID string, params map[string]interface{}) (map[string]interface{}, error) {
	se.logger.Info("Executing skill locally: %s", skillID)

	// 获取技能信息
	skill, err := se.repo.Get(skillID)
	if err != nil {
		return nil, fmt.Errorf("skill not found: %w", err)
	}

	// 检查技能目录
	skillDir := skill.Path
	if skillDir == "" {
		skillDir = filepath.Join(se.skillsDir, skillID)
	}

	// 查找执行脚本
	executablePath := se.findExecutable(skillDir)
	if executablePath == "" {
		return nil, fmt.Errorf("no executable found for skill: %s", skillID)
	}

	// 构建命令参数
	args := []string{}

	// 添加参数
	if params != nil {
		for key, value := range params {
			args = append(args, fmt.Sprintf("--%s", key))
			args = append(args, fmt.Sprintf("%v", value))
		}
	}

	// 执行命令
	cmd := exec.Command(executablePath, args...)
	cmd.Dir = skillDir

	// 执行并获取输出
	output, err := cmd.CombinedOutput()
	if err != nil {
		return map[string]interface{}{
			"status":  "error",
			"message": fmt.Sprintf("Execution failed: %v", err),
			"output":  string(output),
		}, nil
	}

	// 解析输出
	result, err := se.parseSkillOutput(string(output))
	if err != nil {
		// 如果解析失败，返回原始输出
		return map[string]interface{}{
			"status":  "success",
			"output":  string(output),
		}, nil
	}

	return result, nil
}

// HandleSkillResult 处理技能执行结果
func (se *SkillExecutor) HandleSkillResult(executionID string, result map[string]interface{}) {
	se.resultsMu.Lock()
	resultChan, exists := se.results[executionID]
	se.resultsMu.Unlock()

	if exists {
		select {
		case resultChan <- result:
			se.logger.Info("Skill execution result received for %s", executionID)
		default:
			se.logger.Warn("Result channel full for %s", executionID)
		}
	}
}

// findExecutable 查找技能可执行文件
func (se *SkillExecutor) findExecutable(skillDir string) string {
	// 检查 scripts 目录
	scriptsDir := filepath.Join(skillDir, "scripts")
	scripts, err := exec.Command("ls", scriptsDir).Output()
	if err == nil {
		scriptFiles := strings.Split(string(scripts), "\n")
		for _, script := range scriptFiles {
			script = strings.TrimSpace(script)
			if script == "" {
				continue
			}
			scriptPath := filepath.Join(scriptsDir, script)
			if se.isExecutable(scriptPath) {
				return scriptPath
			}
		}
	}

	// 检查根目录
	rootFiles, err := exec.Command("ls", skillDir).Output()
	if err == nil {
		rootFilesList := strings.Split(string(rootFiles), "\n")
		for _, file := range rootFilesList {
			file = strings.TrimSpace(file)
			if file == "" || file == "scripts" || file == "SKILL.md" {
				continue
			}
			filePath := filepath.Join(skillDir, file)
			if se.isExecutable(filePath) {
				return filePath
			}
		}
	}

	return ""
}

// isExecutable 检查文件是否可执行
func (se *SkillExecutor) isExecutable(path string) bool {
	info, err := exec.Command("ls", "-l", path).Output()
	if err != nil {
		return false
	}

	output := string(info)
	// 检查权限位
	if len(output) > 9 && (output[3] == 'x' || output[6] == 'x' || output[9] == 'x') {
		return true
	}

	return false
}

// parseSkillOutput 解析技能输出
func (se *SkillExecutor) parseSkillOutput(output string) (map[string]interface{}, error) {
	// 尝试 JSON 解析
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(output), &result); err == nil {
		return result, nil
	}

	// 尝试 YAML 解析
	var yamlResult map[string]interface{}
	if err := yaml.Unmarshal([]byte(output), &yamlResult); err == nil {
		return yamlResult, nil
	}

	// 默认为文本输出
	return map[string]interface{}{
		"status":  "success",
		"output":  output,
		"message": "Skill executed successfully",
	}, nil
}

// GetSkillStatus 获取技能状态
func (se *SkillExecutor) GetSkillStatus(skillID string) (map[string]interface{}, error) {
	skill, err := se.repo.Get(skillID)
	if err != nil {
		return nil, fmt.Errorf("skill not found: %w", err)
	}

	// 检查技能目录
	skillDir := skill.Path
	if skillDir == "" {
		skillDir = filepath.Join(se.skillsDir, skillID)
	}

	// 检查技能是否存在
	_, err = exec.Command("ls", skillDir).Output()
	if err != nil {
		return map[string]interface{}{
			"status":  "error",
			"message": "Skill directory not found",
		}, nil
	}

	// 检查执行文件
	executable := se.findExecutable(skillDir)
	if executable == "" {
		return map[string]interface{}{
			"status":  "warning",
			"message": "No executable found",
		}, nil
	}

	return map[string]interface{}{
		"status":    "ready",
		"message":   "Skill is ready to execute",
		"executable": executable,
		"version":    skill.Version,
	}, nil
}

// ListSkillExecutables 列出技能可执行文件
func (se *SkillExecutor) ListSkillExecutables(skillID string) ([]string, error) {
	skill, err := se.repo.Get(skillID)
	if err != nil {
		return nil, fmt.Errorf("skill not found: %w", err)
	}

	skillDir := skill.Path
	if skillDir == "" {
		skillDir = filepath.Join(se.skillsDir, skillID)
	}

	var executables []string

	// 检查 scripts 目录
	scriptsDir := filepath.Join(skillDir, "scripts")
	scripts, err := exec.Command("ls", scriptsDir).Output()
	if err == nil {
		scriptFiles := strings.Split(string(scripts), "\n")
		for _, script := range scriptFiles {
			script = strings.TrimSpace(script)
			if script == "" {
				continue
			}
			scriptPath := filepath.Join(scriptsDir, script)
			if se.isExecutable(scriptPath) {
				executables = append(executables, scriptPath)
			}
		}
	}

	// 检查根目录
	rootFiles, err := exec.Command("ls", skillDir).Output()
	if err == nil {
		rootFilesList := strings.Split(string(rootFiles), "\n")
		for _, file := range rootFilesList {
			file = strings.TrimSpace(file)
			if file == "" || file == "scripts" || file == "SKILL.md" {
				continue
			}
			filePath := filepath.Join(skillDir, file)
			if se.isExecutable(filePath) {
				executables = append(executables, filePath)
			}
		}
	}

	return executables, nil
}

// ValidateSkillExecution 验证技能执行环境
func (se *SkillExecutor) ValidateSkillExecution(skillID string) error {
	skill, err := se.repo.Get(skillID)
	if err != nil {
		return fmt.Errorf("skill not found: %w", err)
	}

	skillDir := skill.Path
	if skillDir == "" {
		skillDir = filepath.Join(se.skillsDir, skillID)
	}

	// 检查技能目录
	_, err = exec.Command("ls", skillDir).Output()
	if err != nil {
		return fmt.Errorf("skill directory not found: %s", skillDir)
	}

	// 检查 SKILL.md
	skillsMDPath := filepath.Join(skillDir, "SKILL.md")
	_, err = exec.Command("ls", skillsMDPath).Output()
	if err != nil {
		return fmt.Errorf("SKILL.md not found in %s", skillDir)
	}

	// 检查可执行文件
	executable := se.findExecutable(skillDir)
	if executable == "" {
		return fmt.Errorf("no executable found for skill: %s", skillID)
	}

	// 检查执行权限
	if !se.isExecutable(executable) {
		return fmt.Errorf("executable has no execute permission: %s", executable)
	}

	return nil
}
