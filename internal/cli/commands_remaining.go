package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/i18n"
	"github.com/urfave/cli/v2"
)

// ListAgents 列出所有智能体
func ListAgents(c *cli.Context) error {
	lang := i18n.GetLanguage()
	agentService := GetAgentService()
	if agentService == nil {
		fmt.Println("Warning: Agent service not available")
		return nil
	}

	agents, err := agentService.ListAgents()
	if err != nil {
		fmt.Printf("Error listing agents: %v\n", err)
		return err
	}

	if len(agents) == 0 {
		fmt.Println(i18n.GetText("noAgentsFound", lang))
		return nil
	}

	fmt.Println(i18n.GetText("agents", lang))
	fmt.Println(strings.Repeat("-", 80))
	for _, agent := range agents {
		statusIndicator := "  "
		if agent.Status == "active" {
			statusIndicator = "✓ "
		}
		fmt.Printf("%sID: %s\n", statusIndicator, agent.ID)
		fmt.Printf("  Name: %s\n", agent.Name)
		fmt.Printf("  Status: %s\n", agent.Status)
		if agent.Alias != "" {
			fmt.Printf("  Alias: %s\n", agent.Alias)
		}
		fmt.Println()
	}
	return nil
}

// CreateAgent 创建智能体
func CreateAgent(c *cli.Context) error {
	lang := i18n.GetLanguage()
	name := c.String("name")
	if name == "" {
		return fmt.Errorf("name is required")
	}

	agentService := GetAgentService()
	if agentService == nil {
		fmt.Println("Warning: Agent service not available")
		return nil
	}

	agent := &domain.Agent{
		ID:          fmt.Sprintf("agent-%d", time.Now().UnixNano()),
		Name:        name,
		Type:        "default",
		Status:      "inactive",
		Alias:       c.String("alias"),
		Description: c.String("description"),
		Config:      make(map[string]interface{}),
	}

	if model := c.String("model"); model != "" {
		agent.Model = model
	}

	if workspace := c.String("workspace"); workspace != "" {
		agent.Workspace = workspace
	}

	if skills := c.StringSlice("skill"); len(skills) > 0 {
		if agent.Skills == nil {
			agent.Skills = &domain.AgentSkills{}
		}
		agent.Skills.SkillList = skills
	}

	if secretSkills := c.StringSlice("secret-skill"); len(secretSkills) > 0 {
		if agent.Skills == nil {
			agent.Skills = &domain.AgentSkills{}
		}
		agent.Skills.SecretSkillList = secretSkills
	}

	if soulName := c.String("soul-name"); soulName != "" {
		if agent.Soul == nil {
			agent.Soul = &domain.AgentSoul{}
		}
		agent.Soul.Name = soulName
	}

	if soulEmoji := c.String("soul-emoji"); soulEmoji != "" {
		if agent.Soul == nil {
			agent.Soul = &domain.AgentSoul{}
		}
		agent.Soul.Emoji = soulEmoji
	}

	err := agentService.CreateAgent(agent)
	if err != nil {
		fmt.Printf("Error creating agent: %v\n", err)
		return err
	}

	fmt.Println(i18n.GetText("agentCreated", lang))
	fmt.Printf("  ID: %s\n", agent.ID)
	fmt.Printf("  Name: %s\n", agent.Name)
	return nil
}

// UpdateAgent 更新智能体
func UpdateAgent(c *cli.Context) error {
	lang := i18n.GetLanguage()
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("agent ID is required")
	}

	agentService := GetAgentService()
	if agentService == nil {
		fmt.Println("Warning: Agent service not available")
		return nil
	}

	agent, err := agentService.GetAgent(id)
	if err != nil {
		fmt.Printf("Error getting agent: %v\n", err)
		return err
	}

	if name := c.String("name"); name != "" {
		agent.Name = name
	}

	if alias := c.String("alias"); alias != "" {
		agent.Alias = alias
	}

	if description := c.String("description"); description != "" {
		agent.Description = description
	}

	if model := c.String("model"); model != "" {
		agent.Model = model
	}

	if workspace := c.String("workspace"); workspace != "" {
		agent.Workspace = workspace
	}

	err = agentService.UpdateAgent(agent)
	if err != nil {
		fmt.Printf("Error updating agent: %v\n", err)
		return err
	}

	fmt.Println(i18n.GetText("agentUpdated", lang))
	return nil
}

// DeleteAgent 删除智能体
func DeleteAgent(c *cli.Context) error {
	lang := i18n.GetLanguage()
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("agent ID is required")
	}

	agentService := GetAgentService()
	if agentService == nil {
		fmt.Println("Warning: Agent service not available")
		return nil
	}

	err := agentService.DeleteAgent(id)
	if err != nil {
		fmt.Printf("Error deleting agent: %v\n", err)
		return err
	}

	fmt.Println(i18n.GetText("agentDeleted", lang))
	return nil
}

// StartAgent 启动智能体
func StartAgent(c *cli.Context) error {
	agentID := c.Args().First()
	if agentID == "" {
		return fmt.Errorf("agent id is required")
	}

	agentService := GetAgentService()
	if agentService == nil {
		fmt.Println("Warning: Agent service not available")
		return nil
	}

	_, err := agentService.GetAgent(agentID)
	if err != nil {
		fmt.Printf("Error: Could not find agent '%s': %v\n", agentID, err)
		return err
	}

	allAgents, err := agentService.ListAgents()
	var currentActiveAgent string
	if err == nil {
		for _, a := range allAgents {
			if a.Status == "active" {
				currentActiveAgent = a.ID
				break
			}
		}
	}

	fmt.Printf("Starting agent: %s\n", agentID)

	if currentActiveAgent != "" && currentActiveAgent != agentID {
		fmt.Printf("Stopping currently active agent: %s\n", currentActiveAgent)
	}

	err = agentService.StartAgent(agentID)
	if err != nil {
		fmt.Printf("Error starting agent: %v\n", err)
		return err
	}

	fmt.Printf("✓ Agent '%s' started successfully and is now active\n", agentID)
	return nil
}

// StopAgent 停止智能体
func StopAgent(c *cli.Context) error {
	agentID := c.Args().First()
	if agentID == "" {
		return fmt.Errorf("agent id is required")
	}

	agentService := GetAgentService()
	if agentService == nil {
		fmt.Println("Warning: Agent service not available")
		return nil
	}

	fmt.Printf("Stopping agent: %s\n", agentID)
	err := agentService.StopAgent(agentID)
	if err != nil {
		fmt.Printf("Error stopping agent: %v\n", err)
		return err
	}

	fmt.Printf("✓ Agent '%s' stopped successfully\n", agentID)
	return nil
}

// ==================== 任务管理命令 ====================
func ListTasks(c *cli.Context) error {
	fmt.Println("Listing tasks...")
	return nil
}

func AddTask(c *cli.Context) error {
	fmt.Println("Adding task...")
	return nil
}

func GetTask(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("task id is required")
	}
	fmt.Printf("Getting task: %s\n", id)
	return nil
}

func UpdateTask(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("task id is required")
	}
	fmt.Printf("Updating task: %s\n", id)
	return nil
}

func DeleteTask(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("task id is required")
	}
	fmt.Printf("Deleting task: %s\n", id)
	return nil
}

func RunTask(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("task id is required")
	}
	fmt.Printf("Running task: %s\n", id)
	return nil
}

func CancelTask(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("task id is required")
	}
	fmt.Printf("Canceling task: %s\n", id)
	return nil
}

// ==================== 技能管理命令 ====================
func ListSkills(c *cli.Context) error {
	fmt.Println("Listing skills...")
	return nil
}

func RunSkill(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("skill id is required")
	}
	fmt.Printf("Running skill: %s\n", id)
	return nil
}

func UploadSkill(c *cli.Context) error {
	fmt.Println("Uploading skill...")
	return nil
}

func DownloadSkill(c *cli.Context) error {
	fmt.Println("Downloading skill...")
	return nil
}

func SearchSkill(c *cli.Context) error {
	query := c.Args().First()
	if query == "" {
		return fmt.Errorf("search query is required")
	}
	fmt.Printf("Searching skills for: %s\n", query)
	return nil
}

func ListSecretSkills(c *cli.Context) error {
	fmt.Println("Listing secret skills...")
	return nil
}

func EncryptSecretSkill(c *cli.Context) error {
	fmt.Println("Encrypting secret skill...")
	return nil
}

func ShareSecretSkill(c *cli.Context) error {
	fmt.Println("Sharing secret skill...")
	return nil
}

// ==================== 插件管理命令 ====================
func ListPlugins(c *cli.Context) error {
	fmt.Println("Listing plugins...")
	return nil
}

func InstallPlugin(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("plugin name is required")
	}
	fmt.Printf("Installing plugin: %s\n", name)
	return nil
}

func UninstallPlugin(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("plugin name is required")
	}
	fmt.Printf("Uninstalling plugin: %s\n", name)
	return nil
}

// ==================== 配置管理命令 ====================
func ListConfig(c *cli.Context) error {
	fmt.Println("Listing config...")
	return nil
}

func SetConfig(c *cli.Context) error {
	key := c.String("key")
	value := c.String("value")
	if key == "" || value == "" {
		return fmt.Errorf("key and value are required")
	}
	fmt.Printf("Setting config: %s = %s\n", key, value)
	return nil
}

func GetConfig(c *cli.Context) error {
	key := c.String("key")
	if key == "" {
		return fmt.Errorf("key is required")
	}
	fmt.Printf("Getting config: %s\n", key)
	return nil
}

func ListIntentConfig(c *cli.Context) error {
	fmt.Println("Listing intent config...")
	return nil
}

func SetIntentConfig(c *cli.Context) error {
	fmt.Println("Setting intent config...")
	return nil
}

// ==================== Token 管理命令 ====================
func ListTokens(c *cli.Context) error {
	fmt.Println("Listing tokens...")
	return nil
}

func CreateToken(c *cli.Context) error {
	fmt.Println("Creating token...")
	return nil
}

func RevokeToken(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("token id is required")
	}
	fmt.Printf("Revoking token: %s\n", id)
	return nil
}

// ==================== 网关管理命令 ====================
func StartGateway(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("gateway id is required")
	}
	fmt.Printf("Starting gateway: %s\n", id)
	return nil
}

func StopGateway(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("gateway id is required")
	}
	fmt.Printf("Stopping gateway: %s\n", id)
	return nil
}

func RestartGateway(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("gateway id is required")
	}
	fmt.Printf("Restarting gateway: %s\n", id)
	return nil
}

func GatewayStatus(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("gateway id is required")
	}
	fmt.Printf("Gateway status for %s: ...\n", id)
	return nil
}

func GatewayConfig(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("gateway id is required")
	}
	fmt.Printf("Gateway config for %s: ...\n", id)
	return nil
}

func StartDaemon(c *cli.Context) error {
	fmt.Println("Starting daemon...")
	return nil
}

func StopDaemon(c *cli.Context) error {
	fmt.Println("Stopping daemon...")
	return nil
}

func RestartDaemon(c *cli.Context) error {
	fmt.Println("Restarting daemon...")
	return nil
}

func EnableDaemon(c *cli.Context) error {
	fmt.Println("Enabling daemon...")
	return nil
}

func DisableDaemon(c *cli.Context) error {
	fmt.Println("Disabling daemon...")
	return nil
}

func DaemonStatus(c *cli.Context) error {
	fmt.Println("Daemon status...")
	return nil
}

// ==================== 语言设置命令 ====================
func SetLanguageCommand(c *cli.Context) error {
	lang := c.Args().First()
	if lang == "" {
		return fmt.Errorf("language is required")
	}
	fmt.Printf("Setting language to: %s\n", lang)
	return nil
}

func GetLanguageCommand(c *cli.Context) error {
	fmt.Println("Getting current language...")
	return nil
}

func ListLanguagesCommand(c *cli.Context) error {
	fmt.Println("Listing available languages...")
	return nil
}

// ==================== 调度器命令 ====================
func StartScheduler(c *cli.Context) error {
	fmt.Println("Starting scheduler...")
	return nil
}

func StopScheduler(c *cli.Context) error {
	fmt.Println("Stopping scheduler...")
	return nil
}

func ListSchedulerJobs(c *cli.Context) error {
	fmt.Println("Listing scheduler jobs...")
	return nil
}

func GetSchedulerJob(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("job id is required")
	}
	fmt.Printf("Getting scheduler job: %s\n", id)
	return nil
}

func AddSchedulerJob(c *cli.Context) error {
	fmt.Println("Adding scheduler job...")
	return nil
}

func UpdateSchedulerJob(c *cli.Context) error {
	fmt.Println("Updating scheduler job...")
	return nil
}

func RemoveSchedulerJob(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("job id is required")
	}
	fmt.Printf("Removing scheduler job: %s\n", id)
	return nil
}

func RunSchedulerJob(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("job id is required")
	}
	fmt.Printf("Running scheduler job: %s\n", id)
	return nil
}

// ==================== 心跳命令 ====================
func StartHeartbeat(c *cli.Context) error {
	fmt.Println("Starting heartbeat...")
	return nil
}

func StopHeartbeat(c *cli.Context) error {
	fmt.Println("Stopping heartbeat...")
	return nil
}

func HeartbeatStatus(c *cli.Context) error {
	fmt.Println("Heartbeat status...")
	return nil
}

func RunHeartbeatOnce(c *cli.Context) error {
	fmt.Println("Running heartbeat once...")
	return nil
}

func ConfigureHeartbeat(c *cli.Context) error {
	fmt.Println("Configuring heartbeat...")
	return nil
}

// ==================== 流程命令 ====================
func ListFlows(c *cli.Context) error {
	fmt.Println("Listing flows...")
	return nil
}

func CreateFlow(c *cli.Context) error {
	goal := c.String("goal")
	if goal == "" {
		return fmt.Errorf("goal is required")
	}
	fmt.Printf("Creating flow with goal: %s\n", goal)
	return nil
}

func GetFlow(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("flow id is required")
	}
	fmt.Printf("Getting flow: %s\n", id)
	return nil
}

func DeleteFlow(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("flow id is required")
	}
	fmt.Printf("Deleting flow: %s\n", id)
	return nil
}

func RunTaskInFlow(c *cli.Context) error {
	fmt.Println("Running task in flow...")
	return nil
}

func SetFlowWaiting(c *cli.Context) error {
	fmt.Println("Setting flow to waiting...")
	return nil
}

func ResumeFlow(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("flow id is required")
	}
	fmt.Printf("Resuming flow: %s\n", id)
	return nil
}

func FinishFlow(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("flow id is required")
	}
	fmt.Printf("Finishing flow: %s\n", id)
	return nil
}

func CancelFlow(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("flow id is required")
	}
	fmt.Printf("Canceling flow: %s\n", id)
	return nil
}

// ==================== 其他命令 ====================
func ListSessions(c *cli.Context) error {
	fmt.Println("Listing sessions...")
	return nil
}

func DeleteSession(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("session id is required")
	}
	fmt.Printf("Deleting session: %s\n", id)
	return nil
}

func EditSession(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("session id is required")
	}
	fmt.Printf("Editing session: %s\n", id)
	return nil
}

func ViewSession(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("session id is required")
	}
	fmt.Printf("Viewing session: %s\n", id)
	return nil
}


