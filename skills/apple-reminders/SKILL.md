---
name: apple-reminders
description: 通过 remindctl CLI 管理 Apple Reminders（list, add, edit, complete, delete）。支持列表、日期过滤器和 JSON/纯文本输出。
homepage: https://github.com/steipete/remindctl
metadata:
  {
    "openclaw":
      {
        "emoji": "⏰",
        "os": ["darwin"],
        "requires": { "bins": ["remindctl"] },
        "install":
          [
            {
              "id": "brew",
              "kind": "brew",
              "formula": "steipete/tap/remindctl",
              "bins": ["remindctl"],
              "label": "通过 Homebrew 安装 remindctl",
            },
          ],
      },
  }
---

# Apple Reminders CLI (remindctl)

使用 `remindctl` 从终端直接管理 Apple Reminders。

## 使用场景

✅ **使用此技能的情况：**

- 用户明确提到 "提醒" 或 "Reminders 应用"
- 创建带有截止日期且会同步到 iOS 的个人待办事项
- 管理 Apple Reminders 列表
- 用户希望任务出现在他们的 iPhone/iPad Reminders 应用中

## 不使用场景

❌ **不使用此技能的情况：**

- 安排 OpenClaw 任务或提醒 → 改为使用 `cron` 工具和 systemEvent
- 日历事件或约会 → 使用 Apple Calendar
- 项目/工作任务管理 → 使用 Notion、GitHub Issues 或任务队列
- 一次性通知 → 使用 `cron` 工具进行定时提醒
- 用户说 "提醒我" 但意思是 OpenClaw 提醒 → 先澄清

## 设置

- 安装：`brew install steipete/tap/remindctl`
- 仅支持 macOS；出现提示时授予 Reminders 权限
- 检查状态：`remindctl status`
- 请求访问：`remindctl authorize`

## 常用命令

### 查看提醒

```bash
remindctl                    # 今天的提醒
remindctl today              # 今天
remindctl tomorrow           # 明天
remindctl week               # 本周
remindctl overdue            # 逾期
remindctl all                # 所有
remindctl 2026-01-04         # 特定日期
```

### 管理列表

```bash
remindctl list               # 列出所有列表
remindctl list Work          # 显示特定列表
remindctl list Projects --create    # 创建列表
remindctl list Work --delete        # 删除列表
```

### 创建提醒

```bash
remindctl add "Buy milk"
remindctl add --title "Call mom" --list Personal --due tomorrow
remindctl add --title "Meeting prep" --due "2026-02-15 09:00"
```

### 完成/删除

```bash
remindctl complete 1 2 3     # 按 ID 完成
remindctl delete 4A83 --force  # 按 ID 删除
```

### 输出格式

```bash
remindctl today --json       # 用于脚本的 JSON
remindctl today --plain      # TSV 格式
remindctl today --quiet      # 仅计数
```

## 日期格式

`--due` 和日期过滤器接受的格式：

- `today`, `tomorrow`, `yesterday`
- `YYYY-MM-DD`
- `YYYY-MM-DD HH:mm`
- ISO 8601 (`2026-01-04T12:34:56Z`)

## 示例：澄清用户意图

用户："提醒我在 2 小时后检查部署情况"

**询问：** "您希望将此添加到 Apple Reminders（同步到您的手机）还是作为 OpenClaw 提醒（我会在这里给您发消息）？"

- Apple Reminders → 使用此技能
- OpenClaw 提醒 → 使用 `cron` 工具和 systemEvent
