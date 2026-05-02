package domain

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

type ToolParameterSchema struct {
	Type       string                 `json:"type,omitempty"`
	Properties map[string]interface{} `json:"properties,omitempty"`
	Required   []string               `json:"required,omitempty"`
}

type ToolCallResult struct {
	ToolName  string      `json:"tool_name"`
	CallId    string      `json:"call_id"`
	Result    interface{} `json:"result"`
	Error     string      `json:"error,omitempty"`
	Success   bool        `json:"success"`
	Timestamp int64       `json:"timestamp"`
}

type ToolPolicy struct {
	Allow    []string `json:"allow,omitempty"`
	Deny     []string `json:"deny,omitempty"`
	AllowAll bool     `json:"allow_all,omitempty"`
	DenyAll  bool     `json:"deny_all,omitempty"`
}

type ToolExecutor interface {
	Execute(toolCall ToolCall) (ToolCallResult, error)
	ListTools() []ToolDefinition
	GetToolDefinition(name string) (*ToolDefinition, error)
}

type ToolProvider interface {
	GetProviderName() string
	SupportsToolCalls() bool
	FormatToolDefinitions(tools []ToolDefinition) interface{}
	ParseToolCall(response string) ([]ToolCall, error)
}

func ParseToolCallsFromResponse(response string) ([]ToolCall, error) {
	var parsed struct {
		Tool   string                 `json:"tool"`
		Params map[string]interface{} `json:"params"`
	}

	if err := json.Unmarshal([]byte(response), &parsed); err == nil && parsed.Tool != "" {
		return []ToolCall{
			{
				Name:       parsed.Tool,
				Parameters: parsed.Params,
				RetryCount: 1,
			},
		}, nil
	}

	var toolCallList struct {
		ToolCalls []ToolCall `json:"tool_calls"`
	}

	if err := json.Unmarshal([]byte(response), &toolCallList); err == nil && len(toolCallList.ToolCalls) > 0 {
		return toolCallList.ToolCalls, nil
	}

	return nil, fmt.Errorf("no valid tool call found")
}

func GenerateToolCallID() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("call_%d", rand.Int63())
}
