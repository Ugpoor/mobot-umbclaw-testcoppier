package cli

import (
	"github.com/urfave/cli/v2"
)

func GetCommands() []*cli.Command {
	return buildCommands()
}

func buildCommands() []*cli.Command {
	commands := []*cli.Command{
		BuildCommandWithAliases("help", []string{"h"}, "help", HelpCommand),
		BuildCommandWithAliases("version", []string{"v"}, "version", func(c *cli.Context) error {
			return VersionCommand(c)
		}),
		BuildCommand("chat", "chat", ChatCommand),
		BuildCommandWithSubcommands("tasks", "tasks", buildTasksSubcommands()),
		BuildCommand("setup", "setup", Setup),
		BuildCommand("onboard", "onboard", Onboard),
		BuildCommand("configure", "configure", Configure),
		BuildCommandWithSubcommands("gateway", "gateway", buildGatewaySubcommands()),
		BuildCommandWithSubcommands("skills", "skills", buildSkillsSubcommands()),
		BuildCommandWithSubcommands("secret-skill", "secret_skill", buildSecretSkillSubcommands()),
		BuildCommandWithSubcommands("plugin", "plugin", buildPluginSubcommands()),
		BuildCommandWithSubcommands("vector", "vector", buildVectorSubcommands()),
		BuildCommandWithSubcommands("config", "config", buildConfigSubcommands()),
		BuildCommandWithSubcommands("token", "token", buildTokenSubcommands()),
		BuildCommandWithSubcommands("message", "message", buildMessageSubcommands()),
		BuildCommandWithSubcommands("agent", "agent", buildAgentSubcommands()),
		BuildCommandWithSubcommands("agents", "agents", buildAgentsSubcommands()),
		BuildCommandWithSubcommands("acp", "acp", buildACPSubcommands()),
		BuildCommandWithSubcommands("mcp", "mcp", buildMCPSubcommands()),
		BuildCommandWithSubcommands("sessions", "sessions", buildSessionsSubcommands()),
		BuildCommandWithSubcommands("models", "models", buildModelsSubcommands()),
		BuildCommandWithSubcommands("memory", "memory", buildMemorySubcommands()),
		BuildCommandWithSubcommands("directory", "directory", buildDirectorySubcommands()),
		BuildCommandWithSubcommands("nodes", "nodes", buildNodesSubcommands()),
		BuildCommandWithSubcommands("devices", "devices", buildDevicesSubcommands()),
		BuildCommandWithSubcommands("node", "node", buildNodeSubcommands()),
		BuildCommandWithSubcommands("approvals", "approvals", buildApprovalsSubcommands()),
		BuildCommandWithSubcommands("security", "security", buildSecuritySubcommands()),
		BuildCommandWithSubcommands("secrets", "secrets", buildSecretsSubcommands()),
		BuildCommandWithSubcommands("tui", "tui", buildTUISubcommands()),
		BuildCommandWithSubcommands("tasks", "tasks", buildTasksSubcommands()),
		BuildCommandWithSubcommands("hooks", "hooks", buildHooksSubcommands()),
		BuildCommandWithSubcommands("pairing", "pairing", buildPairingSubcommands()),
		BuildCommandWithSubcommands("qr", "qr", buildQRSubcommands()),
		BuildCommandWithSubcommands("channels", "channels", buildChannelsSubcommands()),
		BuildCommandWithSubcommands("language", "language", buildLanguageSubcommands()),
		BuildCommandWithSubcommands("tmux", "tmux", buildTmuxSubcommands()),
		BuildCommandWithSubcommands("system", "system", buildSystemSubcommands()),
		BuildCommandWithSubcommands("flows", "flows", buildFlowsSubcommands()),
		BuildCommandWithSubcommands("heartbeat", "heartbeat", buildHeartbeatSubcommands()),
	}

	if isSchedulerEnabled() {
		commands = append(commands, BuildCommandWithSubcommands("scheduler", "scheduler", buildSchedulerSubcommands()))
	}

	return commands
}

func isSchedulerEnabled() bool {
	return false
}

func buildGatewaySubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("start", "start", StartGateway),
		BuildCommand("stop", "stop", StopGateway),
		BuildCommand("restart", "restart", RestartGateway),
		BuildCommand("status", "status_cmd", GatewayStatus),
		BuildCommand("config", "config_cmd", GatewayConfig),
		BuildCommandWithSubcommands("daemon", "daemon", buildDaemonSubcommands()),
	}
}

func buildDaemonSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("start", "start", StartDaemon),
		BuildCommand("stop", "stop", StopDaemon),
		BuildCommand("restart", "restart", RestartDaemon),
		BuildCommand("enable", "enable", EnableDaemon),
		BuildCommand("disable", "disable", DisableDaemon),
		BuildCommand("status", "status_cmd", DaemonStatus),
	}
}

func buildSkillsSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListSkills),
		BuildCommand("run", "run", RunSkill),
		BuildCommandWithFlags("upload", "upload", []cli.Flag{
			&cli.StringFlag{Name: "api-key", Aliases: []string{"k"}, Required: true, Usage: I18nFlagUsage("api-key")},
		}, UploadSkill),
		BuildCommandWithFlags("download", "download", []cli.Flag{
			&cli.StringFlag{Name: "api-key", Aliases: []string{"k"}, Required: true, Usage: I18nFlagUsage("api-key")},
		}, DownloadSkill),
		BuildCommand("search", "search", SearchSkill),
	}
}

func buildSecretSkillSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListSecretSkills),
		BuildCommandWithFlags("encrypt", "encrypt", []cli.Flag{
			&cli.StringFlag{Name: "output", Aliases: []string{"o"}, Required: true, Usage: I18nFlagUsage("output")},
			&cli.StringFlag{Name: "issuer-token", Aliases: []string{"it"}, Required: true, Usage: I18nFlagUsage("issuer-token")},
		}, EncryptSecretSkill),
		BuildCommandWithFlags("upload", "upload", []cli.Flag{
			&cli.StringFlag{Name: "issuer-token", Aliases: []string{"it"}, Required: true, Usage: I18nFlagUsage("issuer-token")},
		}, UploadSecretSkill),
		BuildCommandWithFlags("download", "download", []cli.Flag{
			&cli.StringFlag{Name: "token", Aliases: []string{"t"}, Required: true, Usage: I18nFlagUsage("token")},
		}, DownloadSecretSkill),
		BuildCommandWithFlags("share", "share", []cli.Flag{
			&cli.StringFlag{Name: "issuer-token", Aliases: []string{"it"}, Required: true, Usage: I18nFlagUsage("issuer-token")},
		}, ShareSecretSkill),
	}
}

func buildPluginSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListPlugins),
		BuildCommand("install", "install", InstallPlugin),
		BuildCommand("uninstall", "uninstall_plugin", UninstallPlugin),
	}
}

func buildVectorSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("add", "add", AddVector),
		BuildCommand("search", "search", SearchVector),
		BuildCommand("delete", "remove", DeleteVector),
	}
}

func buildConfigSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListConfig),
		BuildCommandWithFlags("set", "config_cmd", []cli.Flag{
			&cli.StringFlag{Name: "key", Required: true, Usage: I18nFlagUsage("key")},
			&cli.StringFlag{Name: "value", Required: true, Usage: I18nFlagUsage("value")},
		}, SetConfig),
		BuildCommandWithFlags("get", "config_cmd", []cli.Flag{
			&cli.StringFlag{Name: "key", Required: true, Usage: I18nFlagUsage("key")},
		}, GetConfig),
		BuildCommandWithSubcommands("intent", "intent", buildIntentSubcommands()),
	}
}

func buildIntentSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListIntentConfig),
		BuildCommandWithFlags("set", "config_cmd", []cli.Flag{
			&cli.BoolFlag{Name: "enabled", Usage: "Enable intent analysis"},
			&cli.Float64Flag{Name: "threshold", Usage: "Confidence threshold (0-1)"},
			&cli.BoolFlag{Name: "require-confirmation", Usage: "Require user confirmation before triggering"},
		}, SetIntentConfig),
	}
}

func buildTokenSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListTokens),
		BuildCommand("create", "add", CreateToken),
		BuildCommand("revoke", "remove", RevokeToken),
	}
}

func buildMessageSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListMessages),
		BuildCommand("status", "status_cmd", MessageStatus),
	}
}

func buildAgentSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("start", "start", StartAgent),
		BuildCommand("stop", "stop", StopAgent),
		BuildCommand("delete", "remove", DeleteAgent),
	}
}

func buildAgentsSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListAgents),
		BuildCommandWithFlags("create", "add", []cli.Flag{
			// 基本信息
			&cli.StringFlag{Name: "name", Required: true, Usage: "Agent name"},
			&cli.StringFlag{Name: "alias", Usage: "Agent alias"},
			&cli.StringFlag{Name: "description", Usage: "Agent description"},
			&cli.StringFlag{Name: "model", Usage: "Model alias to use"},
			
			// 工作空间设置
			&cli.StringFlag{Name: "workspace", Usage: "Workspace directory"},
			&cli.StringFlag{Name: "output-dir", Usage: "Output directory"},
			&cli.StringFlag{Name: "temp-dir", Usage: "Temporary directory"},
			
			// 资源访问控制
			&cli.StringSliceFlag{Name: "allow-dir", Usage: "Allowed directories (whitelist)"},
			&cli.StringSliceFlag{Name: "block-dir", Usage: "Blocked directories (blacklist)"},
			&cli.BoolFlag{Name: "allow-parent", Usage: "Allow access to parent directories"},
			&cli.BoolFlag{Name: "allow-symlinks", Usage: "Allow symbolic links"},
			
			// 文件权限
			&cli.BoolFlag{Name: "allow-read", Usage: "Allow file reading"},
			&cli.BoolFlag{Name: "allow-write", Usage: "Allow file writing"},
			&cli.BoolFlag{Name: "allow-delete", Usage: "Allow file deletion"},
			&cli.BoolFlag{Name: "allow-execute", Usage: "Allow file execution"},
			
			// 技能配置
			&cli.StringSliceFlag{Name: "skill", Usage: "Add skill to skill list"},
			&cli.StringSliceFlag{Name: "secret-skill", Usage: "Add secret skill to secret skill list"},
			&cli.BoolFlag{Name: "auto-load-skills", Usage: "Auto load skills"},
			&cli.IntFlag{Name: "skill-timeout", Usage: "Skill execution timeout in seconds"},
			
			// 沙盒配置
			&cli.BoolFlag{Name: "sandbox", Usage: "Enable sandbox mode"},
			&cli.StringFlag{Name: "sandbox-mode", Usage: "Sandbox mode: strict/relaxed/off"},
			&cli.BoolFlag{Name: "isolate-fs", Usage: "Isolate filesystem"},
			&cli.BoolFlag{Name: "isolate-network", Usage: "Isolate network"},
			&cli.BoolFlag{Name: "isolate-process", Usage: "Isolate process space"},
			
			// 环境变量传递
			&cli.StringSliceFlag{Name: "pass-env", Usage: "Environment variables to pass"},
			&cli.BoolFlag{Name: "pass-all-env", Usage: "Pass all environment variables"},
			&cli.StringSliceFlag{Name: "block-env", Usage: "Environment variables to block"},
			
			// 资源限制
			&cli.IntFlag{Name: "max-memory", Usage: "Maximum memory in MB"},
			&cli.Float64Flag{Name: "max-cpu", Usage: "Maximum CPU usage (0.0-1.0)"},
			&cli.IntFlag{Name: "max-files", Usage: "Maximum open files"},
			&cli.IntFlag{Name: "max-processes", Usage: "Maximum processes"},
			
			// Soul 配置
			&cli.StringFlag{Name: "soul-name", Usage: "Soul display name"},
			&cli.StringFlag{Name: "soul-emoji", Usage: "Soul emoji"},
			&cli.StringFlag{Name: "soul-theme", Usage: "Soul theme color"},
			&cli.StringFlag{Name: "soul-avatar", Usage: "Soul avatar path/URL"},
			&cli.StringFlag{Name: "soul-work-standard", Usage: "Soul work standard"},
			&cli.StringFlag{Name: "soul-main-dir", Usage: "Soul main directory"},
			&cli.StringFlag{Name: "soul-instructions", Usage: "Soul preset instructions"},
			&cli.StringFlag{Name: "soul-expertise", Usage: "Soul expertise field"},
			&cli.StringFlag{Name: "soul-format-style", Usage: "Soul output format style"},
		}, CreateAgent),
		BuildCommandWithFlags("update", "update agent attributes", []cli.Flag{
			&cli.StringFlag{Name: "name", Usage: "Agent name"},
			&cli.StringFlag{Name: "alias", Usage: "Agent alias"},
			&cli.StringFlag{Name: "description", Usage: "Agent description"},
			&cli.StringFlag{Name: "model", Usage: "Model alias to use"},
			&cli.StringFlag{Name: "workspace", Usage: "Workspace directory"},
			&cli.StringFlag{Name: "soulname", Usage: "Soul display name"},
			&cli.StringFlag{Name: "soulemoji", Usage: "Soul emoji"},
			&cli.StringSliceFlag{Name: "skill", Usage: "Add skill to skill list"},
			&cli.StringSliceFlag{Name: "secret-skill", Usage: "Add secret skill to secret skill list"},
		}, UpdateAgent),
		BuildCommand("delete", "remove", DeleteAgent),
		BuildCommand("start", "start", StartAgent),
		BuildCommand("stop", "stop", StopAgent),
	}
}

func buildACPSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("create", "add", CreateACP),
		BuildCommand("delete", "remove", DeleteACP),
		BuildCommand("list", "list", ListACP),
		BuildCommand("test", "test", TestACP),
	}
}

func buildMCPSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("add", "add", AddMCPServer),
		BuildCommand("remove", "remove", RemoveMCPServer),
		BuildCommand("list", "list", ListMCPServers),
		BuildCommand("clients", "list", ListMCPClients),
	}
}

func buildSessionsSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommandWithFlags("list", "list", []cli.Flag{
			&cli.StringFlag{
				Name:    "agent",
				Aliases: []string{"a"},
				Usage:   "Filter sessions by agent ID",
			},
		}, ListSessions),
		BuildCommand("delete", "remove", DeleteSession),
		BuildCommand("edit", "edit", EditSession),
		BuildCommand("view", "view", ViewSession),
	}
}

func buildModelsSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListModels),
		BuildCommandWithFlags("add", "add", []cli.Flag{
			&cli.StringFlag{
				Name:     "provider",
				Usage:    "LLM provider (openai, anthropic, google, azure, custom)",
				Required: true,
			},
			&cli.StringFlag{
				Name:     "model",
				Usage:    "Model name",
				Required: true,
			},
			&cli.StringFlag{
				Name:  "api-key",
				Usage: "API key for the provider",
			},
			&cli.StringFlag{
				Name:  "base-url",
				Usage: "Custom base URL for the provider",
			},
			&cli.StringFlag{
				Name:  "alias",
				Usage: "Model alias (default: <provider>/<model>)",
			},
			&cli.IntFlag{
				Name:  "context-window",
				Usage: "Context window size",
			},
			&cli.IntFlag{
				Name:  "max-tokens",
				Usage: "Max tokens per response",
			},
		}, AddModel),
		BuildCommand("delete", "delete", DeleteModel),
	}
}

func buildMemorySubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("add", "add", AddMemory),
		BuildCommand("delete", "remove", DeleteMemory),
		BuildCommand("clear", "remove", ClearMemory),
	}
}

func buildDirectorySubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListDirectory),
	}
}

func buildNodesSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListNodes),
		BuildCommand("add", "add", AddNode),
	}
}

func buildDevicesSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListDevices),
		BuildCommand("add", "add", AddDevice),
	}
}

func buildNodeSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("info", "list", NodeInfo),
		BuildCommand("start", "start", StartNode),
		BuildCommand("stop", "stop", StopNode),
		BuildCommand("restart", "restart", RestartNode),
	}
}

func buildApprovalsSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListApprovals),
	}
}

func buildSecuritySubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("audit", "list", SecurityAudit),
		BuildCommand("scan", "test", SecurityScan),
	}
}

func buildSecretsSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListSecrets),
		BuildCommand("add", "add", AddSecret),
	}
}

func buildTUISubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("dashboard", "dashboard", TUIDashboard),
		BuildCommand("config", "config", TUIConfig),
		BuildCommand("skills", "skills", TUISkills),
	}
}

func buildTasksSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListTasks),
		BuildCommandWithFlags("add", "add", []cli.Flag{
			&cli.StringFlag{Name: "name", Required: true, Usage: "Task name"},
			&cli.StringFlag{Name: "type", Required: true, Usage: "Task type: cron, one_shot, heartbeat, periodic"},
			&cli.StringFlag{Name: "schedule", Usage: "Cron expression (for cron type)"},
			&cli.IntFlag{Name: "interval", Usage: "Interval in seconds (for periodic/heartbeat type)"},
			&cli.StringFlag{Name: "action", Usage: "Action to execute"},
			&cli.StringFlag{Name: "topic", Usage: "UMB topic to publish"},
		}, AddTask),
		BuildCommand("get", "get", GetTask),
		BuildCommandWithFlags("update", "update", []cli.Flag{
			&cli.StringFlag{Name: "name", Usage: "Task name"},
			&cli.StringFlag{Name: "schedule", Usage: "Cron expression"},
			&cli.IntFlag{Name: "interval", Usage: "Interval in seconds"},
		}, UpdateTask),
		BuildCommand("delete", "delete", DeleteTask),
		BuildCommand("run", "run", RunTask),
		BuildCommand("cancel", "cancel", CancelTask),
	}
}

func buildSchedulerSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("start", "start", StartScheduler),
		BuildCommand("stop", "stop", StopScheduler),
		BuildCommand("status", "status", SchedulerStatus),
		BuildCommand("jobs", "jobs", ListSchedulerJobs),
		BuildCommand("get-job", "get_job", GetSchedulerJob),
		BuildCommandWithFlags("add-job", "add_job", []cli.Flag{
			&cli.StringFlag{Name: "name", Required: true, Usage: "Job name"},
			&cli.StringFlag{Name: "schedule", Required: true, Usage: "Cron schedule expression"},
			&cli.StringFlag{Name: "description", Usage: "Job description"},
			&cli.BoolFlag{Name: "enabled", Usage: "Enable job"},
		}, AddSchedulerJob),
		BuildCommandWithFlags("update-job", "update_job", []cli.Flag{
			&cli.StringFlag{Name: "name", Usage: "Job name"},
			&cli.StringFlag{Name: "schedule", Usage: "Cron schedule expression"},
			&cli.StringFlag{Name: "description", Usage: "Job description"},
			&cli.BoolFlag{Name: "enabled", Usage: "Enable job"},
		}, UpdateSchedulerJob),
		BuildCommand("remove-job", "remove_job", RemoveSchedulerJob),
		BuildCommand("run-job", "run_job", RunSchedulerJob),
	}
}

func buildHooksSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListHooks),
		BuildCommand("add", "add", AddHook),
		BuildCommand("enable", "enable", EnableHook),
		BuildCommand("disable", "disable", DisableHook),
	}
}

func buildPairingSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("start", "start", StartPairing),
	}
}

func buildQRSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("generate", "add", GenerateQR),
		BuildCommand("scan", "test", ScanQR),
	}
}

func buildChannelsSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListChannels),
		BuildCommand("add", "add", AddChannel),
		BuildCommand("delete", "remove", DeleteChannel),
		BuildCommand("enable", "enable", EnableChannel),
		BuildCommand("disable", "disable", DisableChannel),
	}
}

func buildLanguageSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("set", "config_cmd", SetLanguageCommand),
		BuildCommand("get", "list", GetLanguageCommand),
		BuildCommand("list", "list", ListLanguagesCommand),
	}
}

func buildTmuxSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListTmuxSessions),
		BuildCommand("create", "add", CreateTmuxSession),
	}
}

func buildSystemSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("info", "list", SystemInfo),
	}
}

func buildFlowsSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("list", "list", ListFlows),
		BuildCommandWithFlags("create", "create", []cli.Flag{
			&cli.StringFlag{Name: "goal", Required: true, Usage: "Flow goal/description"},
			&cli.StringFlag{Name: "owner", Usage: "Owner key"},
			&cli.StringFlag{Name: "controller", Usage: "Controller ID"},
		}, CreateFlow),
		BuildCommand("get", "get", GetFlow),
		BuildCommand("delete", "delete", DeleteFlow),
		BuildCommandWithFlags("run-task", "run_task", []cli.Flag{
			&cli.StringFlag{Name: "flow-id", Required: true, Usage: "Flow ID"},
			&cli.StringFlag{Name: "label", Required: true, Usage: "Task label"},
			&cli.StringFlag{Name: "task", Required: true, Usage: "Task name"},
			&cli.StringFlag{Name: "runtime", Usage: "Task runtime: cli, acp, subagent"},
			&cli.StringFlag{Name: "agent-id", Usage: "Agent ID"},
		}, RunTaskInFlow),
		BuildCommand("wait", "wait", SetFlowWaiting),
		BuildCommand("resume", "resume", ResumeFlow),
		BuildCommand("finish", "finish", FinishFlow),
		BuildCommand("cancel", "cancel", CancelFlow),
	}
}

func buildHeartbeatSubcommands() []*cli.Command {
	return []*cli.Command{
		BuildCommand("start", "start", StartHeartbeat),
		BuildCommand("stop", "stop", StopHeartbeat),
		BuildCommand("status", "status", HeartbeatStatus),
		BuildCommand("run", "run", RunHeartbeatOnce),
		BuildCommandWithFlags("config", "config", []cli.Flag{
			&cli.BoolFlag{Name: "enabled", Usage: "Enable heartbeat"},
			&cli.StringFlag{Name: "every", Usage: "Interval (e.g., 1h, 30m)"},
			&cli.StringFlag{Name: "prompt", Usage: "Heartbeat prompt"},
			&cli.StringFlag{Name: "target", Usage: "Target session"},
			&cli.StringFlag{Name: "model", Usage: "Model to use"},
			&cli.StringFlag{Name: "start-hour", Usage: "Active hours start (e.g., 09:00)"},
			&cli.StringFlag{Name: "end-hour", Usage: "Active hours end (e.g., 18:00)"},
			&cli.StringFlag{Name: "timezone", Usage: "Timezone"},
		}, ConfigureHeartbeat),
	}
}
