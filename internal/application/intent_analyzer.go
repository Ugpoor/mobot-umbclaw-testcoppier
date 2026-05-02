package application

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/openclaw/mobot/internal/domain"
)

// IntentAnalyzer 意图分析器
type IntentAnalyzer struct {
	llmService LLMService
	logger     Logger
	threshold  float64
	mu         sync.RWMutex
}

// LLMService LLM服务接口
type LLMService interface {
	CreateChatCompletion(messages []map[string]string, model string, maxTokens int) (string, error)
}

// NewIntentAnalyzer 创建意图分析器
func NewIntentAnalyzer(llmService LLMService, logger Logger) *IntentAnalyzer {
	return &IntentAnalyzer{
		llmService: llmService,
		logger:     logger,
		threshold:  0.7,
	}
}

// SetThreshold 设置置信度阈值
func (a *IntentAnalyzer) SetThreshold(threshold float64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.threshold = threshold
}

// GetThreshold 获取置信度阈值
func (a *IntentAnalyzer) GetThreshold() float64 {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.threshold
}

// IntentAnalysisResult 意图分析结果
type IntentAnalysisResult struct {
	Intent     string  `json:"intent"`
	Confidence float64 `json:"confidence"`
	Goal       string  `json:"goal"`
	Reason     string  `json:"reason"`
}

// IntentType 意图类型
const (
	IntentTriggerFlow = "trigger_flow"
	IntentAskAbout    = "ask_about"
	IntentDiscuss     = "discuss"
	IntentOther       = "other"
)

// AnalyzeIntent 分析用户意图
func (a *IntentAnalyzer) AnalyzeIntent(message string, context []string) (*IntentAnalysisResult, error) {
	prompt := a.buildIntentPrompt(message, context)

	if a.llmService == nil {
		return a.fallbackAnalysis(message), nil
	}

	messages := []map[string]string{
		{"role": "system", "content": "你是一个意图分析专家，专门分析用户输入的意图。"},
		{"role": "user", "content": prompt},
	}

	reply, err := a.llmService.CreateChatCompletion(messages, "", 200)
	if err != nil {
		a.logger.Error("LLM error in intent analysis: %v", err)
		return a.fallbackAnalysis(message), nil
	}

	return a.parseAnalysis(reply)
}

func (a *IntentAnalyzer) buildIntentPrompt(message string, context []string) string {
	prompt := fmt.Sprintf(`分析用户的输入意图：

用户输入：%s

上下文历史（最近消息）：
`, message)

	for i, msg := range context {
		prompt += fmt.Sprintf("%d. %s\n", i+1, msg)
	}

	prompt += `

请输出JSON格式的分析结果：
{
    "intent": "trigger_flow" | "ask_about" | "discuss" | "other",
    "confidence": 0.0-1.0,
    "goal": "提取的任务目标（仅当intent为trigger_flow时填写）",
    "reason": "分析理由"
}

意图定义：
- trigger_flow: 用户明确想要启动一个任务流/工作流程
- ask_about: 用户在询问关于任务流的信息，不是要启动
- discuss: 用户在讨论任务流相关话题，不是要启动
- other: 其他无关意图

置信度说明：
- 0.9-1.0: 非常确定
- 0.7-0.89: 比较确定
- 0.5-0.69: 不确定
- 0-0.49: 不太可能
`

	return prompt
}

func (a *IntentAnalyzer) parseAnalysis(reply string) (*IntentAnalysisResult, error) {
	var result IntentAnalysisResult
	if err := json.Unmarshal([]byte(reply), &result); err != nil {
		a.logger.Warn("Failed to parse intent analysis result, using fallback: %v", err)
		return a.fallbackAnalysis(reply), nil
	}

	if result.Confidence < 0 || result.Confidence > 1 {
		result.Confidence = 0.5
	}

	return &result, nil
}

func (a *IntentAnalyzer) fallbackAnalysis(message string) *IntentAnalysisResult {
	result := &IntentAnalysisResult{
		Intent:     IntentOther,
		Confidence: 0.5,
		Goal:       "",
		Reason:     "LLM不可用，使用简单关键词匹配",
	}

	triggerKeywords := []string{"开始任务", "启动流程", "创建任务", "执行任务", "run task", "start flow", "begin task"}
	askKeywords := []string{"什么是", "如何", "怎么", "哪里", "为什么", "what", "how", "where", "why"}
	discussKeywords := []string{"讨论", "聊聊", "谈谈", "想法", "建议", "discuss", "talk about"}

	for _, kw := range triggerKeywords {
		if containsIgnoreCase(message, kw) {
			result.Intent = IntentTriggerFlow
			result.Confidence = 0.7
			result.Goal = extractGoal(message)
			result.Reason = "包含触发关键词"
			return result
		}
	}

	for _, kw := range askKeywords {
		if containsIgnoreCase(message, kw) {
			result.Intent = IntentAskAbout
			result.Confidence = 0.6
			result.Reason = "包含询问关键词"
			return result
		}
	}

	for _, kw := range discussKeywords {
		if containsIgnoreCase(message, kw) {
			result.Intent = IntentDiscuss
			result.Confidence = 0.6
			result.Reason = "包含讨论关键词"
			return result
		}
	}

	return result
}

func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) && stringsToLower(s)[0:len(s)] >= stringsToLower(substr) && 
		stringsToLower(s)[0:len(s)] <= stringsToLower(substr+"~") || 
		strings.Contains(stringsToLower(s), stringsToLower(substr))
}

func stringsToLower(s string) string {
	result := make([]rune, len(s))
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			result[i] = r + 32
		} else {
			result[i] = r
		}
	}
	return string(result)
}

func extractGoal(message string) string {
	keywords := []string{"任务", "流程", "task", "flow"}
	for _, kw := range keywords {
		idx := stringsIndexOfIgnoreCase(message, kw)
		if idx != -1 {
			return message[idx+len(kw):]
		}
	}
	return message
}

func stringsIndexOfIgnoreCase(s, substr string) int {
	sLower := stringsToLower(s)
	subLower := stringsToLower(substr)
	for i := 0; i <= len(sLower)-len(subLower); i++ {
		if sLower[i:i+len(subLower)] == subLower {
			return i
		}
	}
	return -1
}

// ShouldTrigger 判断是否应该触发任务流
func (a *IntentAnalyzer) ShouldTrigger(message string, context []string) (bool, string, error) {
	result, err := a.AnalyzeIntent(message, context)
	if err != nil {
		return false, "", err
	}

	shouldTrigger := result.Intent == IntentTriggerFlow && result.Confidence >= a.threshold

	if shouldTrigger {
		return true, result.Goal, nil
	}

	if a.logger != nil {
		a.logger.Info("Intent analysis: %s (confidence: %.2f), threshold: %.2f",
			result.Intent, result.Confidence, a.threshold)
	}

	return false, "", nil
}

// ToolCallExecutor 工具调用执行器
type ToolCallExecutor struct {
	executor   ToolExecutor
	intentAnalyzer *IntentAnalyzer
	logger     Logger
}

// ToolExecutor 工具执行器接口
type ToolExecutor interface {
	Execute(toolName string, params map[string]interface{}) (interface{}, error)
	ListTools() []domain.ToolDefinition
}

// NewToolCallExecutor 创建工具调用执行器
func NewToolCallExecutor(executor ToolExecutor, intentAnalyzer *IntentAnalyzer, logger Logger) *ToolCallExecutor {
	return &ToolCallExecutor{
		executor:       executor,
		intentAnalyzer: intentAnalyzer,
		logger:         logger,
	}
}

// ToolCallResult 工具调用结果
type ToolCallResult struct {
	Success bool        `json:"success"`
	Result  interface{} `json:"result,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// ExecuteToolCall 执行工具调用
func (e *ToolCallExecutor) ExecuteToolCall(toolName string, params map[string]interface{}) (*ToolCallResult, error) {
	result, err := e.executor.Execute(toolName, params)
	if err != nil {
		return &ToolCallResult{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return &ToolCallResult{
		Success: true,
		Result:  result,
	}, nil
}

// ExecuteToolCalls 执行多个工具调用（链式调用）
func (e *ToolCallExecutor) ExecuteToolCalls(toolCalls []domain.ToolCall) ([]*ToolCallResult, error) {
	var results []*ToolCallResult

	for _, toolCall := range toolCalls {
		result, err := e.ExecuteToolCall(toolCall.Name, toolCall.Parameters)
		if err != nil {
			return results, err
		}
		results = append(results, result)

		if !result.Success && e.shouldRetry(toolCall) {
			e.logger.Info("Retrying tool call: %s", toolCall.Name)
			result, err = e.ExecuteToolCall(toolCall.Name, toolCall.Parameters)
			if err == nil {
				results = append(results, result)
			}
		}
	}

	return results, nil
}

func (e *ToolCallExecutor) shouldRetry(toolCall domain.ToolCall) bool {
	if toolCall.RetryCount > 0 {
		return true
	}
	return false
}

// ParseToolCallsFromReply 从LLM回复中解析工具调用
func (e *ToolCallExecutor) ParseToolCallsFromReply(reply string) ([]domain.ToolCall, error) {
	var toolCalls []domain.ToolCall

	var parsed struct {
		Tool   string                 `json:"tool"`
		Params map[string]interface{} `json:"params"`
	}

	if err := json.Unmarshal([]byte(reply), &parsed); err == nil && parsed.Tool != "" {
		toolCalls = append(toolCalls, domain.ToolCall{
			Name:       parsed.Tool,
			Parameters: parsed.Params,
			RetryCount: 1,
		})
		return toolCalls, nil
	}

	var toolCallList struct {
		ToolCalls []domain.ToolCall `json:"tool_calls"`
	}

	if err := json.Unmarshal([]byte(reply), &toolCallList); err == nil && len(toolCallList.ToolCalls) > 0 {
		return toolCallList.ToolCalls, nil
	}

	return nil, fmt.Errorf("no valid tool call found in reply")
}

// HandleChatMessage 处理聊天消息，支持意图识别和工具调用
func (e *ToolCallExecutor) HandleChatMessage(message string, context []string) (*ChatMessageResult, error) {
	if e.intentAnalyzer != nil {
		shouldTrigger, goal, err := e.intentAnalyzer.ShouldTrigger(message, context)
		if err != nil {
			e.logger.Warn("Intent analysis error: %v", err)
		}

		if shouldTrigger {
			return &ChatMessageResult{
				Type:      "task_flow_trigger",
				Content:   goal,
				Intent:    IntentTriggerFlow,
				Confidence: e.intentAnalyzer.GetThreshold(),
			}, nil
		}
	}

	return &ChatMessageResult{
		Type:    "normal_message",
		Content: message,
	}, nil
}

// ChatMessageResult 聊天消息处理结果
type ChatMessageResult struct {
	Type       string  `json:"type"`
	Content    string  `json:"content"`
	Intent     string  `json:"intent,omitempty"`
	Confidence float64 `json:"confidence,omitempty"`
	ToolCalls  []domain.ToolCall `json:"tool_calls,omitempty"`
}

// IntentAnalysisConfig 意图分析配置
type IntentAnalysisConfig struct {
	Enabled              bool    `json:"enabled"`
	Threshold            float64 `json:"threshold"`
	RequireConfirmation  bool    `json:"require_confirmation"`
}