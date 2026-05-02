package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

// SkillLoader 技能加载器
type SkillLoader struct {
	repo        domain.SkillRepository
	logger      *infrastructure.Logger
	skillsDirs  []string
	loadedSkills map[string]*domain.Skill
	mu          sync.RWMutex
	watcher     *SkillWatcher
}

// NewSkillLoader 创建技能加载器实例
func NewSkillLoader(repo domain.SkillRepository, logger *infrastructure.Logger, skillsDirs []string) *SkillLoader {
	loader := &SkillLoader{
		repo:        repo,
		logger:      logger,
		skillsDirs:  skillsDirs,
		loadedSkills: make(map[string]*domain.Skill),
	}

	// 创建技能监听器
	loader.watcher = NewSkillWatcher(logger, skillsDirs)
	loader.watcher.SetCallback(loader.handleSkillChange)

	return loader
}

// LoadSkills 加载所有技能
func (sl *SkillLoader) LoadSkills() error {
	sl.logger.Info("Loading skills from directories: %v", sl.skillsDirs)

	sl.mu.Lock()
	defer sl.mu.Unlock()

	// 遍历所有技能目录
	for _, skillsDir := range sl.skillsDirs {
		if err := sl.loadSkillsFromDir(skillsDir); err != nil {
			sl.logger.Warn("Failed to load skills from %s: %v", skillsDir, err)
		}
	}

	sl.logger.Info("Loaded %d skills", len(sl.loadedSkills))
	return nil
}

// loadSkillsFromDir 从目录加载技能
func (sl *SkillLoader) loadSkillsFromDir(dir string) error {
	// 检查目录是否存在
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("directory does not exist: %s", dir)
	}

	// 读取目录内容
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("failed to read directory: %w", err)
	}

	// 遍历目录条目
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		skillDir := filepath.Join(dir, entry.Name())
		skill, err := sl.loadSkill(skillDir)
		if err != nil {
			sl.logger.Warn("Failed to load skill from %s: %v", skillDir, err)
			continue
		}

		// 保存技能
		sl.loadedSkills[skill.ID] = skill
		if err := sl.repo.Create(skill); err != nil {
			sl.logger.Warn("Failed to save skill %s: %v", skill.ID, err)
		}
	}

	return nil
}

// loadSkill 加载单个技能
func (sl *SkillLoader) loadSkill(skillDir string) (*domain.Skill, error) {
	// 读取 SKILL.md 文件
	skillMDPath := filepath.Join(skillDir, "SKILL.md")
	if _, err := os.Stat(skillMDPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("SKILL.md not found in %s", skillDir)
	}

	// 解析技能信息
	skillInfo, err := sl.parseSkillMD(skillMDPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse SKILL.md: %w", err)
	}

	// 创建技能对象
	skill := &domain.Skill{
		ID:          skillInfo["id"],
		Name:        skillInfo["name"],
		Description: skillInfo["description"],
		Version:     skillInfo["version"],
		Path:        skillDir,
		Config:      make(map[string]interface{}),
	}

	return skill, nil
}

// parseSkillMD 解析 SKILL.md 文件
func (sl *SkillLoader) parseSkillMD(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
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

// GetSkill 获取技能
func (sl *SkillLoader) GetSkill(skillID string) (*domain.Skill, error) {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	skill, exists := sl.loadedSkills[skillID]
	if !exists {
		// 尝试从存储中获取
		skill, err := sl.repo.Get(skillID)
		if err != nil {
			return nil, fmt.Errorf("skill not found: %s", skillID)
		}
		return skill, nil
	}

	return skill, nil
}

// ListSkills 列出所有技能
func (sl *SkillLoader) ListSkills() ([]*domain.Skill, error) {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	skills := make([]*domain.Skill, 0, len(sl.loadedSkills))
	for _, skill := range sl.loadedSkills {
		skills = append(skills, skill)
	}

	return skills, nil
}

// StartWatching 开始监听技能变化
func (sl *SkillLoader) StartWatching() error {
	sl.logger.Info("Starting skill watcher")
	return sl.watcher.Start()
}

// StopWatching 停止监听技能变化
func (sl *SkillLoader) StopWatching() error {
	sl.logger.Info("Stopping skill watcher")
	return sl.watcher.Stop()
}

// handleSkillChange 处理技能变化
func (sl *SkillLoader) handleSkillChange(event SkillWatchEvent) {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	switch event.Type {
	case SkillWatchEventAdd:
		sl.handleSkillAdd(event.Path)
	case SkillWatchEventModify:
		sl.handleSkillModify(event.Path)
	case SkillWatchEventRemove:
		sl.handleSkillRemove(event.Path)
	}
}

// handleSkillAdd 处理技能添加
func (sl *SkillLoader) handleSkillAdd(path string) {
	skill, err := sl.loadSkill(path)
	if err != nil {
		sl.logger.Warn("Failed to load new skill: %v", err)
		return
	}

	sl.loadedSkills[skill.ID] = skill
	if err := sl.repo.Create(skill); err != nil {
		sl.logger.Warn("Failed to save new skill: %v", err)
	}

	sl.logger.Info("Skill added: %s", skill.ID)
}

// handleSkillModify 处理技能修改
func (sl *SkillLoader) handleSkillModify(path string) {
	skill, err := sl.loadSkill(path)
	if err != nil {
		sl.logger.Warn("Failed to reload skill: %v", err)
		return
	}

	sl.loadedSkills[skill.ID] = skill
	if err := sl.repo.Update(skill); err != nil {
		sl.logger.Warn("Failed to update skill: %v", err)
	}

	sl.logger.Info("Skill updated: %s", skill.ID)
}

// handleSkillRemove 处理技能删除
func (sl *SkillLoader) handleSkillRemove(path string) {
	skillID := filepath.Base(path)
	delete(sl.loadedSkills, skillID)
	if err := sl.repo.Delete(skillID); err != nil {
		sl.logger.Warn("Failed to delete skill: %v", err)
	}

	sl.logger.Info("Skill removed: %s", skillID)
}

// SkillWatchEvent 技能监听事件
type SkillWatchEvent struct {
	Type SkillWatchEventType
	Path string
}

// SkillWatchEventType 技能监听事件类型
type SkillWatchEventType string

const (
	SkillWatchEventAdd    SkillWatchEventType = "add"
	SkillWatchEventModify SkillWatchEventType = "modify"
	SkillWatchEventRemove SkillWatchEventType = "remove"
)

// SkillWatcher 技能监听器
type SkillWatcher struct {
	logger     *infrastructure.Logger
	skillsDirs []string
	callback   func(SkillWatchEvent)
	running    bool
	mu         sync.Mutex
}

// NewSkillWatcher 创建技能监听器实例
func NewSkillWatcher(logger *infrastructure.Logger, skillsDirs []string) *SkillWatcher {
	return &SkillWatcher{
		logger:     logger,
		skillsDirs: skillsDirs,
	}
}

// SetCallback 设置回调函数
func (sw *SkillWatcher) SetCallback(callback func(SkillWatchEvent)) {
	sw.callback = callback
}

// Start 开始监听
func (sw *SkillWatcher) Start() error {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	if sw.running {
		return nil
	}

	sw.running = true

	// 启动监听协程
	go sw.watch()

	return nil
}

// Stop 停止监听
func (sw *SkillWatcher) Stop() error {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	if !sw.running {
		return nil
	}

	sw.running = false
	return nil
}

// watch 监听技能变化
func (sw *SkillWatcher) watch() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	// 记录上次状态
	lastState := make(map[string]time.Time)

	for {
		select {
		case <-ticker.C:
			sw.checkChanges(lastState)
		}

		sw.mu.Lock()
		running := sw.running
		sw.mu.Unlock()

		if !running {
			break
		}
	}
}

// checkChanges 检查技能变化
func (sw *SkillWatcher) checkChanges(lastState map[string]time.Time) {
	for _, skillsDir := range sw.skillsDirs {
		if _, err := os.Stat(skillsDir); os.IsNotExist(err) {
			continue
		}

		entries, err := os.ReadDir(skillsDir)
		if err != nil {
			continue
		}

		currentState := make(map[string]time.Time)

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			skillDir := filepath.Join(skillsDir, entry.Name())
			skillMDPath := filepath.Join(skillDir, "SKILL.md")

			info, err := os.Stat(skillMDPath)
			if err != nil {
				continue
			}

			currentState[skillDir] = info.ModTime()

			// 检查变化
			if lastModTime, exists := lastState[skillDir]; !exists {
				// 新技能
				if sw.callback != nil {
					sw.callback(SkillWatchEvent{
						Type: SkillWatchEventAdd,
						Path: skillDir,
					})
				}
			} else if info.ModTime().After(lastModTime) {
				// 技能修改
				if sw.callback != nil {
					sw.callback(SkillWatchEvent{
						Type: SkillWatchEventModify,
						Path: skillDir,
					})
				}
			}
		}

		// 检查删除的技能
		for skillDir, _ := range lastState {
			if _, exists := currentState[skillDir]; !exists {
				if sw.callback != nil {
					sw.callback(SkillWatchEvent{
						Type: SkillWatchEventRemove,
						Path: skillDir,
					})
				}
			}
		}

		// 更新状态
		for skillDir, modTime := range currentState {
			lastState[skillDir] = modTime
		}

		// 清理已删除的技能
		for skillDir, _ := range lastState {
			if _, exists := currentState[skillDir]; !exists {
				delete(lastState, skillDir)
			}
		}
	}
}
