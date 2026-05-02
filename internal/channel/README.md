# mobot 渠道系统 (Channels)

mobot 的渠道系统完全继承 OpenClaw 的架构设计，提供完整的多渠道消息处理、路由、状态反应和会话绑定功能。

## 目录

- [核心概念](#核心概念)
- [快速开始](#快速开始)
- [渠道类型](#渠道类型)
- [消息路由](#消息路由)
- [状态反应](#状态反应)
- [打字状态](#打字状态)
- [会话绑定](#会话绑定)
- [入站防抖](#入站防抖)
- [使用示例](#使用示例)

## 核心概念

### ChannelID
渠道标识符：
```go
channel.ChannelDiscord      // "discord"
channel.ChannelSlack        // "slack"
channel.ChannelTelegram     // "telegram"
channel.ChannelWhatsApp     // "whatsapp"
channel.ChanneliMessage     // "imessage"
channel.ChannelSignal       // "signal"
channel.ChannelBlueBubbles  // "bluebubbles"
channel.ChannelWeb          // "web"
channel.ChannelMatrix       // "matrix"
channel.ChannelEmail        // "email"
channel.ChannelSMS          // "sms"
```

### ChatType
聊天类型：
- `dm` - 私聊
- `group` - 群组
- `channel` - 频道

### 路由策略
- `default` - 默认路由
- `binding` - 绑定路由
- `mention` - 提及路由
- `command` - 命令路由
- `allowlist` - 白名单路由

## 快速开始

```go
package main

import "github.com/mobot/internal/channel"

func main() {
    // 创建路由器
    router := channel.NewRouter("main")

    // 注册渠道插件
    discordPlugin := NewDiscordPlugin()
    router.RegisterChannel(discordPlugin)

    // 路由消息
    msg := &channel.ChannelMessage{
        ChannelID: channel.ChannelDiscord,
        AccountID: "bot-1",
        ChatID:    "chat-123",
        Text:      "Hello",
    }

    result, err := router.RouteMessage(msg)
    // result.AgentID, result.SessionKey, result.ShouldReply
}
```

## 渠道类型

### ChannelMessage
渠道消息结构：

```go
type ChannelMessage struct {
    ID          string
    ChannelID   ChannelID
    AccountID   string
    ChatID      string
    ChatType    ChatType
    ThreadID    string
    SenderID    string
    SenderName  string
    Text        string
    MediaURLs   []string
    ReplyToID   string
    Mentions    []string
    IsCommand   bool
    CommandName string
    CommandArgs []string
    Timestamp   time.Time
    RawPayload  map[string]interface{}
}
```

### ChannelPlugin 接口
渠道插件必须实现：

```go
type ChannelPlugin interface {
    GetID() ChannelID
    GetName() string
    GetCapabilities() *ChannelCapabilities
    Initialize(config *ChannelConfig) error
    Start() error
    Stop() error
    SendMessage(msg *OutboundMessage) error
    SetTyping(target *ChannelTarget, typing bool) error
    SetReaction(target *ChannelTarget, messageID string, emoji string) error
    RemoveReaction(target *ChannelTarget, messageID string, emoji string) error
}
```

### ChannelCapabilities
渠道能力：

```go
type ChannelCapabilities struct {
    SupportsText        bool
    SupportsMedia       bool
    SupportsReactions   bool
    SupportsTyping      bool
    SupportsThreads     bool
    SupportsEphemeral   bool
    SupportsDM          bool
    SupportsGroup       bool
    SupportsChannel     bool
    MaxMessageLength    int
    MaxMediaSize        int64
    SupportedMediaTypes []string
}
```

## 消息路由

### 创建路由器

```go
router := channel.NewRouter("main")

// 注册渠道
router.RegisterChannel(discordPlugin)
router.RegisterChannel(telegramPlugin)
```

### 路由消息

```go
result, err := router.RouteMessage(msg)
if err != nil {
    log.Fatal(err)
}

fmt.Println(result.AgentID)     // "main"
fmt.Println(result.SessionKey)  // "discord:bot-1:chat-123"
fmt.Println(result.ShouldReply) // true
fmt.Println(result.Reason)      // "binding"
```

### 路由优先级

1. **命令路由** - 如果消息是命令
2. **绑定路由** - 如果存在会话绑定
3. **提及路由** - 如果消息提及了 Bot
4. **白名单路由** - 如果发送者在白名单中
5. **默认路由** - 使用默认智能体

### 会话绑定

```go
binding := &channel.ConversationBinding{
    ID:             "binding-1",
    ChannelID:      channel.ChannelDiscord,
    AccountID:      "bot-1",
    ChatID:         "chat-123",
    SessionKey:     "discord:bot-1:chat-123",
    AgentID:        "codex",
    BoundAt:        time.Now(),
    LastActivityAt: time.Now(),
    IdleTimeoutMs:  3600000, // 1小时
    MaxAgeMs:       86400000, // 24小时
}

// 创建绑定
router.CreateBinding(binding)

// 获取绑定
binding, exists := router.GetBinding(channelID, accountID, chatID)

// 移除绑定
router.RemoveBinding(channelID, accountID, chatID)

// 清理过期绑定
removed := router.CleanupExpiredBindings()
```

### 白名单

```go
// 设置白名单
router.SetAllowlist(channel.ChannelDiscord, []string{"user-1", "user-2"})

// 允许所有用户
router.SetAllowlist(channel.ChannelDiscord, []string{"*"})
```

### 渠道注册表

```go
registry := channel.NewChannelRegistry()

// 注册
registry.Register(discordPlugin)

// 获取
plugin, exists := registry.Get(channel.ChannelDiscord)

// 列出所有
plugins := registry.List()
ids := registry.ListIDs()
```

## 状态反应

### 状态反应表情

| 状态 | 默认表情 |
|------|---------|
| queued | 👀 |
| thinking | 🤔 |
| tool | 🔥 |
| coding | 👨‍💻 |
| web | ⚡ |
| done | 👍 |
| error | 😱 |
| stallSoft | 🥱 |
| stallHard | 😨 |
| compacting | ✍ |

### 创建状态反应管理器

```go
config := &channel.StatusReactionConfig{
    Enabled:     true,
    DebounceMs:  700,
    StallSoftMs: 10000,
    StallHardMs: 30000,
    DoneHoldMs:  1500,
    ErrorHoldMs: 2500,
}

srm := channel.NewStatusReactionManager(config)
```

### 使用状态反应控制器

```go
controller := srm.CreateController(
    target,
    messageID,
    func(emoji string) error {
        // 设置反应
        return discord.SetReaction(target, messageID, emoji)
    },
    func(emoji string) error {
        // 移除反应
        return discord.RemoveReaction(target, messageID, emoji)
    },
)

// 设置状态
controller.SetQueued()
controller.SetThinking()
controller.SetTool("bash")
controller.SetCompacting()

// 完成/错误
controller.SetDone()
controller.SetError()

// 清除
controller.Clear()
```

## 打字状态

### 打字管理器

```go
tm := channel.NewTypingManager()

// 开始打字
controller, err := tm.StartTyping(
    target,
    discordPlugin,
    3*time.Second,  // 保活间隔
    60*time.Second, // 最大持续时间
)

// 停止打字
err = tm.StopTyping(target)

// 获取控制器
controller, exists := tm.GetController(target)
```

## 会话绑定

### ConversationBinding

```go
type ConversationBinding struct {
    ID              string
    ChannelID       ChannelID
    AccountID       string
    ChatID          string
    ChatType        ChatType
    SessionKey      string
    AgentID         string
    BoundAt         time.Time
    LastActivityAt  time.Time
    IdleTimeoutMs   int64
    MaxAgeMs        int64
    Metadata        map[string]interface{}
}
```

### 绑定管理

```go
// 创建绑定
binding := &channel.ConversationBinding{
    ChannelID:      channel.ChannelDiscord,
    AccountID:      "bot-1",
    ChatID:         "chat-123",
    SessionKey:     "discord:bot-1:chat-123",
    AgentID:        "codex",
    IdleTimeoutMs:  3600000,
    MaxAgeMs:       86400000,
}
router.CreateBinding(binding)

// 通过会话键获取绑定
bindings := router.GetBindingsBySessionKey("discord:bot-1:chat-123")

// 清理过期绑定
removed := router.CleanupExpiredBindings()
```

## 入站防抖

### InboundDebouncePolicy

```go
policy := &channel.InboundDebouncePolicy{
    Enabled:       true,
    DebounceMs:    1000,
    HasMediaSkip:  true,
    EmptyTextSkip: true,
    CommandSkip:   true,
}
```

### 使用防抖器

```go
// 创建防抖器
debouncer := channel.NewInboundDebouncer(1000, func(msg *channel.ChannelMessage) {
    // 处理消息
    result, _ := router.RouteMessage(msg)
})

// 检查是否应该防抖
if channel.ShouldDebounce(msg, policy) {
    debouncer.Debounce(msg)
} else {
    // 立即处理
    result, _ := router.RouteMessage(msg)
}
```

## 完整示例

```go
package main

import (
    "log"
    "time"
    "github.com/mobot/internal/channel"
)

func main() {
    // 创建路由器
    router := channel.NewRouter("main")

    // 注册 Discord 插件
    discord := NewDiscordPlugin()
    if err := router.RegisterChannel(discord); err != nil {
        log.Fatal(err)
    }

    // 设置白名单
    router.SetAllowlist(channel.ChannelDiscord, []string{"*"})

    // 创建会话绑定
    binding := &channel.ConversationBinding{
        ChannelID:      channel.ChannelDiscord,
        AccountID:      "bot-1",
        ChatID:         "general",
        SessionKey:     "discord:bot-1:general",
        AgentID:        "codex",
        BoundAt:        time.Now(),
        LastActivityAt: time.Now(),
        IdleTimeoutMs:  3600000,
    }
    router.CreateBinding(binding)

    // 创建状态反应管理器
    srm := channel.NewStatusReactionManager(nil)

    // 创建打字管理器
    tm := channel.NewTypingManager()

    // 处理消息
    msg := &channel.ChannelMessage{
        ChannelID:  channel.ChannelDiscord,
        AccountID:  "bot-1",
        ChatID:     "general",
        SenderID:   "user-123",
        Text:       "Hello, bot!",
        Timestamp:  time.Now(),
    }

    // 路由消息
    result, err := router.RouteMessage(msg)
    if err != nil {
        log.Fatal(err)
    }

    if result.ShouldReply {
        target := &channel.ChannelTarget{
            ChannelID: msg.ChannelID,
            AccountID: msg.AccountID,
            ChatID:    msg.ChatID,
        }

        // 开始打字
        tm.StartTyping(target, discord, 3*time.Second, 60*time.Second)

        // 设置状态反应
        controller := srm.CreateController(
            target,
            msg.ID,
            discord.SetReaction,
            discord.RemoveReaction,
        )
        controller.SetThinking()

        // ... 生成回复 ...

        // 发送回复
        discord.SendMessage(&channel.OutboundMessage{
            Target: target,
            Text:   "Hello, user!",
        })

        // 设置完成状态
        controller.SetDone()

        // 停止打字
        tm.StopTyping(target)
    }
}
```

## 与 OpenClaw 兼容性

| OpenClaw | mobot | 状态 |
|----------|---------|------|
| `channel-config.ts` | `channel/types.go` | ✅ 完全兼容 |
| `status-reactions.ts` | `channel/status_reaction.go` | ✅ 已实现 |
| `typing.ts` | `channel/status_reaction.go` | ✅ 已实现 |
| `inbound-debounce-policy.ts` | `channel/status_reaction.go` | ✅ 已实现 |
| `conversation-bindings.ts` | `channel/router.go` | ✅ 已实现 |
| `routing/*.ts` | `channel/router.go` | ✅ 已实现 |

## 下一步

- 查看 [Agent 系统](../agent/) 了解智能体管理
- 查看 [Session 系统](../session/) 了解会话管理
- 查看 [Cron 系统](../cron/) 了解任务调度
