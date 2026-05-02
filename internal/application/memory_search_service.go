package application

import (
	"math"
	"sort"
	"strings"
	"time"

	"github.com/openclaw/mobot/internal/infrastructure"
)

type MemorySearchService struct {
	sessionService *SessionService
	logger         *infrastructure.Logger
	config         *infrastructure.Config
}

func NewMemorySearchService(sessionService *SessionService, logger *infrastructure.Logger, config *infrastructure.Config) *MemorySearchService {
	return &MemorySearchService{
		sessionService: sessionService,
		logger:         logger,
		config:         config,
	}
}

type SearchResult struct {
	SessionID   string
	MessageID   int
	Content     string
	Role        string
	Score       float64
	Time        int64
	SessionTitle string
	AgentID     string
}

type SearchConfig struct {
	Enabled          bool
	MaxResults       int
	MinScore         float64
	HybridEnabled    bool
	VectorWeight     float64
	TextWeight       float64
	TemporalDecay    bool
	HalfLifeDays     int
	IncludeClosed    bool
	AgentFilter      string
}

func (m *MemorySearchService) getSearchConfig() SearchConfig {
	return SearchConfig{
		Enabled:          m.config.GetBool("memory.search.enabled"),
		MaxResults:       m.config.GetInt("memory.search.max_results"),
		MinScore:         m.config.GetFloat64("memory.search.min_score"),
		HybridEnabled:    m.config.GetBool("memory.search.hybrid.enabled"),
		VectorWeight:     m.config.GetFloat64("memory.search.hybrid.vector_weight"),
		TextWeight:       m.config.GetFloat64("memory.search.hybrid.text_weight"),
		TemporalDecay:    m.config.GetBool("memory.search.hybrid.temporal_decay.enabled"),
		HalfLifeDays:     m.config.GetInt("memory.search.hybrid.temporal_decay.half_life_days"),
		IncludeClosed:    m.config.GetBool("memory.search.include_closed"),
	}
}

func (m *MemorySearchService) Search(query string, agentID string) ([]SearchResult, error) {
	m.logger.Info("Searching memory for query: %s", query)

	config := m.getSearchConfig()
	if !config.Enabled {
		return []SearchResult{}, nil
	}

	sessions, err := m.sessionService.ListSessions()
	if err != nil {
		return nil, err
	}

	var results []SearchResult

	for _, session := range sessions {
		if !config.IncludeClosed && session.Status == "closed" {
			continue
		}

		if agentID != "" && session.AgentID != agentID {
			continue
		}

		for idx, msg := range session.Messages {
			if msg.Role == "system" && (len(msg.Content) > 0 && msg.Content[:1] == "[") {
				continue
			}

			score := m.calculateScore(query, msg.Content, msg.Time, config)
			if score >= config.MinScore {
				results = append(results, SearchResult{
					SessionID:   session.ID,
					MessageID:   idx,
					Content:     msg.Content,
					Role:        msg.Role,
					Score:       score,
					Time:        msg.Time,
					SessionTitle: session.Title,
					AgentID:     session.AgentID,
				})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > config.MaxResults {
		results = results[:config.MaxResults]
	}

	return results, nil
}

func (m *MemorySearchService) calculateScore(query, content string, timestamp int64, config SearchConfig) float64 {
	textScore := m.calculateTextScore(query, content)
	decayScore := m.calculateTemporalDecay(timestamp, config)

	vectorScore := 0.0
	if config.HybridEnabled {
		vectorScore = m.calculateVectorScore(query, content)
	}

	var finalScore float64
	if config.HybridEnabled {
		sum := config.VectorWeight + config.TextWeight
		if sum > 0 {
			finalScore = (config.VectorWeight/sum)*vectorScore + (config.TextWeight/sum)*textScore
		} else {
			finalScore = (vectorScore + textScore) / 2
		}
	} else {
		finalScore = textScore
	}

	if config.TemporalDecay {
		finalScore *= decayScore
	}

	return finalScore
}

func (m *MemorySearchService) calculateTextScore(query, content string) float64 {
	if query == "" || content == "" {
		return 0.0
	}

	queryWords := strings.Fields(strings.ToLower(query))
	contentWords := strings.Fields(strings.ToLower(content))

	if len(queryWords) == 0 {
		return 0.0
	}

	matches := 0
	for _, qWord := range queryWords {
		for _, cWord := range contentWords {
			if strings.Contains(cWord, qWord) || strings.Contains(qWord, cWord) {
				matches++
				break
			}
		}
	}

	return float64(matches) / float64(len(queryWords))
}

func (m *MemorySearchService) calculateVectorScore(query, content string) float64 {
	queryWords := m.tokenize(query)
	contentWords := m.tokenize(content)

	if len(queryWords) == 0 || len(contentWords) == 0 {
		return 0.0
	}

	intersection := 0
	querySet := make(map[string]bool)
	for _, word := range queryWords {
		querySet[word] = true
	}

	for _, word := range contentWords {
		if querySet[word] {
			intersection++
		}
	}

	return float64(intersection) / float64(len(queryWords))
}

func (m *MemorySearchService) calculateTemporalDecay(timestamp int64, config SearchConfig) float64 {
	if !config.TemporalDecay || config.HalfLifeDays <= 0 {
		return 1.0
	}

	now := time.Now().Unix()
	ageSeconds := now - timestamp

	halfLifeSeconds := float64(config.HalfLifeDays) * 24 * 60 * 60
	decay := math.Exp(-math.Log(2) * float64(ageSeconds) / halfLifeSeconds)

	return decay
}

func (m *MemorySearchService) tokenize(text string) []string {
	words := strings.Fields(strings.ToLower(text))
	result := []string{}
	for _, word := range words {
		if len(word) > 2 {
			result = append(result, word)
		}
	}
	return result
}

func (m *MemorySearchService) SearchByAgent(query string, agentID string) ([]SearchResult, error) {
	return m.Search(query, agentID)
}

func (m *MemorySearchService) SearchBySession(sessionID string, query string) ([]SearchResult, error) {
	m.logger.Info("Searching memory in session %s for query: %s", sessionID, query)

	session, err := m.sessionService.GetSession(sessionID)
	if err != nil {
		return nil, err
	}

	config := m.getSearchConfig()
	var results []SearchResult

	for idx, msg := range session.Messages {
		if msg.Role == "system" && (len(msg.Content) > 0 && msg.Content[:1] == "[") {
			continue
		}

		score := m.calculateScore(query, msg.Content, msg.Time, config)
		if score >= config.MinScore {
			results = append(results, SearchResult{
				SessionID:   session.ID,
				MessageID:   idx,
				Content:     msg.Content,
				Role:        msg.Role,
				Score:       score,
				Time:        msg.Time,
				SessionTitle: session.Title,
				AgentID:     session.AgentID,
			})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > config.MaxResults {
		results = results[:config.MaxResults]
	}

	return results, nil
}

func (m *MemorySearchService) GetRecentMemories(hours int) ([]SearchResult, error) {
	m.logger.Info("Getting memories from last %d hours", hours)

	sessions, err := m.sessionService.ListSessions()
	if err != nil {
		return nil, err
	}

	cutoff := time.Now().Unix() - int64(hours)*60*60
	var results []SearchResult

	for _, session := range sessions {
		if session.Status == "closed" {
			continue
		}

		for idx, msg := range session.Messages {
			if msg.Time >= cutoff {
				results = append(results, SearchResult{
					SessionID:   session.ID,
					MessageID:   idx,
					Content:     msg.Content,
					Role:        msg.Role,
					Score:       1.0,
					Time:        msg.Time,
					SessionTitle: session.Title,
					AgentID:     session.AgentID,
				})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Time > results[j].Time
	})

	return results, nil
}

func (m *MemorySearchService) GetMemoryStats() (map[string]interface{}, error) {
	m.logger.Info("Getting memory stats")

	sessions, err := m.sessionService.ListSessions()
	if err != nil {
		return nil, err
	}

	totalMessages := 0
	totalSessions := len(sessions)
	activeSessions := 0
	closedSessions := 0

	for _, session := range sessions {
		totalMessages += len(session.Messages)
		if session.Status == "active" {
			activeSessions++
		} else if session.Status == "closed" {
			closedSessions++
		}
	}

	return map[string]interface{}{
		"total_sessions":   totalSessions,
		"active_sessions":  activeSessions,
		"closed_sessions":  closedSessions,
		"total_messages":   totalMessages,
		"average_messages": float64(totalMessages) / float64(totalSessions),
		"timestamp":        time.Now().Unix(),
	}, nil
}
