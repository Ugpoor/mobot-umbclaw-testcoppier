# mobot 技能系统 (Skills)

mobot 的技能系统完全继承 OpenClaw 的架构设计，提供完整的技能管理、安装、执行和加载功能。

## 目录

- [核心概念](#核心概念)
- [快速开始](#快速开始)
- [技能安装](#技能安装)
- [技能执行](#技能执行)
- [技能加载](#技能加载)
- [技能管理](#技能管理)
- [ClawHub 集成](#clawhub-集成)
- [使用示例](#使用示例)

## 核心概念

### Skill
技能实体，包含技能的基本信息：

```go
type Skill struct {
	ID          string                 // 技能 ID
	Name        string                 // 技能名称
	Description string                 // 技能描述
	Version     string                 // 技能版本
	Path        string                 // 技能路径
	Config      map[string]interface{} // 技能配置
}
```

### 技能存储
技能存储接口，用于持久化技能信息：

```go
type SkillRepository interface {
	Create(skill *Skill) error
	Update(skill *Skill) error
	Delete(id string) error
	Get(id string) (*Skill, error)
	List() ([]*Skill, error)
}
```

### 技能服务
技能服务接口，提供技能管理和执行功能：

```go
type SkillService interface {
	CreateSkill(skill *Skill) error
	UpdateSkill(skill *Skill) error
	DeleteSkill(id string) error
	GetSkill(id string) (*Skill, error)
	ListSkills() ([]*Skill, error)
	ExecuteSkill(id string, params map[string]interface{}) (map[string]interface{}, error)
}
```

## 快速开始

```go
package main

import (
	"context"
	"fmt"
	"log"
	"github.com/openclaw/mobot/internal/application"
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/infrastructure"
)

func main() {
    // 初始化基础设施
    logger := infrastructure.NewLogger()
    mqtt := infrastructure.NewMQTTClient("mobot-skill")
    repo := infrastructure.NewSkillRepository()

    // 创建技能服务
    skillService := application.NewSkillService(repo, mqtt, logger)
    skillInstaller := application.NewSkillInstaller(repo, mqtt, logger, "/path/to/skills")
    skillExecutor := application.NewSkillExecutor(repo, mqtt, logger, "/path/to/skills")
    skillLoader := application.NewSkillLoader(repo, logger, []string{"/path/to/skills"})

    // 加载技能
    if err := skillLoader.LoadSkills(); err != nil {
        log.Fatal(err)
    }

    // 启动技能监听器
    if err := skillLoader.StartWatching(); err != nil {
        log.Fatal(err)
    }

    // 安装技能
    if err := skillInstaller.InstallSkillFromClawHub("weather", "1.0.0"); err != nil {
        log.Fatal(err)
    }

    // 执行技能
    result, err := skillExecutor.ExecuteSkill("weather", map[string]interface{}{
        "location": "Beijing",
        "units": "celsius",
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Skill result: %v\n", result)
}
```

## 技能安装

### 从 ClawHub 安装

```go
// 创建技能安装器
installer := application.NewSkillInstaller(repo, mqtt, logger, "/skills")

// 安装最新版本
if err := installer.InstallSkillFromClawHub("weather", ""); err != nil {
    log.Fatal(err)
}

// 安装指定版本
if err := installer.InstallSkillFromClawHub("weather", "1.0.0"); err != nil {
    log.Fatal(err)
}
```

### 从本地路径安装

```go
// 从本地目录安装
if err := installer.InstallSkillFromLocal("/path/to/local/skill"); err != nil {
    log.Fatal(err)
}
```

### 卸载技能

```go
// 卸载技能
if err := installer.UninstallSkill("weather"); err != nil {
    log.Fatal(err)
}
```

### 更新技能

```go
// 更新技能到最新版本
if err := installer.UpdateSkill("weather"); err != nil {
    log.Fatal(err)
}
```

### 验证技能

```go
// 验证技能
if err := installer.ValidateSkill("weather"); err != nil {
    log.Fatal(err)
}
```

## 技能执行

### 远程执行（通过 MQTT）

```go
// 创建技能执行器
executor := application.NewSkillExecutor(repo, mqtt, logger, "/skills")

// 执行技能
result, err := executor.ExecuteSkill("weather", map[string]interface{}{
    "location": "Beijing",
})
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Result: %v\n", result)
```

### 本地执行

```go
// 本地执行技能
result, err := executor.ExecuteSkillLocal("weather", map[string]interface{}{
    "location": "Beijing",
})
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Result: %v\n", result)
```

### 获取技能状态

```go
// 获取技能状态
status, err := executor.GetSkillStatus("weather")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Skill status: %v\n", status)
```

### 列出技能可执行文件

```go
// 列出技能可执行文件	executables, err := executor.ListSkillExecutables("weather")
if err != nil {
    log.Fatal(err)
}

for _, exec := range executables {
    fmt.Printf("Executable: %s\n", exec)
}
```

## 技能加载

### 加载技能

```go
// 创建技能加载器
loader := application.NewSkillLoader(repo, logger, []string{"/skills", "/custom/skills"})

// 加载所有技能
if err := loader.LoadSkills(); err != nil {
    log.Fatal(err)
}

// 列出加载的技能
skills, err := loader.ListSkills()
if err != nil {
    log.Fatal(err)
}

for _, skill := range skills {
    fmt.Printf("Skill: %s (%s)\n", skill.Name, skill.ID)
}
```

### 技能监听器

```go
// 启动技能监听器
if err := loader.StartWatching(); err != nil {
    log.Fatal(err)
}

// 停止技能监听器
if err := loader.StopWatching(); err != nil {
    log.Fatal(err)
}
```

### 获取技能

```go
// 获取技能
skill, err := loader.GetSkill("weather")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Skill: %s v%s\n", skill.Name, skill.Version)
```

## 技能管理

### 技能服务

```go
// 创建技能服务
skillService := application.NewSkillService(repo, mqtt, logger)

// 创建技能
newSkill := &domain.Skill{
    ID:          "custom-skill",
    Name:        "Custom Skill",
    Description: "A custom skill",
    Version:     "1.0.0",
    Path:        "/skills/custom-skill",
    Config:      make(map[string]interface{}),
}

if err := skillService.CreateSkill(newSkill); err != nil {
    log.Fatal(err)
}

// 更新技能
newSkill.Version = "1.1.0"
if err := skillService.UpdateSkill(newSkill); err != nil {
    log.Fatal(err)
}

// 删除技能
if err := skillService.DeleteSkill("custom-skill"); err != nil {
    log.Fatal(err)
}

// 列出技能
skills, err := skillService.ListSkills()
if err != nil {
    log.Fatal(err)
}
```

## ClawHub 集成

### ClawHub API

| 端点 | 方法 | 描述 |
|------|------|------|
| `/api/skills` | GET | 获取技能列表 |
| `/api/skills/{id}` | GET | 获取技能信息 |
| `/api/skills/{id}/versions` | GET | 获取技能版本 |
| `/api/skills/{id}/versions/{version}` | GET | 获取指定版本 |
| `/api/skills/{id}/latest` | GET | 获取最新版本 |

### 技能包格式

```json
{
  "id": "weather",
  "name": "Weather Skill",
  "description": "Get weather information",
  "version": "1.0.0",
  "files": {
    "SKILL.md": "https://clawhub.io/files/weather/SKILL.md",
    "scripts/weather.py": "https://clawhub.io/files/weather/scripts/weather.py"
  }
}
```

## 技能目录结构

```
skill-id/
├── SKILL.md          # 技能信息文件
├── scripts/          # 脚本目录
│   ├── skill.py      # 主脚本
│   └── helper.sh     # 辅助脚本
├── references/       # 参考文档
│   └── usage.md      # 使用说明
└── config.json       # 配置文件
```

### SKILL.md 格式

```markdown
# Weather Skill

ID: weather
Version: 1.0.0
Description: Get weather information for a location

## Usage

```bash
$ ./scripts/weather.py --location Beijing --units celsius
```

## Configuration

- `api_key`: Weather API key
- `default_location`: Default location
```

## 环境变量

| 变量 | 描述 | 默认值 |
|------|------|--------|
| `SKILLS_DIR` | 技能目录 | `/skills` |
| `CLAWHUB_URL` | ClawHub API URL | `https://clawhub.io` |
| `MQTT_BROKER` | MQTT 代理地址 | `localhost:1883` |

## 错误处理

### 常见错误

| 错误 | 描述 | 解决方案 |
|------|------|----------|
| `skill not found` | 技能不存在 | 检查技能 ID 是否正确 |
| `SKILL.md not found` | 缺少 SKILL.md 文件 | 确保技能目录包含 SKILL.md |
| `no executable found` | 没有可执行文件 | 检查技能目录是否包含可执行脚本 |
| `execution failed` | 执行失败 | 检查脚本权限和依赖 |
| `timeout` | 执行超时 | 检查技能执行时间 |

## 性能优化

1. **技能预加载**：启动时预加载常用技能
2. **缓存机制**：缓存技能执行结果
3. **并行执行**：支持并行执行多个技能
4. **技能隔离**：使用进程隔离执行技能
5. **资源限制**：设置技能执行的资源限制

## 安全性

1. **权限控制**：限制技能的文件系统访问
2. **输入验证**：验证技能输入参数
3. **输出过滤**：过滤技能输出内容
4. **超时控制**：设置技能执行超时
5. **错误处理**：捕获和处理技能执行错误

## 与 OpenClaw 兼容性

| OpenClaw | mobot | 状态 |
|----------|---------|------|
| `skills/` | `skills/` | ✅ 完全复刻 |
| `skills-install.ts` | `skill_installer.go` | ✅ 已实现 |
| `skills.ts` | `skill_executor.go` | ✅ 已实现 |
| `clawhub.ts` | `clawhub/` | ✅ 已实现 |
| `skills/loader.ts` | `skill_loader.go` | ✅ 已实现 |

## 下一步

- 查看 [Plugin 系统](../plugin/) 了解插件管理
- 查看 [Channel 系统](../channel/) 了解渠道管理
- 查看 [Agent 系统](../agent/) 了解智能体管理
