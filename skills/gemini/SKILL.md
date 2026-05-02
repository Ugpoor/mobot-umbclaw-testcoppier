---
name: gemini
description: Gemini CLI 用于一次性问答、摘要和生成。
homepage: https://ai.google.dev/
metadata:
  {
    "openclaw":
      {
        "emoji": "✨",
        "requires": { "bins": ["gemini"] },
        "install":
          [
            {
              "id": "brew",
              "kind": "brew",
              "formula": "gemini-cli",
              "bins": ["gemini"],
              "label": "安装 Gemini CLI (brew)",
            },
          ],
      },
  }
---

# Gemini CLI

使用带有位置提示的一次性模式使用 Gemini（避免交互模式）。

快速开始

- `gemini "回答这个问题..."`
- `gemini --model <name> "提示..."`
- `gemini --output-format json "返回 JSON"`

扩展

- 列出：`gemini --list-extensions`
- 管理：`gemini extensions <command>`

注意事项

- 如果需要认证，交互式运行一次 `gemini` 并按照登录流程操作。
- 为了安全，避免使用 `--yolo`。
