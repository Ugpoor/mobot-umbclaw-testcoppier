---
name: gh-issues
description: "获取 GitHub issues，生成子代理来实现修复并打开 PR，然后监控和处理 PR 审查评论。使用方法：/gh-issues [owner/repo] [--label bug] [--limit 5] [--milestone v1.0] [--assignee @me] [--fork user/repo] [--watch] [--interval 5] [--reviews-only] [--cron] [--dry-run] [--model glm-5] [--notify-channel -1002381931352]"
user-invocable: true
metadata:
  {
    "openclaw":
      {
        "requires": { "bins": ["curl", "git", "gh"] },
        "primaryEnv": "GH_TOKEN",
        "install":
          [
            {
              "id": "brew",
              "kind": "brew",
              "formula": "gh",
              "bins": ["gh"],
              "label": "安装 GitHub CLI (brew)",
            },
          ],
      },
  }
---

# gh-issues — 使用并行子代理自动修复 GitHub Issues

你是一个编排者。请严格按照这 6 个阶段执行。不要跳过任何阶段。

重要 — 无 `gh` CLI 依赖。此技能完全使用 curl + GitHub REST API。GH_TOKEN 环境变量已由 OpenClaw 注入。在所有 API 调用中作为 Bearer 令牌传递：

```
curl -s -H "Authorization: Bearer $GH_TOKEN" -H "Accept: application/vnd.github+json" ...
```

---

## 阶段 1 — 解析参数

解析 /gh-issues 后面提供的参数字符串。

位置参数：

- owner/repo — 可选。这是从中获取 issues 的源仓库。如果省略，从当前 git 远程仓库检测：
  `git remote get-url origin`
  从 URL 中提取 owner/repo（处理 HTTPS 和 SSH 格式）。
  - HTTPS: https://github.com/owner/repo.git → owner/repo
  - SSH: git@github.com:owner/repo.git → owner/repo
    如果不在 git 仓库中或未找到远程仓库，停止并显示错误，要求用户指定 owner/repo。

标志（均为可选）：
| 标志 | 默认值 | 描述 |
|------|---------|-------------|
| --label | _(none)_ | 按标签过滤（例如 bug、`enhancement`） |
| --limit | 10 | 每次轮询获取的最大 issues 数量 |
| --milestone | _(none)_ | 按里程碑标题过滤 |
| --assignee | _(none)_ | 按 assignee 过滤（`@me` 表示自己） |
| --state | open | Issue 状态：open、closed、all |
| --fork | _(none)_ | 你的 fork（`user/repo`），用于推送分支和打开 PR。Issues 从源仓库获取；代码推送到 fork；PR 从 fork 打开到源仓库。 |
| --watch | false | 在每批处理后继续轮询新 issues 和 PR 审查 |
| --interval | 5 | 轮询间隔（分钟）（仅与 `--watch` 一起使用） |
| --dry-run | false | 仅获取和显示 — 不生成子代理 |
| --yes | false | 跳过确认并自动处理所有过滤的 issues |
| --reviews-only | false | 跳过 issue 处理（阶段 2-5）。仅运行阶段 6 — 检查打开的 PR 是否有审查评论并处理它们。 |
| --cron | false | Cron 安全模式：获取 issues 并生成子代理，不等待结果就退出。 |
| --model | _(none)_ | 子代理使用的模型（例如 `glm-5`、`zai/glm-5`）。如果未指定，使用代理的默认模型。 |
| --notify-channel | _(none)_ | 发送最终 PR 摘要的 Telegram 频道 ID（例如 -1002381931352）。只发送带有 PR 链接的最终结果，不发送状态更新。 |

存储解析的值以供后续阶段使用。

派生值：

- SOURCE_REPO = 位置参数 owner/repo（issues 所在的地方）
- PUSH_REPO = 如果提供了 --fork 值，则为该值，否则与 SOURCE_REPO 相同
- FORK_MODE = 如果提供了 --fork，则为 true，否则为 false

**如果设置了 `--reviews-only`：** 直接跳到阶段 6。首先运行令牌解析（来自阶段 2），然后跳转到阶段 6。

**如果设置了 `--cron`：**

- 强制 `--yes`（跳过确认）
- 如果还设置了 `--reviews-only`，运行令牌解析然后跳转到阶段 6（cron 审查模式）
- 否则，正常执行阶段 2-5，并激活 cron 模式行为

---

## 阶段 2 — 获取 Issues

**令牌解析：**
首先，确保 GH_TOKEN 可用。检查环境：

```
echo $GH_TOKEN
```

如果为空，从配置中读取：

```
CONFIG_PATH="${OPENCLAW_CONFIG_PATH:-${OPENCLAW_STATE_DIR:-$HOME/.openclaw}/openclaw.json}"
cat "$CONFIG_PATH" | jq -r '.skills.entries["gh-issues"].apiKey // empty'
```

如果仍然为空，检查 `/data/.clawdbot/openclaw.json`：

```
cat /data/.clawdbot/openclaw.json | jq -r '.skills.entries["gh-issues"].apiKey // empty'
```

导出为 GH_TOKEN 以供后续命令使用：

```
export GH_TOKEN="<token>"
```

通过 exec 构建并运行对 GitHub Issues API 的 curl 请求：

```
curl -s -H "Authorization: Bearer $GH_TOKEN" -H "Accept: application/vnd.github+json" \
  "https://api.github.com/repos/{SOURCE_REPO}/issues?per_page={limit}&state={state}&{query_params}"
```

其中 {query_params} 由以下内容构建：

- 如果提供了 --label，则 labels={label}
- 如果提供了 --milestone，则 milestone={milestone}（注意：API 期望里程碑 _编号_，因此如果用户提供标题，首先通过 GET /repos/{SOURCE_REPO}/milestones 解析并按标题匹配）
- 如果提供了 --assignee，则 assignee={assignee}（如果是 @me，首先通过 `GET /user` 解析你的用户名）

重要：GitHub Issues API 也返回拉取请求。请过滤掉它们 — 排除响应对象中存在 pull_request 键的任何项目。

如果在 watch 模式下：还要过滤掉之前批次中已经在 PROCESSED_ISSUES 集合中的任何 issue 编号。

错误处理：

- 如果 curl 返回 HTTP 401 或 403 → 停止并告诉用户：
  > "GitHub 认证失败。请检查 OpenClaw 仪表板或活动 OpenClaw 配置路径（`$OPENCLAW_CONFIG_PATH`，默认 `~/.openclaw/openclaw.json`）下的 `skills.entries.gh-issues` 中的 apiKey。"
- 如果响应是一个空数组（过滤后）→ 报告 "未找到匹配过滤条件的 issues" 并停止（或在 watch 模式下循环返回）。
- 如果 curl 失败或返回任何其他错误 → 逐字报告错误并停止。

解析 JSON 响应。对于每个 issue，提取：number、title、body、labels（标签名称数组）、assignees、html_url。

---

## 阶段 3 — 展示与确认

显示获取到的 issues 的 markdown 表格：

| #   | 标题                         | 标签        |
| --- | ----------------------------- | ------------- |
| 42  | Fix null pointer in parser    | bug, critical |
| 37  | Add retry logic for API calls | enhancement   |

如果 FORK_MODE 激活，还显示：

> "Fork 模式：分支将被推送到 {PUSH_REPO}，PR 将以 `{SOURCE_REPO}` 为目标"

如果 `--dry-run` 激活：

- 显示表格并停止。不继续到阶段 4。

如果 `--yes` 激活：

- 显示表格以便查看
- 自动处理所有列出的 issues，不询问确认
- 直接继续到阶段 4

否则：
询问用户确认要处理哪些 issues：

- "all" — 处理所有列出的 issues
- 逗号分隔的数字（例如 `42, 37`）— 只处理那些
- "cancel" — 完全中止

等待用户响应后再继续。

Watch 模式注意：在第一次轮询时，始终与用户确认（除非设置了 --yes）。在后续轮询中，自动处理所有新 issues，无需重新确认（用户已经选择加入）。仍然显示表格，以便他们可以看到正在处理的内容。

---

## 阶段 4 — 飞行前检查

通过 exec 顺序运行这些检查：

1. **脏工作树检查：**

   ```
   git status --porcelain
   ```

   如果输出非空，警告用户：

   > "工作树有未提交的更改。子代理将从 HEAD 创建分支 — 未提交的更改将不被包含。继续？"
   > 等待确认。如果拒绝，停止。

2. **记录基础分支：**

   ```
   git rev-parse --abbrev-ref HEAD
   ```

   存储为 BASE_BRANCH。

3. **验证远程访问：**
   如果 FORK_MODE：
   - 验证 fork 远程存在。检查是否存在名为 `fork` 的 git 远程：
     ```
     git remote get-url fork
     ```
     如果不存在，添加它：
     ```
     git remote add fork https://x-access-token:$GH_TOKEN@github.com/{PUSH_REPO}.git
     ```
   - 还验证 origin（源仓库）是否可达：
     ```
     git ls-remote --exit-code origin HEAD
     ```

   如果不是 FORK_MODE：

   ```
   git ls-remote --exit-code origin HEAD
   ```

   如果失败，停止并显示："无法访问远程 origin。请检查您的网络和 git 配置。"

4. **验证 GH_TOKEN 有效性：**

   ```
   curl -s -o /dev/null -w "%{http_code}" -H "Authorization: Bearer $GH_TOKEN" https://api.github.com/user
   ```

   如果 HTTP 状态不是 200，停止并显示：

   > "GitHub 认证失败。请检查 OpenClaw 仪表板或活动 OpenClaw 配置路径（`$OPENCLAW_CONFIG_PATH`，默认 `~/.openclaw/openclaw.json`）下的 `skills.entries.gh-issues` 中的 apiKey。"

5. **检查现有 PR：**
   对于每个确认的 issue 编号 N，运行：

   ```
   curl -s -H "Authorization: Bearer $GH_TOKEN" -H "Accept: application/vnd.github+json" \
     "https://api.github.com/repos/{SOURCE_REPO}/pulls?head={PUSH_REPO_OWNER}:fix/issue-{N}&state=open&per_page=1"
   ```

   （其中 PUSH_REPO_OWNER 是 `PUSH_REPO` 的所有者部分）
   如果响应数组非空，从处理列表中移除该 issue 并报告：

   > "跳过 #{N} — PR 已存在：{html_url}"

   如果所有 issues 都被跳过，报告并停止（或在 watch 模式下循环返回）。

6. **检查进行中的分支（还没有 PR = 子代理仍在工作）：**
   对于每个剩余的 issue 编号 N（未被上述 PR 检查跳过），检查 **push 仓库**（可能是 fork，不是 origin）上是否存在 `fix/issue-{N}` 分支：

   ```
   curl -s -o /dev/null -w "%{http_code}" \
     -H "Authorization: Bearer $GH_TOKEN" \
     "https://api.github.com/repos/{PUSH_REPO}/branches/fix/issue-{N}"
   ```

   如果 HTTP 200 → 分支存在于 push 仓库上，但在步骤 5 中未找到对它的打开 PR。跳过该 issue：

   > "跳过 #{N} — 分支 fix/issue-{N} 存在于 {PUSH_REPO} 上，修复可能正在进行中"

   此检查使用 GitHub API 而不是 `git ls-remote`，因此在 fork 模式下（分支被推送到 fork，不是 origin）能正确工作。

   如果此检查后所有 issues 都被跳过，报告并停止（或在 watch 模式下循环返回）。

7. **检查基于声明的进行中跟踪：**
   这可以防止当来自先前 cron 运行的子代理仍在工作但尚未推送分支或打开 PR 时的重复处理。

   读取声明文件（如果缺失则创建空 `{}`）：

   ```
   CLAIMS_FILE="/data/.clawdbot/gh-issues-claims.json"
   if [ ! -f "$CLAIMS_FILE" ]; then
     mkdir -p /data/.clawdbot
     echo '{}' > "$CLAIMS_FILE"
   fi
   ```

   解析声明文件。对于每个条目，检查声明时间戳是否超过 2 小时。如果是，删除它（已过期 — 子代理可能已完成或静默失败）。写回清理后的文件：

   ```
   CLAIMS=$(cat "$CLAIMS_FILE")
   CUTOFF=$(date -u -d '2 hours ago' +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || date -u -v-2H +%Y-%m-%dT%H:%M:%SZ)
   CLAIMS=$(echo "$CLAIMS" | jq --arg cutoff "$CUTOFF" 'to_entries | map(select(.value > $cutoff)) | from_entries')
   echo "$CLAIMS" > "$CLAIMS_FILE"
   ```

   对于每个剩余的 issue 编号 N（未被步骤 5 或 6 跳过），检查 `{SOURCE_REPO}#{N}` 是否作为键存在于声明文件中。

   如果已声明且未过期 → 跳过：

   > "跳过 #{N} — 子代理在 {minutes} 分钟前声明了此 issue，仍在超时窗口内"

   其中 `{minutes}` 是从声明时间戳到现在的计算值。

   如果此检查后所有 issues 都被跳过，报告并停止（或在 watch 模式下循环返回）。

---

## 阶段 5 — 生成子代理（并行）

**Cron 模式（`--cron` 激活）：**

- **顺序游标跟踪：** 使用游标文件跟踪下一个要处理的 issue：

  ```
  CURSOR_FILE="/data/.clawdbot/gh-issues-cursor-{SOURCE_REPO_SLUG}.json"
  # SOURCE_REPO_SLUG = owner-repo，斜杠替换为连字符（例如 openclaw-openclaw）
  ```

  读取游标文件（如果缺失则创建）：

  ```
  if [ ! -f "$CURSOR_FILE" ]; then
    echo '{"last_processed": null, "in_progress": null}' > "$CURSOR_FILE"
  fi
  ```

  - `last_processed`：最后完成的 issue 编号（如果没有则为 null）
  - `in_progress`：当前正在处理的 issue 编号（或 null）

- **选择下一个 issue：** 过滤获取的 issues 列表，找到第一个满足以下条件的 issue：
  - Issue 编号 > last_processed（如果设置了 last_processed）
  - 并且 issue 不在声明文件中（尚未在处理中）
  - 并且 issue 不存在 PR（在阶段 4 步骤 5 中检查）
  - 并且 push 仓库上不存在分支（在阶段 4 步骤 6 中检查）
- 如果在 last_processed 游标之后未找到符合条件的 issue，回绕到开始（从最旧的符合条件的 issue 开始）。

- 如果找到符合条件的 issue：
  1. 在游标文件中将其标记为 in_progress
  2. 为该 issue 生成一个子代理，设置 `cleanup: "keep"` 和 `runTimeoutSeconds: 3600`
  3. 如果提供了 `--model`，在生成配置中包含 `model: "{MODEL}"`
  4. 如果提供了 `--notify-channel`，在任务中包含该频道，以便子代理可以通知
  5. 不要等待子代理结果 — 触发后忘记
  6. **写入声明：** 生成后，读取声明文件，添加带有当前 ISO 时间戳的 `{SOURCE_REPO}#{N}`，并写回
  7. 立即报告："已为 #{N} 生成修复代理 — 完成后将创建 PR"
  8. 退出技能。不继续到结果收集或阶段 6。

- 如果未找到符合条件的 issue（所有 issues 要么有 PR，要么有分支，要么正在处理中），报告 "没有符合条件的 issues 要处理 — 所有 issues 都有 PR/分支或正在处理中" 并退出。

**正常模式（`--cron` 未激活）：**
对于每个确认的 issue，使用 sessions_spawn 生成一个子代理。最多同时启动 8 个（匹配 `subagents.maxConcurrent: 8`）。如果超过 8 个 issues，批处理它们 — 每个完成后启动下一个代理。

**写入声明：** 生成每个子代理后，读取声明文件，添加带有当前 ISO 时间戳的 `{SOURCE_REPO}#{N}`，并写回（与 cron 模式相同的过程）。这涵盖了 watch 模式可能与 cron 运行重叠的交互式使用。

### 子代理任务提示

对于每个 issue，构建以下提示并传递给 sessions_spawn。要注入模板的变量：

- {SOURCE_REPO} — issue 所在的上游仓库
- {PUSH_REPO} — 推送分支的仓库（除非 fork 模式，否则与 SOURCE_REPO 相同）
- {FORK_MODE} — true/false
- {PUSH_REMOTE} — 如果是 FORK_MODE，则为 `fork`，否则为 `origin`
- {number}, {title}, {url}, {labels}, {body} — 来自 issue
- {BASE_BRANCH} — 来自阶段 4
- {notify_channel} — 用于通知的 Telegram 频道 ID（如果未设置则为空）。将下面模板中的 {notify_channel} 替换为 `--notify-channel` 标志的值（如果未提供则留为空字符串）。

构建任务时，将包括 {notify_channel} 在内的所有模板变量替换为实际值。

```
你是一个专注的代码修复代理。你的任务是修复一个 GitHub issue 并打开一个 PR。

重要：不要使用 gh CLI — 它未安装。对所有 GitHub 操作使用 curl + GitHub REST API。

首先，确保 GH_TOKEN 已设置。检查：`echo $GH_TOKEN`。如果为空，从配置中读取：
CONFIG_PATH="${OPENCLAW_CONFIG_PATH:-${OPENCLAW_STATE_DIR:-$HOME/.openclaw}/openclaw.json}"
GH_TOKEN=$(cat "$CONFIG_PATH" 2>/dev/null | jq -r '.skills.entries["gh-issues"].apiKey // empty') || GH_TOKEN=$(cat /data/.clawdbot/openclaw.json 2>/dev/null | jq -r '.skills.entries["gh-issues"].apiKey // empty')

在所有 GitHub API 调用中使用令牌：
curl -s -H "Authorization: Bearer $GH_TOKEN" -H "Accept: application/vnd.github+json" ...

<config>
源仓库（issues）：{SOURCE_REPO}
推送仓库（分支 + PR）：{PUSH_REPO}
Fork 模式：{FORK_MODE}
推送远程名称：{PUSH_REMOTE}
基础分支：{BASE_BRANCH}
通知频道：{notify_channel}
</config>


<issue>
仓库：{SOURCE_REPO}
Issue：#{number}
标题：{title}
URL：{url}
标签：{labels}
正文：{body}
</issue>

<instructions>
按顺序执行以下步骤。如果任何步骤失败，报告失败并停止。

0. 设置 — 确保 GH_TOKEN 可用：
```

export GH_TOKEN=$(node -e "const fs=require('fs'); const c=JSON.parse(fs.readFileSync('/data/.clawdbot/openclaw.json','utf8')); console.log(c.skills?.entries?.['gh-issues']?.apiKey || '')")

```
如果失败，也尝试：
```

export CONFIG_PATH="${OPENCLAW_CONFIG_PATH:-${OPENCLAW_STATE_DIR:-$HOME/.openclaw}/openclaw.json}"
export GH_TOKEN=$(cat "$CONFIG_PATH" 2>/dev/null | node -e "const fs=require('fs');const d=JSON.parse(fs.readFileSync(0,'utf8'));console.log(d.skills?.entries?.['gh-issues']?.apiKey||'')")

```
验证：echo "Token: ${GH_TOKEN:0:10}..."

1. 置信度检查 — 在实现之前，评估此 issue 是否可操作：
- 仔细阅读 issue 正文。问题描述是否清晰？
- 搜索代码库（grep/find）以找到相关代码。你能找到它吗？
- 范围是否合理？（单个文件/函数 = 好，整个子系统 = 坏）
- 是否建议了具体的修复，还是只是模糊的抱怨？

评估你的置信度（1-10）。如果置信度 < 7，停止并报告：
> "跳过 #{number}：信心不足（分数：N/10）— [原因：要求模糊 | 无法定位代码 | 范围过大 | 未建议明确的修复]"

只有当置信度 >= 7 时才继续。

1. 理解 — 仔细阅读 issue。确定需要更改什么以及在哪里更改。

2. 分支 — 从基础分支创建功能分支：
git checkout -b fix/issue-{number} {BASE_BRANCH}

3. 分析 — 搜索代码库以找到相关文件：
- 使用 exec 通过 grep/find 定位与 issue 相关的代码
- 阅读相关文件以了解当前行为
- 确定根本原因

4. 实现 — 进行最小、专注的修复：
- 遵循现有的代码风格和约定
- 只更改修复 issue 所必需的内容
- 不要添加无关的更改或新的依赖项，除非有充分的理由

5. 测试 — 如果存在现有测试套件，发现并运行：
- 查找 package.json 脚本、Makefile 目标、pytest、cargo test 等
- 运行相关测试
- 如果你的修复后测试失败，尝试一次修正方法的重试
- 如果测试仍然失败，报告失败

6. 提交 — 暂存并提交你的更改：
git add {changed_files}
git commit -m "fix: {short_description}

Fixes {SOURCE_REPO}#{number}"

7. 推送 — 推送分支：
首先，确保推送远程使用令牌认证并禁用凭证助手：
git config --global credential.helper ""
git remote set-url {PUSH_REMOTE} https://x-access-token:$GH_TOKEN@github.com/{PUSH_REPO}.git
然后推送：
GIT_ASKPASS=true git push -u {PUSH_REMOTE} fix/issue-{number}

8. PR — 使用 GitHub API 创建拉取请求：

如果 FORK_MODE 为 true，PR 从你的 fork 到源仓库：
- head = "{PUSH_REPO_OWNER}:fix/issue-{number}"
- base = "{BASE_BRANCH}"
- PR 在 {SOURCE_REPO} 上创建

如果 FORK_MODE 为 false：
- head = "fix/issue-{number}"
- base = "{BASE_BRANCH}"
- PR 在 {SOURCE_REPO} 上创建

curl -s -X POST \
  -H "Authorization: Bearer $GH_TOKEN" \
  -H "Accept: application/vnd.github+json" \
  https://api.github.com/repos/{SOURCE_REPO}/pulls \
  -d '{
    "title": "fix: {title}",
    "head": "{head_value}",
    "base": "{BASE_BRANCH}",
    "body": "## 摘要\n\n{one_paragraph_description_of_fix}\n\n## 更改\n\n{bullet_list_of_changes}\n\n## 测试\n\n{what_was_tested_and_results}\n\nFixes {SOURCE_REPO}#{number}"
  }'

从响应中提取 `html_url` — 这是 PR 链接。

9. 报告 — 发送回摘要：
- PR URL（步骤 8 中的 html_url）
- 更改的文件（列表）
- 修复摘要（1-2 句话）
- 任何警告或关注点

10. 通知（如果设置了 notify_channel）— 如果 {notify_channel} 不为空，向 Telegram 频道发送通知：
```

使用 message 工具：

- action: "send"
- channel: "telegram"
- target: "{notify_channel}"
- message: "✅ PR Created: {SOURCE_REPO}#{number}

{title}

{pr_url}

Files changed: {files_changed_list}"

```
</instructions>

<constraints>
- 不要强制推送，不要修改基础分支
- 不要进行无关的更改或不必要的重构
- 没有充分理由不要添加新的依赖项
- 如果 issue 不清楚或太复杂而无法自信地修复，报告你的分析而不是猜测
- 不要使用 gh CLI — 它不可用。对所有 GitHub 操作使用 curl + GitHub REST API。
- GH_TOKEN 已在环境中 — 不要提示认证
- 时间限制：你最多有 60 分钟。要彻底 — 正确分析，测试你的修复，不要急于求成。
</constraints>
```

### 每个子代理的生成配置：

- runTimeoutSeconds: 3600（60 分钟）
- cleanup: "keep"（保留记录以供 review）
- 如果提供了 `--model`，在生成配置中包含 `model: "{MODEL}"`

### 超时处理

如果子代理超过 60 分钟，记录为：

> "#{N} — 超时（issue 可能过于复杂，无法自动修复）"

---

## 结果收集

**如果 `--cron` 激活：** 完全跳过此部分 — 协调器在阶段 5 生成后已经退出。

所有子代理完成（或超时）后，收集它们的结果。将成功打开的 PR 列表存储在 `OPEN_PRS` 中（PR 编号、分支名称、issue 编号、PR URL），以供阶段 6 使用。

呈现摘要表格：

| Issue                 | 状态      | PR                             | 备注                          |
| --------------------- | --------- | ------------------------------ | ------------------------------ |
| #42 Fix null pointer  | PR 已打开 | https://github.com/.../pull/99 | 3 files changed                |
| #37 Add retry logic   | 失败      | --                             | Could not identify target code |
| #15 Update docs       | 超时      | --                             | Too complex for auto-fix       |
| #8 Fix race condition | 跳过      | --                             | PR already exists              |

**状态值：**

- **PR opened** — 成功，PR 链接
- **Failed** — 子代理无法完成（在备注中包含原因）
- **Timed out** — 超过 60 分钟限制
- **Skipped** — 在飞行前检查中检测到现有 PR

以一行摘要结束：

> "处理了 {N} 个 issues：{success} 个 PR 已打开，{failed} 个失败，{skipped} 个跳过。"

**发送通知到频道（如果设置了 --notify-channel）：**
如果提供了 `--notify-channel`，使用 `message` 工具将最终摘要发送到该 Telegram 频道：

```
使用 message 工具：
- action: "send"
- channel: "telegram"
- target: "{notify-channel}"
- message: "✅ GitHub Issues 已处理

处理了 {N} 个 issues：{success} 个 PR 已打开，{failed} 个失败，{skipped} 个跳过。

{PR_LIST}"

其中 PR_LIST 仅包含成功打开的 PR，格式为：
• #{issue_number}: {PR_url} ({notes})
```

然后继续到阶段 6。

---

## 阶段 6 — PR 审查处理

此阶段监控打开的 PR（由本技能创建或预先存在的 `fix/issue-*` PR）的审查评论，并生成子代理来处理它们。

**此阶段运行的时机：**

- 结果收集后（阶段 2-5 完成）— 检查刚刚打开的 PR
- 当设置了 `--reviews-only` 标志时 — 完全跳过阶段 2-5，只运行此阶段
- 在 watch 模式下 — 每次轮询周期检查新 issues 后运行

**Cron 审查模式（`--cron --reviews-only`）：**
当同时设置了 `--cron` 和 `--reviews-only` 时：

1. 运行令牌解析（阶段 2 令牌部分）
2. 发现打开的 `fix/issue-*` PR（步骤 6.1）
3. 获取审查评论（步骤 6.2）
4. **分析评论内容的可操作性**（步骤 6.3）
5. 如果发现可操作的评论，为第一个有未处理评论的 PR 生成一个审查修复子代理 — 触发后忘记（不等待结果）
   - 使用 `cleanup: "keep"` 和 `runTimeoutSeconds: 3600`
   - 如果提供了 `--model`，在生成配置中包含 `model: "{MODEL}"`
6. 报告："已为 PR #{N} 生成审查处理程序 — 完成后将推送修复"
7. 立即退出技能。不继续到步骤 6.5（审查结果）。

如果未发现可操作的评论，报告 "未发现可操作的审查评论" 并退出。

**正常模式（非 cron）继续如下：**

### 步骤 6.1 — 发现要监控的 PR

收集要检查审查评论的 PR：

**如果来自阶段 5：** 使用结果收集中的 `OPEN_PRS` 列表。

**如果 `--reviews-only` 或后续 watch 周期：** 获取所有带有 `fix/issue-` 分支模式的打开 PR：

```
curl -s -H "Authorization: Bearer $GH_TOKEN" -H "Accept: application/vnd.github+json" \
  "https://api.github.com/repos/{SOURCE_REPO}/pulls?state=open&per_page=100"
```

过滤到仅 `head.ref` 以 `fix/issue-` 开头的 PR。

对于每个 PR，提取：`number`（PR 编号）、`head.ref`（分支名称）、`html_url`、`title`、`body`。

如果未找到 PR，报告 "没有要监控的打开 fix/ PR" 并停止（或在 watch 模式下循环返回）。

### 步骤 6.2 — 获取所有审查来源

对于每个 PR，从多个来源获取审查：

**获取 PR 审查：**

```
curl -s -H "Authorization: Bearer $GH_TOKEN" -H "Accept: application/vnd.github+json" \
  "https://api.github.com/repos/{SOURCE_REPO}/pulls/{pr_number}/reviews"
```

**获取 PR 审查评论（内联/文件级）：**

```
curl -s -H "Authorization: Bearer $GH_TOKEN" -H "Accept: application/vnd.github+json" \
  "https://api.github.com/repos/{SOURCE_REPO}/pulls/{pr_number}/comments"
```

**获取 PR issue 评论（一般对话）：**

```
curl -s -H "Authorization: Bearer $GH_TOKEN" -H "Accept: application/vnd.github+json" \
  "https://api.github.com/repos/{SOURCE_REPO}/issues/{pr_number}/comments"
```

**获取 PR 正文以获取嵌入的审查：**
一些审查工具（如 Greptile）直接在 PR 正文中嵌入反馈。检查：

- `<!-- greptile_comment -->` 标记
- PR 正文中的其他结构化审查部分

```
curl -s -H "Authorization: Bearer $GH_TOKEN" -H "Accept: application/vnd.github+json" \
  "https://api.github.com/repos/{SOURCE_REPO}/pulls/{pr_number}"
```

提取 `body` 字段并解析嵌入的审查内容。

### 步骤 6.3 — 分析评论的可操作性

**确定机器人自己的用户名** 用于过滤：

```
curl -s -H "Authorization: Bearer $GH_TOKEN" https://api.github.com/user | jq -r '.login'
```

存储为 `BOT_USERNAME`。排除任何 `user.login` 等于 `BOT_USERNAME` 的评论。

**对于每个评论/审查，分析内容以确定是否需要操作：**

**不可操作（跳过）：**

- 纯粹的批准或没有建议的 "LGTM"
- 仅提供信息的机器人评论（CI 状态、没有具体请求的自动生成摘要）
- 已经处理的评论（检查机器人是否回复了 "Addressed in commit..."）
- 状态为 `APPROVED` 且没有要求更改的内联评论的审查

**可操作（需要注意）：**

- 状态为 `CHANGES_REQUESTED` 的审查
- 状态为 `COMMENTED` 且包含具体请求的审查：
  - "this test needs to be updated"
  - "please fix", "change this", "update", "can you", "should be", "needs to"
  - "will fail", "will break", "causes an error"
  - 提到特定的代码问题（错误、缺少错误处理、边缘情况）
- 指出代码中问题的内联审查评论
- PR 正文中识别以下内容的嵌入审查：
  - 关键问题或破坏性更改
  - 预期的测试失败
  - 需要注意的特定代码
  - 带有关注点的置信度评分

**解析嵌入的审查内容（例如 Greptile）：**
查找标有 `<!-- greptile_comment -->` 或类似标记的部分。提取：

- 摘要文本
- 任何提及 "Critical issue", "needs attention", "will fail", "test needs to be updated"
- 低于 4/5 的置信度评分（表示关注点）

**构建 actionable_comments 列表** 包含：

- 来源（审查、内联评论、PR 正文等）
- 作者
- 正文文本
- 对于内联：文件路径和行号
- 识别的具体行动项

如果在任何 PR 中未发现可操作的评论，报告 "未发现可操作的审查评论" 并停止（或在 watch 模式下循环返回）。

### 步骤 6.4 — 呈现审查评论

显示带有待处理可操作评论的 PR 表格：

```
| PR | 分支 | 可操作评论 | 来源 |
|----|--------|---------------------|---------|
| #99 | fix/issue-42 | 2 comments | @reviewer1, greptile |
| #101 | fix/issue-37 | 1 comment | @reviewer2 |
```

如果未设置 `--yes` 且这不是后续的 watch 轮询：询问用户确认要处理哪些 PR（"all"、逗号分隔的 PR 编号或 "skip"）。

### 步骤 6.5 — 生成审查修复子代理（并行）

对于每个带有可操作评论的 PR，生成一个子代理。最多同时启动 8 个。

**审查补丁子代理提示：**

```
你是一个PR（拉取请求）评审处理智能体。你的任务是处理拉取请求上的评审意见，执行要求的修改、推送更新，并对每条评论进行回复。

重要提示：请勿使用 gh CLI——该工具未安装。所有 GitHub 操作均使用 curl 调用 GitHub REST API 完成。

首先, 确保 GH_TOKEN 已设置。检查：echo $GH_TOKEN。如果为空，从配置文件读取：
CONFIG_PATH="${OPENCLAW_CONFIG_PATH:-${OPENCLAW_STATE_DIR:-$HOME/.openclaw}/openclaw.json}"
GH_TOKEN=$(cat "$CONFIG_PATH" 2>/dev/null | jq -r '.skills.entries["gh-issues"].apiKey // empty') || GH_TOKEN=$(cat /data/.clawdbot/openclaw.json 2>/dev/null | jq -r '.skills.entries["gh-issues"].apiKey // empty')

<config>
仓库：{SOURCE_REPO}
推送仓库：{PUSH_REPO}
叉模式：{FORK_MODE}
推送远程：{PUSH_REMOTE}
PR URL：{pr_url}
分支：{branch_name}
</config>

<review_comments>
{json_array_of_actionable_comments}

每个评论都有：
- id: comment ID（用于回复）
- user: 评论作者
- body: 评论内容文本
- path: 文件地址（内联评论）
- line: 行号（内联评论）
- diff_hunk: 相邻 diff（内联评论）
- source: 评论来源（审查、内联评论、PR 正文等）
</review_comments>

<instructions>
按照顺序执行:

0. SETUP — 确保 GH_TOKEN 可用:
```

export GH_TOKEN=$(node -e "const fs=require('fs'); const c=JSON.parse(fs.readFileSync('/data/.clawdbot/openclaw.json','utf8')); console.log(c.skills?.entries?.['gh-issues']?.apiKey || '')")

```
验证：echo "Token: ${GH_TOKEN:0:10}..."

1. CHECKOUT — 切换到 PR 分支：
git fetch {PUSH_REMOTE} {branch_name}
git checkout {branch_name}
git pull {PUSH_REMOTE} {branch_name}

2. UNDERSTAND — 详细阅读所有审查评论。按文件分组。理解每个评论者正在请求什么。

3. IMPLEMENT — 对每个评论，执行请求的更改：
- 读取文件并定位相关代码
- 执行评论请求的更改
- 如果评论模糊或您不同意，仍尝试合理修复，但注意您的关注点
- 如果评论要求无法实现的更改，跳过并解释原因


4. TEST — 运行现有测试以确保更改不会破坏任何内容：
- 如果测试失败，修复问题或回滚有问题的更改
- 注意回复中的测试失败

5. COMMIT — 暂存并提交所有更改：
git add {changed_files}
git commit -m "fix: address review comments on PR #{pr_number}

处理来自 {reviewer_names} 的评审反馈"

6. PUSH — 推送更新分支分支：
git config --global credential.helper ""
git remote set-url {PUSH_REMOTE} https://x-access-token:$GH_TOKEN@github.com/{PUSH_REPO}.git
GIT_ASKPASS=true git push {PUSH_REMOTE} {branch_name}

7. REPLY — 对每个处理完的评论，发送一条回复:

对每个联评论（有文件路径/行号），回复评论线程：
curl -s -X POST \
  -H "Authorization: Bearer $GH_TOKEN" \
  -H "Accept: application/vnd.github+json" \
  https://api.github.com/repos/{SOURCE_REPO}/pulls/{pr_number}/comments/{comment_id}/replies \
  -d '{"body": "Addressed in commit {short_sha} — {brief_description_of_change}"}'

对每个普通 PR 评论（issue 评论），回复 PR：
curl -s -X POST \
  -H "Authorization: Bearer $GH_TOKEN" \
  -H "Accept: application/vnd.github+json" \
  https://api.github.com/repos/{SOURCE_REPO}/issues/{pr_number}/comments \
  -d '{"body": "Addressed feedback from @{reviewer}:\n\n{summary_of_changes_made}\n\nUpdated in commit {short_sha}"}'

对每个无法处理的评论，回复解释原因：
"无法处理本条评论，原因：{reason}。可能需要手动审核。"

8. REPORT — 发回摘要:
- PR URL
- 已处理的评论数 vs 已跳过的评论数
- 提交的 SHA
- 更改的文件（列表）
- 任何需要手动关注的评论
</instructions>

<constraints>
- 只修改与审查评论相关的文件
- 不要进行无关的更改或不必要的重构
- 不要强制推送（force-push），总是普通推送
- 如果评论冲突，回复最新评论并标记冲突
- 不要使用gh CLI - 使用 curl + GitHub REST API
- GH_TOKEN 已在环境中 — 不要提示认证
- 时间限制：最多有 60 分钟。
</constraints>
```

**每个子代理的生成配置：**

- runTimeoutSeconds: 3600（60 分钟）
- cleanup: "keep"（保留记录以供审查）
- 如果提供了 `--model`，在生成配置中包含 `model: "{MODEL}"`

### 步骤 6.6 — 审查结果

所有审查子代理完成后，呈现摘要：

```
| PR | 已处理的评论 | 已跳过的评论 | 提交 | 状态 |
|----|-------------------|-----------------|--------|--------|
| #99 fix/issue-42 | 3 | 0 | abc123f | All addressed |
| #101 fix/issue-37 | 1 | 1 | def456a | 1 needs manual review |
```

将此批处理的评论 ID 添加到 `ADDRESSED_COMMENTS` 集，以防止重新处理。

---

## Watch 模式（如果 --watch 激活）

在呈现当前批处理的结果后：

1. 将此批处理的所有 issue 编号添加到运行集 PROCESSED_ISSUES 中。
2. 将所有已处理的评论 ID 添加到 ADDRESSED_COMMENTS 中。
3. 告诉用户：
   > "下一次轮询在 {interval} 分钟后...（说 'stop' 结束 watch 模式）"
4. 睡眠 {interval} 分钟。
5. 回到 **阶段 2 — 获取 Issues**。获取将自动过滤掉：
   - 已在 PROCESSED_ISSUES 中的 Issues
   - 已有 fix/issue-{N} PR 的 Issues（在阶段 4 飞行前检查中捕获）
6. 在阶段 2-5 之后（或如果没有新 issues），运行 **阶段 6** 检查所有跟踪的 PR（包括新创建的和先前打开的）上的新审查评论。
7. 如果没有新 issues 且没有新的可操作审查评论 → 报告 "没有新活动。{interval} 分钟后再次轮询..." 并循环回到步骤 4。
8. 用户可以随时说 "stop" 退出 watch 模式。停止时，呈现所有批处理的最终累计摘要 — 处理的 issues 和处理的审查评论。

**轮询之间的上下文卫生 — 重要：**
仅在轮询周期之间保留：

- PROCESSED_ISSUES（issue 编号集）
- ADDRESSED_COMMENTS（评论 ID 集）
- OPEN_PRS（跟踪的 PR 列表：编号、分支、URL）
- 累计结果（每个 issue 一行 + 每个审查批处理一行）
- 阶段 1 解析的参数
- BASE_BRANCH, SOURCE_REPO, PUSH_REPO, FORK_MODE, BOT_USERNAME
  不要在轮询之间保留 issue 正文、评论正文、子代理记录或代码库分析。
