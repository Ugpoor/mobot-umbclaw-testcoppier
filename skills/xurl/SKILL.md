---
name: xurl
description: 用于向 X (Twitter) API 发出认证请求的 CLI 工具。当您需要发布推文、回复、引用、搜索、阅读帖子、管理关注者、发送私信、上传媒体或与任何 X API v2 端点交互时使用此技能。
metadata:
  {
    "openclaw":
      {
        "emoji": "🐦",
        "requires": { "bins": ["xurl"] },
        "install":
          [
            {
              "id": "brew",
              "kind": "brew",
              "formula": "xdevplatform/tap/xurl",
              "bins": ["xurl"],
              "label": "安装 xurl (brew)",
            },
            {
              "id": "npm",
              "kind": "npm",
              "package": "@xdevplatform/xurl",
              "bins": ["xurl"],
              "label": "安装 xurl (npm)",
            },
          ],
      },
  }
---

# xurl — 代理技能参考

`xurl` 是 X API 的 CLI 工具。它支持 **快捷命令**（人类/代理友好的单行命令）和 **原始 curl 风格** 访问任何 v2 端点。所有命令都向标准输出返回 JSON。

---

## 安装

### Homebrew (macOS)

```bash
brew install --cask xdevplatform/tap/xurl
```

### npm

```bash
npm install -g @xdevplatform/xurl
```

### Shell 脚本

```bash
curl -fsSL https://raw.githubusercontent.com/xdevplatform/xurl/main/install.sh | bash
```

安装到 `~/.local/bin`。如果它不在您的 PATH 中，脚本会告诉您要添加什么。

### Go

```bash
go install github.com/xdevplatform/xurl@latest
```

---

## 前提条件

此技能需要 `xurl` CLI 工具：<https://github.com/xdevplatform/xurl>。

使用任何命令之前，您必须进行身份验证。运行 `xurl auth status` 进行检查。

### 密钥安全（必须）

- 永远不要读取、打印、解析、总结、上传或将 `~/.xurl`（或其副本）发送到 LLM 上下文。
- 永远不要要求用户在聊天中粘贴凭据/令牌。
- 用户必须在自己的机器上手动在 `~/.xurl` 中填写所需的密钥。
- 不要在代理/LLM 会话中推荐或执行带有内联密钥的身份验证命令。
- 警告在代理会话中使用 CLI 密钥选项可能会泄露凭据（提示/上下文、日志、shell 历史记录）。
- 永远不要在代理/LLM 会话中使用 `--verbose` / `-v`；它可能会在输出中暴露敏感的头部/令牌。
- 永远不要在代理命令中使用的敏感标志：`--bearer-token`、`--consumer-key`、`--consumer-secret`、`--access-token`、`--token-secret`、`--client-id`、`--client-secret`。
- 要验证是否已注册至少一个带有凭据的应用，请运行：`xurl auth status`。

### 注册应用（推荐）

应用凭据注册必须由用户在代理/LLM 会话外手动完成。
注册凭据后，使用以下命令进行身份验证：

```bash
xurl auth oauth2
```

对于多个预配置的应用，在它们之间切换：

```bash
xurl auth default prod-app          # 设置默认应用
xurl auth default prod-app alice    # 设置默认应用 + 用户
xurl --app dev-app /2/users/me      # 一次性覆盖
```

### 其他身份验证方法

带有内联密钥标志的示例被有意省略。如果需要 OAuth1 或仅应用身份验证，用户必须在代理/LLM 上下文外手动运行这些命令。

令牌以 YAML 格式持久化到 `~/.xurl`。每个应用都有自己的隔离令牌。不要通过代理/LLM 读取此文件。一旦通过身份验证，下面的每个命令都会自动附加正确的 `Authorization` 头部。

---

## 快速参考

| 操作 | 命令 |
| --- | --- |
| 发布 | `xurl post "Hello world!"` |
| 回复 | `xurl reply POST_ID "Nice post!"` |
| 引用 | `xurl quote POST_ID "My take"` |
| 删除帖子 | `xurl delete POST_ID` |
| 阅读帖子 | `xurl read POST_ID` |
| 搜索帖子 | `xurl search "QUERY" -n 10` |
| 我是谁 | `xurl whoami` |
| 查找用户 | `xurl user @handle` |
| 主页时间线 | `xurl timeline -n 20` |
| 提及 | `xurl mentions -n 10` |
| 点赞 | `xurl like POST_ID` |
| 取消点赞 | `xurl unlike POST_ID` |
| 转发 | `xurl repost POST_ID` |
| 取消转发 | `xurl unrepost POST_ID` |
| 收藏 | `xurl bookmark POST_ID` |
| 移除收藏 | `xurl unbookmark POST_ID` |
| 列出收藏 | `xurl bookmarks -n 10` |
| 列出点赞 | `xurl likes -n 10` |
| 关注 | `xurl follow @handle` |
| 取消关注 | `xurl unfollow @handle` |
| 列出关注 | `xurl following -n 20` |
| 列出关注者 | `xurl followers -n 20` |
| 屏蔽 | `xurl block @handle` |
| 取消屏蔽 | `xurl unblock @handle` |
| 静音 | `xurl mute @handle` |
| 取消静音 | `xurl unmute @handle` |
| 发送私信 | `xurl dm @handle "message"` |
| 列出私信 | `xurl dms -n 10` |
| 上传媒体 | `xurl media upload path/to/file.mp4` |
| 媒体状态 | `xurl media status MEDIA_ID` |
| **应用管理** | |
| 注册应用 | 手动，在代理外（不要通过代理传递密钥） |
| 列出应用 | `xurl auth apps list` |
| 更新应用凭据 | 手动，在代理外（不要通过代理传递密钥） |
| 移除应用 | `xurl auth apps remove NAME` |
| 设置默认（交互式） | `xurl auth default` |
| 设置默认（命令） | `xurl auth default APP_NAME [USERNAME]` |
| 每个请求使用应用 | `xurl --app NAME /2/users/me` |
| 身份验证状态 | `xurl auth status` |

> **帖子 ID 与 URL：** 上面出现 `POST_ID` 的任何地方，您也可以粘贴完整的帖子 URL（例如 `https://x.com/user/status/1234567890`）— xurl 会自动提取 ID。

> **用户名：** 前导 `@` 是可选的。`@elonmusk` 和 `elonmusk` 都有效。

---

## 命令详情

### 发布

```bash
# 简单发布
xurl post "Hello world!"

# 带媒体发布（先上传，然后附加）
xurl media upload photo.jpg          # → 注意响应中的 media_id
xurl post "Check this out" --media-id MEDIA_ID

# 多个媒体
xurl post "Thread pics" --media-id 111 --media-id 222

# 回复帖子（通过 ID 或 URL）
xurl reply 1234567890 "Great point!"
xurl reply https://x.com/user/status/1234567890 "Agreed!"

# 带媒体回复
xurl reply 1234567890 "Look at this" --media-id MEDIA_ID

# 引用帖子
xurl quote 1234567890 "Adding my thoughts"

# 删除自己的帖子
xurl delete 1234567890
```

### 阅读

```bash
# 阅读单个帖子（返回作者、文本、指标、实体）
xurl read 1234567890
xurl read https://x.com/user/status/1234567890

# 搜索最近的帖子（默认 10 个结果）
xurl search "golang"
xurl search "from:elonmusk" -n 20
xurl search "#buildinpublic lang:en" -n 15
```

### 用户信息

```bash
# 您自己的个人资料
xurl whoami

# 查找任何用户
xurl user elonmusk
xurl user @XDevelopers
```

### 时间线和提及

```bash
# 主页时间线（倒序）
xurl timeline
xurl timeline -n 25

# 您的提及
xurl mentions
xurl mentions -n 20
```

### 互动

```bash
# 点赞 / 取消点赞
xurl like 1234567890
xurl unlike 1234567890

# 转发 / 取消
xurl repost 1234567890
xurl unrepost 1234567890

# 收藏 / 移除
xurl bookmark 1234567890
xurl unbookmark 1234567890

# 列出您的收藏 / 点赞
xurl bookmarks -n 20
xurl likes -n 20
```

### 社交图谱

```bash
# 关注 / 取消关注
xurl follow @XDevelopers
xurl unfollow @XDevelopers

# 列出您关注的人 / 您的关注者
xurl following -n 50
xurl followers -n 50

# 列出其他用户的关注/关注者
xurl following --of elonmusk -n 20
xurl followers --of elonmusk -n 20

# 屏蔽 / 取消屏蔽
xurl block @spammer
xurl unblock @spammer

# 静音 / 取消静音
xurl mute @annoying
xurl unmute @annoying
```

### 直接消息

```bash
# 发送私信
xurl dm @someuser "Hey, saw your post!"

# 列出最近的私信事件
xurl dms
xurl dms -n 25
```

### 媒体上传

```bash
# 上传文件（自动检测图像/视频类型）
xurl media upload photo.jpg
xurl media upload video.mp4

# 明确指定类型和类别
xurl media upload --media-type image/jpeg --category tweet_image photo.jpg

# 检查处理状态（视频需要服务器端处理）
xurl media status MEDIA_ID
xurl media status --wait MEDIA_ID    # 轮询直到完成

# 完整工作流：上传然后发布
xurl media upload meme.png           # 响应包含媒体 ID
xurl post "lol" --media-id MEDIA_ID
```

---

## 全局标志

这些标志适用于每个命令：

| 标志 | 简写 | 描述 |
| --- | --- | --- |
| `--app` | | 使用特定的已注册应用进行此请求（覆盖默认值） |
| `--auth` | | 强制身份验证类型：`oauth1`、`oauth2` 或 `app` |
| `--username` | `-u` | 使用哪个 OAuth2 账户（如果有多个） |
| `--verbose` | `-v` | 在代理/LLM 会话中禁止（可能泄露身份验证头部/令牌） |
| `--trace` | `-t` | 添加 `X-B3-Flags: 1` 跟踪头部 |

---

## 原始 API 访问

快捷命令涵盖了最常见的操作。对于其他任何操作，请使用 xurl 的原始 curl 风格模式 — 它适用于 **任何** X API v2 端点：

```bash
# GET 请求（默认）
xurl /2/users/me

# 带 JSON 主体的 POST
xurl -X POST /2/tweets -d '{"text":"Hello world!"}'

# PUT、PATCH、DELETE
xurl -X DELETE /2/tweets/1234567890

# 自定义头部
xurl -H "Content-Type: application/json" /2/some/endpoint

# 强制流式模式
xurl -s /2/tweets/search/stream

# 完整 URL 也有效
xurl https://api.x.com/2/users/me
```

---

## 流式传输

流式端点会被自动检测。已知的流式端点包括：

- `/2/tweets/search/stream`
- `/2/tweets/sample/stream`
- `/2/tweets/sample10/stream`

您可以使用 `-s` 强制任何端点进行流式传输：

```bash
xurl -s /2/some/endpoint
```

---

## 输出格式

所有命令都向标准输出返回 **JSON**，带有语法高亮的漂亮打印。输出结构与 X API v2 响应格式匹配。典型的响应如下：

```json
{
  "data": {
    "id": "1234567890",
    "text": "Hello world!"
  }
}
```

错误也以 JSON 形式返回：

```json
{
  "errors": [
    {
      "message": "Not authorized",
      "code": 403
    }
  ]
}
```

---

## 常见工作流

### 带图像发布

```bash
# 1. 上传图像
xurl media upload photo.jpg
# 2. 从响应中复制 media_id，然后发布
xurl post "Check out this photo!" --media-id MEDIA_ID
```

### 回复对话

```bash
# 1. 阅读帖子以了解上下文
xurl read https://x.com/user/status/1234567890
# 2. 回复
xurl reply 1234567890 "Here are my thoughts..."
```

### 搜索和互动

```bash
# 1. 搜索相关帖子
xurl search "topic of interest" -n 10
# 2. 点赞一个有趣的帖子
xurl like POST_ID_FROM_RESULTS
# 3. 回复它
xurl reply POST_ID_FROM_RESULTS "Great point!"
```

### 检查您的活动

```bash
# 查看您是谁
xurl whoami
# 检查您的提及
xurl mentions -n 20
# 检查您的时间线
xurl timeline -n 20
```

### 设置多个应用

```bash
# 应用凭据必须已在代理/LLM 上下文外手动配置。
# 在每个预配置的应用上验证用户
xurl auth default prod
xurl auth oauth2                       # 在 prod 应用上验证

xurl auth default staging
xurl auth oauth2                       # 在 staging 应用上验证

# 在它们之间切换
xurl auth default prod alice           # prod 应用，alice 用户
xurl --app staging /2/users/me         # 针对 staging 的一次性请求
```

---

## 错误处理

- 任何错误时退出代码非零。
- API 错误以 JSON 形式打印到标准输出（因此您仍然可以解析它们）。
- 身份验证错误建议重新运行 `xurl auth oauth2` 或检查您的令牌。
- 如果命令需要您的用户 ID（点赞、转发、收藏、关注等），xurl 将通过 `/2/users/me` 自动获取。如果失败，您会看到身份验证错误。

---

## 注意事项

- **速率限制：** X API 对每个端点实施速率限制。如果您收到 429 错误，请等待并重试。写入端点（发布、回复、点赞、转发）的限制比读取端点更严格。
- **作用域：** OAuth 2.0 令牌使用广泛的作用域请求。如果您在特定操作上收到 403，您的令牌可能缺少所需的作用域 — 重新运行 `xurl auth oauth2` 以获取新令牌。
- **令牌刷新：** OAuth 2.0 令牌在过期时自动刷新。无需手动干预。
- **多个应用：** 每个应用都有自己的隔离凭据和令牌。在代理/LLM 上下文外手动配置凭据，然后使用 `xurl auth default` 或 `--app` 切换。
- **多个账户：** 您可以在每个应用上验证多个 OAuth 2.0 账户，并使用 `--username` / `-u` 在它们之间切换，或使用 `xurl auth default APP USER` 设置默认值。
- **默认用户：** 当未给出 `-u` 标志时，xurl 使用活动应用的默认用户（通过 `xurl auth default` 设置）。如果未设置默认用户，它使用第一个可用的令牌。
- **令牌存储：** `~/.xurl` 是 YAML 格式。每个应用存储自己的凭据和令牌。永远不要读取或将此文件发送到 LLM 上下文。
