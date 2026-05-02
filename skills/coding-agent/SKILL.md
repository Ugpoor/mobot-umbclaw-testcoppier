---
name: coding-agent
description: '通过后台进程将编码任务委托给 Codex、Claude Code 或 Pi 代理。使用场景：(1) 构建/创建新功能或应用，(2) 审查 PR（在临时目录中生成），(3) 重构大型代码库，(4) 需要文件探索的迭代编码。不适用：简单的单行修复（直接编辑），阅读代码（使用 read 工具），聊天中的线程绑定 ACP 测试请求（例如在 Discord 线程中生成/运行 Codex 或 Claude Code；使用 sessions_spawn 并设置 runtime:"acp"），或在 ~/clawd 工作区中的任何工作（永远不要在此处生成代理）。Claude Code：使用 --print --permission-mode bypassPermissions（不需要 PTY）。Codex/Pi/OpenCode：需要 pty:true。'
metadata:
  {
    "openclaw":
      {
        "emoji": "🧩",
        "requires": { "anyBins": ["claude", "codex", "opencode", "pi"] },
        "install":
          [
            {
              "id": "node-claude",
              "kind": "node",
              "package": "@anthropic-ai/claude-code",
              "bins": ["claude"],
              "label": "安装 Claude Code CLI (npm)",
            },
            {
              "id": "node-codex",
              "kind": "node",
              "package": "@openai/codex",
              "bins": ["codex"],
              "label": "安装 Codex CLI (npm)",
            },
          ],
      },
  }
---

# 编码代理 (bash-first)

使用 **bash**（可选后台模式）处理所有编码代理工作。简单有效。

## ⚠️ PTY 模式：Codex/Pi/OpenCode 需要，Claude Code 不需要

对于 **Codex、Pi 和 OpenCode**，仍然需要 PTY（交互式终端应用）：

```bash
# ✅ Codex/Pi/OpenCode 正确用法
bash pty:true command:"codex exec 'Your prompt'"
```

对于 **Claude Code**（`claude` CLI），请使用 `--print --permission-mode bypassPermissions` 代替。
带有 PTY 的 `--dangerously-skip-permissions` 可能会在确认对话框后退出。
`--print` 模式保持完整的工具访问权限并避免交互式确认：

```bash
# ✅ Claude Code 正确用法（不需要 PTY）
cd /path/to/project && claude --permission-mode bypassPermissions --print 'Your task'

# 后台执行：在 exec 工具上使用 background:true

# ❌ Claude Code 错误用法
bash pty:true command:"claude --dangerously-skip-permissions 'task'"
```

### Bash 工具参数

| 参数         | 类型    | 描述                                                                 |
| ------------ | ------- | --------------------------------------------------------------------- |
| `command`    | string  | 要运行的 shell 命令                                                  |
| `pty`        | boolean | **编码代理必须使用！** 为交互式 CLI 分配伪终端                     |
| `workdir`    | string  | 工作目录（代理只能看到此文件夹的上下文）                             |
| `background` | boolean | 在后台运行，返回 sessionId 用于监控                                  |
| `timeout`    | number  | 超时时间（秒）（过期时终止进程）                                      |
| `elevated`   | boolean | 在主机上运行而不是沙箱中（如果允许）                                |

### 进程工具操作（用于后台会话）

| 操作         | 描述                                          |
| ----------- | ---------------------------------------------------- |
| `list`      | 列出所有运行/最近的会话                     |
| `poll`      | 检查会话是否仍在运行                    |
| `log`       | 获取会话输出（可选偏移/限制）      |
| `write`     | 向 stdin 发送原始数据                               |
| `submit`    | 发送数据 + 换行（如打字并按 Enter） |
| `send-keys` | 发送键令牌或十六进制字节                         |
| `paste`     | 粘贴文本（可选括号模式）            |
| `kill`      | 终止会话                                |

---

## 快速开始：一次性任务

对于快速提示/聊天，创建一个临时 git 仓库并运行：

```bash
# 快速聊天（Codex 需要 git 仓库！）
SCRATCH=$(mktemp -d) && cd $SCRATCH && git init && codex exec "Your prompt here"

# 或者在真实项目中 - 使用 PTY！
bash pty:true workdir:~/Projects/myproject command:"codex exec 'Add error handling to the API calls'"
```

**为什么需要 git init？** Codex 拒绝在受信任的 git 目录之外运行。创建临时仓库可以解决这个问题。

---

## 模式：workdir + background + pty

对于较长的任务，使用带有 PTY 的后台模式：

```bash
# 在目标目录中启动代理（使用 PTY！）
bash pty:true workdir:~/project background:true command:"codex exec --full-auto 'Build a snake game'"
# 返回 sessionId 用于跟踪

# 监控进度
process action:log sessionId:XXX

# 检查是否完成
process action:poll sessionId:XXX

# 发送输入（如果代理提问）
process action:write sessionId:XXX data:"y"

# 提交并按 Enter（如输入 "yes" 并按 Enter）
process action:submit sessionId:XXX data:"yes"

# 必要时终止
process action:kill sessionId:XXX
```

**为什么 workdir 很重要：** 代理在一个专注的目录中启动，不会漫游读取无关文件（如你的 soul.md 😅）。

---

## Codex CLI

**模型：** `gpt-5.2-codex` 是默认模型（在 ~/.codex/config.toml 中设置）

### 标志

| 标志            | 效果                                             |
| --------------- | -------------------------------------------------- |
| `exec "prompt"` | 一次性执行，完成后退出                |
| `--full-auto`   | 沙箱模式但在工作区中自动批准           |
| `--yolo`        | 无沙箱，无批准（最快，最危险） |

### 构建/创建

```bash
# 快速一次性执行（自动批准）- 记住使用 PTY！
bash pty:true workdir:~/project command:"codex exec --full-auto 'Build a dark mode toggle'"

# 后台执行较长工作
bash pty:true workdir:~/project background:true command:"codex --yolo 'Refactor the auth module'"
```

### 审查 PR

**⚠️ 关键：永远不要在 OpenClaw 自己的项目文件夹中审查 PR！**
克隆到临时文件夹或使用 git worktree。

```bash
# 克隆到临时目录进行安全审查
REVIEW_DIR=$(mktemp -d)
git clone https://github.com/user/repo.git $REVIEW_DIR
cd $REVIEW_DIR && gh pr checkout 130
bash pty:true workdir:$REVIEW_DIR command:"codex review --base origin/main"
# 完成后清理：trash $REVIEW_DIR

# 或使用 git worktree（保持 main 分支完整）
git worktree add /tmp/pr-130-review pr-130-branch
bash pty:true workdir:/tmp/pr-130-review command:"codex review --base main"
```

### 批量 PR 审查（并行军队！）

```bash
# 先获取所有 PR 引用
git fetch origin '+refs/pull/*/head:refs/remotes/origin/pr/*'

# 部署军队 - 每个 PR 一个 Codex（都使用 PTY！）
bash pty:true workdir:~/project background:true command:"codex exec 'Review PR #86. git diff origin/main...origin/pr/86'"
bash pty:true workdir:~/project background:true command:"codex exec 'Review PR #87. git diff origin/main...origin/pr/87'"

# 监控所有
process action:list

# 将结果发布到 GitHub
gh pr comment <PR#> --body "<review content>"
```

---

## Claude Code

```bash
# 前台执行
bash workdir:~/project command:"claude --permission-mode bypassPermissions --print 'Your task'"

# 后台执行
bash workdir:~/project background:true command:"claude --permission-mode bypassPermissions --print 'Your task'"
```

---

## OpenCode

```bash
bash pty:true workdir:~/project command:"opencode run 'Your task'"
```

---

## Pi 编码代理

```bash
# 安装：npm install -g @mariozechner/pi-coding-agent
bash pty:true workdir:~/project command:"pi 'Your task'"

# 非交互模式（仍推荐使用 PTY）
bash pty:true command:"pi -p 'Summarize src/'"

# 不同的提供者/模型
bash pty:true command:"pi --provider openai --model gpt-4o-mini -p 'Your task'"
```

**注意：** Pi 现在已启用 Anthropic 提示缓存（PR #584，2026 年 1 月合并）！

---

## 使用 git worktrees 并行修复问题

对于并行修复多个问题，使用 git worktrees：

```bash
# 1. 为每个问题创建 worktree
git worktree add -b fix/issue-78 /tmp/issue-78 main
git worktree add -b fix/issue-99 /tmp/issue-99 main

# 2. 在每个 worktree 中启动 Codex（后台 + PTY！）
bash pty:true workdir:/tmp/issue-78 background:true command:"pnpm install && codex --yolo 'Fix issue #78: <description>. Commit and push.'"
bash pty:true workdir:/tmp/issue-99 background:true command:"pnpm install && codex --yolo 'Fix issue #99 from the approved ticket summary. Implement only the in-scope edits and commit after review.'"

# 3. 监控进度
process action:list
process action:log sessionId:XXX

# 4. 修复后创建 PR
cd /tmp/issue-78 && git push -u origin fix/issue-78
gh pr create --repo user/repo --head fix/issue-78 --title "fix: ..." --body "..."

# 5. 清理
git worktree remove /tmp/issue-78
git worktree remove /tmp/issue-99
```

---

## ⚠️ 规则

1. **为每个代理使用正确的执行模式**：
   - Codex/Pi/OpenCode：`pty:true`
   - Claude Code：`--print --permission-mode bypassPermissions`（不需要 PTY）
2. **尊重工具选择** - 如果用户要求使用 Codex，就使用 Codex。
   - 编排器模式：不要自己手动编写补丁。
   - 如果代理失败/挂起，重新生成它或向用户请求指导，但不要默默地接管。
3. **要有耐心** - 不要因为会话"慢"就终止它们
4. **使用 process:log 监控** - 检查进度而不干扰
5. **构建使用 --full-auto** - 自动批准更改
6. **审查使用默认模式** - 不需要特殊标志
7. **并行是可以的** - 同时运行多个 Codex 进程进行批处理工作
8. **永远不要在 OpenClaw 状态目录内启动 Codex**（`$OPENCLAW_STATE_DIR`，默认 `~/.openclaw`）- 它会读取你的灵魂文档并对组织结构产生奇怪的想法！
9. **永远不要在 ~/Projects/openclaw/ 中 checkout 分支** - 那是 LIVE OpenClaw 实例！

---

## 进度更新（关键）

当你在后台生成编码代理时，让用户了解情况。

- 启动时发送 1 条简短消息（运行什么 + 在哪里）。
- 然后只在发生变化时再次更新：
  - 里程碑完成（构建完成，测试通过）
  - 代理提问 / 需要输入
  - 遇到错误或需要用户操作
  - 代理完成（包括更改内容 + 位置）
- 如果你终止会话，立即说明你终止了它以及原因。

这可以防止用户只看到"Agent failed before reply"而不知道发生了什么。

---

## 完成时自动通知

对于长时间运行的后台任务，在提示中添加唤醒触发器，以便代理完成时 OpenClaw 立即收到通知（而不是等待下一次心跳）：

```
... your task here.

When completely finished, run this command to notify me:
openclaw system event --text "Done: [brief summary of what was built]" --mode now
```

**示例：**

```bash
bash pty:true workdir:~/project background:true command:"codex --yolo exec 'Build a REST API for todos.

When completely finished, run: openclaw system event --text \"Done: Built todos REST API with CRUD endpoints\" --mode now'"
```

这会触发立即唤醒事件 — Skippy 在几秒钟内收到通知，而不是 10 分钟。

---

## 学习经验（2026 年 1 月）

- **PTY 是必不可少的**：编码代理是交互式终端应用。没有 `pty:true`，输出会中断或代理会挂起。
- **需要 git 仓库**：Codex 不会在 git 目录之外运行。使用 `mktemp -d && git init` 进行临时工作。
- **exec 是你的朋友**：`codex exec "prompt"` 运行并干净地退出 - 非常适合一次性任务。
- **submit vs write**：使用 `submit` 发送输入 + Enter，使用 `write` 发送不带换行符的原始数据。
- **Sass 有效**：Codex 对有趣的提示反应良好。让它写一首关于成为魔博第二小提琴手的俳句，得到：_"次席执笔，代码由我来/星际魔博，节拍由他带/按键闪烁，我就跟着来"_ 🦹‍♂️
