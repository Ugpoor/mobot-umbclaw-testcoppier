package hybrid

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RuntimeDecision 运行时决策
type RuntimeDecision struct {
	PluginID     string     `json:"plugin_id"`
	Decision     PluginType `json:"decision"`
	Confidence   float64    `json:"confidence"`
	Reasons      []string   `json:"reasons"`
	Alternatives []PluginType `json:"alternatives"`
}

// DecisionEngine 决策引擎
type DecisionEngine struct {
	// 决策规则
	rules []DecisionRule
	
	// 插件分析器
	analyzer *PluginAnalyzer
}

// DecisionRule 决策规则
type DecisionRule struct {
	Name        string
	Priority    int
	Condition   func(analysis *PluginAnalysis) (bool, float64)
	Decision    PluginType
	Reason      string
}

// PluginAnalysis 插件分析结果
type PluginAnalysis struct {
	// 基本信息
	ID          string
	Name        string
	Version     string
	Author      string
	Description string
	
	// 代码分析
	IsTypeScript     bool
	IsGo             bool
	HasNativeDeps    bool
	HasNetworkCalls  bool
	HasFileSystemOps bool
	CodeComplexity   int // 1-10
	
	// 运行时特征
	ExpectedFrequency string // "high", "medium", "low"
	MemoryRequirement   string // "high", "medium", "low"
	StabilityLevel      string // "stable", "beta", "experimental"
	
	// 历史数据
	CrashHistory      int
	AvgResponseTime   int64
	ErrorRate         float64
	
	// 用户配置
	UserPreference    PluginType
	ForceRuntime      bool
}

// NewDecisionEngine 创建决策引擎
func NewDecisionEngine() *DecisionEngine {
	engine := &DecisionEngine{
		analyzer: NewPluginAnalyzer(),
	}
	
	// 初始化决策规则（按优先级排序）
	engine.rules = []DecisionRule{
		// 规则1: 用户强制指定
		{
			Name:     "user_preference",
			Priority: 100,
			Condition: func(a *PluginAnalysis) (bool, float64) {
				if a.ForceRuntime && a.UserPreference != "" {
					return true, 1.0
				}
				return false, 0
			},
			Decision: PluginTypeGo, // 会被用户偏好覆盖
			Reason:   "User explicitly specified runtime",
		},
		
		// 规则2: Go语言插件
		{
			Name:     "go_language",
			Priority: 90,
			Condition: func(a *PluginAnalysis) (bool, float64) {
				if a.IsGo {
					return true, 0.95
				}
				return false, 0
			},
			Decision: PluginTypeGo,
			Reason:   "Native Go plugin for best performance",
		},
		
		// 规则3: 高频使用 + 稳定
		{
			Name:     "high_frequency_stable",
			Priority: 80,
			Condition: func(a *PluginAnalysis) (bool, float64) {
				if a.ExpectedFrequency == "high" && a.StabilityLevel == "stable" {
					return true, 0.9
				}
				return false, 0
			},
			Decision: PluginTypeGo,
			Reason:   "High-frequency stable plugin needs Go performance",
		},
		
		// 规则4: 实验性插件
		{
			Name:     "experimental_plugin",
			Priority: 85,
			Condition: func(a *PluginAnalysis) (bool, float64) {
				if a.StabilityLevel == "experimental" {
					return true, 0.95
				}
				return false, 0
			},
			Decision: PluginTypeNodeIsolated,
			Reason:   "Experimental plugin needs isolation for crash protection",
		},
		
		// 规则5: 有崩溃历史
		{
			Name:     "crash_history",
			Priority: 75,
			Condition: func(a *PluginAnalysis) (bool, float64) {
				if a.CrashHistory > 2 {
					return true, 0.85
				}
				return false, 0
			},
			Decision: PluginTypeNodeIsolated,
			Reason:   "Plugin with crash history needs isolation",
		},
		
		// 规则6: 原生依赖
		{
			Name:     "native_dependencies",
			Priority: 70,
			Condition: func(a *PluginAnalysis) (bool, float64) {
				if a.HasNativeDeps {
					return true, 0.8
				}
				return false, 0
			},
			Decision: PluginTypeNodeIsolated,
			Reason:   "Native dependencies may cause instability, needs isolation",
		},
		
		// 规则7: 高频使用但不稳定
		{
			Name:     "high_frequency_unstable",
			Priority: 65,
			Condition: func(a *PluginAnalysis) (bool, float64) {
				if a.ExpectedFrequency == "high" && a.StabilityLevel != "stable" {
					return true, 0.75
				}
				return false, 0
			},
			Decision: PluginTypeNodeShared,
			Reason:   "High-frequency but unstable plugin, use shared for balance",
		},
		
		// 规则8: 低频使用
		{
			Name:     "low_frequency",
			Priority: 60,
			Condition: func(a *PluginAnalysis) (bool, float64) {
				if a.ExpectedFrequency == "low" {
					return true, 0.7
				}
				return false, 0
			},
			Decision: PluginTypeNodeShared,
			Reason:   "Low-frequency plugin, shared process is sufficient",
		},
		
		// 规则9: 默认规则
		{
			Name:     "default",
			Priority: 0,
			Condition: func(a *PluginAnalysis) (bool, float64) {
				return true, 0.5
			},
			Decision: PluginTypeNodeShared,
			Reason:   "Default to shared process for resource efficiency",
		},
	}
	
	return engine
}

// Decide 为插件决定运行时
func (e *DecisionEngine) Decide(pluginPath string, userPreference PluginType, force bool) (*RuntimeDecision, error) {
	// 分析插件
	analysis, err := e.analyzer.Analyze(pluginPath)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze plugin: %w", err)
	}
	
	// 应用用户偏好
	analysis.UserPreference = userPreference
	analysis.ForceRuntime = force
	
	// 应用决策规则
	return e.applyRules(analysis)
}

// applyRules 应用决策规则
func (e *DecisionEngine) applyRules(analysis *PluginAnalysis) (*RuntimeDecision, error) {
	decision := &RuntimeDecision{
		PluginID: analysis.ID,
		Reasons:  []string{},
	}
	
	// 按优先级排序规则
	candidates := make(map[PluginType]float64)
	
	for _, rule := range e.rules {
		matched, confidence := rule.Condition(analysis)
		if matched {
			// 如果是用户强制指定，使用用户偏好
			if rule.Name == "user_preference" && analysis.ForceRuntime {
				decision.Decision = analysis.UserPreference
				decision.Confidence = confidence
				decision.Reasons = append(decision.Reasons, rule.Reason)
				return decision, nil
			}
			
			candidates[rule.Decision] += confidence * float64(rule.Priority)
			
			if decision.Decision == "" {
				decision.Decision = rule.Decision
				decision.Confidence = confidence
				decision.Reasons = append(decision.Reasons, rule.Reason)
			}
		}
	}
	
	// 收集备选方案
	for runtime, score := range candidates {
		if runtime != decision.Decision && score > 0.3 {
			decision.Alternatives = append(decision.Alternatives, runtime)
		}
	}
	
	return decision, nil
}

// PluginAnalyzer 插件分析器
type PluginAnalyzer struct{}

// NewPluginAnalyzer 创建插件分析器
func NewPluginAnalyzer() *PluginAnalyzer {
	return &PluginAnalyzer{}
}

// Analyze 分析插件
func (a *PluginAnalyzer) Analyze(pluginPath string) (*PluginAnalysis, error) {
	analysis := &PluginAnalysis{
		ID: filepath.Base(pluginPath),
	}
	
	// 读取插件清单
	manifestPath := filepath.Join(pluginPath, "openclaw.plugin.json")
	if data, err := os.ReadFile(manifestPath); err == nil {
		var manifest struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Version     string `json:"version"`
			Author      string `json:"author"`
			Description string `json:"description"`
		}
		if err := json.Unmarshal(data, &manifest); err == nil {
			analysis.ID = manifest.ID
			analysis.Name = manifest.Name
			analysis.Version = manifest.Version
			analysis.Author = manifest.Author
			analysis.Description = manifest.Description
		}
	}
	
	// 分析代码类型
	analysis.IsTypeScript = a.hasFile(pluginPath, ".ts")
	analysis.IsGo = a.hasFile(pluginPath, ".go")
	
	// 分析依赖
	packageJSONPath := filepath.Join(pluginPath, "package.json")
	if data, err := os.ReadFile(packageJSONPath); err == nil {
		var pkg struct {
			Dependencies    map[string]string `json:"dependencies"`
			DevDependencies map[string]string `json:"devDependencies"`
		}
		if err := json.Unmarshal(data, &pkg); err == nil {
			// 检查是否有原生依赖
			nativeDeps := []string{"sqlite3", "bcrypt", "sharp", "canvas", "node-sass"}
			for _, dep := range nativeDeps {
				if _, has := pkg.Dependencies[dep]; has {
					analysis.HasNativeDeps = true
					break
				}
			}
			
			// 检查是否有网络调用
			networkDeps := []string{"axios", "node-fetch", "request", "ws", "socket.io"}
			for _, dep := range networkDeps {
				if _, has := pkg.Dependencies[dep]; has {
					analysis.HasNetworkCalls = true
					break
				}
			}
		}
	}
	
	// 分析代码复杂度（简单统计代码行数）
	analysis.CodeComplexity = a.estimateComplexity(pluginPath)
	
	// 从描述推断稳定性
	analysis.StabilityLevel = a.inferStability(analysis.Description)
	
	// 默认频率
	analysis.ExpectedFrequency = "medium"
	
	return analysis, nil
}

// hasFile 检查是否有某类文件
func (a *PluginAnalyzer) hasFile(dir string, ext string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(entry.Name(), ext) {
			return true
		}
	}
	
	return false
}

// estimateComplexity 估算代码复杂度
func (a *PluginAnalyzer) estimateComplexity(pluginPath string) int {
	totalLines := 0
	
	filepath.Walk(pluginPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		
		if strings.HasSuffix(path, ".ts") || strings.HasSuffix(path, ".js") {
			if data, err := os.ReadFile(path); err == nil {
				lines := strings.Count(string(data), "\n")
				totalLines += lines
			}
		}
		
		return nil
	})
	
	// 简单估算：100行=复杂度1，1000行=复杂度5，5000行=复杂度10
	if totalLines < 100 {
		return 1
	} else if totalLines < 1000 {
		return 3
	} else if totalLines < 5000 {
		return 5
	} else {
		return 8
	}
}

// inferStability 从描述推断稳定性
func (a *PluginAnalyzer) inferStability(description string) string {
	desc := strings.ToLower(description)
	
	if strings.Contains(desc, "experimental") || strings.Contains(desc, "alpha") || strings.Contains(desc, "beta") {
		return "experimental"
	}
	
	if strings.Contains(desc, "stable") || strings.Contains(desc, "production") {
		return "stable"
	}
	
	return "beta"
}

// DecisionReport 决策报告
type DecisionReport struct {
	PluginID   string           `json:"plugin_id"`
	Decision   PluginType       `json:"decision"`
	Analysis   *PluginAnalysis  `json:"analysis"`
	Confidence float64          `json:"confidence"`
	Reasons    []string         `json:"reasons"`
	Suggestion string           `json:"suggestion"`
}

// GenerateReport 生成决策报告
func (e *DecisionEngine) GenerateReport(pluginPath string) (*DecisionReport, error) {
	decision, err := e.Decide(pluginPath, "", false)
	if err != nil {
		return nil, err
	}
	
	analysis, _ := e.analyzer.Analyze(pluginPath)
	
	report := &DecisionReport{
		PluginID:   decision.PluginID,
		Decision:   decision.Decision,
		Analysis:   analysis,
		Confidence: decision.Confidence,
		Reasons:    decision.Reasons,
	}
	
	// 生成建议
	switch decision.Decision {
	case PluginTypeGo:
		report.Suggestion = "This plugin is recommended to run as a Go native plugin for optimal performance. Consider rewriting it in Go if it's currently TypeScript."
	case PluginTypeNodeShared:
		report.Suggestion = "This plugin is suitable for the shared Node.js process. It will share resources with other stable plugins."
	case PluginTypeNodeIsolated:
		report.Suggestion = "This plugin should run in isolation due to its experimental nature or instability. This protects other plugins from crashes."
	}
	
	return report, nil
}
