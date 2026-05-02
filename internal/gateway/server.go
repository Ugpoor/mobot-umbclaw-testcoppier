package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/openclaw/mobot/internal/infrastructure"
)

type Client struct {
	conn     *websocket.Conn
	send     chan []byte
	clientID string
	gateway  *GatewayServer
	logger   *infrastructure.Logger
}

type GatewayServer struct {
	mu             sync.Mutex
	clients        map[string]*Client
	port           int
	http           *http.Server
	logger         *infrastructure.Logger
	agentService   AgentService
	sessionService SessionService
	channelService ChannelService
}

func NewGatewayServer(
	port int,
	logger *infrastructure.Logger,
	agentService AgentService,
	sessionService SessionService,
	channelService ChannelService,
) *GatewayServer {
	return &GatewayServer{
		clients:        make(map[string]*Client),
		port:           port,
		logger:         logger,
		agentService:   agentService,
		sessionService: sessionService,
		channelService: channelService,
	}
}

func (g *GatewayServer) Start() error {
	g.logger.Info("Starting gateway server on port %d", g.port)

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", g.handleWebSocket)
	mux.HandleFunc("/health", g.handleHealth)

	g.http = &http.Server{
		Addr:    fmt.Sprintf(":%d", g.port),
		Handler: mux,
	}

	return g.http.ListenAndServe()
}

func (g *GatewayServer) Stop() error {
	g.logger.Info("Stopping gateway server")

	g.mu.Lock()
	for _, client := range g.clients {
		close(client.send)
		client.conn.Close()
	}
	g.clients = make(map[string]*Client)
	g.mu.Unlock()

	if g.http != nil {
		return g.http.Close()
	}
	return nil
}

func (g *GatewayServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		g.logger.Error("Failed to upgrade connection: %v", err)
		return
	}

	clientID := fmt.Sprintf("client-%d", time.Now().UnixNano())
	client := &Client{
		conn:     conn,
		send:     make(chan []byte, 256),
		clientID: clientID,
		gateway:  g,
		logger:   g.logger,
	}

	g.mu.Lock()
	g.clients[clientID] = client
	g.mu.Unlock()

	g.logger.Info("Client connected: %s", clientID)

	go client.writePump()
	go client.readPump()
}

func (g *GatewayServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok"}`))
}

func (c *Client) readPump() {
	defer func() {
		c.gateway.mu.Lock()
		delete(c.gateway.clients, c.clientID)
		c.gateway.mu.Unlock()
		c.conn.Close()
		c.logger.Info("Client disconnected: %s", c.clientID)
	}()

	c.conn.SetReadLimit(512 << 10)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.logger.Error("WebSocket error: %v", err)
			}
			break
		}

		c.handleMessage(message)
	}
}

func (c *Client) writePump() {
	defer func() {
		c.conn.Close()
	}()

	for message := range c.send {
		c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
			c.logger.Error("Failed to send message: %v", err)
			return
		}
	}
}

func (c *Client) handleMessage(data []byte) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		c.logger.Error("Failed to parse message: %v", err)
		c.sendError(msg.ID, "Invalid message format")
		return
	}

	switch msg.Type {
	case MessageTypeHello:
		c.handleHello(&msg)
	case MessageTypeRequest:
		c.handleRequest(&msg)
	default:
		c.sendError(msg.ID, fmt.Sprintf("Unknown message type: %s", msg.Type))
	}
}

func (c *Client) handleHello(msg *Message) {
	var hello HelloMessage
	if err := json.Unmarshal(msg.Payload, &hello); err != nil {
		c.sendError(msg.ID, "Invalid hello message")
		return
	}

	c.logger.Info("Hello from client %s, protocol: %s, version: %s",
		hello.ClientID, hello.Protocol, hello.Version)

	response := NewMessage(MessageTypeResponse, msg.ID, map[string]interface{}{
		"protocol":  ProtocolVersion,
		"client_id": c.clientID,
		"message":   "Welcome to mobot Gateway",
	})

	c.sendResponse(response)
}

func (c *Client) handleRequest(msg *Message) {
	var req RequestMessage
	if err := json.Unmarshal(msg.Payload, &req); err != nil {
		c.sendError(msg.ID, "Invalid request format")
		return
	}

	c.logger.Debug("Received request: %s", req.Method)

	switch req.Method {
	case "agents.list":
		c.handleAgentsList(msg.ID)
	case "agents.get":
		c.handleAgentsGet(msg.ID, req.Params)
	case "sessions.list":
		c.handleSessionsList(msg.ID)
	case "sessions.create":
		c.handleSessionsCreate(msg.ID, req.Params)
	case "channels.list":
		c.handleChannelsList(msg.ID)
	case "chat.send":
		c.handleChatSend(msg.ID, req.Params)
	default:
		c.sendError(msg.ID, fmt.Sprintf("Unknown method: %s", req.Method))
	}
}

func (c *Client) handleAgentsList(msgID string) {
	if c.gateway.agentService == nil {
		c.sendError(msgID, "Agent service not available")
		return
	}

	agents, err := c.gateway.agentService.ListAgents()
	if err != nil {
		c.sendError(msgID, fmt.Sprintf("Failed to list agents: %v", err))
		return
	}

	c.sendResult(msgID, agents)
}

func (c *Client) handleAgentsGet(msgID string, params json.RawMessage) {
	if c.gateway.agentService == nil {
		c.sendError(msgID, "Agent service not available")
		return
	}

	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		c.sendError(msgID, "Invalid params")
		return
	}

	agent, err := c.gateway.agentService.GetAgent(p.ID)
	if err != nil {
		c.sendError(msgID, fmt.Sprintf("Failed to get agent: %v", err))
		return
	}

	c.sendResult(msgID, agent)
}

func (c *Client) handleSessionsList(msgID string) {
	if c.gateway.sessionService == nil {
		c.sendError(msgID, "Session service not available")
		return
	}

	sessions, err := c.gateway.sessionService.ListSessions()
	if err != nil {
		c.sendError(msgID, fmt.Sprintf("Failed to list sessions: %v", err))
		return
	}

	c.sendResult(msgID, sessions)
}

func (c *Client) handleSessionsCreate(msgID string, params json.RawMessage) {
	if c.gateway.sessionService == nil {
		c.sendError(msgID, "Session service not available")
		return
	}

	var p struct {
		AgentID   string `json:"agent_id"`
		ChannelID string `json:"channel_id,omitempty"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		c.sendError(msgID, "Invalid params")
		return
	}

	session, err := c.gateway.sessionService.CreateSession(p.AgentID, p.ChannelID)
	if err != nil {
		c.sendError(msgID, fmt.Sprintf("Failed to create session: %v", err))
		return
	}

	c.sendResult(msgID, session)
}

func (c *Client) handleChannelsList(msgID string) {
	if c.gateway.channelService == nil {
		c.sendError(msgID, "Channel service not available")
		return
	}

	channels, err := c.gateway.channelService.ListChannels()
	if err != nil {
		c.sendError(msgID, fmt.Sprintf("Failed to list channels: %v", err))
		return
	}

	c.sendResult(msgID, channels)
}

func (c *Client) handleChatSend(msgID string, params json.RawMessage) {
	var p struct {
		SessionID string `json:"session_id"`
		Message   string `json:"message"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		c.sendError(msgID, "Invalid params")
		return
	}

	result := map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Message received for session %s", p.SessionID),
	}

	c.sendResult(msgID, result)
}

func (c *Client) sendResult(msgID string, result interface{}) {
	response := NewMessage(MessageTypeResponse, msgID, result)
	c.sendResponse(response)
}

func (c *Client) sendError(msgID string, message string) {
	response := &Message{
		Type:      MessageTypeError,
		ID:        msgID,
		Error:     message,
		Timestamp: time.Now().Unix(),
	}
	c.sendResponse(response)
}

func (c *Client) sendResponse(msg *Message) {
	data, err := json.Marshal(msg)
	if err != nil {
		c.logger.Error("Failed to marshal response: %v", err)
		return
	}

	select {
	case c.send <- data:
	default:
		c.logger.Warn("Message queue full for client %s", c.clientID)
	}
}

func (g *GatewayServer) Broadcast(event string, payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		g.logger.Error("Failed to marshal broadcast payload: %v", err)
		return
	}

	msg := NewMessage(MessageTypeEvent, "", map[string]string{
		"event":   event,
		"payload": string(data),
	})

	msgData, _ := json.Marshal(msg)

	g.mu.Lock()
	for _, client := range g.clients {
		select {
		case client.send <- msgData:
		default:
			g.logger.Warn("Message queue full for client %s", client.clientID)
		}
	}
	g.mu.Unlock()
}