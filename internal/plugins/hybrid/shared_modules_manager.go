package hybrid

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/openclaw/mobot/internal/infrastructure"
)

// SharedModulesManager 共享 node_modules 管理器
type SharedModulesManager struct {
	pluginsPath string
	nodePath    string
	logger      *infrastructure.Logger
}

// NewSharedModulesManager 创建共享模块管理器
func NewSharedModulesManager(pluginsPath, nodePath string, logger *infrastructure.Logger) *SharedModulesManager {
	return &SharedModulesManager{
		pluginsPath: pluginsPath,
		nodePath:    nodePath,
		logger:      logger,
	}
}

// InitSharedModules 初始化共享 node_modules
func (m *SharedModulesManager) InitSharedModules() error {
	nodeModulesPath := filepath.Join(m.pluginsPath, "node_modules")
	
	// 检查 node_modules 是否存在
	if _, err := os.Stat(nodeModulesPath); os.IsNotExist(err) {
		m.logger.Info("Creating shared node_modules directory")
		if err := os.MkdirAll(nodeModulesPath, 0755); err != nil {
			return fmt.Errorf("failed to create node_modules: %w", err)
		}
	}
	
	// 创建/更新 package.json
	if err := m.createRootPackageJSON(); err != nil {
		return err
	}
	
	return nil
}

// createRootPackageJSON 创建根 package.json
func (m *SharedModulesManager) createRootPackageJSON() error {
	packageJSONPath := filepath.Join(m.pluginsPath, "package.json")
	
	rootPackage := map[string]interface{}{
		"name":        "mobot-shared-plugins",
		"version":     "1.0.0",
		"description": "Shared dependencies for mobot plugins",
		"private":     true,
		"dependencies": map[string]string{
			"mqtt": "^5.0.3",
		},
	}
	
	data, err := json.MarshalIndent(rootPackage, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(packageJSONPath, data, 0644)
}

// CollectDependencies 收集所有插件的依赖
func (m *SharedModulesManager) CollectDependencies() (map[string]string, error) {
	deps := make(map[string]string)
	
	// 读取插件目录
	entries, err := os.ReadDir(m.pluginsPath)
	if err != nil {
		return nil, err
	}
	
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		
		pluginPath := filepath.Join(m.pluginsPath, entry.Name())
		packageJSONPath := filepath.Join(pluginPath, "package.json")
		
		// 读取插件的 package.json
		data, err := os.ReadFile(packageJSONPath)
		if err != nil {
			continue // 跳过没有 package.json 的目录
		}
		
		var pkg struct {
			Dependencies    map[string]string `json:"dependencies"`
			DevDependencies map[string]string `json:"devDependencies"`
		}
		
		if err := json.Unmarshal(data, &pkg); err != nil {
			m.logger.Warn("Failed to parse package.json for %s: %v", entry.Name(), err)
			continue
		}
		
		// 合并依赖
		for name, version := range pkg.Dependencies {
			if existing, ok := deps[name]; ok && existing != version {
				m.logger.Warn("Dependency conflict: %s@%s vs %s, using %s", 
					name, existing, version, version)
			}
			deps[name] = version
		}
		
		for name, version := range pkg.DevDependencies {
			if existing, ok := deps[name]; ok && existing != version {
				m.logger.Warn("DevDependency conflict: %s@%s vs %s, using %s", 
					name, existing, version, version)
			}
			deps[name] = version
		}
	}
	
	return deps, nil
}

// InstallDependencies 安装依赖到共享 node_modules
func (m *SharedModulesManager) InstallDependencies() error {
	// 收集所有依赖
	deps, err := m.CollectDependencies()
	if err != nil {
		return fmt.Errorf("failed to collect dependencies: %w", err)
	}
	
	if len(deps) == 0 {
		m.logger.Info("No dependencies to install")
		return nil
	}
	
	// 更新根 package.json
	if err := m.updateRootDependencies(deps); err != nil {
		return err
	}
	
	// 执行 npm install
	m.logger.Info("Installing shared dependencies...")
	cmd := exec.Command(m.nodePath, "npm", "install")
	cmd.Dir = m.pluginsPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("npm install failed: %w", err)
	}
	
	m.logger.Info("Shared dependencies installed successfully")
	return nil
}

// updateRootDependencies 更新根 package.json 的依赖
func (m *SharedModulesManager) updateRootDependencies(deps map[string]string) error {
	packageJSONPath := filepath.Join(m.pluginsPath, "package.json")
	
	data, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return err
	}
	
	var pkg map[string]interface{}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return err
	}
	
	// 合并新依赖
	existingDeps, ok := pkg["dependencies"].(map[string]interface{})
	if !ok {
		existingDeps = make(map[string]interface{})
	}
	
	for name, version := range deps {
		existingDeps[name] = version
	}
	
	pkg["dependencies"] = existingDeps
	
	// 写回文件
	newData, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(packageJSONPath, newData, 0644)
}

// AddDependency 添加单个依赖
func (m *SharedModulesManager) AddDependency(name, version string) error {
	m.logger.Info("Adding dependency: %s@%s", name, version)
	
	cmd := exec.Command(m.nodePath, "npm", "install", fmt.Sprintf("%s@%s", name, version))
	cmd.Dir = m.pluginsPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add dependency: %w", err)
	}
	
	return nil
}

// RemoveDependency 移除依赖
func (m *SharedModulesManager) RemoveDependency(name string) error {
	m.logger.Info("Removing dependency: %s", name)
	
	cmd := exec.Command(m.nodePath, "npm", "uninstall", name)
	cmd.Dir = m.pluginsPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to remove dependency: %w", err)
	}
	
	return nil
}

// ListDependencies 列出所有已安装的依赖
func (m *SharedModulesManager) ListDependencies() ([]string, error) {
	packageJSONPath := filepath.Join(m.pluginsPath, "package.json")
	
	data, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return nil, err
	}
	
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, err
	}
	
	var deps []string
	for name, version := range pkg.Dependencies {
		deps = append(deps, fmt.Sprintf("%s@%s", name, version))
	}
	
	sort.Strings(deps)
	return deps, nil
}

// GetDependencyPath 获取依赖的路径
func (m *SharedModulesManager) GetDependencyPath(name string) string {
	return filepath.Join(m.pluginsPath, "node_modules", name)
}

// HasDependency 检查是否已安装某个依赖
func (m *SharedModulesManager) HasDependency(name string) bool {
	depPath := m.GetDependencyPath(name)
	_, err := os.Stat(depPath)
	return err == nil
}

// CleanUnusedDependencies 清理未使用的依赖
func (m *SharedModulesManager) CleanUnusedDependencies() error {
	// 收集所有插件实际使用的依赖
	usedDeps := make(map[string]bool)
	
	entries, err := os.ReadDir(m.pluginsPath)
	if err != nil {
		return err
	}
	
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "node_modules" {
			continue
		}
		
		pluginPath := filepath.Join(m.pluginsPath, entry.Name())
		
		// 读取插件代码，分析 require/import
		deps, err := m.analyzePluginDependencies(pluginPath)
		if err != nil {
			continue
		}
		
		for _, dep := range deps {
			usedDeps[dep] = true
		}
	}
	
	// 获取当前安装的所有依赖
	allDeps, err := m.ListDependencies()
	if err != nil {
		return err
	}
	
	// 找出未使用的依赖
	var unused []string
	for _, dep := range allDeps {
		name := strings.Split(dep, "@")[0]
		if !usedDeps[name] && name != "mqtt" { // 保留核心依赖
			unused = append(unused, name)
		}
	}
	
	// 移除未使用的依赖
	for _, name := range unused {
		m.logger.Info("Removing unused dependency: %s", name)
		if err := m.RemoveDependency(name); err != nil {
			m.logger.Warn("Failed to remove %s: %v", name, err)
		}
	}
	
	return nil
}

// analyzePluginDependencies 分析插件的依赖
func (m *SharedModulesManager) analyzePluginDependencies(pluginPath string) ([]string, error) {
	var deps []string
	
	// 简单的正则匹配 require() 和 import
	// 实际实现可能需要更复杂的 AST 解析
	
	return deps, nil
}

// SyncPluginDependencies 同步插件依赖到共享 node_modules
func (m *SharedModulesManager) SyncPluginDependencies(pluginPath string) error {
	packageJSONPath := filepath.Join(pluginPath, "package.json")
	
	data, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return err
	}
	
	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	
	if err := json.Unmarshal(data, &pkg); err != nil {
		return err
	}
	
	// 合并所有依赖
	allDeps := make(map[string]string)
	for name, version := range pkg.Dependencies {
		allDeps[name] = version
	}
	for name, version := range pkg.DevDependencies {
		allDeps[name] = version
	}
	
	// 安装到共享目录
	for name, version := range allDeps {
		if !m.HasDependency(name) {
			if err := m.AddDependency(name, version); err != nil {
				m.logger.Warn("Failed to add %s@%s: %v", name, version, err)
			}
		}
	}
	
	return nil
}
