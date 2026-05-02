---
name: wacli
description: 通过 wacli CLI 向其他人发送 WhatsApp 消息或搜索/同步 WhatsApp 历史记录（不用于正常用户聊天）。
homepage: https://wacli.sh
metadata:
  {
    "openclaw":
      {
        "emoji": "📱",
        "requires": { "bins": ["wacli"] },
        "install":
          [
            {
              "id": "brew",
              "kind": "brew",
              "formula": "steipete/tap/wacli",
              "bins": ["wacli"],
              "label": "安装 wacli (brew)",
            },
            {
              "id": "go",
              "kind": "go",
              "module": "github.com/steipete/wacli/cmd/wacli@latest",
              "bins": ["wacli"],
              "label": "安装 wacli (go)",
            },
          ],
      },
  }
---

# wacli

仅当用户明确要求您在 WhatsApp 上向其他人发送消息或要求同步/搜索 WhatsApp 历史记录时使用 `wacli`。
不要将 `wacli` 用于正常的用户聊天；OpenClaw 会自动路由 WhatsApp 对话。
如果用户正在 WhatsApp 上与您聊天，除非他们要求您联系第三方，否则不应使用此工具。

安全

- 需要明确的收件人和消息文本。
- 发送前确认收件人和消息。
- 如果有任何歧义，请提出澄清问题。

认证和同步

- `wacli auth`（QR 登录 + 初始同步）
- `wacli sync --follow`（持续同步）
- `wacli doctor`

查找聊天和消息

- `wacli chats list --limit 20 --query "name or number"`
- `wacli messages search "query" --limit 20 --chat <jid>`
- `wacli messages search "invoice" --after 2025-01-01 --before 2025-12-31`

历史记录回填

- `wacli history backfill --chat <jid> --requests 2 --count 50`

发送

- 文本：`wacli send text --to "+14155551212" --message "Hello! Are you free at 3pm?"`
- 群组：`wacli send text --to "1234567890-123456789@g.us" --message "Running 5 min late."`
- 文件：`wacli send file --to "+14155551212" --file /path/agenda.pdf --caption "Agenda"`

注意事项

- 存储目录：`~/.wacli`（使用 `--store` 覆盖）。
- 解析时使用 `--json` 获取机器可读输出。
- 回填需要您的手机在线；结果是尽力而为的。
- 常规用户聊天不需要 WhatsApp CLI；它用于向其他人发送消息。
- JID：直接聊天看起来像 `<number>@s.whatsapp.net`；群组看起来像 `<id>@g.us`（使用 `wacli chats list` 查找）。
