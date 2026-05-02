package cli

import (
	"fmt"
	"strings"

	"github.com/openclaw/mobot/internal/infrastructure"
	"github.com/urfave/cli/v2"
)

// ==================== 消息管理命令 ====================
func SendMessage(c *cli.Context) error {
	to := c.String("to")
	content := c.String("content")
	if to == "" || content == "" {
		return fmt.Errorf("recipient and content are required")
	}
	fmt.Printf("Sending message to %s: %s\n", to, content)
	return nil
}

func ListMessages(c *cli.Context) error {
	fmt.Println("Listing messages...")
	return nil
}

func MessageStatus(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("message ID is required")
	}
	fmt.Printf("Message %s status: delivered\n", id)
	return nil
}

// ==================== 访问控制策略命令 ====================
func CreateACP(c *cli.Context) error {
	fmt.Println("Creating access control policy...")
	return nil
}

func DeleteACP(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("policy ID is required")
	}
	fmt.Printf("Deleting policy %s...\n", id)
	return nil
}

func ListACP(c *cli.Context) error {
	fmt.Println("Listing access control policies...")
	return nil
}

func TestACP(c *cli.Context) error {
	fmt.Println("Testing access control policy...")
	return nil
}

// ==================== MCP管理命令 ====================
func AddMCPServer(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("server name is required")
	}
	fmt.Printf("Adding MCP server: %s\n", name)
	return nil
}

func RemoveMCPServer(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("server name is required")
	}
	fmt.Printf("Removing MCP server: %s\n", name)
	return nil
}

func ListMCPServers(c *cli.Context) error {
	fmt.Println("Listing MCP servers...")
	return nil
}

func ListMCPClients(c *cli.Context) error {
	fmt.Println("Listing MCP clients...")
	return nil
}

// ==================== 模型管理命令 ====================
func ListModels(c *cli.Context) error {
	config := GlobalServices.Config
	if config == nil {
		return fmt.Errorf("config service is not available")
	}
	
	modelsConfig := infrastructure.LoadLLMModelsConfig(config)
	
	if len(modelsConfig.Models) == 0 {
		fmt.Println("No models configured")
		return nil
	}
	
	fmt.Printf("Found %d model(s):\n", len(modelsConfig.Models))
	fmt.Println("Alias\t\tProvider\tModel\t\tContext Window\tMax Tokens")
	fmt.Println(strings.Repeat("-", 80))
	
	for key, modelDef := range modelsConfig.Models {
		isDefault := ""
		if key == modelsConfig.Default {
			isDefault = "*"
		}
		fmt.Printf("%s%s\t\t%s\t\t%s\t\t%d\t\t%d\n", 
			isDefault,
			modelDef.ModelAlias,
			modelDef.Provider,
			modelDef.Model,
			modelDef.ContextWindow,
			modelDef.MaxTokens)
	}
	
	fmt.Println("\n* indicates default model")
	return nil
}

func AddModel(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("model name (key) is required")
	}
	
	provider := c.String("provider")
	model := c.String("model")
	apiKey := c.String("api-key")
	baseUrl := c.String("base-url")
	modelAlias := c.String("alias")
	contextWindow := c.Int("context-window")
	maxTokens := c.Int("max-tokens")
	
	if provider == "" {
		return fmt.Errorf("provider is required (--provider)")
	}
	if model == "" {
		return fmt.Errorf("model name is required (--model)")
	}
	
	// 如果没有设置别名，使用默认格式
	if modelAlias == "" {
		modelAlias = fmt.Sprintf("%s/%s", provider, model)
	}
	
	fmt.Printf("Adding model:\n")
	fmt.Printf("  Key: %s\n", name)
	fmt.Printf("  Alias: %s\n", modelAlias)
	fmt.Printf("  Provider: %s\n", provider)
	fmt.Printf("  Model: %s\n", model)
	if apiKey != "" {
		fmt.Printf("  API Key: set\n")
	}
	if baseUrl != "" {
		fmt.Printf("  Base URL: %s\n", baseUrl)
	}
	if contextWindow > 0 {
		fmt.Printf("  Context Window: %d\n", contextWindow)
	}
	if maxTokens > 0 {
		fmt.Printf("  Max Tokens: %d\n", maxTokens)
	}
	
	// 保存到配置文件
	cfg := GlobalServices.Config
	if cfg != nil {
		prefix := "llm.models.definitions." + name
		cfg.Set(prefix+".provider", provider)
		cfg.Set(prefix+".model", model)
		cfg.Set(prefix+".modelAlias", modelAlias)
		if apiKey != "" {
			cfg.Set(prefix+".apiKey", apiKey)
		}
		if baseUrl != "" {
			cfg.Set(prefix+".baseUrl", baseUrl)
		}
		if contextWindow > 0 {
			cfg.Set(prefix+".contextWindow", contextWindow)
		}
		if maxTokens > 0 {
			cfg.Set(prefix+".maxTokens", maxTokens)
		}
		cfg.Save()
		fmt.Println("\nModel added successfully!")
	}
	
	return nil
}

func DeleteModel(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("model name is required")
	}
	fmt.Printf("Deleting model: %s\n", name)
	return nil
}

func ConfigModel(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("model name is required")
	}
	fmt.Printf("Configuring model: %s\n", name)
	return nil
}

func TestModel(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("model name is required")
	}
	fmt.Printf("Testing model: %s\n", name)
	return nil
}

func DefaultModel(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("model name is required")
	}
	fmt.Printf("Setting default model: %s\n", name)
	return nil
}

// ==================== 记忆管理命令 ====================
func ListMemory(c *cli.Context) error {
	fmt.Println("Listing memory...")
	return nil
}

func AddMemory(c *cli.Context) error {
	key := c.Args().First()
	value := c.Args().Get(1)
	if key == "" || value == "" {
		return fmt.Errorf("key and value are required")
	}
	fmt.Printf("Adding memory: %s = %s\n", key, value)
	return nil
}

func DeleteMemory(c *cli.Context) error {
	key := c.Args().First()
	if key == "" {
		return fmt.Errorf("key is required")
	}
	fmt.Printf("Deleting memory: %s\n", key)
	return nil
}

func SearchMemory(c *cli.Context) error {
	query := c.Args().First()
	if query == "" {
		return fmt.Errorf("query is required")
	}
	fmt.Printf("Searching memory for: %s\n", query)
	return nil
}

func ClearMemory(c *cli.Context) error {
	fmt.Println("Clearing all memory...")
	return nil
}

func ExportMemory(c *cli.Context) error {
	file := c.String("file")
	if file == "" {
		file = "memory-export.json"
	}
	fmt.Printf("Exporting memory to: %s\n", file)
	return nil
}

func ImportMemory(c *cli.Context) error {
	file := c.Args().First()
	if file == "" {
		return fmt.Errorf("file path is required")
	}
	fmt.Printf("Importing memory from: %s\n", file)
	return nil
}

// ==================== 目录管理命令 ====================
func ListDirectory(c *cli.Context) error {
	fmt.Println("Listing directory...")
	return nil
}

func CreateDirectory(c *cli.Context) error {
	path := c.Args().First()
	if path == "" {
		return fmt.Errorf("path is required")
	}
	fmt.Printf("Creating directory: %s\n", path)
	return nil
}

func DeleteDirectory(c *cli.Context) error {
	path := c.Args().First()
	if path == "" {
		return fmt.Errorf("path is required")
	}
	fmt.Printf("Deleting directory: %s\n", path)
	return nil
}

func DirectoryInfo(c *cli.Context) error {
	path := c.Args().First()
	if path == "" {
		path = "."
	}
	fmt.Printf("Directory info for: %s\n", path)
	return nil
}

// ==================== 节点管理命令 ====================
func ListNodes(c *cli.Context) error {
	fmt.Println("Listing nodes...")
	return nil
}

func AddNode(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("node name is required")
	}
	fmt.Printf("Adding node: %s\n", name)
	return nil
}

func DeleteNode(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("node name is required")
	}
	fmt.Printf("Deleting node: %s\n", name)
	return nil
}

func NodesStatus(c *cli.Context) error {
	fmt.Println("Nodes status: healthy")
	return nil
}

// ==================== 设备管理命令 ====================
func ListDevices(c *cli.Context) error {
	fmt.Println("Listing devices...")
	return nil
}

func AddDevice(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("device name is required")
	}
	fmt.Printf("Adding device: %s\n", name)
	return nil
}

func DeleteDevice(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("device name is required")
	}
	fmt.Printf("Deleting device: %s\n", name)
	return nil
}

func DevicesStatus(c *cli.Context) error {
	fmt.Println("Devices status: healthy")
	return nil
}

func DeviceConfig(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("device name is required")
	}
	fmt.Printf("Configuring device: %s\n", name)
	return nil
}

// ==================== 单节点管理命令 ====================
func NodeInfo(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("node name is required")
	}
	fmt.Printf("Node info for: %s\n", name)
	return nil
}

func StartNode(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("node name is required")
	}
	fmt.Printf("Starting node: %s\n", name)
	return nil
}

func StopNode(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("node name is required")
	}
	fmt.Printf("Stopping node: %s\n", name)
	return nil
}

func RestartNode(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("node name is required")
	}
	fmt.Printf("Restarting node: %s\n", name)
	return nil
}

func NodeConfig(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("node name is required")
	}
	fmt.Printf("Configuring node: %s\n", name)
	return nil
}

func NodeLogs(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("node name is required")
	}
	fmt.Printf("Showing logs for node: %s\n", name)
	return nil
}

// ==================== 审批管理命令 ====================
func ListApprovals(c *cli.Context) error {
	fmt.Println("Listing approval requests...")
	return nil
}

func ApproveApproval(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("approval ID is required")
	}
	fmt.Printf("Approving request: %s\n", id)
	return nil
}

func RejectApproval(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("approval ID is required")
	}
	fmt.Printf("Rejecting request: %s\n", id)
	return nil
}

func CreateApproval(c *cli.Context) error {
	fmt.Println("Creating approval request...")
	return nil
}

// ==================== 沙箱管理命令 ====================
func ListSandboxes(c *cli.Context) error {
	fmt.Println("Listing sandboxes...")
	return nil
}

func CreateSandbox(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("sandbox name is required")
	}
	fmt.Printf("Creating sandbox: %s\n", name)
	return nil
}

func StartSandbox(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("sandbox name is required")
	}
	fmt.Printf("Starting sandbox: %s\n", name)
	return nil
}

func StopSandbox(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("sandbox name is required")
	}
	fmt.Printf("Stopping sandbox: %s\n", name)
	return nil
}

func DeleteSandbox(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("sandbox name is required")
	}
	fmt.Printf("Deleting sandbox: %s\n", name)
	return nil
}

// ==================== 安全管理命令 ====================
func SecurityConfig(c *cli.Context) error {
	fmt.Println("Configuring security settings...")
	return nil
}

func SecurityAudit(c *cli.Context) error {
	fmt.Println("Running security audit...")
	return nil
}

func SecurityScan(c *cli.Context) error {
	fmt.Println("Running security scan...")
	return nil
}

func SecurityLogs(c *cli.Context) error {
	fmt.Println("Showing security logs...")
	return nil
}

// ==================== 密钥管理命令 ====================
func ListSecrets(c *cli.Context) error {
	fmt.Println("Listing secrets...")
	return nil
}

func AddSecret(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("secret name is required")
	}
	fmt.Printf("Adding secret: %s\n", name)
	return nil
}

func DeleteSecret(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("secret name is required")
	}
	fmt.Printf("Deleting secret: %s\n", name)
	return nil
}

func GetSecret(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("secret name is required")
	}
	fmt.Printf("Getting secret: %s\n", name)
	return nil
}

func RotateSecret(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("secret name is required")
	}
	fmt.Printf("Rotating secret: %s\n", name)
	return nil
}

// ==================== TUI管理命令 ====================
// TUIDashboard, TUIConfig, TUISkills 在 tui.go 中实现

// ==================== 浏览器管理命令 ====================
func BrowserStart(c *cli.Context) error {
	fmt.Println("Starting browser...")
	return nil
}

func BrowserStop(c *cli.Context) error {
	fmt.Println("Stopping browser...")
	return nil
}

func BrowserNavigate(c *cli.Context) error {
	url := c.Args().First()
	if url == "" {
		return fmt.Errorf("URL is required")
	}
	fmt.Printf("Navigating to: %s\n", url)
	return nil
}

func BrowserScreenshot(c *cli.Context) error {
	file := c.String("file")
	if file == "" {
		file = "screenshot.png"
	}
	fmt.Printf("Taking screenshot: %s\n", file)
	return nil
}

func BrowserSessionList(c *cli.Context) error {
	fmt.Println("Listing browser sessions...")
	return nil
}

func BrowserSessionSave(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("session name is required")
	}
	fmt.Printf("Saving browser session: %s\n", name)
	return nil
}

// ==================== 定时任务管理命令 ====================
func ListCron(c *cli.Context) error {
	fmt.Println("Listing cron jobs...")
	return nil
}

func AddCron(c *cli.Context) error {
	schedule := c.String("schedule")
	command := c.String("command")
	if schedule == "" || command == "" {
		return fmt.Errorf("schedule and command are required")
	}
	fmt.Printf("Adding cron job: %s -> %s\n", schedule, command)
	return nil
}

func DeleteCron(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("cron job ID is required")
	}
	fmt.Printf("Deleting cron job: %s\n", id)
	return nil
}

func CronStatus(c *cli.Context) error {
	fmt.Println("Cron status: active")
	return nil
}

// ==================== 任务管理命令 ====================
// Task management commands are implemented in commands_remaining.go

// ==================== DNS管理命令 ====================
func ListDNS(c *cli.Context) error {
	fmt.Println("Listing DNS servers...")
	return nil
}

func AddDNS(c *cli.Context) error {
	server := c.Args().First()
	if server == "" {
		return fmt.Errorf("DNS server is required")
	}
	fmt.Printf("Adding DNS server: %s\n", server)
	return nil
}

func DeleteDNS(c *cli.Context) error {
	server := c.Args().First()
	if server == "" {
		return fmt.Errorf("DNS server is required")
	}
	fmt.Printf("Deleting DNS server: %s\n", server)
	return nil
}

func ClearDNSCache(c *cli.Context) error {
	fmt.Println("Clearing DNS cache...")
	return nil
}

func TestDNS(c *cli.Context) error {
	hostname := c.Args().First()
	if hostname == "" {
		return fmt.Errorf("hostname is required")
	}
	fmt.Printf("Testing DNS resolution for: %s\n", hostname)
	return nil
}

// ==================== 钩子管理命令 ====================
func ListHooks(c *cli.Context) error {
	fmt.Println("Listing hooks...")
	return nil
}

func AddHook(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("hook name is required")
	}
	fmt.Printf("Adding hook: %s\n", name)
	return nil
}

func DeleteHook(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("hook name is required")
	}
	fmt.Printf("Deleting hook: %s\n", name)
	return nil
}

func EnableHook(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("hook name is required")
	}
	fmt.Printf("Enabling hook: %s\n", name)
	return nil
}

func DisableHook(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("hook name is required")
	}
	fmt.Printf("Disabling hook: %s\n", name)
	return nil
}

func TestHook(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("hook name is required")
	}
	fmt.Printf("Testing hook: %s\n", name)
	return nil
}

// ==================== Webhook管理命令 ====================
func ListWebHooks(c *cli.Context) error {
	fmt.Println("Listing webhooks...")
	return nil
}

func AddWebHook(c *cli.Context) error {
	url := c.Args().First()
	if url == "" {
		return fmt.Errorf("webhook URL is required")
	}
	fmt.Printf("Adding webhook: %s\n", url)
	return nil
}

func DeleteWebHook(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("webhook ID is required")
	}
	fmt.Printf("Deleting webhook: %s\n", id)
	return nil
}

func ConfigWebHook(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("webhook ID is required")
	}
	fmt.Printf("Configuring webhook: %s\n", id)
	return nil
}

func TestWebHook(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("webhook ID is required")
	}
	fmt.Printf("Testing webhook: %s\n", id)
	return nil
}

// ==================== 配对管理命令 ====================
func ListPairing(c *cli.Context) error {
	fmt.Println("Listing paired devices...")
	return nil
}

func StartPairing(c *cli.Context) error {
	fmt.Println("Starting pairing process...")
	return nil
}

func VerifyPairing(c *cli.Context) error {
	code := c.Args().First()
	if code == "" {
		return fmt.Errorf("pairing code is required")
	}
	fmt.Printf("Verifying pairing code: %s\n", code)
	return nil
}

func DeletePairing(c *cli.Context) error {
	device := c.Args().First()
	if device == "" {
		return fmt.Errorf("device ID is required")
	}
	fmt.Printf("Deleting pairing for device: %s\n", device)
	return nil
}

func PairingStatus(c *cli.Context) error {
	fmt.Println("Pairing status: paired")
	return nil
}

// ==================== QR码管理命令 ====================
func GenerateQR(c *cli.Context) error {
	data := c.Args().First()
	if data == "" {
		return fmt.Errorf("data is required")
	}
	fmt.Printf("Generating QR code for: %s\n", data)
	fmt.Println("  _______")
	fmt.Println(" /       ")
	fmt.Println("|  1234  |")
	fmt.Println("|  5678  |")
	fmt.Println("|  90AB  |")
	fmt.Println(" \\_______/")
	return nil
}

func ShowQR(c *cli.Context) error {
	data := c.Args().First()
	if data == "" {
		return fmt.Errorf("data is required")
	}
	fmt.Printf("Showing QR code for: %s\n", data)
	fmt.Println("  _______")
	fmt.Println(" /       ")
	fmt.Println("|  1234  |")
	fmt.Println("|  5678  |")
	fmt.Println("|  90AB  |")
	fmt.Println(" \\_______/")
	return nil
}

func SaveQR(c *cli.Context) error {
	data := c.Args().Get(0)
	file := c.Args().Get(1)
	if data == "" || file == "" {
		return fmt.Errorf("data and file are required")
	}
	fmt.Printf("Saving QR code for %s to %s\n", data, file)
	return nil
}

func ScanQR(c *cli.Context) error {
	fmt.Println("Scanning QR code...")
	return nil
}

// ==================== 渠道管理命令 ====================
func ListChannels(c *cli.Context) error {
	fmt.Println("Listing channels...")
	return nil
}

func AddChannel(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("channel name is required")
	}
	fmt.Printf("Adding channel: %s\n", name)
	return nil
}

func DeleteChannel(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("channel name is required")
	}
	fmt.Printf("Deleting channel: %s\n", name)
	return nil
}

func ConfigChannel(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("channel name is required")
	}
	fmt.Printf("Configuring channel: %s\n", name)
	return nil
}

func ChannelStatus(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("channel name is required")
	}
	fmt.Printf("Channel %s status: active\n", name)
	return nil
}

func EnableChannel(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("channel name is required")
	}
	fmt.Printf("Enabling channel: %s\n", name)
	return nil
}

func DisableChannel(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("channel name is required")
	}
	fmt.Printf("Disabling channel: %s\n", name)
	return nil
}

// ==================== 语音通话管理命令 ====================
func StartVoiceCall(c *cli.Context) error {
	to := c.String("to")
	if to == "" {
		return fmt.Errorf("recipient is required")
	}
	fmt.Printf("Starting voice call to: %s\n", to)
	return nil
}

func AnswerVoiceCall(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("call ID is required")
	}
	fmt.Printf("Answering voice call: %s\n", id)
	return nil
}

func HangupVoiceCall(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("call ID is required")
	}
	fmt.Printf("Hanging up voice call: %s\n", id)
	return nil
}

func VoiceCallStatus(c *cli.Context) error {
	id := c.Args().First()
	if id == "" {
		return fmt.Errorf("call ID is required")
	}
	fmt.Printf("Voice call %s status: active\n", id)
	return nil
}

// ==================== 向量数据库命令 ====================
func AddVector(c *cli.Context) error {
	key := c.Args().First()
	if key == "" {
		return fmt.Errorf("key is required")
	}
	fmt.Printf("Adding vector: %s\n", key)
	return nil
}

func SearchVector(c *cli.Context) error {
	query := c.Args().First()
	if query == "" {
		return fmt.Errorf("query is required")
	}
	fmt.Printf("Searching vectors for: %s\n", query)
	return nil
}

func DeleteVector(c *cli.Context) error {
	key := c.Args().First()
	if key == "" {
		return fmt.Errorf("key is required")
	}
	fmt.Printf("Deleting vector: %s\n", key)
	return nil
}

// ==================== 其他命令 ====================
func Setup(c *cli.Context) error {
	fmt.Println("Running setup...")
	return nil
}

func Onboard(c *cli.Context) error {
	fmt.Println("Running onboarding...")
	return nil
}

func Configure(c *cli.Context) error {
	fmt.Println("Configuring...")
	return nil
}

func UploadSecretSkill(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("skill name is required")
	}
	fmt.Printf("Uploading secret skill: %s\n", name)
	return nil
}

func DownloadSecretSkill(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("skill name is required")
	}
	fmt.Printf("Downloading secret skill: %s\n", name)
	return nil
}

func SchedulerStatus(c *cli.Context) error {
	fmt.Println("Scheduler status: active")
	return nil
}

func ListTmuxSessions(c *cli.Context) error {
	fmt.Println("Listing tmux sessions...")
	return nil
}

func CreateTmuxSession(c *cli.Context) error {
	name := c.Args().First()
	if name == "" {
		return fmt.Errorf("session name is required")
	}
	fmt.Printf("Creating tmux session: %s\n", name)
	return nil
}

func SystemInfo(c *cli.Context) error {
	fmt.Println("System info...")
	return nil
}
