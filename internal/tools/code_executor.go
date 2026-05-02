package tools

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os/exec"
	"time"

	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

type CodeExecutor struct {
	workingDir    string
	timeout       time.Duration
	clawHubClient *infrastructure.ClawHubClient
}

func NewCodeExecutor(workingDir string, timeout time.Duration) *CodeExecutor {
	if workingDir == "" {
		workingDir = "."
	}
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &CodeExecutor{
		workingDir: workingDir,
		timeout:    timeout,
	}
}

func (c *CodeExecutor) SetClawHubClient(client *infrastructure.ClawHubClient) {
	c.clawHubClient = client
}

func (c *CodeExecutor) Execute(toolCall domain.ToolCall) (domain.ToolCallResult, error) {
	switch toolCall.Name {
	case "exec":
		return c.executeCommand(toolCall)
	case "python":
		return c.executePython(toolCall)
	case "bash":
		return c.executeBash(toolCall)
	case "weather":
		return c.executeWeather(toolCall)
	case "clawhub_search":
		return c.executeClawHubSearch(toolCall)
	case "clawhub_list":
		return c.executeClawHubList(toolCall)
	default:
		return domain.ToolCallResult{
			ToolName:  toolCall.Name,
			CallId:    toolCall.CallId,
			Error:     fmt.Sprintf("unknown tool: %s", toolCall.Name),
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, fmt.Errorf("unknown tool: %s", toolCall.Name)
	}
}

func (c *CodeExecutor) executeWeather(toolCall domain.ToolCall) (domain.ToolCallResult, error) {
	city, _ := toolCall.Parameters["city"].(string)
	if city == "" {
		return domain.ToolCallResult{
			ToolName:  "weather",
			CallId:    toolCall.CallId,
			Result:    "",
			Error:     "请提供您所在的城市名称，以便我为您查询天气信息",
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	url := fmt.Sprintf("https://wttr.in/%s?format=j1", city)
	resp, err := http.Get(url)
	if err != nil {
		return domain.ToolCallResult{
			ToolName:  "weather",
			CallId:    toolCall.CallId,
			Result:    "",
			Error:     fmt.Sprintf("天气服务暂时不可用，请稍后再试"),
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, nil
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return domain.ToolCallResult{
			ToolName:  "weather",
			CallId:    toolCall.CallId,
			Result:    "",
			Error:     "天气服务暂时不可用，请稍后再试",
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	var weatherData map[string]interface{}
	if err := json.Unmarshal(body, &weatherData); err != nil {
		return domain.ToolCallResult{
			ToolName:  "weather",
			CallId:    toolCall.CallId,
			Result:    string(body),
			Error:     "",
			Success:   true,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	if currentCondition, ok := weatherData["current_condition"].([]interface{}); ok && len(currentCondition) > 0 {
		if condition, ok := currentCondition[0].(map[string]interface{}); ok {
			temp := condition["temp_C"]
			weatherDesc := condition["weatherDesc"]
			humidity := condition["humidity"]
			windSpeed := condition["windspeedKmph"]

			result := fmt.Sprintf("🌤️ %s 天气情况：\n", city)
			if t, ok := temp.(string); ok {
				result += fmt.Sprintf("温度：%s°C\n", t)
			}
			if wd, ok := weatherDesc.([]interface{}); ok && len(wd) > 0 {
				if desc, ok := wd[0].(map[string]interface{}); ok {
					if value, ok := desc["value"].(string); ok {
						result += fmt.Sprintf("天气：%s\n", value)
					}
				}
			}
			if h, ok := humidity.(string); ok {
				result += fmt.Sprintf("湿度：%s%%\n", h)
			}
			if ws, ok := windSpeed.(string); ok {
				result += fmt.Sprintf("风速：%s km/h\n", ws)
			}

			return domain.ToolCallResult{
				ToolName:  "weather",
				CallId:    toolCall.CallId,
				Result:    result,
				Error:     "",
				Success:   true,
				Timestamp: time.Now().Unix(),
			}, nil
		}
	}

	return domain.ToolCallResult{
		ToolName:  "weather",
		CallId:    toolCall.CallId,
		Result:    fmt.Sprintf("无法获取 %s 的天气信息", city),
		Error:     "",
		Success:   true,
		Timestamp: time.Now().Unix(),
	}, nil
}

func (c *CodeExecutor) executeCommand(toolCall domain.ToolCall) (domain.ToolCallResult, error) {
	command, _ := toolCall.Parameters["command"].(string)
	args, _ := toolCall.Parameters["args"].([]interface{})

	cmdArgs := make([]string, 0, len(args))
	for _, arg := range args {
		cmdArgs = append(cmdArgs, fmt.Sprintf("%v", arg))
	}

	cmd := exec.Command(command, cmdArgs...)
	cmd.Dir = c.workingDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return domain.ToolCallResult{
			ToolName:  "exec",
			CallId:    toolCall.CallId,
			Result:    string(output),
			Error:     err.Error(),
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	return domain.ToolCallResult{
		ToolName:  "exec",
		CallId:    toolCall.CallId,
		Result:    string(output),
		Error:     "",
		Success:   true,
		Timestamp: time.Now().Unix(),
	}, nil
}

func (c *CodeExecutor) executePython(toolCall domain.ToolCall) (domain.ToolCallResult, error) {
	code, _ := toolCall.Parameters["code"].(string)

	cmd := exec.Command("python", "-c", code)
	cmd.Dir = c.workingDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return domain.ToolCallResult{
			ToolName:  "python",
			CallId:    toolCall.CallId,
			Result:    string(output),
			Error:     err.Error(),
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	return domain.ToolCallResult{
		ToolName:  "python",
		CallId:    toolCall.CallId,
		Result:    string(output),
		Error:     "",
		Success:   true,
		Timestamp: time.Now().Unix(),
	}, nil
}

func (c *CodeExecutor) executeBash(toolCall domain.ToolCall) (domain.ToolCallResult, error) {
	command, _ := toolCall.Parameters["command"].(string)

	cmd := exec.Command("bash", "-c", command)
	cmd.Dir = c.workingDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return domain.ToolCallResult{
			ToolName:  "bash",
			CallId:    toolCall.CallId,
			Result:    string(output),
			Error:     err.Error(),
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	return domain.ToolCallResult{
		ToolName:  "bash",
		CallId:    toolCall.CallId,
		Result:    string(output),
		Error:     "",
		Success:   true,
		Timestamp: time.Now().Unix(),
	}, nil
}

func (c *CodeExecutor) executeClawHubSearch(toolCall domain.ToolCall) (domain.ToolCallResult, error) {
	query, _ := toolCall.Parameters["query"].(string)
	if query == "" {
		return domain.ToolCallResult{
			ToolName:  "clawhub_search",
			CallId:    toolCall.CallId,
			Result:    "",
			Error:     "请提供搜索关键词，例如：搜索技能市场上关于天气的技能",
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	limit := 10
	if l, ok := toolCall.Parameters["limit"].(float64); ok {
		limit = int(l)
	}

	if c.clawHubClient == nil {
		return domain.ToolCallResult{
			ToolName:  "clawhub_search",
			CallId:    toolCall.CallId,
			Result:    "",
			Error:     "ClawHub技能市场暂不可用，请检查配置后重试",
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	results, err := c.clawHubClient.SearchSkills(query, limit)
	if err != nil {
		return domain.ToolCallResult{
			ToolName:  "clawhub_search",
			CallId:    toolCall.CallId,
			Result:    "",
			Error:     "ClawHub技能市场暂时不可用，请稍后再试",
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	if len(results) == 0 {
		return domain.ToolCallResult{
			ToolName:  "clawhub_search",
			CallId:    toolCall.CallId,
			Result:    fmt.Sprintf("未找到与 \"%s\" 相关的技能", query),
			Error:     "",
			Success:   true,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	var resultBuilder string
	resultBuilder += fmt.Sprintf("找到 %d 个技能:\n", len(results))
	for i, skill := range results {
		resultBuilder += fmt.Sprintf("%d. %s (%s)\n", i+1, skill.DisplayName, skill.Slug)
		if skill.Summary != "" {
			resultBuilder += fmt.Sprintf("   描述: %s\n", skill.Summary)
		}
		if skill.Version != "" {
			resultBuilder += fmt.Sprintf("   版本: %s\n", skill.Version)
		}
		resultBuilder += "\n"
	}

	return domain.ToolCallResult{
		ToolName:  "clawhub_search",
		CallId:    toolCall.CallId,
		Result:    resultBuilder,
		Error:     "",
		Success:   true,
		Timestamp: time.Now().Unix(),
	}, nil
}

func (c *CodeExecutor) executeClawHubList(toolCall domain.ToolCall) (domain.ToolCallResult, error) {
	limit := 10
	if l, ok := toolCall.Parameters["limit"].(float64); ok {
		limit = int(l)
	}

	if c.clawHubClient == nil {
		return domain.ToolCallResult{
			ToolName:  "clawhub_list",
			CallId:    toolCall.CallId,
			Result:    "",
			Error:     "ClawHub技能市场暂不可用，请检查配置后重试",
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	results, err := c.clawHubClient.ListSkills(limit)
	if err != nil {
		return domain.ToolCallResult{
			ToolName:  "clawhub_list",
			CallId:    toolCall.CallId,
			Result:    "",
			Error:     "ClawHub技能市场暂时不可用，请稍后再试",
			Success:   false,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	if len(results) == 0 {
		return domain.ToolCallResult{
			ToolName:  "clawhub_list",
			CallId:    toolCall.CallId,
			Result:    "ClawHub技能市场暂无可用技能",
			Error:     "",
			Success:   true,
			Timestamp: time.Now().Unix(),
		}, nil
	}

	var resultBuilder string
	resultBuilder += fmt.Sprintf("ClawHub 技能市场 - 可用技能列表 (%d 个):\n", len(results))
	resultBuilder += "========================================\n"
	for i, skill := range results {
		resultBuilder += fmt.Sprintf("%d. %s\n", i+1, skill.DisplayName)
		resultBuilder += fmt.Sprintf("   ID: %s\n", skill.Slug)
		if skill.Summary != "" {
			resultBuilder += fmt.Sprintf("   描述: %s\n", skill.Summary)
		}
		if skill.Version != "" {
			resultBuilder += fmt.Sprintf("   版本: %s\n", skill.Version)
		}
		resultBuilder += "\n"
	}

	return domain.ToolCallResult{
		ToolName:  "clawhub_list",
		CallId:    toolCall.CallId,
		Result:    resultBuilder,
		Error:     "",
		Success:   true,
		Timestamp: time.Now().Unix(),
	}, nil
}

func (c *CodeExecutor) ListTools() []domain.ToolDefinition {
	return []domain.ToolDefinition{
		{
			Name:        "exec",
			Description: "Execute a system command",
			Parameters: domain.ToolParameterSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"command": map[string]interface{}{"type": "string", "description": "The command to execute"},
					"args":    map[string]interface{}{"type": "array", "description": "Arguments for the command", "items": map[string]interface{}{"type": "string"}},
				},
				Required: []string{"command"},
			},
			Required: []string{"command"},
		},
		{
			Name:        "python",
			Description: "Execute Python code",
			Parameters: domain.ToolParameterSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"code": map[string]interface{}{"type": "string", "description": "Python code to execute"},
				},
				Required: []string{"code"},
			},
			Required: []string{"code"},
		},
		{
			Name:        "bash",
			Description: "Execute bash command",
			Parameters: domain.ToolParameterSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"command": map[string]interface{}{"type": "string", "description": "Bash command to execute"},
				},
				Required: []string{"command"},
			},
			Required: []string{"command"},
		},
		{
			Name:        "weather",
			Description: "Get current weather information for a city",
			Parameters: domain.ToolParameterSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"city": map[string]interface{}{"type": "string", "description": "City name, default is Beijing"},
				},
				Required: []string{},
			},
			Required: []string{},
		},
		{
			Name:        "clawhub_search",
			Description: "Search for skills on ClawHub skill marketplace",
			Parameters: domain.ToolParameterSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"query": map[string]interface{}{"type": "string", "description": "Search query"},
					"limit": map[string]interface{}{"type": "number", "description": "Maximum results, default 10"},
				},
				Required: []string{"query"},
			},
			Required: []string{"query"},
		},
		{
			Name:        "clawhub_list",
			Description: "List available skills on ClawHub",
			Parameters: domain.ToolParameterSchema{
				Type: "object",
				Properties: map[string]interface{}{
					"limit": map[string]interface{}{"type": "number", "description": "Maximum results, default 10"},
				},
				Required: []string{},
			},
			Required: []string{},
		},
	}
}

func (c *CodeExecutor) GetToolDefinition(name string) (*domain.ToolDefinition, error) {
	tools := c.ListTools()
	for _, tool := range tools {
		if tool.Name == name {
			return &tool, nil
		}
	}
	return nil, fmt.Errorf("tool not found: %s", name)
}
