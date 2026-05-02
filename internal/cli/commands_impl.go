package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/openclaw/mobot/internal/agent"
	"github.com/openclaw/mobot/internal/application"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/i18n"
	"github.com/openclaw/mobot/internal/tools"
	"github.com/urfave/cli/v2"
)

func VersionCommand(c *cli.Context) error {
	lang := i18n.GetLanguage()
	title := i18n.GetText("titleText", lang)
	if title == "titleText" {
		title = "mobot: mobot"
	}
	fmt.Printf("%s 版本 1.0.0\n", title)
	return nil
}

func parseIndex(s string) int {
	var idx int
	_, err := fmt.Sscanf(s, "%d", &idx)
	if err != nil {
		return -1
	}
	return idx
}

func HelpCommand(c *cli.Context) error {
	cli.ShowAppHelp(c)
	return nil
}

func WelcomeMessage() string {
	return `欢迎使用魔博智能助手！

可用命令：
  chat        - 启动交互式聊天
  sessions    - 管理会话
  skills      - 管理技能
  tasks       - 任务管理
  onboard     - 配置向导
  version     - 显示版本信息
  help        - 显示帮助信息

输入 'mobot help <command>' 获取详细帮助。
`
}

func printToolsList(toolManager *tools.ToolManager) {
	var toolsList []domain.ToolDefinition
	if toolManager != nil {
		toolsList = toolManager.ListAllTools()
	}

	fmt.Println("\n可用工具列表:")
	fmt.Println("=============")
	if len(toolsList) == 0 {
		fmt.Println("（暂无可用工具）")
	} else {
		for _, tool := range toolsList {
			fmt.Printf("\n工具: %s\n", tool.Name)
			fmt.Printf("描述: %s\n", tool.Description)
			fmt.Println("参数:")
			if tool.Parameters.Properties != nil {
				for name, props := range tool.Parameters.Properties {
					desc := ""
					if propMap, ok := props.(map[string]interface{}); ok {
						if d, ok := propMap["description"].(string); ok {
							desc = d
						}
					}
					fmt.Printf("  - %s: %s\n", name, desc)
				}
			}
			if len(tool.Required) > 0 {
				fmt.Printf("必填: %s\n", strings.Join(tool.Required, ", "))
			}
		}
	}
	fmt.Println("\n使用方法:")
	fmt.Println(`{"tool":"工具名称","params":{"参数":值}}`)
	fmt.Println("示例:")
	fmt.Println(`{"tool":"python","params":{"code":"print(1+2)"}}`)
	fmt.Println()
}

// ==================== 聊天命令 ====================

// ChatCommand 启动交互式聊天
func ChatCommand(c *cli.Context) error {
	lang := i18n.GetLanguage()

	chatWithAgent := i18n.GetText("chat_with_agent", lang)
	if chatWithAgent == "chat_with_agent" {
		chatWithAgent = "=== 与智能体聊天 ==="
	} else {
		chatWithAgent = "=== 与智能体聊天 ==="
	}
	chatEndConversation := i18n.GetText("chat_end_conversation", lang)
	if chatEndConversation == "chat_end_conversation" {
		chatEndConversation = "输入'exit'或'quit'结束对话，输入'tools'查看可用工具，输入'flows'查看任务流，输入'agent'切换智能体"
	}
	endingConversation := i18n.GetText("endingConversation", lang)
	if endingConversation == "endingConversation" {
		endingConversation = "正在结束对话..."
	}

	// 获取会话服务
	sessionService := GetSessionService()
	if sessionService == nil {
		fmt.Println("警告：会话服务不可用，聊天记录将不会保存")
	}

	// 获取LLM服务
	llmService := GlobalServices.LLMService
	if llmService == nil {
		fmt.Println("警告：LLM服务不可用，将使用模拟回复")
	}

	// 获取Agent服务
	agentService := GetAgentService()

	// 解析agent ID
	agentID := c.String("agent")
	var activeAgent *domain.Agent
	if agentID == "" {
		// 如果没指定，尝试获取 active agent
		if agentService != nil {
			var err error
			activeAgent, err = agentService.GetActiveAgent()
			if err == nil && activeAgent != nil {
				agentID = activeAgent.ID
			} else {
				// 如果没有 active agent，随便选一个
				allAgents, err := agentService.ListAgents()
				if err == nil && len(allAgents) > 0 {
					agentID = allAgents[0].ID
					activeAgent = allAgents[0]
				} else {
					// 没有 agents，使用默认值
					agentID = "main"
				}
			}
		} else {
			agentID = "main"
		}
	} else if agentService != nil {
		// 如果指定了 agent ID，验证它是否存在
		var err error
		activeAgent, err = agentService.GetAgent(agentID)
		if err != nil {
			fmt.Printf("警告：无法找到智能体 '%s'，尝试获取 active agent\n", agentID)
			activeAgent, _ = agentService.GetActiveAgent()
			if activeAgent != nil {
				agentID = activeAgent.ID
			} else {
				agentID = "main"
			}
		}
	}

	// 解析工作空间目录
	var workspaceDir string
	var agentDir string
	if activeAgent != nil && activeAgent.Workspace != "" {
		workspaceDir = activeAgent.Workspace
		agentDir = "./data/agents/" + agentID
	} else {
		// 如果 agent 没有配置 workspace，使用默认规则
		if agentID == "main" {
			workspaceDir = "./workspace"
		} else {
			workspaceDir = "./workspace/" + agentID
		}
		agentDir = "./data/agents/" + agentID
	}

	// 创建目录
	os.MkdirAll("./data/sessions", 0755)
	os.MkdirAll(workspaceDir, 0755)
	os.MkdirAll(agentDir, 0755)

	// 创建会话ID（参考OpenClaw的session key格式: agentId:channel:userId
	sessionID := fmt.Sprintf("%d", time.Now().Unix())

	fmt.Printf("\n当前智能体: %s", agentID)
	if activeAgent != nil {
		if activeAgent.Name != "" {
			fmt.Printf(" (%s)", activeAgent.Name)
		}
		if activeAgent.Alias != "" {
			fmt.Printf(" [@%s]", activeAgent.Alias)
		}
	}
	fmt.Println()
	fmt.Printf("工作空间: %s\n", workspaceDir)

	// 创建CodingAgent
	codingAgent := agent.NewCodingAgent(sessionID, agentID, llmService)

	// 注册代码执行器作为工具（使用agent专属工作空间）
	codeExecutor := tools.NewCodeExecutor(workspaceDir, 30)
	if GlobalServices != nil && GlobalServices.ClawHubClient != nil {
		codeExecutor.SetClawHubClient(GlobalServices.ClawHubClient)
	}

	// 将代码执行器注册到CodingAgent的工具管理器
	toolManager := codingAgent.GetToolManager()
	toolManager.RegisterExecutor("code", codeExecutor)

	// 创建会话记录
	if sessionService != nil {
		err := sessionService.CreateSession(&domain.Session{
			ID:        sessionID,
			AgentID:   agentID,
			ChannelID: "cli",
			Status:    "active",
			Config:    map[string]interface{}{"workspace": workspaceDir},
		})
		if err != nil {
			fmt.Printf("警告：创建会话失败: %v\n", err)
		}
	}

	// 获取技能执行器
	var skillExecutor *application.SkillExecutor
	if GlobalServices != nil && GlobalServices.SkillExecutor != nil {
		skillExecutor = GlobalServices.SkillExecutor
	}

	// 获取意图分析配置
	var intentEnabled bool
	var intentThreshold float64
	var requireConfirmation bool
	if GlobalServices != nil && GlobalServices.Config != nil {
		intentEnabled = GlobalServices.Config.GetBool("intent.enabled")
		intentThreshold = GlobalServices.Config.GetFloat64("intent.threshold")
		requireConfirmation = GlobalServices.Config.GetBool("intent.require_confirmation")
	} else {
		intentEnabled = true
		intentThreshold = 0.7
		requireConfirmation = true
	}

	// 创建意图分析器
	intentAnalyzer := application.NewIntentAnalyzer(nil, nil)
	intentAnalyzer.SetThreshold(float64(intentThreshold))

	// 消息历史（用于意图分析的上下文）
	contextHistory := []string{}

	// 显示聊天界面
	fmt.Println(chatWithAgent)
	fmt.Println(chatEndConversation)
	fmt.Println()

	fmt.Printf("会话已创建，ID: %s\n\n", sessionID)

	// 聊天循环
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			fmt.Println("\n输入流已结束，正在退出...")
			fmt.Printf("对话已结束，会话 ID: %s\n", sessionID)
			return nil
		}
		input := strings.TrimSpace(scanner.Text())

		if strings.ToLower(input) == "exit" || strings.ToLower(input) == "quit" {
			fmt.Println(endingConversation)

			var title string
			if len(contextHistory) > 0 {
				firstUserMsg := ""
				for _, msg := range contextHistory {
					if strings.HasPrefix(msg, "用户: ") {
						firstUserMsg = strings.TrimPrefix(msg, "用户: ")
						break
					}
				}
				if firstUserMsg != "" {
					suggestedTitle := firstUserMsg
					if len(suggestedTitle) > 10 {
						suggestedTitle = suggestedTitle[:10]
					}
					fmt.Printf("\n建议标题：\"%s\"，是否使用此标题？(Y/n): ", suggestedTitle)
					var useDefault string
					fmt.Scanln(&useDefault)
					if strings.ToLower(useDefault) == "y" || useDefault == "" {
						title = suggestedTitle
					} else {
						fmt.Print("请输入会话标题：")
						fmt.Scanln(&title)
					}
				}
			}

			if title == "" {
				title = fmt.Sprintf("会话 %d", time.Now().Unix())
			}

			if sessionService != nil {
				var err error
				title, err = sessionService.GetUniqueTitle(title)
				if err != nil {
					fmt.Printf("警告：获取唯一标题失败: %v\n", err)
				}
				if err := sessionService.UpdateSessionTitle(sessionID, title); err != nil {
					fmt.Printf("警告：更新标题失败: %v\n", err)
				}
				if err := sessionService.CloseSession(sessionID); err != nil {
					fmt.Printf("警告：关闭会话失败: %v\n", err)
				}
			}

			fmt.Printf("\n对话已结束，会话 ID: %s，标题: %s\n", sessionID, title)
			return nil
		}

		if strings.ToLower(input) == "tools" {
			printToolsList(codingAgent.GetToolManager())
			continue
		}

		if strings.ToLower(input) == "flows" {
			ListFlows(c)
			continue
		}

		if input == "" {
			continue
		}

		var shouldTrigger bool
		var goal string
		if intentEnabled {
			var err error
			shouldTrigger, goal, err = intentAnalyzer.ShouldTrigger(input, contextHistory)
			if err != nil {
				fmt.Printf("意图分析错误: %v\n", err)
			}
		}

		if shouldTrigger {
			fmt.Printf("\n检测到任务流触发意图，置信度: 高\n")
			fmt.Printf("提取的目标: %s\n", goal)

			if requireConfirmation {
				fmt.Print("确认要创建任务流吗？(y/N): ")
				var confirm string
				fmt.Scanln(&confirm)
				if strings.ToLower(confirm) == "y" || strings.ToLower(confirm) == "yes" {
					CreateFlowWithGoal(sessionID, goal)
					continue
				} else {
					fmt.Println("已取消任务流创建\n")
				}
			} else {
				fmt.Println("自动创建任务流（配置为无需确认）...")
				CreateFlowWithGoal(sessionID, goal)
				continue
			}
		}

		if strings.HasPrefix(input, "{") && strings.HasSuffix(input, "}") {
			var toolCall struct {
				Tool   string                 `json:"tool"`
				Params map[string]interface{} `json:"params"`
			}
			if err := json.Unmarshal([]byte(input), &toolCall); err == nil && toolCall.Tool != "" {
				fmt.Println("正在执行工具调用...")

				if toolCall.Tool == "skill" && skillExecutor != nil {
					skillID, ok := toolCall.Params["skill_id"].(string)
					if !ok || skillID == "" {
						fmt.Println("错误：技能调用需要提供 skill_id 参数\n")
						continue
					}
					skillParams := make(map[string]interface{})
					for k, v := range toolCall.Params {
						if k != "skill_id" {
							skillParams[k] = v
						}
					}
					result, err := skillExecutor.ExecuteSkillLocal(skillID, skillParams)
					if err != nil {
						fmt.Printf("技能执行失败，请稍后再试\n\n")
					} else {
						status, _ := result["status"].(string)
						if status == "error" {
							message, _ := result["message"].(string)
							output, _ := result["output"].(string)
							fmt.Printf("执行结果:\n状态: %s\n消息: %s\n输出: %s\n\n", status, message, output)
						} else {
							output, _ := result["output"].(string)
							fmt.Printf("执行结果:\n%s\n\n", output)
						}
					}
				} else {
					toolCallObj := domain.ToolCall{
						Name:       toolCall.Tool,
						Parameters: toolCall.Params,
					}
					toolResult, err := codeExecutor.Execute(toolCallObj)
					if err != nil {
						fmt.Printf("工具执行失败，请稍后再试\n\n")
					} else {
						if toolResult.Error != "" {
							if toolResult.Result != nil && toolResult.Result != "" {
								fmt.Printf("执行结果:\n%s\n提示: %s\n\n", toolResult.Result, toolResult.Error)
							} else {
								fmt.Printf("提示: %s\n\n", toolResult.Error)
							}
						} else {
							fmt.Printf("执行结果:\n%s\n\n", toolResult.Result)
						}
					}
				}

				contextHistory = append(contextHistory, fmt.Sprintf("工具调用: %s", input))
				if len(contextHistory) > 10 {
					contextHistory = contextHistory[1:]
				}
				continue
			}
		}

		contextHistory = append(contextHistory, fmt.Sprintf("用户: %s", input))
		if len(contextHistory) > 10 {
			contextHistory = contextHistory[1:]
		}

		if sessionService != nil {
			if err := sessionService.RecordMessage(sessionID, map[string]interface{}{
				"role":    "user",
				"content": input,
				"time":    time.Now().Unix(),
			}); err != nil {
				fmt.Printf("警告：保存消息失败: %v\n", err)
			}
		}

		fmt.Println("🤔 正在思考...")

		response, err := codingAgent.Execute(input)
		if err != nil {
			fmt.Printf("执行失败: %v\n\n", err)
			continue
		}

		if response.Status == agent.StatusError {
			fmt.Printf("错误: %s\n\n", response.Error)
			continue
		}

		// 显示工具调用过程
		if len(response.ToolCalls) > 0 {
			fmt.Println("\n" + strings.Repeat("=", 60))
			fmt.Println("🛠️  工具调用过程:")
			fmt.Println(strings.Repeat("=", 60))
			for i, tc := range response.ToolCalls {
				fmt.Printf("\n📦 工具 #%d: %s\n", i+1, tc.ToolName)
				if tc.Arguments != "" {
					fmt.Printf("   参数: %s\n", tc.Arguments)
				}
				fmt.Printf("   结果: %v\n", tc.Result)
			}
			fmt.Println(strings.Repeat("=", 60))
		}

		// 显示思考结果
		if response.Content != "" {
			fmt.Printf("\n💬 回答:\n%s\n\n", response.Content)
		} else if len(response.ToolCalls) > 0 {
			fmt.Println()
		}

		if sessionService != nil {
			if err := sessionService.RecordMessage(sessionID, map[string]interface{}{
				"role":    "assistant",
				"content": response.Content,
				"time":    time.Now().Unix(),
			}); err != nil {
				fmt.Printf("警告：保存消息失败: %v\n", err)
			}
		}

		contextHistory = append(contextHistory, fmt.Sprintf("助手: %s", response.Content))
		if len(contextHistory) > 20 {
			contextHistory = contextHistory[len(contextHistory)-20:]
		}
	}
}

// CreateFlowWithGoal 根据目标创建任务流
func CreateFlowWithGoal(ownerKey, goal string) {
	flow, err := taskFlowService.CreateManagedFlow(ownerKey, "chat", goal)
	if err != nil {
		fmt.Printf("创建任务流失败: %v\n", err)
		return
	}

	fmt.Printf("任务流创建成功！\n")
	fmt.Printf("  Flow ID: %s\n", flow.FlowID)
	fmt.Printf("  目标: %s\n", flow.Goal)
	fmt.Printf("  状态: %s\n\n", flow.Status)

	fmt.Println("任务流已创建，等待调度执行...")
}

// buildSkillsPrompt 构建技能列表提示字符串
func buildSkillsPrompt(skills []*domain.Skill) string {
	if len(skills) == 0 {
		return "（无可用技能）"
	}

	var prompt strings.Builder
	for _, skill := range skills {
		prompt.WriteString("- ")
		prompt.WriteString(skill.ID)
		if skill.Name != "" {
			prompt.WriteString(" (")
			prompt.WriteString(skill.Name)
			prompt.WriteString(")")
		}
		if skill.Description != "" {
			prompt.WriteString(": ")
			desc := skill.Description
			if len(desc) > 50 {
				desc = desc[:50] + "..."
			}
			prompt.WriteString(desc)
		}
		prompt.WriteString("\n")
	}
	return prompt.String()
}

// Flows Commands
var flowStore = application.NewTaskFlowMemoryStore()

func init() {
	taskFlowService = application.NewTaskFlowService(flowStore, nil, nil)
}

var taskFlowService *application.TaskFlowService
