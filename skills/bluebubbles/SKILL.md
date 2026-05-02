---
name: bluebubbles
description: 当您需要通过 BlueBubbles（推荐的 iMessage 集成）发送或管理 iMessage 时使用。调用通过通用消息工具进行，channel="bluebubbles"。
metadata: { "openclaw": { "emoji": "🫧", "requires": { "config": ["channels.bluebubbles"] } } }
---

# BlueBubbles 操作

## 概述

BlueBubbles 是 OpenClaw 推荐的 iMessage 集成。使用带有 `channel: "bluebubbles"` 的 `message` 工具发送消息和管理 iMessage 对话：发送文本和附件、反应（tapbacks）、编辑/撤回、线程回复以及管理群组成员/名称/图标。

## 需要收集的输入

- `target`（优先使用 `chat_guid:...`；也可以使用 E.164 格式的 `+15551234567` 或 `user@example.com`）
- `message` 发送/编辑/回复的文本
- `messageId` 用于反应/编辑/撤回/回复
- 附件 `path` 用于本地文件，或 `buffer` + `filename` 用于 base64 编码

如果用户表述模糊（如"给我妈妈发短信"），请询问收件人处理方式或聊天 GUID 以及确切的消息内容。

## 操作

### 发送消息

```json
{
  "action": "send",
  "channel": "bluebubbles",
  "target": "+15551234567",
  "message": "来自 OpenClaw 的问候"
}
```

### 反应（tapback）

```json
{
  "action": "react",
  "channel": "bluebubbles",
  "target": "+15551234567",
  "messageId": "<message-guid>",
  "emoji": "❤️"
}
```

### 移除反应

```json
{
  "action": "react",
  "channel": "bluebubbles",
  "target": "+15551234567",
  "messageId": "<message-guid>",
  "emoji": "❤️",
  "remove": true
}
```

### 编辑已发送的消息

```json
{
  "action": "edit",
  "channel": "bluebubbles",
  "target": "+15551234567",
  "messageId": "<message-guid>",
  "message": "更新的文本"
}
```

### 撤回消息

```json
{
  "action": "unsend",
  "channel": "bluebubbles",
  "target": "+15551234567",
  "messageId": "<message-guid>"
}
```

### 回复特定消息

```json
{
  "action": "reply",
  "channel": "bluebubbles",
  "target": "+15551234567",
  "replyTo": "<message-guid>",
  "message": "回复那条消息"
}
```

### 发送附件

```json
{
  "action": "sendAttachment",
  "channel": "bluebubbles",
  "target": "+15551234567",
  "path": "/tmp/photo.jpg",
  "caption": "给你"
}
```

### 使用 iMessage 效果发送

```json
{
  "action": "sendWithEffect",
  "channel": "bluebubbles",
  "target": "+15551234567",
  "message": "重大新闻",
  "effect": "balloons"
}
```

## 注意事项

- 需要网关配置 `channels.bluebubbles`（serverUrl/password/webhookPath）。
- 当有 `chat_guid` 时优先使用（尤其是群聊）。
- BlueBubbles 支持丰富的操作，但有些操作依赖于 macOS 版本（例如，在 macOS 26 Tahoe 上编辑功能可能损坏）。
- 网关可能同时暴露短消息 ID 和完整消息 ID；完整 ID 在重启后更持久。
- 底层插件的开发参考位于 BlueBubbles 插件包的 README 中。

## 尝试的想法

- 使用 tapback 反应来确认请求。
- 当用户引用特定消息时，在线程中回复。
- 发送带有简短说明的文件附件。
