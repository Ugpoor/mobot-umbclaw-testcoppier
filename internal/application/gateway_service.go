package application

import (
	"net/url"
	"strconv"
	"time"

	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/gateway"
	"github.com/openclaw/mobot/internal/infrastructure"
	"github.com/openclaw/mobot/internal/plugins"
	"github.com/openclaw/mobot/internal/skills"
)

type GatewayService struct {
	repo           domain.GatewayRepository
	logger         *infrastructure.Logger
	skillManager   *skills.Manager
	pluginManager  *plugins.Manager
	agentService   *AgentService
	sessionService *SessionService
	channelService *ChannelService
	wsServer       *gateway.GatewayServer
}

func NewGatewayService(repo domain.GatewayRepository, logger *infrastructure.Logger, skillManager *skills.Manager, pluginManager *plugins.Manager) *GatewayService {
	return &GatewayService{
		repo:          repo,
		logger:        logger,
		skillManager:  skillManager,
		pluginManager: pluginManager,
	}
}

func NewGatewayServiceWithDependencies(
	repo domain.GatewayRepository,
	logger *infrastructure.Logger,
	skillManager *skills.Manager,
	pluginManager *plugins.Manager,
	agentService *AgentService,
	sessionService *SessionService,
	channelService *ChannelService,
) *GatewayService {
	return &GatewayService{
		repo:           repo,
		logger:         logger,
		skillManager:   skillManager,
		pluginManager:  pluginManager,
		agentService:   agentService,
		sessionService: sessionService,
		channelService: channelService,
	}
}

func (s *GatewayService) CreateGateway(gateway *domain.Gateway) error {
	s.logger.Info("Creating gateway: " + gateway.ID)
	gateway.Status = "stopped"
	gateway.CreatedAt = time.Now().Unix()
	return s.repo.Create(gateway)
}

func (s *GatewayService) UpdateGateway(gateway *domain.Gateway) error {
	s.logger.Info("Updating gateway: " + gateway.ID)
	gateway.UpdatedAt = time.Now().Unix()
	return s.repo.Update(gateway)
}

func (s *GatewayService) DeleteGateway(id string) error {
	s.logger.Info("Deleting gateway: " + id)
	if err := s.StopGateway(id); err != nil {
		s.logger.Warn("Failed to stop gateway before deletion: " + err.Error())
	}
	return s.repo.Delete(id)
}

func (s *GatewayService) GetGateway(id string) (*domain.Gateway, error) {
	s.logger.Info("Getting gateway: " + id)
	return s.repo.Get(id)
}

func (s *GatewayService) ListGateways() ([]*domain.Gateway, error) {
	s.logger.Info("Listing gateways")
	return s.repo.List()
}

func (s *GatewayService) StartGateway(id string) error {
	s.logger.Info("Starting gateway: " + id)
	gw, err := s.repo.Get(id)
	if err != nil {
		return err
	}

	if s.skillManager != nil {
		if err := s.skillManager.Start(); err != nil {
			s.logger.Warn("Failed to start skill manager: " + err.Error())
		}
	}

	if s.pluginManager != nil {
		if err := s.pluginManager.Start(); err != nil {
			s.logger.Warn("Failed to start plugin manager: " + err.Error())
		}
	}

	port := extractPortFromURL(gw.URL)
	if port == 0 {
		port = gw.DefaultPort
	}

	s.logger.Info("Starting WebSocket server on port %d", port)

	agentAdapter := &agentServiceAdapter{agentService: s.agentService}
	sessionAdapter := &sessionServiceAdapter{sessionService: s.sessionService}
	channelAdapter := &channelServiceAdapter{channelService: s.channelService}

	s.wsServer = gateway.NewGatewayServer(port, s.logger, agentAdapter, sessionAdapter, channelAdapter)

	go func() {
		if err := s.wsServer.Start(); err != nil {
			s.logger.Error("WebSocket server failed: " + err.Error())
		}
	}()

	time.Sleep(500 * time.Millisecond)

	gw.Status = "running"
	gw.StartedAt = time.Now().Unix()
	gw.UpdatedAt = time.Now().Unix()
	return s.repo.Update(gw)
}

func (s *GatewayService) StopGateway(id string) error {
	s.logger.Info("Stopping gateway: " + id)
	gw, err := s.repo.Get(id)
	if err != nil {
		return err
	}

	if s.wsServer != nil {
		s.wsServer.Stop()
		s.wsServer = nil
	}

	s.skillManager.Stop()
	s.pluginManager.Stop()

	gw.Status = "stopped"
	gw.UpdatedAt = time.Now().Unix()
	return s.repo.Update(gw)
}

func (s *GatewayService) GetGatewayStatus(id string) (string, error) {
	gw, err := s.repo.Get(id)
	if err != nil {
		return "", err
	}
	return gw.Status, nil
}

func (s *GatewayService) RestartGateway(id string) error {
	s.logger.Info("Restarting gateway: " + id)
	if err := s.StopGateway(id); err != nil {
		return err
	}
	time.Sleep(1 * time.Second)
	return s.StartGateway(id)
}

func (s *GatewayService) UpdateGatewayConfig(id string, config map[string]interface{}) error {
	s.logger.Info("Updating gateway config: " + id)
	gw, err := s.repo.Get(id)
	if err != nil {
		return err
	}

	gw.Config = config
	gw.UpdatedAt = time.Now().Unix()
	return s.repo.Update(gw)
}

func extractPortFromURL(urlStr string) int {
	if urlStr == "" {
		return 0
	}
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return 0
	}
	if parsedURL.Port() != "" {
		port, err := strconv.Atoi(parsedURL.Port())
		if err == nil {
			return port
		}
	}
	return 0
}

type agentServiceAdapter struct {
	agentService *AgentService
}

func (a *agentServiceAdapter) ListAgents() ([]*gateway.AgentInfo, error) {
	if a.agentService == nil {
		return nil, nil
	}
	agents, err := a.agentService.ListAgents()
	if err != nil {
		return nil, err
	}
	result := make([]*gateway.AgentInfo, 0, len(agents))
	for _, agent := range agents {
		result = append(result, &gateway.AgentInfo{
			ID:          agent.ID,
			Name:        agent.Name,
			Description: agent.Description,
			Type:        agent.Type,
			Status:      agent.Status,
			Config:      agent.Config,
			CreatedAt:   agent.CreatedAt,
			UpdatedAt:   agent.UpdatedAt,
		})
	}
	return result, nil
}

func (a *agentServiceAdapter) GetAgent(id string) (*gateway.AgentInfo, error) {
	if a.agentService == nil {
		return nil, nil
	}
	agent, err := a.agentService.GetAgent(id)
	if err != nil {
		return nil, err
	}
	return &gateway.AgentInfo{
		ID:          agent.ID,
		Name:        agent.Name,
		Description: agent.Description,
		Type:        agent.Type,
		Status:      agent.Status,
		Config:      agent.Config,
		CreatedAt:   agent.CreatedAt,
		UpdatedAt:   agent.UpdatedAt,
	}, nil
}

type sessionServiceAdapter struct {
	sessionService *SessionService
}

func (s *sessionServiceAdapter) ListSessions() ([]*gateway.SessionInfo, error) {
	if s.sessionService == nil {
		return nil, nil
	}
	sessions, err := s.sessionService.ListSessions()
	if err != nil {
		return nil, err
	}
	result := make([]*gateway.SessionInfo, 0, len(sessions))
	for _, session := range sessions {
		result = append(result, &gateway.SessionInfo{
			ID:            session.ID,
			AgentID:       session.AgentID,
			ChannelID:     session.ChannelID,
			Status:        session.Status,
			MessageCount:  session.MessageCount,
			StartedAt:     session.StartedAt,
			EndedAt:       session.EndedAt,
			LastMessageAt: session.LastMessageAt,
		})
	}
	return result, nil
}

func (s *sessionServiceAdapter) CreateSession(agentID, channelID string) (*gateway.SessionInfo, error) {
	if s.sessionService == nil {
		return nil, nil
	}
	session := &domain.Session{
		AgentID:   agentID,
		ChannelID: channelID,
		Status:    "active",
	}
	err := s.sessionService.CreateSession(session)
	if err != nil {
		return nil, err
	}
	return &gateway.SessionInfo{
		ID:            session.ID,
		AgentID:       session.AgentID,
		ChannelID:     session.ChannelID,
		Status:        session.Status,
		MessageCount:  session.MessageCount,
		StartedAt:     session.StartedAt,
		EndedAt:       session.EndedAt,
		LastMessageAt: session.LastMessageAt,
	}, nil
}

type channelServiceAdapter struct {
	channelService *ChannelService
}

func (c *channelServiceAdapter) ListChannels() ([]*gateway.ChannelInfo, error) {
	if c.channelService == nil {
		return nil, nil
	}
	channels, err := c.channelService.ListChannels()
	if err != nil {
		return nil, err
	}
	result := make([]*gateway.ChannelInfo, 0, len(channels))
	for _, channel := range channels {
		result = append(result, &gateway.ChannelInfo{
			ID:          channel.ID,
			Name:        channel.Name,
			Description: channel.Description,
			Type:        channel.Type,
			Status:      channel.Status,
			Config:      channel.Config,
			CreatedAt:   channel.CreatedAt,
			UpdatedAt:   channel.UpdatedAt,
		})
	}
	return result, nil
}