package application

import (
	"fmt"
	"time"
	"github.com/google/uuid"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

// SessionService 会话服务实现
type SessionService struct {
	repo   domain.SessionRepository
	logger *infrastructure.Logger
}

// NewSessionService 创建会话服务实例
func NewSessionService(repo domain.SessionRepository, logger *infrastructure.Logger) *SessionService {
	return &SessionService{
		repo:   repo,
		logger: logger,
	}
}

// CreateSession 创建会话
func (s *SessionService) CreateSession(session *domain.Session) error {
	s.logger.Info("Creating session for agent: %s", session.AgentID)
	
	// 生成会话ID和会话密钥
	if session.ID == "" {
		session.ID = uuid.New().String()
	}
	
	if session.SessionKey == "" {
		session.SessionKey = fmt.Sprintf("%s:%s:%s", session.AgentID, session.ChannelID, uuid.New().String())
	}
	
	session.Status = "active"
	session.StartedAt = time.Now().Unix()
	session.LastMessageAt = time.Now().Unix()
	session.CreatedAt = time.Now().Unix()
	session.UpdatedAt = time.Now().Unix()
	
	// 初始化默认配置和元数据
	if session.Config == nil {
		session.Config = make(map[string]interface{})
	}
	
	if session.Metadata == nil {
		session.Metadata = make(map[string]interface{})
	}
	
	return s.repo.Create(session)
}

// UpdateSession 更新会话
func (s *SessionService) UpdateSession(session *domain.Session) error {
	s.logger.Info("Updating session: %s", session.ID)
	session.UpdatedAt = time.Now().Unix()
	return s.repo.Update(session)
}

// DeleteSession 删除会话
func (s *SessionService) DeleteSession(id string) error {
	s.logger.Info("Deleting session: %s", id)
	return s.repo.Delete(id)
}

// GetSession 获取会话
func (s *SessionService) GetSession(id string) (*domain.Session, error) {
	s.logger.Info("Getting session: %s", id)
	return s.repo.Get(id)
}

// GetSessionByKey 根据会话密钥获取会话
func (s *SessionService) GetSessionByKey(sessionKey string) (*domain.Session, error) {
	s.logger.Info("Getting session by key: %s", sessionKey)
	return s.repo.GetBySessionKey(sessionKey)
}

// ListSessions 列出所有会话
func (s *SessionService) ListSessions() ([]*domain.Session, error) {
	s.logger.Info("Listing sessions")
	return s.repo.List()
}

// ListSessionsByAgentID 列出指定智能体的会话
func (s *SessionService) ListSessionsByAgentID(agentID string) ([]*domain.Session, error) {
	s.logger.Info("Listing sessions for agent: %s", agentID)
	return s.repo.ListByAgentID(agentID)
}

// ListSessionsByChannelID 列出指定渠道的会话
func (s *SessionService) ListSessionsByChannelID(channelID string) ([]*domain.Session, error) {
	s.logger.Info("Listing sessions for channel: %s", channelID)
	return s.repo.ListByChannelID(channelID)
}

// ListSessionsByUserID 列出指定用户的会话
func (s *SessionService) ListSessionsByUserID(userID string) ([]*domain.Session, error) {
	s.logger.Info("Listing sessions for user: %s", userID)
	return s.repo.ListByUserID(userID)
}

// CloseSession 关闭会话
func (s *SessionService) CloseSession(id string) error {
	s.logger.Info("Closing session: %s", id)
	session, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	
	session.Status = "closed"
	session.EndedAt = time.Now().Unix()
	session.UpdatedAt = time.Now().Unix()
	return s.repo.Update(session)
}

// ActivateSession 激活会话
func (s *SessionService) ActivateSession(id string) error {
	s.logger.Info("Activating session: %s", id)
	session, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	
	session.Status = "active"
	session.LastMessageAt = time.Now().Unix()
	session.UpdatedAt = time.Now().Unix()
	return s.repo.Update(session)
}

// InactivateSession 停用会话
func (s *SessionService) InactivateSession(id string) error {
	s.logger.Info("Inactivating session: %s", id)
	session, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	
	session.Status = "inactive"
	session.UpdatedAt = time.Now().Unix()
	return s.repo.Update(session)
}

// RecordMessage 记录消息
func (s *SessionService) RecordMessage(id string, message map[string]interface{}) error {
	s.logger.Info("Recording message for session: %s", id)
	session, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	
	role := message["role"].(string)
	content := message["content"].(string)
	msgTime := int64(0)
	if t, ok := message["time"].(int64); ok {
		msgTime = t
	}
	
	session.Messages = append(session.Messages, domain.SessionMessage{
		Role:    role,
		Content: content,
		Time:    msgTime,
	})
	session.MessageCount++
	session.LastMessageAt = time.Now().Unix()
	session.UpdatedAt = time.Now().Unix()
	return s.repo.Update(session)
}

// UpdateSessionTitle 更新会话标题
func (s *SessionService) UpdateSessionTitle(id string, title string) error {
	s.logger.Info("Updating session title: %s -> %s", id, title)
	session, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	session.Title = title
	session.UpdatedAt = time.Now().Unix()
	return s.repo.Update(session)
}

// IsTitleExists 检查标题是否已存在
func (s *SessionService) IsTitleExists(title string) (bool, error) {
	s.logger.Info("Checking if title exists: %s", title)
	sessions, err := s.repo.List()
	if err != nil {
		return false, err
	}
	for _, session := range sessions {
		if session.Title == title {
			return true, nil
		}
	}
	return false, nil
}

// GetUniqueTitle 获取唯一标题（如果重复则添加时间戳）
func (s *SessionService) GetUniqueTitle(title string) (string, error) {
	exists, err := s.IsTitleExists(title)
	if err != nil {
		return "", err
	}
	if !exists {
		return title, nil
	}
	
	timestamp := time.Now().Format("20060102 150405")
	return fmt.Sprintf("%s %s", title, timestamp), nil
}

// UpdateSessionConfig 更新会话配置
func (s *SessionService) UpdateSessionConfig(id string, config map[string]interface{}) error {
	s.logger.Info("Updating session config: %s", id)
	session, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	
	session.Config = config
	session.UpdatedAt = time.Now().Unix()
	return s.repo.Update(session)
}

// UpdateSessionMetadata 更新会话元数据
func (s *SessionService) UpdateSessionMetadata(id string, metadata map[string]interface{}) error {
	s.logger.Info("Updating session metadata: %s", id)
	session, err := s.repo.Get(id)
	if err != nil {
		return err
	}
	
	session.Metadata = metadata
	session.UpdatedAt = time.Now().Unix()
	return s.repo.Update(session)
}

// GetSessionCount 获取会话总数
func (s *SessionService) GetSessionCount() (int, error) {
	s.logger.Info("Getting session count")
	return s.repo.Count()
}

// CleanupInactiveSessions 清理 inactive 会话
func (s *SessionService) CleanupInactiveSessions(days int) error {
	s.logger.Info("Cleaning up inactive sessions older than %d days", days)
	return s.repo.CleanupInactive(days)
}

// GetSessionStats 获取会话统计信息
func (s *SessionService) GetSessionStats() (map[string]interface{}, error) {
	s.logger.Info("Getting session stats")
	
	// 获取总会话数
	total, err := s.repo.Count()
	if err != nil {
		return nil, err
	}
	
	// 获取所有会话
	sessions, err := s.repo.List()
	if err != nil {
		return nil, err
	}
	
	// 统计各状态的会话数
	statusCount := make(map[string]int)
	for _, session := range sessions {
		statusCount[session.Status]++
	}
	
	// 构建统计信息
	stats := map[string]interface{}{
		"total":       total,
		"status_count": statusCount,
		"timestamp":    time.Now().Unix(),
	}
	
	return stats, nil
}
