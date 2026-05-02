package adapter

import (
	"fmt"
	"time"
	"github.com/gin-gonic/gin"
	"net/http"
	"github.com/openclaw/mobot/internal/application"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

// HTTPAdapter HTTP 适配器
type HTTPAdapter struct {
	router         *gin.Engine
	agentService   *application.AgentService
	channelService *application.ChannelService
	skillService   *application.SkillService
	i18nService    *application.I18nService
	logger         *infrastructure.Logger
}

// NewHTTPAdapter 创建 HTTP 适配器实例
func NewHTTPAdapter(
	agentService *application.AgentService,
	channelService *application.ChannelService,
	skillService *application.SkillService,
	i18nService *application.I18nService,
	logger *infrastructure.Logger,
) *HTTPAdapter {
	router := gin.Default()

	adapter := &HTTPAdapter{
		router:         router,
		agentService:   agentService,
		channelService: channelService,
		skillService:   skillService,
		i18nService:    i18nService,
		logger:         logger,
	}

	// 注册路由
	adapter.registerRoutes()

	return adapter
}

// registerRoutes 注册路由
func (a *HTTPAdapter) registerRoutes() {
	// 健康检查
	a.router.GET("/health", a.healthCheck)

	// 智能体相关路由
	agentGroup := a.router.Group("/api/agents")
	{
		agentGroup.GET("", a.listAgents)
		agentGroup.GET("/:id", a.getAgent)
		agentGroup.POST("", a.createAgent)
		agentGroup.PUT("/:id", a.updateAgent)
		agentGroup.DELETE("/:id", a.deleteAgent)
		agentGroup.POST("/:id/task", a.executeTask)
	}

	// 渠道相关路由
	channelGroup := a.router.Group("/api/channels")
	{
		channelGroup.GET("", a.listChannels)
		channelGroup.GET("/:id", a.getChannel)
		channelGroup.POST("", a.createChannel)
		channelGroup.PUT("/:id", a.updateChannel)
		channelGroup.DELETE("/:id", a.deleteChannel)
		channelGroup.POST("/:id/message", a.sendMessage)
	}

	// 技能相关路由
	skillGroup := a.router.Group("/api/skills")
	{
		skillGroup.GET("", a.listSkills)
		skillGroup.GET("/:id", a.getSkill)
		skillGroup.POST("", a.createSkill)
		skillGroup.PUT("/:id", a.updateSkill)
		skillGroup.DELETE("/:id", a.deleteSkill)
		skillGroup.POST("/:id/execute", a.executeSkill)
	}

	// 国际化相关路由
	i18nGroup := a.router.Group("/api/i18n")
	{
		i18nGroup.GET("/languages", a.listLanguages)
		i18nGroup.GET("/text", a.getText)
	}
}

// healthCheck 健康检查
func (a *HTTPAdapter) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

// listAgents 列出所有智能体
func (a *HTTPAdapter) listAgents(c *gin.Context) {
	agents, err := a.agentService.ListAgents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, agents)
}

// getAgent 获取智能体
func (a *HTTPAdapter) getAgent(c *gin.Context) {
	id := c.Param("id")
	agent, err := a.agentService.GetAgent(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, agent)
}

// createAgent 创建智能体
func (a *HTTPAdapter) createAgent(c *gin.Context) {
	var agent struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		Type        string                 `json:"type"`
		Config      map[string]interface{} `json:"config"`
	}

	if err := c.ShouldBindJSON(&agent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	newAgent := &domain.Agent{
		ID:          fmt.Sprintf("agent-%d", time.Now().UnixNano()),
		Name:        agent.Name,
		Description: agent.Description,
		Type:        agent.Type,
		Status:      "active",
		Config:      agent.Config,
	}

	if err := a.agentService.CreateAgent(newAgent); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, newAgent)
}

// updateAgent 更新智能体
func (a *HTTPAdapter) updateAgent(c *gin.Context) {
	id := c.Param("id")
	var agent struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		Type        string                 `json:"type"`
		Status      string                 `json:"status"`
		Config      map[string]interface{} `json:"config"`
	}

	if err := c.ShouldBindJSON(&agent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	existingAgent, err := a.agentService.GetAgent(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	existingAgent.Name = agent.Name
	existingAgent.Description = agent.Description
	existingAgent.Type = agent.Type
	existingAgent.Status = agent.Status
	existingAgent.Config = agent.Config

	if err := a.agentService.UpdateAgent(existingAgent); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, existingAgent)
}

// deleteAgent 删除智能体
func (a *HTTPAdapter) deleteAgent(c *gin.Context) {
	id := c.Param("id")
	if err := a.agentService.DeleteAgent(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "deleted",
	})
}

// executeTask 执行任务
func (a *HTTPAdapter) executeTask(c *gin.Context) {
	id := c.Param("id")
	var task struct {
		Action     string                 `json:"action"`
		Parameters map[string]interface{} `json:"parameters"`
	}

	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	result, err := a.agentService.ExecuteTask(id, map[string]interface{}{
		"action":     task.Action,
		"parameters": task.Parameters,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// listChannels 列出所有渠道
func (a *HTTPAdapter) listChannels(c *gin.Context) {
	channels, err := a.channelService.ListChannels()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, channels)
}

// getChannel 获取渠道
func (a *HTTPAdapter) getChannel(c *gin.Context) {
	id := c.Param("id")
	channel, err := a.channelService.GetChannel(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, channel)
}

// createChannel 创建渠道
func (a *HTTPAdapter) createChannel(c *gin.Context) {
	var channel struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		Type        string                 `json:"type"`
		Config      map[string]interface{} `json:"config"`
	}

	if err := c.ShouldBindJSON(&channel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	newChannel := &domain.Channel{
		ID:          fmt.Sprintf("channel-%d", time.Now().UnixNano()),
		Name:        channel.Name,
		Description: channel.Description,
		Type:        channel.Type,
		Status:      "active",
		Config:      channel.Config,
	}

	if err := a.channelService.CreateChannel(newChannel); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, newChannel)
}

// updateChannel 更新渠道
func (a *HTTPAdapter) updateChannel(c *gin.Context) {
	id := c.Param("id")
	var channel struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		Type        string                 `json:"type"`
		Status      string                 `json:"status"`
		Config      map[string]interface{} `json:"config"`
	}

	if err := c.ShouldBindJSON(&channel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	existingChannel, err := a.channelService.GetChannel(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	existingChannel.Name = channel.Name
	existingChannel.Description = channel.Description
	existingChannel.Type = channel.Type
	existingChannel.Status = channel.Status
	existingChannel.Config = channel.Config

	if err := a.channelService.UpdateChannel(existingChannel); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, existingChannel)
}

// deleteChannel 删除渠道
func (a *HTTPAdapter) deleteChannel(c *gin.Context) {
	id := c.Param("id")
	if err := a.channelService.DeleteChannel(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "deleted",
	})
}

// sendMessage 发送消息
func (a *HTTPAdapter) sendMessage(c *gin.Context) {
	id := c.Param("id")
	var message map[string]interface{}

	if err := c.ShouldBindJSON(&message); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := a.channelService.SendMessage(id, message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "message_sent",
	})
}

// listSkills 列出所有技能
func (a *HTTPAdapter) listSkills(c *gin.Context) {
	skills, err := a.skillService.ListSkills()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, skills)
}

// getSkill 获取技能
func (a *HTTPAdapter) getSkill(c *gin.Context) {
	id := c.Param("id")
	skill, err := a.skillService.GetSkill(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, skill)
}

// createSkill 创建技能
func (a *HTTPAdapter) createSkill(c *gin.Context) {
	var skill struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		Version     string                 `json:"version"`
		Path        string                 `json:"path"`
		Config      map[string]interface{} `json:"config"`
	}

	if err := c.ShouldBindJSON(&skill); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	newSkill := &domain.Skill{
		ID:          fmt.Sprintf("skill-%d", time.Now().UnixNano()),
		Name:        skill.Name,
		Description: skill.Description,
		Version:     skill.Version,
		Path:        skill.Path,
		Config:      skill.Config,
	}

	if err := a.skillService.CreateSkill(newSkill); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, newSkill)
}

// updateSkill 更新技能
func (a *HTTPAdapter) updateSkill(c *gin.Context) {
	id := c.Param("id")
	var skill struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		Version     string                 `json:"version"`
		Path        string                 `json:"path"`
		Config      map[string]interface{} `json:"config"`
	}

	if err := c.ShouldBindJSON(&skill); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	existingSkill, err := a.skillService.GetSkill(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	existingSkill.Name = skill.Name
	existingSkill.Description = skill.Description
	existingSkill.Version = skill.Version
	existingSkill.Path = skill.Path
	existingSkill.Config = skill.Config

	if err := a.skillService.UpdateSkill(existingSkill); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, existingSkill)
}

// deleteSkill 删除技能
func (a *HTTPAdapter) deleteSkill(c *gin.Context) {
	id := c.Param("id")
	if err := a.skillService.DeleteSkill(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "deleted",
	})
}

// executeSkill 执行技能
func (a *HTTPAdapter) executeSkill(c *gin.Context) {
	id := c.Param("id")
	var params map[string]interface{}

	if err := c.ShouldBindJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	result, err := a.skillService.ExecuteSkill(id, params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// listLanguages 列出所有语言
func (a *HTTPAdapter) listLanguages(c *gin.Context) {
	languages, err := a.i18nService.ListLanguages()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, languages)
}

// getText 获取翻译文本
func (a *HTTPAdapter) getText(c *gin.Context) {
	key := c.Query("key")
	lang := c.DefaultQuery("lang", a.i18nService.GetDefaultLanguage())

	text := a.i18nService.GetText(key, lang)
	c.JSON(http.StatusOK, gin.H{
		"text": text,
	})
}

// Start 启动 HTTP 服务器
func (a *HTTPAdapter) Start(port int) error {
	a.logger.Info("Starting HTTP server on port %d", port)
	return a.router.Run(fmt.Sprintf(":%d", port))
}
