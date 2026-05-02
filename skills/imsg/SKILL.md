---
name: imsg
description: 通过 Messages.app 列出聊天、历史记录和发送消息的 iMessage/SMS CLI。
homepage: https://imsg.to
metadata:
  {
    "openclaw":
      {
        "emoji": "📨",
        "os": ["darwin"],
        "requires": { "bins": ["imsg"] },
        "install":
          [
            {
              "id": "brew",
              "kind": "brew",
              "formula": "steipete/tap/imsg",
              "bins": ["imsg"],
              "label": "安装 imsg (brew)",
            },
          ],
      },
  }
---

# imsg

使用 `imsg` 通过 macOS Messages.app 读取和发送 iMessage/SMS。

## 使用时机

✅ **使用此技能的场景：**

- 用户明确要求发送 iMessage 或 SMS
- 读取 iMessage 对话历史
- 检查最近的 Messages.app 聊天
- 发送到电话号码或 Apple ID

## 不适用场景

❌ **不要使用此技能的场景：**

- Telegram 消息 → 使用带有 `channel:telegram` 的 `message` 工具
- Signal 消息 → 如果配置了 Signal 频道则使用
- WhatsApp 消息 → 如果配置了 WhatsApp 频道则使用
- Discord 消息 → 使用带有 `channel:discord` 的 `message` 工具
- Slack 消息 → 使用 `slack` 技能
- 群聊管理（添加/删除成员）→ 不支持
- 批量/大量消息 → 始终先与用户确认
- 在当前对话中回复 → 正常回复即可（OpenClaw 会自动路由）

## 要求

- 已登录 Messages.app 的 macOS
- 终端的完全磁盘访问权限
- Messages.app 的自动化权限（用于发送）

## 常用命令

### 列出聊天

```bash
imsg chats --limit 10 --json
```

### 查看历史记录

```bash
# 按聊天 ID
imsg history --chat-id 1 --limit 20 --json

# 带附件信息
imsg history --chat-id 1 --limit 20 --attachments --json
```

### 监视新消息

```bash
imsg watch --chat-id 1 --attachments
```

### 发送消息

```bash
# 仅文本
imsg send --to "+14155551212" --text "Hello!"

# 带附件
imsg send --to "+14155551212" --text "Check this out" --file /path/to/image.jpg

# 指定服务
imsg send --to "+14155551212" --text "Hi" --service imessage
imsg send --to "+14155551212" --text "Hi" --service sms
```

## 服务选项

- `--service imessage` — 强制使用 iMessage（要求接收者有 iMessage）
- `--service sms` — 强制使用 SMS（绿色气泡）
- `--service auto` — 让 Messages.app 决定（默认）

## 安全规则

1. **发送前始终确认接收者和消息内容**
2. **未经用户明确批准，切勿发送给未知号码**
3. **小心处理附件** — 确认文件路径存在
4. **限制发送频率** — 不要发送垃圾消息

## 示例工作流

用户："给妈妈发短信说我会迟到"

```bash
# 1. 查找妈妈的聊天
imsg chats --limit 20 --json | jq '.[] | select(.displayName | contains("Mom"))'

# 2. 与用户确认
# "找到妈妈的号码 +1555123456。发送 'I'll be late'  via iMessage？"

# 3. 确认后发送
imsg send --to "+1555123456" --text "I'll be late"
```
