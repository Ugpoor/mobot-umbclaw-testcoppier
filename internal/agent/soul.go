package agent

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/openclaw/mobot/internal/domain"
)

const DEFAULT_SOUL_FILENAME = "soul.md"

// ParseSoulFromContent 解析 soul 文件内容（参考 OpenClaw 的 parseIdentityMarkdown）
func ParseSoulFromContent(content string) *domain.AgentSoul {
	soul := &domain.AgentSoul{}
	lines := strings.Split(content, "\n")
	
	for _, line := range lines {
		cleaned := strings.TrimSpace(strings.TrimPrefix(line, "- "))
		colonIndex := strings.Index(cleaned, ":")
		if colonIndex == -1 {
			continue
		}
		
		label := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(cleaned[:colonIndex], "*", "")))
		value := strings.TrimSpace(strings.Trim(strings.TrimSpace(cleaned[colonIndex+1:]), "*_"))
		
		if value == "" || isPlaceholder(value) {
			continue
		}
		
		switch label {
		case "name":
			soul.Name = value
		case "emoji":
			soul.Emoji = value
		case "theme":
			soul.Theme = value
		case "avatar":
			soul.Avatar = value
		case "work_standard", "work-standard", "workstandard":
			soul.WorkStandard = value
		case "main_directory", "main-directory", "maindirectory", "directory":
			soul.MainDirectory = value
		case "instructions", "prompt", "system_prompt", "system-prompt":
			soul.Instructions = value
		case "expertise", "skills", "specialty":
			soul.Expertise = value
		case "format_style", "format-style", "formatstyle", "style":
			soul.FormatStyle = value
		}
	}
	
	if soul.HasValues() {
		return soul
	}
	return nil
}

// isPlaceholder 检查是否为占位符值
func isPlaceholder(value string) bool {
	normalized := strings.ToLower(strings.TrimSpace(value))
	placeholders := []string{
		"pick something you like",
		"ai? robot? familiar? ghost in the machine?",
		"how do you come across?",
		"your signature",
		"workspace-relative path",
		"http(s) url",
		"data uri",
	}
	
	for _, placeholder := range placeholders {
		if strings.Contains(normalized, placeholder) {
			return true
		}
	}
	return false
}

// LoadSoulFromFile 从文件加载 soul 配置
func LoadSoulFromFile(path string) (*domain.AgentSoul, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return ParseSoulFromContent(string(content)), nil
}

// LoadSoulFromWorkspace 从工作目录加载 soul 配置
func LoadSoulFromWorkspace(workspace string) (*domain.AgentSoul, error) {
	soulPath := filepath.Join(workspace, DEFAULT_SOUL_FILENAME)
	return LoadSoulFromFile(soulPath)
}
