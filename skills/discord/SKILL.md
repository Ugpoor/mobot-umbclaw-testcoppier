---
name: discord
description: "通过消息工具进行 Discord 操作（channel=discord）。"
metadata: { "openclaw": { "emoji": "🎮", "requires": { "config": ["channels.discord.token"] } } }
allowed-tools: ["message"]
---

# Discord（通过 `message`）

使用 `message` 工具。没有向代理公开特定于提供者的 `discord` 工具。

## 必须

- 始终：`channel: "discord"`。
- 尊重门控：`channels.discord.actions.*`（默认关闭的一些：`roles`、`moderation`、`presence`、`channels`）。
- 优先使用显式 ID：`guildId`、`channelId`、`messageId`、`userId`。
- 多账户：可选的 `accountId`。

## 指南

- 避免在出站 Discord 消息中使用 Markdown 表格。
- 提及用户为 `<@USER_ID>`。
- 优先使用 Discord 组件 v2（`components`）进行丰富 UI；仅在必要时使用传统 `embeds`。

## 目标

- 发送类操作：`to: "channel:<id>"` 或 `to: "user:<id>"`。
- 消息特定操作：`channelId: "<id>"`（或 `to`）+ `messageId: "<id>"`。

## 常见操作（示例）

发送消息：

```json
{
  "action": "send",
  "channel": "discord",
  "to": "channel:123",
  "message": "你好",
  "silent": true
}
```

发送带媒体的消息：

```json
{
  "action": "send",
  "channel": "discord",
  "to": "channel:123",
  "message": "查看附件",
  "media": "file:///tmp/example.png"
}
```

- 可选的 `silent: true` 以抑制 Discord 通知。

发送带组件 v2 的消息（推荐用于丰富 UI）：

```json
{
  "action": "send",
  "channel": "discord",
  "to": "channel:123",
  "message": "状态更新",
  "components": "[Carbon v2 components]"
}
```

- `components` 期望来自 JS/TS 集成的 Carbon 组件实例（Container、TextDisplay 等）。
- 不要将 `components` 与 `embeds` 结合使用（Discord 拒绝 v2 + embeds）。

传统嵌入（不推荐）：

```json
{
  "action": "send",
  "channel": "discord",
  "to": "channel:123",
  "message": "状态更新",
  "embeds": [{ "title": "传统", "description": "嵌入是传统的。" }]
}
```

- 当组件 v2 存在时，`embeds` 会被忽略。

反应：

```json
{
  "action": "react",
  "channel": "discord",
  "channelId": "123",
  "messageId": "456",
  "emoji": "✅"
}
```

读取：

```json
{
  "action": "read",
  "channel": "discord",
  "to": "channel:123",
  "limit": 20
}
```

编辑/删除：

```json
{
  "action": "edit",
  "channel": "discord",
  "channelId": "123",
  "messageId": "456",
  "message": "修正拼写错误"
}
```

```json
{
  "action": "delete",
  "channel": "discord",
  "channelId": "123",
  "messageId": "456"
}
```

投票：

```json
{
  "action": "poll",
  "channel": "discord",
  "to": "channel:123",
  "pollQuestion": "午餐？",
  "pollOption": ["披萨", "寿司", "沙拉"],
  "pollMulti": false,
  "pollDurationHours": 24
}
```

置顶：

```json
{
  "action": "pin",
  "channel": "discord",
  "channelId": "123",
  "messageId": "456"
}
```

线程：

```json
{
  "action": "thread-create",
  "channel": "discord",
  "channelId": "123",
  "messageId": "456",
  "threadName": "bug 分类"
}
```

搜索：

```json
{
  "action": "search",
  "channel": "discord",
  "guildId": "999",
  "query": "发布说明",
  "channelIds": ["123", "456"],
  "limit": 10
}
```

状态（通常需要门控）：

```json
{
  "action": "set-presence",
  "channel": "discord",
  "activityType": "playing",
  "activityName": "玩火",
  "status": "online"
}
```

## 写作风格（Discord）

- 简短、对话式、低仪式感。
- 无 Markdown 表格。
- 提及用户为 `<@USER_ID>`。
