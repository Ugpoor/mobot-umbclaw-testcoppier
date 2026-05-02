---
name: nano-pdf
description: 使用 nano-pdf CLI 通过自然语言指令编辑 PDF。
homepage: https://pypi.org/project/nano-pdf/
metadata:
  {
    "openclaw":
      {
        "emoji": "📄",
        "requires": { "bins": ["nano-pdf"] },
        "install":
          [
            {
              "id": "uv",
              "kind": "uv",
              "package": "nano-pdf",
              "bins": ["nano-pdf"],
              "label": "安装 nano-pdf (uv)",
            },
          ],
      },
  }
---

# nano-pdf

使用 `nano-pdf` 通过自然语言指令对 PDF 中的特定页面应用编辑。

## 快速开始

```bash
nano-pdf edit deck.pdf 1 "Change the title to 'Q3 Results' and fix the typo in the subtitle"
```

注意事项：

- 页码是从 0 开始还是从 1 开始取决于工具的版本/配置；如果结果看起来差一位，尝试使用另一种方式。
- 在发送输出 PDF 之前，始终要进行合理性检查。
