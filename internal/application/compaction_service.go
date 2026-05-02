package application

import (
	"fmt"
	"strings"
	"time"

	"github.com/sashabaranov/go-openai"

	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

type CompactionService struct {
	sessionService *SessionService
	llmService     infrastructure.LLMService
	logger         *infrastructure.Logger
	config         *infrastructure.Config
}

func NewCompactionService(sessionService *SessionService, llmService infrastructure.LLMService, logger *infrastructure.Logger, config *infrastructure.Config) *CompactionService {
	return &CompactionService{
		sessionService: sessionService,
		llmService:     llmService,
		logger:         logger,
		config:         config,
	}
}

type CompactionResult struct {
	Success           bool
	SessionID         string
	OriginalMessages  int
	CompressedMessages int
	Summary           string
	Reason           string
}

type CompactionConfig struct {
	Enabled              bool
	MaxMessages         int
	MinMessages         int
	CompressionRatio    float64
	SummaryPrompt       string
	IncludeToolResults  bool
}

func (c *CompactionService) getCompactionConfig() CompactionConfig {
	return CompactionConfig{
		Enabled:             c.config.GetBool("memory.compaction.enabled"),
		MaxMessages:         c.config.GetInt("memory.compaction.max_messages"),
		MinMessages:         c.config.GetInt("memory.compaction.min_messages"),
		CompressionRatio:    c.config.GetFloat64("memory.compaction.compression_ratio"),
		SummaryPrompt:       c.config.GetString("memory.compaction.summary_prompt"),
		IncludeToolResults:  c.config.GetBool("memory.compaction.include_tool_results"),
	}
}

func (c *CompactionService) CompactSession(sessionID string) (CompactionResult, error) {
	c.logger.Info("Starting compaction for session: %s", sessionID)

	config := c.getCompactionConfig()
	if !config.Enabled {
		return CompactionResult{
			Success: false,
			SessionID: sessionID,
			Reason: "compaction is disabled",
		}, nil
	}

	session, err := c.sessionService.GetSession(sessionID)
	if err != nil {
		return CompactionResult{}, err
	}

	originalCount := len(session.Messages)
	if originalCount < config.MinMessages {
		return CompactionResult{
			Success:           false,
			SessionID:         sessionID,
			OriginalMessages:  originalCount,
			CompressedMessages: originalCount,
			Reason:           fmt.Sprintf("only %d messages, below minimum %d", originalCount, config.MinMessages),
		}, nil
	}

	if originalCount <= config.MaxMessages {
		return CompactionResult{
			Success:           false,
			SessionID:         sessionID,
			OriginalMessages:  originalCount,
			CompressedMessages: originalCount,
			Reason:           fmt.Sprintf("only %d messages, below max %d for compaction", originalCount, config.MaxMessages),
		}, nil
	}

	messagesToCompact := session.Messages[:int(float64(originalCount)*config.CompressionRatio)]
	messagesToKeep := session.Messages[int(float64(originalCount)*config.CompressionRatio):]

	messagesText := ""
	for _, msg := range messagesToCompact {
		messagesText += fmt.Sprintf("%s: %s\n", msg.Role, msg.Content)
	}

	prompt := config.SummaryPrompt
	if prompt == "" {
		prompt = `请总结以下对话历史，保持关键信息和上下文：

%s

总结：`
	}

	fullPrompt := fmt.Sprintf(prompt, messagesText)

	if c.llmService == nil {
		return CompactionResult{
			Success:           false,
			SessionID:         sessionID,
			OriginalMessages:  originalCount,
			CompressedMessages: originalCount,
			Reason:           "LLM service not available",
		}, nil
	}

	messages := []openai.ChatCompletionMessage{
		{
			Role:    "user",
			Content: fullPrompt,
		},
	}

	summary, err := c.llmService.CreateChatCompletion(messages, c.llmService.GetConfig().Model, 500)
	if err != nil {
		c.logger.Error("Failed to generate summary: %v", err)
		return CompactionResult{
			Success:           false,
			SessionID:         sessionID,
			OriginalMessages:  originalCount,
			CompressedMessages: originalCount,
			Reason:           fmt.Sprintf("failed to generate summary: %v", err),
		}, nil
	}

	summary = strings.TrimSpace(summary)

	compactionMessage := domain.SessionMessage{
		Role:    "system",
		Content: fmt.Sprintf("[COMPACTION SUMMARY]\n%s\n[END OF COMPACTION SUMMARY]", summary),
		Time:    time.Now().Unix(),
	}

	newMessages := []domain.SessionMessage{compactionMessage}
	newMessages = append(newMessages, messagesToKeep...)

	session.Messages = newMessages
	session.MessageCount = len(newMessages)
	session.UpdatedAt = time.Now().Unix()

	err = c.sessionService.UpdateSession(session)
	if err != nil {
		return CompactionResult{}, err
	}

	c.logger.Info("Compaction completed for session %s: %d -> %d messages", sessionID, originalCount, len(newMessages))

	return CompactionResult{
		Success:           true,
		SessionID:         sessionID,
		OriginalMessages:  originalCount,
		CompressedMessages: len(newMessages),
		Summary:           summary,
	}, nil
}

func (c *CompactionService) CompactAllSessions() ([]CompactionResult, error) {
	c.logger.Info("Starting compaction for all sessions")

	sessions, err := c.sessionService.ListSessions()
	if err != nil {
		return nil, err
	}

	results := []CompactionResult{}
	for _, session := range sessions {
		if session.Status == "active" {
			result, err := c.CompactSession(session.ID)
			if err != nil {
				c.logger.Error("Failed to compact session %s: %v", session.ID, err)
				continue
			}
			results = append(results, result)
		}
	}

	return results, nil
}

func (c *CompactionService) ShouldCompact(sessionID string) (bool, error) {
	session, err := c.sessionService.GetSession(sessionID)
	if err != nil {
		return false, err
	}

	config := c.getCompactionConfig()
	return len(session.Messages) >= config.MaxMessages, nil
}
