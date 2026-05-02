package infrastructure

import (
	"context"
	"fmt"
	"time"

	"github.com/sashabaranov/go-openai"
)

// LLMProvider LLM提供商类型
type LLMProvider string

const (
	LLMProviderOpenAI   LLMProvider = "openai"
	LLMProviderAnthropic LLMProvider = "anthropic"
	LLMProviderGoogle   LLMProvider = "google"
	LLMProviderAzure    LLMProvider = "azure"
	LLMProviderCustom   LLMProvider = "custom"
)

// LLMConfig LLM配置
type LLMConfig struct {
	Provider      LLMProvider
	Model         string
	ModelAlias    string
	APIKey        string
	BaseURL       string
	Protocol      string
	ContextWindow int
	MaxTokens     int
}

// GetModelAlias 获取模型别名，默认格式为 "<provider>/<model>"
func (c LLMConfig) GetModelAlias() string {
	if c.ModelAlias != "" {
		return c.ModelAlias
	}
	return fmt.Sprintf("%s/%s", c.Provider, c.Model)
}

// LLMModelDefinition 模型定义（用于多模型配置）
type LLMModelDefinition struct {
	Provider      string `yaml:"provider"`
	Model         string `yaml:"model"`
	ModelAlias    string `yaml:"modelAlias,omitempty"`
	APIKey        string `yaml:"apiKey,omitempty"`
	BaseURL       string `yaml:"baseUrl,omitempty"`
	ContextWindow int    `yaml:"contextWindow,omitempty"`
	MaxTokens     int    `yaml:"maxTokens,omitempty"`
}

// LLMModelsConfig 多模型配置
type LLMModelsConfig struct {
	Default string                  `yaml:"default"`
	Models  map[string]LLMModelDefinition `yaml:"models"`
}

// LLMService LLM服务接口
type LLMService interface {
	GetClient() interface{}
	GetConfig() LLMConfig
	CreateChatCompletion(messages []openai.ChatCompletionMessage, model string, maxTokens int) (string, error)
}

// OpenAILLMService OpenAI LLM服务实现
type OpenAILLMService struct {
	client *openai.Client
	config LLMConfig
}

// NewLLMService 创建LLM服务实例
func NewLLMService(config *Config) LLMService {
	llmConfig := loadLLMConfig(config)
	
	switch llmConfig.Provider {
	case LLMProviderOpenAI, LLMProviderCustom:
		return NewOpenAILLMService(llmConfig)
	default:
		return NewOpenAILLMService(llmConfig)
	}
}

// loadLLMConfig 加载LLM配置
func loadLLMConfig(config *Config) LLMConfig {
	return LLMConfig{
		Provider:      LLMProvider(config.GetString("llm.provider")),
		Model:         config.GetString("llm.model"),
		ModelAlias:    config.GetString("llm.modelAlias"),
		APIKey:        config.GetString("llm.apiKey"),
		BaseURL:       config.GetString("llm.baseUrl"),
		Protocol:      config.GetString("llm.protocol"),
		ContextWindow: config.GetInt("llm.contextWindow"),
		MaxTokens:     config.GetInt("llm.maxTokens"),
	}
}

// LoadLLMModelsConfig 加载多模型配置
func LoadLLMModelsConfig(config *Config) LLMModelsConfig {
	defaultModel := config.GetString("llm.models.default")
	if defaultModel == "" {
		defaultModel = "default"
	}
	
	return LLMModelsConfig{
		Default: defaultModel,
		Models:  loadModelDefinitions(config),
	}
}

func loadModelDefinitions(config *Config) map[string]LLMModelDefinition {
	models := make(map[string]LLMModelDefinition)
	
	// 使用预定义的模型键列表（从配置文件中读取）
	// 这是一个简化的实现，实际生产环境可以使用更复杂的配置解析
	modelKeys := []string{"gpt4o", "gpt4", "claude", "gemini", "local"}
	
	for _, key := range modelKeys {
		prefix := "llm.models.definitions." + key
		
		// 检查该模型是否在配置中定义
		if !config.IsSet(prefix + ".provider") {
			continue
		}
		
		modelDef := LLMModelDefinition{
			Provider:      config.GetString(prefix + ".provider"),
			Model:         config.GetString(prefix + ".model"),
			ModelAlias:    config.GetString(prefix + ".modelAlias"),
			APIKey:        config.GetString(prefix + ".apiKey"),
			BaseURL:       config.GetString(prefix + ".baseUrl"),
			ContextWindow: config.GetInt(prefix + ".contextWindow"),
			MaxTokens:     config.GetInt(prefix + ".maxTokens"),
		}
		
		// 如果没有设置别名，使用默认格式
		if modelDef.ModelAlias == "" {
			modelDef.ModelAlias = fmt.Sprintf("%s/%s", modelDef.Provider, modelDef.Model)
		}
		
		models[key] = modelDef
	}
	
	return models
}

// GetModelConfig 根据别名获取模型配置
func GetModelConfig(modelsConfig LLMModelsConfig, modelAlias string) (*LLMConfig, error) {
	for key, modelDef := range modelsConfig.Models {
		if modelDef.ModelAlias == modelAlias || key == modelAlias {
			return &LLMConfig{
				Provider:      LLMProvider(modelDef.Provider),
				Model:         modelDef.Model,
				ModelAlias:    modelDef.ModelAlias,
				APIKey:        modelDef.APIKey,
				BaseURL:       modelDef.BaseURL,
				ContextWindow: modelDef.ContextWindow,
				MaxTokens:     modelDef.MaxTokens,
			}, nil
		}
	}
	
	return nil, fmt.Errorf("model not found: %s", modelAlias)
}

// ListModelAliases 获取所有模型别名列表
func ListModelAliases(modelsConfig LLMModelsConfig) []string {
	aliases := make([]string, 0, len(modelsConfig.Models))
	for _, modelDef := range modelsConfig.Models {
		aliases = append(aliases, modelDef.ModelAlias)
	}
	return aliases
}

// NewOpenAILLMService 创建OpenAI LLM服务
func NewOpenAILLMService(config LLMConfig) *OpenAILLMService {
	clientConfig := openai.DefaultConfig(config.APIKey)
	
	if config.BaseURL != "" {
		clientConfig.BaseURL = config.BaseURL
	}
	
	client := openai.NewClientWithConfig(clientConfig)
	
	return &OpenAILLMService{
		client: client,
		config: config,
	}
}

// GetClient 获取底层客户端
func (s *OpenAILLMService) GetClient() interface{} {
	return s.client
}

// GetConfig 获取配置
func (s *OpenAILLMService) GetConfig() LLMConfig {
	return s.config
}

// CreateChatCompletion 创建聊天补全
func (s *OpenAILLMService) CreateChatCompletion(messages []openai.ChatCompletionMessage, model string, maxTokens int) (string, error) {
	if model == "" {
		model = s.config.Model
	}
	if maxTokens == 0 {
		maxTokens = s.config.MaxTokens
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := s.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:       model,
			Messages:    messages,
			MaxTokens:   maxTokens,
			Temperature: 0.7,
		},
	)

	if err != nil {
		return "", fmt.Errorf("LLM API error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from LLM")
	}

	return resp.Choices[0].Message.Content, nil
}

// CreateChatCompletionWithTools 创建带工具调用的聊天补全
func (s *OpenAILLMService) CreateChatCompletionWithTools(messages []openai.ChatCompletionMessage, model string, maxTokens int, tools []openai.FunctionDefinition) (string, []openai.ChatCompletionMessage, error) {
	if model == "" {
		model = s.config.Model
	}
	if maxTokens == 0 {
		maxTokens = s.config.MaxTokens
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp, err := s.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:       model,
			Messages:    messages,
			MaxTokens:   maxTokens,
			Temperature: 0.7,
			Tools:       convertToTools(tools),
			ToolChoice:  "auto",
		},
	)

	if err != nil {
		return "", nil, fmt.Errorf("LLM API error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", nil, fmt.Errorf("no response from LLM")
	}

	choice := resp.Choices[0]

	// 检查是否有工具调用 (新版本使用 ToolCalls)
	if choice.Message.ToolCalls != nil && len(choice.Message.ToolCalls) > 0 {
		return "", []openai.ChatCompletionMessage{choice.Message}, nil
	}

	// 兼容旧版本的 FunctionCall
	if choice.Message.FunctionCall != nil {
		return "", []openai.ChatCompletionMessage{choice.Message}, nil
	}

	return choice.Message.Content, nil, nil
}

// convertToTools 将 FunctionDefinition 转换为 Tool
func convertToTools(functions []openai.FunctionDefinition) []openai.Tool {
	tools := make([]openai.Tool, 0, len(functions))
	for _, fn := range functions {
		tools = append(tools, openai.Tool{
			Type: "function",
			Function: &openai.FunctionDefinition{
				Name:        fn.Name,
				Description: fn.Description,
				Parameters:  fn.Parameters,
			},
		})
	}
	return tools
}