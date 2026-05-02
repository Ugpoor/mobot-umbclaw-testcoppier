package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/urfave/cli/v2"
	"github.com/openclaw/mobot/internal/application"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/i18n"
	"github.com/openclaw/mobot/internal/umb"
)

func TUIDashboard(c *cli.Context) error {
	return runTUI(c, "dashboard")
}

func TUIConfig(c *cli.Context) error {
	return runTUI(c, "config")
}

func TUISkills(c *cli.Context) error {
	return runTUI(c, "skills")
}

func runTUI(c *cli.Context, mode string) error {
	agentService := GetAgentService()
	sessionService := GetSessionService()
	channelService := GetChannelService()
	gatewayService := GetGatewayService()

	if agentService == nil || sessionService == nil || channelService == nil {
		return fmt.Errorf(i18n.GetText("serviceNotAvailable", i18n.GetLanguage(), "required"))
	}

	lang := i18n.GetLanguage()

	fmt.Println(i18n.GetText("welcome", lang))
	fmt.Printf(i18n.GetText("mode", lang), mode)
	fmt.Println()
	fmt.Println(i18n.GetText("pressCtrlC", lang))
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		if input == "exit" || input == "quit" {
			break
		}

		if input == "help" {
			printHelp()
			continue
		}

		if input == "agents" {
			listAgents(agentService)
			continue
		}

		if input == "channels" {
			listChannels(channelService)
			continue
		}

		if input == "sessions" {
			listSessions(sessionService)
			continue
		}

		if input == "gateways" {
			listGateways(gatewayService)
			continue
		}

		if strings.HasPrefix(input, "agent ") {
			parts := strings.SplitN(input, " ", 2)
			if len(parts) == 2 {
				getAgent(agentService, parts[1])
			}
			continue
		}

		if strings.HasPrefix(input, "channel ") {
			parts := strings.SplitN(input, " ", 2)
			if len(parts) == 2 {
				getChannel(channelService, parts[1])
			}
			continue
		}

		if strings.HasPrefix(input, "session ") {
			parts := strings.SplitN(input, " ", 2)
			if len(parts) == 2 {
				getSession(sessionService, parts[1])
			}
			continue
		}

		if strings.HasPrefix(input, "gateway ") {
			parts := strings.SplitN(input, " ", 2)
			if len(parts) == 2 {
				getGateway(gatewayService, parts[1])
			}
			continue
		}

		if strings.HasPrefix(input, "create session ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) == 3 {
				createSession(sessionService, parts[2])
			}
			continue
		}

		if strings.HasPrefix(input, "create agent ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) == 3 {
				createAgent(agentService, parts[2])
			}
			continue
		}

		if strings.HasPrefix(input, "create channel ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) == 3 {
				createChannel(channelService, parts[2])
			}
			continue
		}

		if strings.HasPrefix(input, "update agent ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) == 3 {
				updateAgent(agentService, parts[2])
			}
			continue
		}

		if strings.HasPrefix(input, "update channel ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) == 3 {
				updateChannel(channelService, parts[2])
			}
			continue
		}

		if strings.HasPrefix(input, "update session ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) == 3 {
				updateSession(sessionService, parts[2])
			}
			continue
		}

		if strings.HasPrefix(input, "update gateway ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) == 3 {
				updateGateway(gatewayService, parts[2])
			}
			continue
		}

		if strings.HasPrefix(input, "delete agent ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) == 3 {
				deleteAgent(agentService, parts[2])
			}
			continue
		}

		if strings.HasPrefix(input, "delete channel ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) == 3 {
				deleteChannel(channelService, parts[2])
			}
			continue
		}

		if strings.HasPrefix(input, "delete session ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) == 3 {
				deleteSession(sessionService, parts[2])
			}
			continue
		}

		if strings.HasPrefix(input, "close session ") {
			parts := strings.SplitN(input, " ", 3)
			if len(parts) == 3 {
				closeSession(sessionService, parts[2])
			}
			continue
		}

		if strings.HasPrefix(input, "chat ") {
			parts := strings.SplitN(input, " ", 2)
			if len(parts) == 2 {
				chatWithAgent(agentService, sessionService, parts[1])
			}
			continue
		}

		if strings.HasPrefix(input, "model ") {
			parts := strings.SplitN(input, " ", 2)
			if len(parts) == 2 {
				setModel(parts[1])
			}
			continue
		}

		if input == "models" {
			listModels()
			continue
		}

		if strings.HasPrefix(input, "think ") {
			parts := strings.SplitN(input, " ", 2)
			if len(parts) == 2 {
				setThinkLevel(parts[1])
			}
			continue
		}

		if strings.HasPrefix(input, "fast ") {
			parts := strings.SplitN(input, " ", 2)
			if len(parts) == 2 {
				setFastMode(parts[1])
			}
			continue
		}

		if strings.HasPrefix(input, "verbose ") {
			parts := strings.SplitN(input, " ", 2)
			if len(parts) == 2 {
				setVerboseMode(parts[1])
			}
			continue
		}

		if input == "status" {
			showStatus(agentService, sessionService)
			continue
		}

		if input == "new" || input == "reset" {
			resetSession()
			continue
		}

		if input == "abort" {
			abortCurrentTask()
			continue
		}

		if strings.HasPrefix(input, "lang ") {
			parts := strings.SplitN(input, " ", 2)
			if len(parts) == 2 {
				changeLanguage(parts[1])
			}
			continue
		}

		if input == "langs" {
			listLangs()
			continue
		}

		fmt.Println(i18n.GetText("unknownCommand", i18n.GetLanguage()))
	}

	return nil
}

func listAgents(service *application.AgentService) {
	lang := i18n.GetLanguage()
	agents, err := service.ListAgents()
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "listing agents"), err)
		return
	}

	if len(agents) == 0 {
		fmt.Println(i18n.GetText("noAgentsFound", lang))
		return
	}

	fmt.Println(i18n.GetText("agents", lang))
	for _, agent := range agents {
		fmt.Printf("  ID: %s\n", agent.ID)
		fmt.Printf("    %s: %s\n", i18n.GetText("name", lang), agent.Name)
		fmt.Printf("    %s: %s\n", i18n.GetText("status", lang), agent.Status)
		if agent.Alias != "" {
			fmt.Printf("    %s: %s\n", i18n.GetText("alias", lang), agent.Alias)
		}
	}
}

func getAgent(service *application.AgentService, id string) {
	lang := i18n.GetLanguage()
	agent, err := service.GetAgent(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "getting agent"), err)
		return
	}

	fmt.Printf("%s:\n", i18n.GetText("agent", lang))
	fmt.Printf("  ID: %s\n", agent.ID)
	fmt.Printf("  %s: %s\n", i18n.GetText("name", lang), agent.Name)
	fmt.Printf("  %s: %s\n", i18n.GetText("status", lang), agent.Status)
	if agent.Alias != "" {
		fmt.Printf("  %s: %s\n", i18n.GetText("alias", lang), agent.Alias)
	}
}

func createAgent(service *application.AgentService, name string) {
	lang := i18n.GetLanguage()
	agent := &domain.Agent{
		ID:          fmt.Sprintf("agent-%d", time.Now().UnixNano()),
		Name:        name,
		Type:        "default",
		Status:      "active",
		Description: i18n.GetText("createdViaTUI", lang),
		Config:      make(map[string]interface{}),
	}

	err := service.CreateAgent(agent)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "creating agent"), err)
		return
	}

	fmt.Println(i18n.GetText("agentCreated", lang))
	fmt.Printf("  ID: %s\n", agent.ID)
	fmt.Printf("  %s: %s\n", i18n.GetText("name", lang), agent.Name)
}

func updateAgent(service *application.AgentService, args string) {
	lang := i18n.GetLanguage()
	parts := strings.SplitN(args, " ", 2)
	if len(parts) != 2 {
		fmt.Printf("%s: update agent <id> <name>\n", i18n.GetText("usage", lang))
		return
	}

	id := parts[0]
	name := parts[1]

	agent, err := service.GetAgent(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "getting agent"), err)
		return
	}

	agent.Name = name
	agent.UpdatedAt = time.Now().Unix()

	err = service.UpdateAgent(agent)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "updating agent"), err)
		return
	}

	fmt.Println(i18n.GetText("agentUpdated", lang))
	fmt.Printf("  ID: %s\n", agent.ID)
	fmt.Printf("  %s: %s\n", i18n.GetText("name", lang), agent.Name)
}

func deleteAgent(service *application.AgentService, id string) {
	lang := i18n.GetLanguage()
	err := service.DeleteAgent(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "deleting agent"), err)
		return
	}

	fmt.Printf("%s '%s'\n", i18n.GetText("agentDeleted", lang), id)
}

func listChannels(service *application.ChannelService) {
	lang := i18n.GetLanguage()
	channels, err := service.ListChannels()
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "listing channels"), err)
		return
	}

	if len(channels) == 0 {
		fmt.Println(i18n.GetText("noChannelsFound", lang))
		return
	}

	fmt.Println(i18n.GetText("channels", lang))
	for _, channel := range channels {
		fmt.Printf("  ID: %s\n", channel.ID)
		fmt.Printf("    %s: %s\n", i18n.GetText("name", lang), channel.Name)
		fmt.Printf("    %s: %s\n", i18n.GetText("status", lang), channel.Status)
	}
}

func getChannel(service *application.ChannelService, id string) {
	lang := i18n.GetLanguage()
	channel, err := service.GetChannel(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "getting channel"), err)
		return
	}

	fmt.Printf("%s:\n", i18n.GetText("channel", lang))
	fmt.Printf("  ID: %s\n", channel.ID)
	fmt.Printf("  %s: %s\n", i18n.GetText("name", lang), channel.Name)
	fmt.Printf("  %s: %s\n", i18n.GetText("status", lang), channel.Status)
}

func createChannel(service *application.ChannelService, name string) {
	lang := i18n.GetLanguage()
	channel := &domain.Channel{
		ID:          fmt.Sprintf("channel-%d", time.Now().UnixNano()),
		Name:        name,
		Type:        "default",
		Status:      "inactive",
		Description: i18n.GetText("createdViaTUI", lang),
		Config:      make(map[string]interface{}),
	}

	err := service.CreateChannel(channel)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "creating channel"), err)
		return
	}

	fmt.Println(i18n.GetText("channelCreated", lang))
	fmt.Printf("  ID: %s\n", channel.ID)
	fmt.Printf("  %s: %s\n", i18n.GetText("name", lang), channel.Name)
}

func updateChannel(service *application.ChannelService, args string) {
	lang := i18n.GetLanguage()
	parts := strings.SplitN(args, " ", 2)
	if len(parts) != 2 {
		fmt.Printf("%s: update channel <id> <name>\n", i18n.GetText("usage", lang))
		return
	}

	id := parts[0]
	name := parts[1]

	channel, err := service.GetChannel(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "getting channel"), err)
		return
	}

	channel.Name = name
	channel.UpdatedAt = time.Now().Unix()

	err = service.UpdateChannel(channel)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "updating channel"), err)
		return
	}

	fmt.Println(i18n.GetText("channelUpdated", lang))
	fmt.Printf("  ID: %s\n", channel.ID)
	fmt.Printf("  %s: %s\n", i18n.GetText("name", lang), channel.Name)
}

func deleteChannel(service *application.ChannelService, id string) {
	lang := i18n.GetLanguage()
	err := service.DeleteChannel(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "deleting channel"), err)
		return
	}

	fmt.Printf("%s '%s'\n", i18n.GetText("channelDeleted", lang), id)
}

func listSessions(service *application.SessionService) {
	lang := i18n.GetLanguage()
	sessions, err := service.ListSessions()
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "listing sessions"), err)
		return
	}

	if len(sessions) == 0 {
		fmt.Println(i18n.GetText("noSessionsFound", lang))
		return
	}

	fmt.Println(i18n.GetText("sessions", lang))
	for _, session := range sessions {
		fmt.Printf("  ID: %s\n", session.ID)
		fmt.Printf("    %s: %s\n", i18n.GetText("agent", lang), session.AgentID)
		fmt.Printf("    %s: %s\n", i18n.GetText("status", lang), session.Status)
	}
}

func getSession(service *application.SessionService, id string) {
	lang := i18n.GetLanguage()
	session, err := service.GetSession(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "getting session"), err)
		return
	}

	fmt.Printf("%s:\n", i18n.GetText("session", lang))
	fmt.Printf("  ID: %s\n", session.ID)
	fmt.Printf("  %s: %s\n", i18n.GetText("agent", lang), session.AgentID)
	fmt.Printf("  %s: %s\n", i18n.GetText("status", lang), session.Status)
}

func createSession(service *application.SessionService, agentID string) {
	lang := i18n.GetLanguage()
	session := &domain.Session{
		AgentID:   agentID,
		ChannelID: "",
		Status:    "active",
	}

	err := service.CreateSession(session)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "creating session"), err)
		return
	}

	fmt.Println(i18n.GetText("sessionCreated", lang))
	fmt.Printf("  ID: %s\n", session.ID)
}

func updateSession(service *application.SessionService, args string) {
	lang := i18n.GetLanguage()
	parts := strings.SplitN(args, " ", 2)
	if len(parts) != 2 {
		fmt.Printf("%s: update session <id> <status>\n", i18n.GetText("usage", lang))
		return
	}

	id := parts[0]
	status := parts[1]

	session, err := service.GetSession(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "getting session"), err)
		return
	}

	session.Status = status
	session.UpdatedAt = time.Now().Unix()

	err = service.UpdateSession(session)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "updating session"), err)
		return
	}

	fmt.Println(i18n.GetText("sessionUpdated", lang))
	fmt.Printf("  ID: %s\n", session.ID)
	fmt.Printf("  %s: %s\n", i18n.GetText("status", lang), session.Status)
}

func deleteSession(service *application.SessionService, id string) {
	lang := i18n.GetLanguage()
	err := service.DeleteSession(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "deleting session"), err)
		return
	}

	fmt.Printf("%s '%s'\n", i18n.GetText("sessionDeleted", lang), id)
}

func closeSession(service *application.SessionService, id string) {
	lang := i18n.GetLanguage()
	err := service.CloseSession(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "closing session"), err)
		return
	}

	fmt.Printf("%s '%s'\n", i18n.GetText("sessionClosed", lang), id)
}

func listGateways(service *application.GatewayService) {
	lang := i18n.GetLanguage()
	if service == nil {
		fmt.Println(i18n.GetText("serviceNotAvailable", lang, "gateway"))
		return
	}

	gateways, err := service.ListGateways()
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "listing gateways"), err)
		return
	}

	if len(gateways) == 0 {
		fmt.Println(i18n.GetText("noGatewaysFound", lang))
		return
	}

	fmt.Println(i18n.GetText("gateways", lang))
	for _, gw := range gateways {
		fmt.Printf("  ID: %s\n", gw.ID)
		fmt.Printf("    %s: %s\n", i18n.GetText("name", lang), gw.Name)
		fmt.Printf("    %s: %s\n", i18n.GetText("status", lang), gw.Status)
	}
}

func getGateway(service *application.GatewayService, id string) {
	lang := i18n.GetLanguage()
	if service == nil {
		fmt.Println(i18n.GetText("serviceNotAvailable", lang, "gateway"))
		return
	}

	gw, err := service.GetGateway(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "getting gateway"), err)
		return
	}

	fmt.Printf("%s:\n", i18n.GetText("gateway", lang))
	fmt.Printf("  ID: %s\n", gw.ID)
	fmt.Printf("  %s: %s\n", i18n.GetText("name", lang), gw.Name)
	fmt.Printf("  %s: %s\n", i18n.GetText("status", lang), gw.Status)
}

func updateGateway(service *application.GatewayService, args string) {
	lang := i18n.GetLanguage()
	if service == nil {
		fmt.Println(i18n.GetText("serviceNotAvailable", lang, "gateway"))
		return
	}

	parts := strings.SplitN(args, " ", 2)
	if len(parts) != 2 {
		fmt.Printf("%s: update gateway <id> <port>\n", i18n.GetText("usage", lang))
		return
	}

	id := parts[0]
	portStr := parts[1]

	port, err := strconv.Atoi(portStr)
	if err != nil {
		fmt.Println(i18n.GetText("invalidPort", lang))
		return
	}

	gw, err := service.GetGateway(id)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "getting gateway"), err)
		return
	}

	gw.DefaultPort = port
	gw.UpdatedAt = time.Now().Unix()

	err = service.UpdateGateway(gw)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "updating gateway"), err)
		return
	}

	fmt.Println(i18n.GetText("gatewayUpdated", lang))
	fmt.Printf("  ID: %s\n", gw.ID)
	fmt.Printf("  %s: %d\n", i18n.GetText("port", lang), gw.DefaultPort)
}

func chatWithAgent(agentService *application.AgentService, sessionService *application.SessionService, agentID string) {
	lang := i18n.GetLanguage()
	agent, err := agentService.GetAgent(agentID)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "getting agent"), err)
		return
	}

	fmt.Printf("\n%s: %s ===\n", i18n.GetText("chatWithAgent", lang), agent.Name)
	fmt.Println(i18n.GetText("chatEndConversation", lang))
	fmt.Println()

	session := &domain.Session{
		AgentID:   agentID,
		ChannelID: "",
		Status:    "active",
	}

	err = sessionService.CreateSession(session)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", lang, "creating session"), err)
		return
	}

	fmt.Printf("%s: %s\n\n", i18n.GetText("sessionStarted", lang), session.ID)

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(i18n.GetText("enterMessage", lang))
		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		if input == "exit" || input == "quit" {
			fmt.Println("\n" + i18n.GetText("endingConversation", lang))
			sessionService.CloseSession(session.ID)
			break
		}

		response := simulateAgentResponse(agentID, input)

		fmt.Printf("%s: %s\n\n", i18n.GetText("agent", lang), response)

		sessionService.RecordMessage(session.ID, map[string]interface{}{
			"role":    "user",
			"content": input,
			"time":    time.Now().Unix(),
		})
	}
}

func simulateAgentResponse(agentID, message string) string {
	lang := i18n.GetLanguage()
	responses := []string{
		i18n.GetText("responseReceived", lang) + ": " + message,
		i18n.GetText("responseUnderstood", lang) + ": " + message,
		i18n.GetText("responseProcessing", lang),
		i18n.GetText("responseGoodQuestion", lang),
		i18n.GetText("responseProcessingTask", lang),
		i18n.GetText("responseAnalyzing", lang),
	}

	index := int(time.Now().UnixNano()) % len(responses)
	return responses[index]
}

var currentModel = "default"
var thinkLevel = "balanced"
var fastMode = false
var verboseMode = false

func setModel(model string) {
	lang := i18n.GetLanguage()
	models := []string{"default", "gpt-4", "gpt-3.5", "claude-3", "gemini", "llama-3"}
	found := false
	for _, m := range models {
		if strings.EqualFold(m, model) {
			currentModel = m
			found = true
			break
		}
	}

	if found {
		fmt.Printf(i18n.GetText("modelSet", lang), currentModel)
		fmt.Println()
	} else {
		fmt.Printf("%s: %s. %s: %s\n", i18n.GetText("unknownModel", lang), model, i18n.GetText("availableModels", lang), strings.Join(models, ", "))
	}
}

func listModels() {
	lang := i18n.GetLanguage()
	models := []struct {
		name        string
		description string
	}{
		{"default", i18n.GetText("modelDefault", lang)},
		{"gpt-4", "GPT-4 (OpenAI)"},
		{"gpt-3.5", "GPT-3.5 Turbo (OpenAI)"},
		{"claude-3", "Claude 3 (Anthropic)"},
		{"gemini", "Gemini (Google)"},
		{"llama-3", "Llama 3 (Meta)"},
	}

	fmt.Println(i18n.GetText("availableModels", lang))
	for _, model := range models {
		marker := " "
		if currentModel == model.name {
			marker = "*"
		}
		fmt.Printf("  %s %s - %s\n", marker, model.name, model.description)
	}
}

func setThinkLevel(level string) {
	lang := i18n.GetLanguage()
	levels := []string{"fast", "balanced", "deep", "creative"}
	found := false
	for _, l := range levels {
		if strings.EqualFold(l, level) {
			thinkLevel = l
			found = true
			break
		}
	}

	if found {
		fmt.Printf(i18n.GetText("thinkLevelSet", lang), thinkLevel)
		fmt.Println()
	} else {
		fmt.Printf("%s: %s. %s: %s\n", i18n.GetText("unknownThinkLevel", lang), level, i18n.GetText("availableLevels", lang), strings.Join(levels, ", "))
	}
}

func setFastMode(value string) {
	lang := i18n.GetLanguage()
	fastMode = strings.EqualFold(value, "on") || strings.EqualFold(value, "true") || value == "1"
	if fastMode {
		fmt.Println(i18n.GetText("fastModeEnabled", lang))
	} else {
		fmt.Println(i18n.GetText("fastModeDisabled", lang))
	}
}

func setVerboseMode(value string) {
	lang := i18n.GetLanguage()
	verboseMode = strings.EqualFold(value, "on") || strings.EqualFold(value, "true") || value == "1"
	if verboseMode {
		fmt.Println(i18n.GetText("verboseModeEnabled", lang))
	} else {
		fmt.Println(i18n.GetText("verboseModeDisabled", lang))
	}
}

func showStatus(agentService *application.AgentService, sessionService *application.SessionService) {
	lang := i18n.GetLanguage()
	agents, _ := agentService.ListAgents()
	sessions, _ := sessionService.ListSessions()

	fmt.Println("\n" + i18n.GetText("statusHeader", lang))
	fmt.Printf(i18n.GetText("statusModel", lang), currentModel)
	fmt.Println()
	fmt.Printf(i18n.GetText("statusThinkLevel", lang), thinkLevel)
	fmt.Println()
	fmt.Printf(i18n.GetText("statusFastMode", lang), map[bool]string{true: i18n.GetText("on", lang), false: i18n.GetText("off", lang)}[fastMode])
	fmt.Println()
	fmt.Printf(i18n.GetText("statusVerboseMode", lang), map[bool]string{true: i18n.GetText("on", lang), false: i18n.GetText("off", lang)}[verboseMode])
	fmt.Println()
	fmt.Printf(i18n.GetText("statusAgents", lang), len(agents))
	fmt.Println()
	fmt.Printf(i18n.GetText("statusSessions", lang), len(sessions))
	fmt.Println()
	fmt.Println(i18n.GetText("statusFooter", lang))
}

func resetSession() {
	fmt.Println(i18n.GetText("sessionReset", i18n.GetLanguage()))
}

func abortCurrentTask() {
	fmt.Println(i18n.GetText("taskAborted", i18n.GetLanguage()))
}

func changeLanguage(lang string) {
	if lang != "zh" && lang != "en" {
		fmt.Println(i18n.GetText("cliInvalidLanguage", i18n.GetLanguage()))
		fmt.Println(i18n.GetText("cliPleaseSpecifyLang", i18n.GetLanguage()))
		return
	}

	if err := i18n.SetLanguage(lang); err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("operationFailed", i18n.GetLanguage(), "setting language"), err)
		return
	}

	langName := i18n.GetText("chinese", lang)
	if lang == "en" {
		langName = i18n.GetText("english", lang)
	}
	fmt.Printf(i18n.GetText("languageChanged", lang), langName)
	fmt.Println()
}

func listLangs() {
	lang := i18n.GetLanguage()
	langs := i18n.ListLanguages()
	fmt.Println(i18n.GetText("languageListHeader", lang))
	for _, l := range langs {
		if l == "zh" {
			fmt.Printf("  %s - %s\n", l, i18n.GetText("chinese", lang))
		} else if l == "en" {
			fmt.Printf("  %s - %s\n", l, i18n.GetText("english", lang))
		} else {
			fmt.Printf("  %s\n", l)
		}
	}
}

func printHelp() {
	lang := i18n.GetLanguage()
	fmt.Println("\n" + i18n.GetText("availableCommands", lang))
	fmt.Println()
	fmt.Println(i18n.GetText("agentInteraction", lang))
	fmt.Println("  agents                    -", i18n.GetText("helpListAgents", lang))
	fmt.Println("  agent <id>                -", i18n.GetText("helpGetAgent", lang))
	fmt.Println("  chat <agent_id>           -", i18n.GetText("helpChatAgent", lang))
	fmt.Println()
	fmt.Println(i18n.GetText("sessionManagement", lang))
	fmt.Println("  sessions                  -", i18n.GetText("helpListSessions", lang))
	fmt.Println("  session <id>              -", i18n.GetText("helpGetSession", lang))
	fmt.Println("  create session <agent_id> -", i18n.GetText("helpCreateSession", lang))
	fmt.Println("  close session <id>        -", i18n.GetText("helpCloseSession", lang))
	fmt.Println("  new / reset               -", i18n.GetText("helpResetSession", lang))
	fmt.Println("  abort                     -", i18n.GetText("helpAbortTask", lang))
	fmt.Println()
	fmt.Println(i18n.GetText("modelSettings", lang))
	fmt.Println("  models                    -", i18n.GetText("helpListModels", lang))
	fmt.Println("  model <name>              -", i18n.GetText("helpSetModel", lang))
	fmt.Println("  think <level>             -", i18n.GetText("helpSetThinkLevel", lang))
	fmt.Println("  fast <on/off>             -", i18n.GetText("helpSetFastMode", lang))
	fmt.Println("  verbose <on/off>          -", i18n.GetText("helpSetVerboseMode", lang))
	fmt.Println()
	fmt.Println(i18n.GetText("system", lang))
	fmt.Println("  status                    -", i18n.GetText("helpShowStatus", lang))
	fmt.Println("  lang <zh/en>              -", i18n.GetText("helpSetLanguage", lang))
	fmt.Println("  langs                     -", i18n.GetText("helpListLanguages", lang))
	fmt.Println("  help                      -", i18n.GetText("helpShowHelp", lang))
	fmt.Println("  exit/quit                 -", i18n.GetText("helpExit", lang))
	fmt.Println()
}

func runTUIWithUMB(broker string) error {
	lang := i18n.GetLanguage()
	client, err := umb.NewClient(broker)
	if err != nil {
		return fmt.Errorf("%s: %w", i18n.GetText("failedConnectUMB", lang), err)
	}
	defer client.Close()

	fmt.Printf("%s: %s\n", i18n.GetText("connectedUMB", lang), broker)
	fmt.Println(i18n.GetText("pressCtrlC", lang))
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		if input == "exit" || input == "quit" {
			break
		}

		if input == "help" {
			printUMBHelp()
			continue
		}

		sendUMBRequest(client, input)
	}

	return nil
}

func sendUMBRequest(client *umb.Client, input string) {
	message := umb.Message{
		ID:       fmt.Sprintf("req-%d", time.Now().UnixNano()),
		Type:     "request",
		Action:   input,
		Payload:  map[string]interface{}{},
		Metadata: map[string]string{"source": "tui"},
	}

	response, err := client.Request(message, 5)
	if err != nil {
		fmt.Printf("%s: %v\n", i18n.GetText("requestFailed", i18n.GetLanguage()), err)
		return
	}

	data, _ := json.MarshalIndent(response, "", "  ")
	fmt.Printf("%s:\n%s\n", i18n.GetText("response", i18n.GetLanguage()), string(data))
}

func printUMBHelp() {
	lang := i18n.GetLanguage()
	fmt.Println("\nUMB " + i18n.GetText("commands", lang))
	fmt.Println("  " + i18n.GetText("umbAnyInput", lang))
	fmt.Println("  help             - " + i18n.GetText("helpShowHelp", lang))
	fmt.Println("  exit/quit        - " + i18n.GetText("helpExit", lang))
	fmt.Println()
}