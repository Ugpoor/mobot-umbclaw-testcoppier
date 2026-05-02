package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type MCPTransportType string

const (
	MCPTransportStdio MCPTransportType = "stdio"
	MCPTransportSSE  MCPTransportType = "sse"
	MCPTransportHTTP MCPTransportType = "http"
)

type MCPServerConfig struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Transport   MCPTransportType `json:"transport"`
	Command     string           `json:"command,omitempty"`
	Args        []string         `json:"args,omitempty"`
	Env         []string         `json:"env,omitempty"`
	URL         string           `json:"url,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Enabled     bool             `json:"enabled"`
	Timeout     time.Duration    `json:"timeout"`
}

type MCPTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

type MCPServer struct {
	config     *MCPServerConfig
	tools      []MCPTool
	requestID  int64
	mu         sync.Mutex
	httpClient *http.Client
	ctx        context.Context
	cancel     context.CancelFunc
}

type MCPRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      interface{}      `json:"id,omitempty"`
}

type MCPResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *MCPError       `json:"error,omitempty"`
	ID      interface{}      `json:"id,omitempty"`
}

type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type MCPToolCallParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments,omitempty"`
}

type MCPToolListResult struct {
	Tools []MCPTool `json:"tools"`
}

type MCPToolCallResult struct {
	Content []map[string]interface{} `json:"content"`
	IsError bool                    `json:"isError,omitempty"`
}

type MCPClient struct {
	servers    map[string]*MCPServer
	pluginID   PluginID
	httpClient *http.Client
	mu         sync.RWMutex
}

func NewMCPClient(pluginID PluginID) *MCPClient {
	return &MCPClient{
		servers: make(map[string]*MCPServer),
		pluginID: pluginID,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (mc *MCPClient) AddServer(config *MCPServerConfig) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	if _, exists := mc.servers[config.ID]; exists {
		return fmt.Errorf("MCP server already exists: %s", config.ID)
	}

	ctx, cancel := context.WithCancel(context.Background())
	server := &MCPServer{
		config:    config,
		tools:     make([]MCPTool, 0),
		httpClient: mc.httpClient,
		ctx:       ctx,
		cancel:    cancel,
	}

	mc.servers[config.ID] = server
	return nil
}

func (mc *MCPClient) RemoveServer(serverID string) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	server, exists := mc.servers[serverID]
	if !exists {
		return fmt.Errorf("MCP server not found: %s", serverID)
	}

	server.cancel()
	delete(mc.servers, serverID)
	return nil
}

func (mc *MCPClient) GetServer(serverID string) (*MCPServer, error) {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	server, exists := mc.servers[serverID]
	if !exists {
		return nil, fmt.Errorf("MCP server not found: %s", serverID)
	}

	return server, nil
}

func (mc *MCPClient) ListServers() []*MCPServerConfig {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	configs := make([]*MCPServerConfig, 0, len(mc.servers))
	for _, server := range mc.servers {
		configs = append(configs, server.config)
	}

	return configs
}

func (mc *MCPClient) ListTools() ([]MCPTool, error) {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	var allTools []MCPTool
	for _, server := range mc.servers {
		allTools = append(allTools, server.tools...)
	}

	return allTools, nil
}

func (mc *MCPClient) CallTool(serverID, toolName string, arguments map[string]interface{}) (*MCPToolCallResult, error) {
	server, err := mc.GetServer(serverID)
	if err != nil {
		return nil, err
	}

	server.mu.Lock()
	server.requestID++
	requestID := server.requestID
	server.mu.Unlock()

	switch server.config.Transport {
	case MCPTransportHTTP:
		return mc.callToolHTTP(server, toolName, arguments, requestID)
	case MCPTransportStdio:
		return mc.callToolStdio(server, toolName, arguments, requestID)
	default:
		return nil, fmt.Errorf("unsupported transport: %s", server.config.Transport)
	}
}

func (mc *MCPClient) callToolHTTP(server *MCPServer, toolName string, arguments map[string]interface{}, requestID int64) (*MCPToolCallResult, error) {
	params := MCPToolCallParams{
		Name:      toolName,
		Arguments: arguments,
	}

	request := MCPRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		Params:  mustMarshalJSON(params),
		ID:      requestID,
	}

	body, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", server.config.URL, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	for key, value := range server.config.Headers {
		req.Header.Set(key, value)
	}

	resp, err := server.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var mcpResp MCPResponse
	if err := json.Unmarshal(respBody, &mcpResp); err != nil {
		return nil, err
	}

	if mcpResp.Error != nil {
		return nil, fmt.Errorf("MCP error: %s (code: %d)", mcpResp.Error.Message, mcpResp.Error.Code)
	}

	var result MCPToolCallResult
	if err := json.Unmarshal(mcpResp.Result, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (mc *MCPClient) callToolStdio(server *MCPServer, toolName string, arguments map[string]interface{}, requestID int64) (*MCPToolCallResult, error) {
	return nil, fmt.Errorf("stdio transport not yet implemented")
}

func (mc *MCPClient) Initialize() error {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	for _, server := range mc.servers {
		if err := mc.initializeServer(server); err != nil {
			return fmt.Errorf("failed to initialize server %s: %w", server.config.ID, err)
		}
	}

	return nil
}

func (mc *MCPClient) initializeServer(server *MCPServer) error {
	request := MCPRequest{
		JSONRPC: "2.0",
		Method:  "initialize",
		Params:  mustMarshalJSON(map[string]interface{}{"protocolVersion": "2024-11-05"}),
		ID:      1,
	}

	body, err := json.Marshal(request)
	if err != nil {
		return err
	}

	switch server.config.Transport {
	case MCPTransportHTTP:
		req, err := http.NewRequest("POST", server.config.URL, bytes.NewBuffer(body))
		if err != nil {
			return err
		}

		req.Header.Set("Content-Type", "application/json")
		for key, value := range server.config.Headers {
			req.Header.Set(key, value)
		}

		resp, err := server.httpClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		respBody, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		var mcpResp MCPResponse
		if err := json.Unmarshal(respBody, &mcpResp); err != nil {
			return err
		}

		if mcpResp.Error != nil {
			return fmt.Errorf("initialize error: %s", mcpResp.Error.Message)
		}

		return nil

	default:
		return nil
	}
}

func (mc *MCPClient) ListToolsForServer(serverID string) ([]MCPTool, error) {
	server, err := mc.GetServer(serverID)
	if err != nil {
		return nil, err
	}

	server.mu.Lock()
	defer server.mu.Unlock()

	if len(server.tools) > 0 {
		return server.tools, nil
	}

	switch server.config.Transport {
	case MCPTransportHTTP:
		return mc.listToolsHTTP(server)
	default:
		return nil, fmt.Errorf("unsupported transport: %s", server.config.Transport)
	}
}

func (mc *MCPClient) listToolsHTTP(server *MCPServer) ([]MCPTool, error) {
	request := MCPRequest{
		JSONRPC: "2.0",
		Method:  "tools/list",
		ID:      1,
	}

	body, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", server.config.URL, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	for key, value := range server.config.Headers {
		req.Header.Set(key, value)
	}

	resp, err := server.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var mcpResp MCPResponse
	if err := json.Unmarshal(respBody, &mcpResp); err != nil {
		return nil, err
	}

	if mcpResp.Error != nil {
		return nil, fmt.Errorf("list tools error: %s", mcpResp.Error.Message)
	}

	var result MCPToolListResult
	if err := json.Unmarshal(mcpResp.Result, &result); err != nil {
		return nil, err
	}

	server.tools = result.Tools
	return result.Tools, nil
}

func (mc *MCPClient) Shutdown() error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	for _, server := range mc.servers {
		server.cancel()
	}

	mc.servers = make(map[string]*MCPServer)
	return nil
}

func mustMarshalJSON(v interface{}) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return data
}

type MCPManager struct {
	clients    map[PluginID]*MCPClient
	httpClient  *http.Client
	mu          sync.RWMutex
}

func NewMCPManager() *MCPManager {
	return &MCPManager{
		clients: make(map[PluginID]*MCPClient),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (mm *MCPManager) CreateClient(pluginID PluginID) *MCPClient {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	if client, exists := mm.clients[pluginID]; exists {
		return client
	}

	client := NewMCPClient(pluginID)
	mm.clients[pluginID] = client
	return client
}

func (mm *MCPManager) GetClient(pluginID PluginID) (*MCPClient, bool) {
	mm.mu.RLock()
	defer mm.mu.RUnlock()

	client, exists := mm.clients[pluginID]
	return client, exists
}

func (mm *MCPManager) RemoveClient(pluginID PluginID) error {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	client, exists := mm.clients[pluginID]
	if !exists {
		return fmt.Errorf("MCP client not found for plugin: %s", pluginID)
	}

	if err := client.Shutdown(); err != nil {
		return err
	}

	delete(mm.clients, pluginID)
	return nil
}

func (mm *MCPManager) ListAllTools() ([]MCPTool, map[string][]string, error) {
	mm.mu.RLock()
	defer mm.mu.RUnlock()

	var allTools []MCPTool
	serverMap := make(map[string][]string)

	for pluginID, client := range mm.clients {
		tools, err := client.ListTools()
		if err != nil {
			continue
		}

		allTools = append(allTools, tools...)
		serverMap[string(pluginID)] = make([]string, len(tools))
		for i, tool := range tools {
			serverMap[string(pluginID)][i] = tool.Name
		}
	}

	return allTools, serverMap, nil
}

func ParseMCPConfig(configJSON string) ([]MCPServerConfig, error) {
	var configs []MCPServerConfig
	if err := json.Unmarshal([]byte(configJSON), &configs); err != nil {
		var singleConfig MCPServerConfig
		if err := json.Unmarshal([]byte(configJSON), &singleConfig); err != nil {
			return nil, fmt.Errorf("failed to parse MCP config: %w", err)
		}
		configs = []MCPServerConfig{singleConfig}
	}

	for i := range configs {
		if configs[i].Timeout == 0 {
			configs[i].Timeout = 30 * time.Second
		}
	}

	return configs, nil
}

func ResolveMCPConfigPaths(config *MCPServerConfig) *MCPServerConfig {
	resolved := *config

	resolved.Command = strings.ReplaceAll(resolved.Command, "~", os.Getenv("HOME"))

	for i, arg := range resolved.Args {
		resolved.Args[i] = strings.ReplaceAll(arg, "~", os.Getenv("HOME"))
	}

	for i, env := range resolved.Env {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) == 2 {
			resolved.Env[i] = parts[0] + "=" + strings.ReplaceAll(parts[1], "~", os.Getenv("HOME"))
		}
	}

	return &resolved
}


