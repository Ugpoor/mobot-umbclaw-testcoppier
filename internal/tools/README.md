# mobot 工具系统 (Tools)

mobot 的工具系统提供了完整的文件操作、命令行执行、浏览器控制、画布绘制和 TTS 功能。

## 目录

- [核心概念](#核心概念)
- [快速开始](#快速开始)
- [文件工具](#文件工具)
- [命令行工具](#命令行工具)
- [浏览器工具](#浏览器工具)
- [Canvas 工具](#canvas-工具)
- [TTS 工具](#tts-工具)
- [MCP 工具](#mcp-工具)
- [使用示例](#使用示例)

## 核心概念

### 工具类型

| 工具 | 说明 | 模块 |
|------|------|------|
| FileTool | 文件操作工具 | `tools/file.go` |
| CLITool | 命令行执行工具 | `tools/cli.go` |
| Browser | 浏览器控制工具 | `browser/browser.go` |
| Canvas | 画布绘制工具 | `canvas/canvas.go` |
| TTS | 文本转语音工具 | `tts/tts.go` |
| MCP | MCP 通信工具 | `mcp/mcp.go` |

## 快速开始

```go
package main

import (
	"fmt"
	"log"
	"time"
	"github.com/openclaw/mobot/internal/tools"
	"github.com/openclaw/mobot/internal/browser"
	"github.com/openclaw/mobot/internal/canvas"
	"github.com/openclaw/mobot/internal/tts"
)

func main() {
    // 文件工具
    fileTool := tools.NewFileTool(".")
    content, err := fileTool.ReadFile("README.md")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("File content:", content)

    // 命令行工具
    cliTool := tools.NewCLITool(".", 30*time.Second)
    result, err := cliTool.Execute("ls", "-la")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Command output:", result.Output)

    // 浏览器工具
    browserManager := browser.NewManager()
    chrome, err := browserManager.CreateBrowser(browser.BrowserTypeChrome, browser.BrowserOptions{
        Headless: true,
        Width:    1920,
        Height:   1080,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Browser created:", chrome.ID())

    // Canvas 工具
    canvasManager := canvas.NewManager()
    canvas2D, err := canvasManager.CreateCanvas(canvas.CanvasOptions{
        Width:  800,
        Height: 600,
        Type:   canvas.CanvasType2D,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Canvas created:", canvas2D.ID())

    // TTS 工具
    ttsEngine := tts.NewTTSEngine("default")
    err = ttsEngine.Speak("Hello, mobot!")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("TTS executed successfully")
}
```

## 文件工具

### FileTool

文件工具提供完整的文件操作功能：

```go
// 创建文件工具
fileTool := tools.NewFileTool(".")

// 读取文件
content, err := fileTool.ReadFile("config.yaml")

// 写入文件
err := fileTool.WriteFile("output.txt", "Hello, world!")

// 追加文件
err := fileTool.AppendFile("log.txt", "New log entry\n")

// 编辑文件
err := fileTool.EditFile("config.yaml", "old_value", "new_value")

// 删除文件
err := fileTool.DeleteFile("temp.txt")

// 列出文件
files, err := fileTool.ListFiles(".", "*.go")

// 读取文件行
lines, err := fileTool.ReadLines("README.md")

// 写入文件行
err := fileTool.WriteLines("lines.txt", []string{"Line 1", "Line 2"})

// 复制文件
err := fileTool.CopyFile("src.txt", "dest.txt")

// 移动文件
err := fileTool.MoveFile("old.txt", "new.txt")

// 检查文件是否存在
exists, err := fileTool.FileExists("config.yaml")

// 获取文件信息
info, err := fileTool.GetFileInfo("config.yaml")

// 创建目录
err := fileTool.CreateDirectory("new_dir")

// 删除目录
err := fileTool.DeleteDirectory("old_dir")
```

## 命令行工具

### CLITool

命令行工具提供完整的命令执行功能：

```go
// 创建命令行工具
cliTool := tools.NewCLITool(".", 30*time.Second)

// 执行命令
result, err := cliTool.Execute("echo", "Hello, world!")
fmt.Printf("Output: %s, ExitCode: %d\n", result.Output, result.ExitCode)

// 执行 Shell 命令
result, err := cliTool.ExecuteShell("ls -la | grep .go")

// 带环境变量执行
result, err := cliTool.ExecuteWithEnv(
    []string{"DEBUG=true", "API_KEY=secret"},
    "python", "script.py"
)

// 带输入执行
result, err := cliTool.ExecuteWithInput(
    "input data",
    "cat"
)

// 获取环境变量
env := cliTool.GetEnvironment()

// 设置环境变量
err := cliTool.SetEnvironment("DEBUG", "true")

// 取消环境变量
err := cliTool.UnsetEnvironment("DEBUG")

// 列出目录文件
files, err := cliTool.ListFiles(".")

// 创建目录
err := cliTool.MakeDirectory("new_dir")

// 删除文件
err := cliTool.RemoveFile("temp.txt")

// 删除目录
err := cliTool.RemoveDirectory("old_dir")

// 复制文件
err := cliTool.CopyFile("src.txt", "dest.txt")

// 移动文件
err := cliTool.MoveFile("old.txt", "new.txt")

// 更改权限
err := cliTool.ChangePermissions("755", "script.sh")

// 获取文件大小
size, err := cliTool.GetFileSize("file.txt")

// 获取文件权限
perms, err := cliTool.GetFilePermissions("file.txt")
```

## 浏览器工具

### Browser

浏览器工具提供浏览器控制功能：

```go
// 创建浏览器管理器
browserManager := browser.NewManager()

// 创建浏览器
chrome, err := browserManager.CreateBrowser(browser.BrowserTypeChrome, browser.BrowserOptions{
    Headless:   true,
    Width:      1920,
    Height:     1080,
    UserAgent:  "Mozilla/5.0...",
    Proxy:      "http://proxy:8080",
    Extensions: []string{"extension.crx"},
})

// 打开浏览器
err := chrome.Open()

// 创建新页面
page, err := chrome.NewPage("https://www.example.com", browser.PageOptions{
    Timeout:   30,
    WaitUntil: "networkidle0",
})

// 导航到URL
err := page.Navigate("https://www.google.com")

// 等待选择器
err := page.WaitForSelector("#search", 10)

// 点击元素
err := page.Click("#search-button")

// 输入文本
err := page.Type("#search-input", "mobot")

// 获取文本
text, err := page.GetText(".result")

// 获取属性
value, err := page.GetAttribute("#input", "value")

// 截图
err := page.Screenshot("screenshot.png")

// 执行 JavaScript
result, err := page.Evaluate("document.title")

// 关闭页面
err := page.Close()

// 关闭浏览器
err := browserManager.CloseBrowser(chrome.ID())

// 关闭所有浏览器
browserManager.CloseAll()
```

## Canvas 工具

### Canvas

Canvas 工具提供画布绘制功能：

```go
// 创建画布管理器
canvasManager := canvas.NewManager()

// 创建 2D 画布
canvas2D, err := canvasManager.CreateCanvas(canvas.CanvasOptions{
    Width:     800,
    Height:    600,
    Type:      canvas.CanvasType2D,
    Antialias: true,
    Alpha:     true,
})

// 清除画布
err := canvas2D.Clear()

// 设置填充样式
err := canvas2D.FillStyle("#FF0000")

// 设置描边样式
err := canvas2D.StrokeStyle("#0000FF")

// 设置线宽
err := canvas2D.LineWidth(2)

// 开始路径
err := canvas2D.BeginPath()

// 移动到
err := canvas2D.MoveTo(100, 100)

// 画线
err := canvas2D.LineTo(200, 200)

// 画圆
err := canvas2D.Arc(400, 300, 50, 0, 2*math.Pi, false)

// 画矩形
err := canvas2D.Rect(300, 200, 100, 100)

// 填充
err := canvas2D.Fill()

// 描边
err := canvas2D.Stroke()

// 填充文本
err := canvas2D.FillText("Hello, Canvas!", 100, 50)

// 描边文本
err := canvas2D.StrokeText("Hello, Canvas!", 100, 80)

// 绘制图像
err := canvas2D.DrawImage(image, 0, 0, 800, 600)

// 保存状态
err := canvas2D.Save()

// 恢复状态
err := canvas2D.Restore()

// 关闭画布
err := canvasManager.CloseCanvas(canvas2D.ID())

// 关闭所有画布
canvasManager.CloseAll()
```

## TTS 工具

### TTS

TTS 工具提供文本转语音功能：

```go
// 创建 TTS 引擎
ttsEngine := tts.NewTTSEngine("default")

// 说话
err := ttsEngine.Speak("Hello, mobot!")

// 说话（带选项）
err := ttsEngine.SpeakWithOptions("Hello, mobot!", tts.TTSOptions{
    Voice:   "en-US",
    Rate:    1.0,
    Volume:  1.0,
    Pitch:   1.0,
})

// 保存到文件
err := ttsEngine.SaveToFile("hello.mp3", "Hello, mobot!")

// 获取可用语音
voices, err := ttsEngine.GetVoices()

// 设置默认语音
ttsEngine.SetDefaultVoice("en-US")

// 获取默认语音
voice := ttsEngine.GetDefaultVoice()
```

## MCP 工具

### MCP

MCP 工具提供 MCP 通信功能：

```go
// 创建 MCP 客户端
client := mcp.NewMCPClient("plugin-id")

// 添加 MCP 服务器
serverConfig := &mcp.MCPServerConfig{
    ID:        "python-mcp",
    Name:      "Python MCP",
    Transport: mcp.MCPTransportHTTP,
    URL:       "http://localhost:8000",
    Enabled:   true,
}
if err := client.AddServer(serverConfig); err != nil {
    log.Fatal(err)
}

// 初始化
if err := client.Initialize(); err != nil {
    log.Fatal(err)
}

// 列出工具
tools, err := client.ListToolsForServer("python-mcp")

// 调用工具
result, err := client.CallTool(
    "python-mcp",
    "code_execute",
    map[string]interface{}{
        "code": "print('Hello, MCP!')",
        "language": "python",
    },
)

// 关闭
if err := client.Shutdown(); err != nil {
    log.Fatal(err)
}
```

## 使用示例

### 1. 文件操作示例

```go
// 读取配置文件
fileTool := tools.NewFileTool(".")
config, err := fileTool.ReadFile("config.yaml")
if err != nil {
    log.Fatal(err)
}

// 修改配置
updatedConfig := strings.Replace(config, "old_value", "new_value", -1)
err = fileTool.WriteFile("config.yaml", updatedConfig)
if err != nil {
    log.Fatal(err)
}

// 备份配置
err = fileTool.CopyFile("config.yaml", "config.yaml.bak")
if err != nil {
    log.Fatal(err)
}

fmt.Println("Configuration updated successfully")
```

### 2. 命令行执行示例

```go
// 执行构建命令
cliTool := tools.NewCLITool(".", 60*time.Second)
result, err := cliTool.ExecuteShell("go build -o mobot .")
if err != nil {
    log.Fatal(err)
}

if result.ExitCode == 0 {
    fmt.Println("Build successful:", result.Output)
} else {
    fmt.Println("Build failed:", result.Error)
}

// 执行测试
result, err = cliTool.ExecuteShell("go test ./...")
if err != nil {
    log.Fatal(err)
}

fmt.Println("Test output:", result.Output)
```

### 3. 浏览器自动化示例

```go
// 打开浏览器并搜索
browserManager := browser.NewManager()
chrome, err := browserManager.CreateBrowser(browser.BrowserTypeChrome, browser.BrowserOptions{
    Headless: true,
})
if err != nil {
    log.Fatal(err)
}

if err := chrome.Open(); err != nil {
    log.Fatal(err)
}

page, err := chrome.NewPage("https://www.google.com", browser.PageOptions{
    WaitUntil: "networkidle0",
})
if err != nil {
    log.Fatal(err)
}

if err := page.Type("#search", "mobot"); err != nil {
    log.Fatal(err)
}

if err := page.Click("#search-button"); err != nil {
    log.Fatal(err)
}

if err := page.WaitForSelector(".g", 10); err != nil {
    log.Fatal(err)
}

text, err := page.GetText(".g h3")
if err != nil {
    log.Fatal(err)
}

fmt.Println("Search results:", text)

if err := page.Close(); err != nil {
    log.Fatal(err)
}

if err := browserManager.CloseBrowser(chrome.ID()); err != nil {
    log.Fatal(err)
}
```

### 4. Canvas 绘制示例

```go
// 绘制简单图形
canvasManager := canvas.NewManager()
canvas2D, err := canvasManager.CreateCanvas(canvas.CanvasOptions{
    Width:  800,
    Height: 600,
    Type:   canvas.CanvasType2D,
})
if err != nil {
    log.Fatal(err)
}

// 绘制矩形
if err := canvas2D.FillStyle("#FF0000"); err != nil {
    log.Fatal(err)
}
if err := canvas2D.Rect(100, 100, 200, 150); err != nil {
    log.Fatal(err)
}
if err := canvas2D.Fill(); err != nil {
    log.Fatal(err)
}

// 绘制圆形
if err := canvas2D.FillStyle("#00FF00"); err != nil {
    log.Fatal(err)
}
if err := canvas2D.Arc(500, 300, 50, 0, 2*math.Pi, false); err != nil {
    log.Fatal(err)
}
if err := canvas2D.Fill(); err != nil {
    log.Fatal(err)
}

// 绘制文本
if err := canvas2D.FillStyle("#000000"); err != nil {
    log.Fatal(err)
}
if err := canvas2D.FillText("Hello, Canvas!", 300, 500); err != nil {
    log.Fatal(err)
}

fmt.Println("Canvas drawing completed")

if err := canvasManager.CloseCanvas(canvas2D.ID()); err != nil {
    log.Fatal(err)
}
```

### 5. TTS 示例

```go
// 文本转语音
ttsEngine := tts.NewTTSEngine("default")

// 说话
err := ttsEngine.Speak("Hello, this is mobot speaking.")
if err != nil {
    log.Fatal(err)
}

// 保存到文件
err = ttsEngine.SaveToFile("greeting.mp3", "Welcome to mobot!")
if err != nil {
    log.Fatal(err)
}

// 获取可用语音
voices, err := ttsEngine.GetVoices()
if err != nil {
    log.Fatal(err)
}

fmt.Println("Available voices:")
for _, voice := range voices {
    fmt.Printf("- %s\n", voice)
}

fmt.Println("TTS demonstration completed")
```

## 性能优化

1. **文件操作**：使用缓冲读写，减少 I/O 操作
2. **命令执行**：设置合理的超时时间，避免无限等待
3. **浏览器控制**：使用无头模式，减少资源消耗
4. **Canvas 绘制**：批量操作，减少状态切换
5. **TTS**：预加载语音模型，提高响应速度

## 安全性

1. **文件操作**：限制文件系统访问范围
2. **命令执行**：验证命令和参数，避免命令注入
3. **浏览器控制**：设置适当的安全策略，防止恶意网站
4. **输入验证**：验证所有用户输入
5. **错误处理**：捕获和处理所有错误

## 与 OpenClaw 兼容性

| OpenClaw | mobot | 状态 |
|----------|---------|------|
| `tools/read.ts` | `tools/file.go` | ✅ 已实现 |
| `tools/edit.ts` | `tools/file.go` | ✅ 已实现 |
| `browser.ts` | `browser/browser.go` | ✅ 已实现 |
| `canvas.ts` | `canvas/canvas.go` | ✅ 已实现 |
| `speech-core/` | `tts/tts.go` | ✅ 已实现 |
| `mcp-stdio.ts` | `mcp/mcp.go` | ✅ 已实现 |

## 下一步

- 查看 [Plugin 系统](../plugin/) 了解插件管理
- 查看 [Skill 系统](../skills/) 了解技能管理
- 查看 [Channel 系统](../channel/) 了解渠道管理
