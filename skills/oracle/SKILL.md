---
name: oracle
description: 使用 oracle CLI 的最佳实践（提示词 + 文件捆绑、引擎、会话和文件附件模式）。
homepage: https://askoracle.dev
metadata:
  {
    "openclaw":
      {
        "emoji": "🧿",
        "requires": { "bins": ["oracle"] },
        "install":
          [
            {
              "id": "node",
              "kind": "node",
              "package": "@steipete/oracle",
              "bins": ["oracle"],
              "label": "安装 oracle (node)",
            },
          ],
      },
  }
---

# oracle — 最佳使用方法

Oracle 将你的提示词 + 选定的文件捆绑到一个 "一次性" 请求中，以便另一个模型可以使用真实的仓库上下文（API 或浏览器自动化）来回答。将输出视为建议：根据代码和测试进行验证。

## 主要用例（浏览器，GPT‑5.2 Pro）

默认工作流：在 ChatGPT 中使用 `--engine browser` 和 GPT‑5.2 Pro。这是常见的 "长时间思考" 路径：~10 分钟到 ~1 小时是正常的；预计会有一个可以重新附加的存储会话。

推荐默认值：

- 引擎：浏览器 (`--engine browser`)
- 模型：GPT‑5.2 Pro (`--model gpt-5.2-pro` 或 `--model "5.2 Pro"`)

## 黄金路径

1. 选择一个紧凑的文件集（包含真相的最少文件）。
2. 预览有效负载 + 令牌消耗 (`--dry-run` + `--files-report`)。
3. 对于通常的 GPT‑5.2 Pro 工作流，使用浏览器模式；仅当你明确需要时才使用 API。
4. 如果运行分离/超时：重新附加到存储的会话（不要重新运行）。

## 命令（首选）

- 帮助：
  - `oracle --help`
  - 如果二进制文件未安装：`npx -y @steipete/oracle --help`（这里避免使用 `pnpx`；sqlite 绑定）。

- 预览（无令牌）：
  - `oracle --dry-run summary -p "<task>" --file "src/**" --file "!**/*.test.*"`
  - `oracle --dry-run full -p "<task>" --file "src/**"`

- 令牌检查：
  - `oracle --dry-run summary --files-report -p "<task>" --file "src/**"`

- 浏览器运行（主要路径；长时间运行是正常的）：
  - `oracle --engine browser --model gpt-5.2-pro -p "<task>" --file "src/**"`

- 手动粘贴回退：
  - `oracle --render --copy -p "<task>" --file "src/**"`
  - 注意：`--copy` 是 `--copy-markdown` 的隐藏别名。

## 附加文件 (`--file`)

`--file` 接受文件、目录和通配符。你可以多次传递它；条目可以用逗号分隔。

- 包含：
  - `--file "src/**"`
  - `--file src/index.ts`
  - `--file docs --file README.md`

- 排除：
  - `--file "src/**" --file "!src/**/*.test.ts" --file "!**/*.snap"`

- 默认值（实现行为）：
  - 默认忽略的目录：`node_modules`、`dist`、`coverage`、`.git`、`.turbo`、`.next`、`build`、`tmp`（除非作为字面目录/文件显式传递，否则会跳过）。
  - 扩展通配符时遵守 `.gitignore`。
  - 不跟随符号链接。
  - 点文件被过滤，除非通过模式选择加入（例如 `--file ".github/**"`）。
  - 大于 1 MB 的文件被拒绝。

## 引擎（API vs 浏览器）

- 自动选择：当设置了 `OPENAI_API_KEY` 时为 `api`；否则为 `browser`。
- 浏览器仅支持 GPT + Gemini；对于 Claude/Grok/Codex 或多模型运行，使用 `--engine api`。
- 浏览器附件：
  - `--browser-attachments auto|never|always`（自动内联粘贴最多 ~60k 字符，然后上传）。
- 远程浏览器主机：
  - 主机：`oracle serve --host 0.0.0.0 --port 9473 --token <secret>`
  - 客户端：`oracle --engine browser --remote-host <host:port> --remote-token <secret> -p "<task>" --file "src/**"`

## 会话 + 标识符

- 存储在 `~/.oracle/sessions` 下（可通过 `ORACLE_HOME_DIR` 覆盖）。
- 运行可能会分离或花费很长时间（浏览器 + GPT‑5.2 Pro 经常这样）。如果 CLI 超时：不要重新运行；重新附加。
  - 列出：`oracle status --hours 72`
  - 附加：`oracle session <id> --render`
- 使用 `--slug "<3-5 words>"` 保持会话 ID 可读。
- 存在重复提示词保护；仅当你真正想要全新运行时才使用 `--force`。

## 提示词模板（高信号）

Oracle 从 **零** 项目知识开始。假设模型无法推断你的堆栈、构建工具、约定或 "明显" 路径。包括：

- 项目简报（堆栈 + 构建/测试命令 + 平台约束）。
- "东西在哪里"（关键目录、入口点、配置文件、边界）。
- 确切的问题 + 你尝试的内容 + 错误文本（逐字）。
- 约束（"不要更改 X"、"必须保持公共 API" 等）。
- 期望的输出（"返回补丁计划 + 测试"、"给出 3 个带权衡的选项"）。

## 安全性

- 默认不要附加机密（`.env`、密钥文件、认证令牌）。积极编辑；只分享必要的内容。

## "详尽提示词" 恢复模式

对于长期调查，编写独立的提示词 + 文件集，以便你可以在几天后重新运行：

- 6-30 句项目简报 + 目标。
- 重现步骤 + 确切错误 + 你尝试的内容。
- 附加所有需要的上下文文件（入口点、配置、关键模块、文档）。

Oracle 运行是一次性的；模型不记得之前的运行。"恢复上下文" 意味着使用相同的提示词 + `--file …` 集重新运行（或重新附加仍在运行的存储会话）。
