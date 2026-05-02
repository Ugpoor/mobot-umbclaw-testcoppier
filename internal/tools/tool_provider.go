package tools

import (
	"github.com/openclaw/mobot/internal/domain"
)

type OpenAIProvider struct{}

func (p *OpenAIProvider) GetProviderName() string {
	return "openai"
}

func (p *OpenAIProvider) SupportsToolCalls() bool {
	return true
}

func (p *OpenAIProvider) FormatToolDefinitions(tools []domain.ToolDefinition) interface{} {
	var formattedTools []map[string]interface{}
	for _, tool := range tools {
		formatted := map[string]interface{}{
			"type": "function",
			"function": map[string]interface{}{
				"name":        tool.Name,
				"description": tool.Description,
				"parameters": map[string]interface{}{
					"type":       "object",
					"properties": tool.Parameters.Properties,
					"required":   tool.Required,
				},
			},
		}
		formattedTools = append(formattedTools, formatted)
	}
	return formattedTools
}

func (p *OpenAIProvider) ParseToolCall(response string) ([]domain.ToolCall, error) {
	return domain.ParseToolCallsFromResponse(response)
}

type AnthropicProvider struct{}

func (p *AnthropicProvider) GetProviderName() string {
	return "anthropic"
}

func (p *AnthropicProvider) SupportsToolCalls() bool {
	return true
}

func (p *AnthropicProvider) FormatToolDefinitions(tools []domain.ToolDefinition) interface{} {
	var formattedTools []map[string]interface{}
	for _, tool := range tools {
		formatted := map[string]interface{}{
			"name":        tool.Name,
			"description": tool.Description,
			"input_schema": map[string]interface{}{
				"type":       "object",
				"properties": tool.Parameters.Properties,
				"required":   tool.Required,
			},
		}
		formattedTools = append(formattedTools, formatted)
	}
	return formattedTools
}

func (p *AnthropicProvider) ParseToolCall(response string) ([]domain.ToolCall, error) {
	return domain.ParseToolCallsFromResponse(response)
}

type GoogleProvider struct{}

func (p *GoogleProvider) GetProviderName() string {
	return "google"
}

func (p *GoogleProvider) SupportsToolCalls() bool {
	return true
}

func (p *GoogleProvider) FormatToolDefinitions(tools []domain.ToolDefinition) interface{} {
	var formattedTools []map[string]interface{}
	for _, tool := range tools {
		parameters := make(map[string]interface{})
		for k, v := range tool.Parameters.Properties {
			paramMap, ok := v.(map[string]interface{})
			if ok {
				cleaned := cleanSchemaForGemini(paramMap)
				parameters[k] = cleaned
			} else {
				parameters[k] = v
			}
		}

		formatted := map[string]interface{}{
			"function_declarations": []interface{}{
				map[string]interface{}{
					"name":        tool.Name,
					"description": tool.Description,
					"parameters": map[string]interface{}{
						"type":       "object",
						"properties": parameters,
						"required":   tool.Required,
					},
				},
			},
		}
		formattedTools = append(formattedTools, formatted)
	}
	return formattedTools
}

func (p *GoogleProvider) ParseToolCall(response string) ([]domain.ToolCall, error) {
	return domain.ParseToolCallsFromResponse(response)
}

type OllamaProvider struct{}

func (p *OllamaProvider) GetProviderName() string {
	return "ollama"
}

func (p *OllamaProvider) SupportsToolCalls() bool {
	return true
}

func (p *OllamaProvider) FormatToolDefinitions(tools []domain.ToolDefinition) interface{} {
	var formattedTools []map[string]interface{}
	for _, tool := range tools {
		formatted := map[string]interface{}{
			"type": "function",
			"function": map[string]interface{}{
				"name":        tool.Name,
				"description": tool.Description,
				"parameters": map[string]interface{}{
					"type":       "object",
					"properties": tool.Parameters.Properties,
					"required":   tool.Required,
				},
			},
		}
		formattedTools = append(formattedTools, formatted)
	}
	return formattedTools
}

func (p *OllamaProvider) ParseToolCall(response string) ([]domain.ToolCall, error) {
	return domain.ParseToolCallsFromResponse(response)
}

type DefaultProvider struct{}

func (p *DefaultProvider) GetProviderName() string {
	return "default"
}

func (p *DefaultProvider) SupportsToolCalls() bool {
	return false
}

func (p *DefaultProvider) FormatToolDefinitions(tools []domain.ToolDefinition) interface{} {
	return tools
}

func (p *DefaultProvider) ParseToolCall(response string) ([]domain.ToolCall, error) {
	return domain.ParseToolCallsFromResponse(response)
}

func NewToolProvider(providerName string) domain.ToolProvider {
	switch providerName {
	case "openai", "openai-codex", "azure-openai":
		return &OpenAIProvider{}
	case "anthropic", "claude":
		return &AnthropicProvider{}
	case "google", "gemini":
		return &GoogleProvider{}
	case "ollama":
		return &OllamaProvider{}
	default:
		return &DefaultProvider{}
	}
}

func cleanSchemaForGemini(schema map[string]interface{}) map[string]interface{} {
	unsupported := []string{"minLength", "maxLength", "minItems", "maxItems", "exclusiveMinimum", "exclusiveMaximum"}
	cleaned := make(map[string]interface{})
	for k, v := range schema {
		skip := false
		for _, unsupportedKey := range unsupported {
			if k == unsupportedKey {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		if nested, ok := v.(map[string]interface{}); ok {
			cleaned[k] = cleanSchemaForGemini(nested)
		} else if arr, ok := v.([]interface{}); ok {
			var cleanedArr []interface{}
			for _, item := range arr {
				if nested, ok := item.(map[string]interface{}); ok {
					cleanedArr = append(cleanedArr, cleanSchemaForGemini(nested))
				} else {
					cleanedArr = append(cleanedArr, item)
				}
			}
			cleaned[k] = cleanedArr
		} else {
			cleaned[k] = v
		}
	}
	return cleaned
}

func SupportsModelTools(providerName string) bool {
	provider := NewToolProvider(providerName)
	return provider.SupportsToolCalls()
}

func FormatToolsForProvider(tools []domain.ToolDefinition, providerName string) interface{} {
	provider := NewToolProvider(providerName)
	return provider.FormatToolDefinitions(tools)
}

func ParseToolCallFromResponse(response string, providerName string) ([]domain.ToolCall, error) {
	provider := NewToolProvider(providerName)
	return provider.ParseToolCall(response)
}
