---
name: obsidian
description: 处理 Obsidian 库（纯 Markdown 笔记）并通过 obsidian-cli 自动化操作。
homepage: https://help.obsidian.md
metadata:
  {
    "openclaw":
      {
        "emoji": "💎",
        "requires": { "bins": ["obsidian-cli"] },
        "install":
          [
            {
              "id": "brew",
              "kind": "brew",
              "formula": "yakitrak/yakitrak/obsidian-cli",
              "bins": ["obsidian-cli"],
              "label": "安装 obsidian-cli (brew)",
            },
          ],
      },
  }
---

# Obsidian

Obsidian 库 = 磁盘上的普通文件夹。

库结构（典型）

- 笔记：`*.md`（纯文本 Markdown；可使用任何编辑器编辑）
- 配置：`.obsidian/`（工作区 + 插件设置；通常不要从脚本中修改）
- 画布：`*.canvas`（JSON）
- 附件：在 Obsidian 设置中选择的任何文件夹（图片/PDF 等）

## 查找活动库

Obsidian 桌面版在此处跟踪库（真实来源）：

- `~/Library/Application Support/obsidian/obsidian.json`

`obsidian-cli` 从该文件解析库；库名称通常是 **文件夹名称**（路径后缀）。

快速查看“哪个库是活动的 / 笔记在哪里？”

- 如果你已经设置了默认库：`obsidian-cli print-default --path-only`
- 否则，读取 `~/Library/Application Support/obsidian/obsidian.json` 并使用带有 `"open": true` 的库条目。

注意事项

- 多个库很常见（iCloud vs `~/Documents`，工作/个人等）。不要猜测；读取配置。
- 避免在脚本中硬编码库路径；首选读取配置或使用 `print-default`。

## obsidian-cli 快速开始

选择默认库（一次性）：

- `obsidian-cli set-default "<vault-folder-name>"`
- `obsidian-cli print-default` / `obsidian-cli print-default --path-only`

搜索

- `obsidian-cli search "query"`（笔记名称）
- `obsidian-cli search-content "query"`（笔记内部；显示片段 + 行）

创建

- `obsidian-cli create "Folder/New note" --content "..." --open`
- 需要 Obsidian URI 处理程序（`obsidian://…`）正常工作（已安装 Obsidian）。
- 避免通过 URI 在“隐藏”的点文件夹下创建笔记（例如 `.something/...`）；Obsidian 可能会拒绝。

移动/重命名（安全重构）

- `obsidian-cli move "old/path/note" "new/path/note"`
- 更新整个库中的 `[[wikilinks]]` 和常见 Markdown 链接（这是与 `mv` 相比的主要优势）。

删除

- `obsidian-cli delete "path/note"`

在适当的情况下，首选直接编辑：打开 `.md` 文件并进行更改；Obsidian 会自动识别。
