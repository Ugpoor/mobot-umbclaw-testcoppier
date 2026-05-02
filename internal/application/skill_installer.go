package application

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

// SkillInstaller 技能安装器
type SkillInstaller struct {
	repo   domain.SkillRepository
	mqtt   *infrastructure.MQTTClient
	logger *infrastructure.Logger
	skillsDir string
}

// NewSkillInstaller 创建技能安装器实例
func NewSkillInstaller(repo domain.SkillRepository, mqtt *infrastructure.MQTTClient, logger *infrastructure.Logger, skillsDir string) *SkillInstaller {
	return &SkillInstaller{
		repo:   repo,
		mqtt:   mqtt,
		logger: logger,
		skillsDir: skillsDir,
	}
}

// InstallSkillFromClawHub 从 ClawHub 安装技能
func (si *SkillInstaller) InstallSkillFromClawHub(skillID string, version string) error {
	si.logger.Info("Installing skill from ClawHub: %s@%s", skillID, version)

	// 构建 ClawHub API URL
	url := fmt.Sprintf("https://clawhub.io/api/skills/%s/versions/%s", skillID, version)
	if version == "" {
		url = fmt.Sprintf("https://clawhub.io/api/skills/%s/latest", skillID)
	}

	// 下载技能包
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download skill: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download skill: status %d", resp.StatusCode)
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// 解析技能信息
	var skillInfo struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Version     string `json:"version"`
		Files       map[string]string `json:"files"`
	}

	if err := json.Unmarshal(body, &skillInfo); err != nil {
		return fmt.Errorf("failed to parse skill info: %w", err)
	}

	// 创建技能目录
	skillDir := filepath.Join(si.skillsDir, skillInfo.ID)
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		return fmt.Errorf("failed to create skill directory: %w", err)
	}

	// 下载技能文件
	for path, url := range skillInfo.Files {
		filePath := filepath.Join(skillDir, path)
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return fmt.Errorf("failed to create file directory: %w", err)
		}

		fileResp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("failed to download file %s: %w", path, err)
		}
		defer fileResp.Body.Close()

		fileBody, err := ioutil.ReadAll(fileResp.Body)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}

		if err := ioutil.WriteFile(filePath, fileBody, 0644); err != nil {
			return fmt.Errorf("failed to write file %s: %w", path, err)
		}
	}

	// 保存技能信息
	skill := &domain.Skill{
		ID:          skillInfo.ID,
		Name:        skillInfo.Name,
		Description: skillInfo.Description,
		Version:     skillInfo.Version,
		Path:        skillDir,
		Config:      make(map[string]interface{}),
	}

	if err := si.repo.Create(skill); err != nil {
		return fmt.Errorf("failed to save skill: %w", err)
	}

	si.logger.Info("Skill installed successfully: %s@%s", skillID, skillInfo.Version)
	return nil
}

// InstallSkillFromLocal 从本地路径安装技能
func (si *SkillInstaller) InstallSkillFromLocal(path string) error {
	si.logger.Info("Installing skill from local path: %s", path)

	// 检查路径是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("skill directory does not exist: %s", path)
	}

	// 读取 SKILL.md 文件
	skillMDPath := filepath.Join(path, "SKILL.md")
	if _, err := os.Stat(skillMDPath); os.IsNotExist(err) {
		return fmt.Errorf("SKILL.md not found in %s", path)
	}

	// 解析 SKILL.md 文件
	skillInfo, err := si.parseSkillMD(skillMDPath)
	if err != nil {
		return fmt.Errorf("failed to parse SKILL.md: %w", err)
	}

	// 复制技能到技能目录
	skillDir := filepath.Join(si.skillsDir, skillInfo["id"])
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		return fmt.Errorf("failed to create skill directory: %w", err)
	}

	if err := si.copyDirectory(path, skillDir); err != nil {
		return fmt.Errorf("failed to copy skill files: %w", err)
	}

	// 保存技能信息
	skill := &domain.Skill{
		ID:          skillInfo["id"],
		Name:        skillInfo["name"],
		Description: skillInfo["description"],
		Version:     skillInfo["version"],
		Path:        skillDir,
		Config:      make(map[string]interface{}),
	}

	if err := si.repo.Create(skill); err != nil {
		return fmt.Errorf("failed to save skill: %w", err)
	}

	si.logger.Info("Skill installed successfully from local path: %s", skillInfo["id"])
	return nil
}

// UninstallSkill 卸载技能
func (si *SkillInstaller) UninstallSkill(skillID string) error {
	si.logger.Info("Uninstalling skill: %s", skillID)

	// 获取技能信息
	skill, err := si.repo.Get(skillID)
	if err != nil {
		return fmt.Errorf("skill not found: %w", err)
	}

	// 删除技能目录
	if err := os.RemoveAll(skill.Path); err != nil {
		return fmt.Errorf("failed to delete skill directory: %w", err)
	}

	// 从存储中删除技能
	if err := si.repo.Delete(skillID); err != nil {
		return fmt.Errorf("failed to delete skill from storage: %w", err)
	}

	si.logger.Info("Skill uninstalled successfully: %s", skillID)
	return nil
}

// UpdateSkill 更新技能
func (si *SkillInstaller) UpdateSkill(skillID string) error {
	si.logger.Info("Updating skill: %s", skillID)

	// 先卸载旧版本
	if err := si.UninstallSkill(skillID); err != nil {
		return fmt.Errorf("failed to uninstall old skill: %w", err)
	}

	// 重新安装最新版本
	return si.InstallSkillFromClawHub(skillID, "")
}

// ListInstalledSkills 列出已安装的技能
func (si *SkillInstaller) ListInstalledSkills() ([]*domain.Skill, error) {
	si.logger.Info("Listing installed skills")
	return si.repo.List()
}

// GetSkillInfo 获取技能信息
func (si *SkillInstaller) GetSkillInfo(skillID string) (*domain.Skill, error) {
	si.logger.Info("Getting skill info: %s", skillID)
	return si.repo.Get(skillID)
}

// parseSkillMD 解析 SKILL.md 文件
func (si *SkillInstaller) parseSkillMD(path string) (map[string]string, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}

	content := string(data)
	info := make(map[string]string)

	// 解析基本信息
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "# ") {
			info["name"] = strings.TrimPrefix(line, "# ")
		}
		if strings.HasPrefix(line, "ID:") {
			info["id"] = strings.TrimSpace(strings.TrimPrefix(line, "ID:"))
		}
		if strings.HasPrefix(line, "Version:") {
			info["version"] = strings.TrimSpace(strings.TrimPrefix(line, "Version:"))
		}
		if strings.HasPrefix(line, "Description:") {
			info["description"] = strings.TrimSpace(strings.TrimPrefix(line, "Description:"))
		}
	}

	// 确保必要字段存在
	if info["id"] == "" {
		// 从目录名生成 ID
		dirName := filepath.Base(filepath.Dir(path))
		info["id"] = dirName
	}

	if info["name"] == "" {
		info["name"] = info["id"]
	}

	if info["version"] == "" {
		info["version"] = "1.0.0"
	}

	if info["description"] == "" {
		info["description"] = "No description provided"
	}

	return info, nil
}

// copyDirectory 复制目录
func (si *SkillInstaller) copyDirectory(src, dst string) error {
	entries, err := ioutil.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := os.MkdirAll(dstPath, 0755); err != nil {
				return err
			}
			if err := si.copyDirectory(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			data, err := ioutil.ReadFile(srcPath)
			if err != nil {
				return err
			}
			if err := ioutil.WriteFile(dstPath, data, entry.Mode()); err != nil {
				return err
			}
		}
	}

	return nil
}

// ValidateSkill 验证技能
func (si *SkillInstaller) ValidateSkill(skillID string) error {
	si.logger.Info("Validating skill: %s", skillID)

	// 获取技能信息
	skill, err := si.repo.Get(skillID)
	if err != nil {
		return fmt.Errorf("skill not found: %w", err)
	}

	// 检查技能目录
	if _, err := os.Stat(skill.Path); os.IsNotExist(err) {
		return fmt.Errorf("skill directory does not exist: %s", skill.Path)
	}

	// 检查 SKILL.md 文件
	skillMDPath := filepath.Join(skill.Path, "SKILL.md")
	if _, err := os.Stat(skillMDPath); os.IsNotExist(err) {
		return fmt.Errorf("SKILL.md not found in %s", skill.Path)
	}

	// 检查脚本文件（如果有）
	scriptsDir := filepath.Join(skill.Path, "scripts")
	if _, err := os.Stat(scriptsDir); err == nil {
		scripts, err := ioutil.ReadDir(scriptsDir)
		if err != nil {
			return fmt.Errorf("failed to read scripts directory: %w", err)
		}

		for _, script := range scripts {
			if !script.IsDir() {
				// 检查脚本执行权限
				if script.Mode()&0111 == 0 {
					si.logger.Warn("Script %s has no execute permission", script.Name())
				}
			}
		}
	}

	si.logger.Info("Skill validated successfully: %s", skillID)
	return nil
}
