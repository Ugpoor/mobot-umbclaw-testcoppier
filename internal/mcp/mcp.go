package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Request MCP 请求结构
type Request struct {
	ID      string                 `json:"id"`
	Method  string                 `json:"method"`
	Params  map[string]interface{} `json:"params"`
	Context map[string]interface{} `json:"context,omitempty"`
}

// Response MCP 响应结构
type Response struct {
	ID     string      `json:"id"`
	Result interface{} `json:"result,omitempty"`
	Error  *Error      `json:"error,omitempty"`
}

// Error MCP 错误结构
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Client MCP 客户端
type Client struct {
	endpoint string
	client   *http.Client
}

// NewClient 创建 MCP 客户端
func NewClient(endpoint string) *Client {
	return &Client{
		endpoint: endpoint,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Call 调用 MCP 方法
func (c *Client) Call(method string, params map[string]interface{}) (*Response, error) {
	request := Request{
		ID:     fmt.Sprintf("req-%d", time.Now().UnixNano()),
		Method: method,
		Params: params,
	}

	data, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", c.endpoint, bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	var response Response
	if err := json.NewDecoder(httpResp.Body).Decode(&response); err != nil {
		return nil, err
	}

	if response.Error != nil {
		return nil, fmt.Errorf("MCP error: %s (code: %d)", response.Error.Message, response.Error.Code)
	}

	return &response, nil
}

// Server MCP 服务器
type Server struct {
	handlers map[string]HandlerFunc
}

// HandlerFunc MCP 处理函数类型
type HandlerFunc func(*Request) (interface{}, error)

// NewServer 创建 MCP 服务器
func NewServer() *Server {
	return &Server{
		handlers: make(map[string]HandlerFunc),
	}
}

// RegisterHandler 注册 MCP 处理函数
func (s *Server) RegisterHandler(method string, handler HandlerFunc) {
	s.handlers[method] = handler
}

// HandleRequest 处理 MCP 请求
func (s *Server) HandleRequest(request *Request) *Response {
	handler, ok := s.handlers[request.Method]
	if !ok {
		return &Response{
			ID: request.ID,
			Error: &Error{
				Code:    404,
				Message: fmt.Sprintf("Method not found: %s", request.Method),
			},
		}
	}

	result, err := handler(request)
	if err != nil {
		return &Response{
			ID: request.ID,
			Error: &Error{
				Code:    500,
				Message: err.Error(),
			},
		}
	}

	return &Response{
		ID:     request.ID,
		Result: result,
	}
}
