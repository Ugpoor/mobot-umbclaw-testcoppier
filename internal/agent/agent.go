package agent

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
	"github.com/openclaw/mobot/internal/tools"
	"github.com/sashabaranov/go-openai"
)

type AgentStatus string

const (
	StatusCreated  AgentStatus = "created"
	StatusRunning  AgentStatus = "running"
	StatusToolCall AgentStatus = "tool_call"
	StatusComplete AgentStatus = "complete"
	StatusError    AgentStatus = "error"
	StatusAborted  AgentStatus = "aborted"
)

type AgentResponse struct {
	Content    string          `json:"content"`
	Status     AgentStatus     `json:"status"`
	ToolCalls []ToolCallResult `json:"tool_calls,omitempty"`
	Error      string          `json:"error,omitempty"`
	Thinking   string          `json:"thinking,omitempty"`
}

type ToolCallResult struct {
	ToolName   string      `json:"tool_name"`
	Arguments  string      `json:"arguments,omitempty"`
	Result     interface{} `json:"result"`
	Error      string      `json:"error,omitempty"`
	ExecutedAt time.Time   `json:"executed_at"`
}

type AgentSession interface {
	ID() string
	AgentID() string
	Status() AgentStatus
	Execute(input string) (*AgentResponse, error)
	AddTool(tool domain.ToolDefinition) error
	RemoveTool(name string) error
	ListTools() []domain.ToolDefinition
	Close() error
}

type CodingAgent struct {
	sessionID    string
	agentID      string
	llmService   infrastructure.LLMService
	toolManager  *tools.ToolManager
	maxToolCalls int
	status       AgentStatus
	messages     []openai.ChatCompletionMessage
	createdAt    time.Time
	updatedAt    time.Time
}

func NewCodingAgent(sessionID, agentID string, llm infrastructure.LLMService) *CodingAgent {
	providerName := "openai"
	if llm != nil {
		providerName = string(llm.GetConfig().Provider)
	}

	toolProvider := tools.NewToolProvider(providerName)
	toolManager := tools.NewToolManager(toolProvider)

	return &CodingAgent{
		sessionID:    sessionID,
		agentID:      agentID,
		llmService:   llm,
		toolManager:  toolManager,
		maxToolCalls: 5,
		status:       StatusCreated,
		messages:     []openai.ChatCompletionMessage{},
		createdAt:    time.Now(),
		updatedAt:    time.Now(),
	}
}

func (a *CodingAgent) ID() string {
	return a.sessionID
}

func (a *CodingAgent) AgentID() string {
	return a.agentID
}

func (a *CodingAgent) Status() AgentStatus {
	return a.status
}

func (a *CodingAgent) GetToolManager() *tools.ToolManager {
	return a.toolManager
}

func (a *CodingAgent) AddTool(tool domain.ToolDefinition) error {
	a.toolManager.RegisterExecutor(tool.Name, &SimpleToolExecutor{tool: tool})
	return nil
}

func (a *CodingAgent) RemoveTool(name string) error {
	return fmt.Errorf("not implemented")
}

func (a *CodingAgent) ListTools() []domain.ToolDefinition {
	return a.toolManager.ListAllTools()
}

func (a *CodingAgent) Close() error {
	a.status = StatusAborted
	a.updatedAt = time.Now()
	return nil
}

func (a *CodingAgent) Execute(input string) (*AgentResponse, error) {
	if a.status == StatusAborted {
		return nil, fmt.Errorf("session has been aborted")
	}

	a.status = StatusRunning
	a.updatedAt = time.Now()

	systemMsg := a.buildSystemMessage()
	
	if len(a.messages) == 0 {
		a.messages = append(a.messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: systemMsg,
		})
	}

	a.messages = append(a.messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: input,
	})

	toolCallCount := 0
	var toolResults []ToolCallResult

	for {
		if a.llmService == nil {
			return &AgentResponse{
				Content: "LLM服务不可用",
				Status:  StatusError,
				Error:   "LLM service not available",
			}, nil
		}

		tools := a.buildToolDefinitions()

		var reply string
		var toolCallMessages []openai.ChatCompletionMessage
		var err error

		if len(tools) > 0 {
			openaiService, ok := a.llmService.(*infrastructure.OpenAILLMService)
			if ok {
				reply, toolCallMessages, err = openaiService.CreateChatCompletionWithTools(
					a.messages, "", 0, tools,
				)
			} else {
				reply, err = a.llmService.CreateChatCompletion(a.messages, "", 0)
			}
		} else {
			reply, err = a.llmService.CreateChatCompletion(a.messages, "", 0)
		}

		if err != nil {
			return &AgentResponse{
				Content: "",
				Status:  StatusError,
				Error:   fmt.Sprintf("LLM error: %v", err),
			}, nil
		}

		if len(toolCallMessages) > 0 && (toolCallMessages[0].FunctionCall != nil || (toolCallMessages[0].ToolCalls != nil && len(toolCallMessages[0].ToolCalls) > 0)) {
			if toolCallCount >= a.maxToolCalls {
				return &AgentResponse{
					Content:   "工具调用次数已达上限，请简化问题或稍后再试。",
					Status:    StatusComplete,
					ToolCalls: toolResults,
				}, nil
			}

			a.status = StatusToolCall
			
			// 处理新版本的 ToolCalls 和旧版本的 FunctionCall
			var fnCall *openai.FunctionCall
			if toolCallMessages[0].ToolCalls != nil && len(toolCallMessages[0].ToolCalls) > 0 {
				// 新版本使用 ToolCalls
				tc := toolCallMessages[0].ToolCalls[0]
				fnCall = &openai.FunctionCall{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				}
			} else {
				// 旧版本使用 FunctionCall
				fnCall = toolCallMessages[0].FunctionCall
			}

			result, err := a.executeTool(fnCall)
			if err != nil {
				return &AgentResponse{
					Content: "",
					Status:  StatusError,
					Error:   fmt.Sprintf("Tool execution error: %v", err),
				}, nil
			}

			toolResults = append(toolResults, ToolCallResult{
				ToolName:   fnCall.Name,
				Arguments:  fnCall.Arguments,
				Result:    result,
				ExecutedAt: time.Now(),
			})

			// 使用 ToolCall 格式添加消息
			if toolCallMessages[0].ToolCalls != nil && len(toolCallMessages[0].ToolCalls) > 0 {
				a.messages = append(a.messages, openai.ChatCompletionMessage{
					Role:      openai.ChatMessageRoleAssistant,
					Content:   "",
					ToolCalls: toolCallMessages[0].ToolCalls,
				})
				
				// 添加 tool 响应消息，需要包含 tool_call_id
				toolCallID := toolCallMessages[0].ToolCalls[0].ID
				a.messages = append(a.messages, openai.ChatCompletionMessage{
					Role:       openai.ChatMessageRoleTool,
					Content:    result,
					ToolCallID: toolCallID,
					Name:       fnCall.Name,
				})
			} else {
				a.messages = append(a.messages, openai.ChatCompletionMessage{
					Role:         openai.ChatMessageRoleAssistant,
					Content:      "",
					FunctionCall: fnCall,
				})
				
				a.messages = append(a.messages, openai.ChatCompletionMessage{
					Role:    openai.ChatMessageRoleTool,
					Content: result,
					Name:    fnCall.Name,
				})
			}

			toolCallCount++
			continue
		}

		a.status = StatusComplete
		a.updatedAt = time.Now()

		return &AgentResponse{
			Content:   reply,
			Status:    StatusComplete,
			ToolCalls: toolResults,
		}, nil
	}
}

func (a *CodingAgent) buildToolDefinitions() []openai.FunctionDefinition {
	var functionDefinitions []openai.FunctionDefinition

	allTools := a.toolManager.ListAllTools()
	for _, tool := range allTools {
		params := make(map[string]interface{})
		if tool.Parameters.Properties != nil {
			for name, props := range tool.Parameters.Properties {
				params[name] = props
			}
		}

		fnDef := openai.FunctionDefinition{
			Name:        tool.Name,
			Description: tool.Description,
			Parameters: map[string]interface{}{
				"type":       "object",
				"properties": params,
				"required":   tool.Required,
			},
		}

		functionDefinitions = append(functionDefinitions, fnDef)
	}

	return functionDefinitions
}

func (a *CodingAgent) buildSystemMessage() string {
	return `你是魔博(mobot)，一个智能助手。

你的任务是：
1. 分析用户的问题，判断是否需要调用工具
2. 如果需要调用工具，使用提供的函数来获取信息
3. 如果不需要调用工具，直接回答用户问题

何时调用工具：
- 当用户询问实时信息（如天气、新闻）时，使用weather工具
- 当用户需要执行代码或命令时，使用exec/python/bash工具
- 当用户需要搜索技能时，使用clawhub_search工具
- 当用户想查看可用技能时，使用clawhub_list工具
`
}

func (a *CodingAgent) executeTool(fnCall *openai.FunctionCall) (string, error) {
	var params map[string]interface{}
	if err := json.Unmarshal([]byte(fnCall.Arguments), &params); err != nil {
		return fmt.Sprintf("无法解析工具调用参数: %v", err), nil
	}

	toolCall := domain.ToolCall{
		Name:       fnCall.Name,
		Parameters: params,
		CallId:     domain.GenerateToolCallID(),
	}

	result, err := a.toolManager.ExecuteTool(a.agentID, toolCall)
	if err != nil {
		return "工具执行失败，请稍后再试", nil
	}

	if result.Error != "" {
		if result.Result != nil && result.Result != "" {
			return fmt.Sprintf("%v\n提示: %s", result.Result, result.Error), nil
		}
		return fmt.Sprintf("%s", result.Error), nil
	}

	return fmt.Sprintf("%v", result.Result), nil
}

type SimpleToolExecutor struct {
	tool domain.ToolDefinition
}

func (e *SimpleToolExecutor) Execute(toolCall domain.ToolCall) (domain.ToolCallResult, error) {
	return domain.ToolCallResult{
		ToolName:  toolCall.Name,
		CallId:    toolCall.CallId,
		Result:    fmt.Sprintf("Tool %s executed with params: %v", toolCall.Name, toolCall.Parameters),
		Success:   true,
		Timestamp: time.Now().Unix(),
	}, nil
}

func (e *SimpleToolExecutor) ListTools() []domain.ToolDefinition {
	return []domain.ToolDefinition{e.tool}
}

func (e *SimpleToolExecutor) GetToolDefinition(name string) (*domain.ToolDefinition, error) {
	if e.tool.Name == name {
		return &e.tool, nil
	}
	return nil, fmt.Errorf("tool not found: %s", name)
}
