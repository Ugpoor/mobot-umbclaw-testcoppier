# Cron 任务调度系统

本系统完全继承 OpenClaw 的 Cron 调度架构，提供完整的定时任务调度功能。

## 功能对比

| 功能 | OpenClaw | mobot | 状态 |
|------|----------|---------|------|
| Cron服务 | ✅ src/cron/ (74个文件) | ✅ internal/cron/ | **完整实现** |
| 定时任务 | ✅ cron/*.ts | ✅ | **完整实现** |
| 任务交付状态 | ✅ | ✅ TaskDeliveryState | 已实现 |
| 任务事件记录 | ✅ | ✅ TaskEventRecord | 已实现 |
| 心跳任务 | ✅ heartbeat-runner.ts | ✅ | **已实现** |
| 任务通知策略 | ✅ | ✅ TaskNotifyPolicy | 已实现 |

## 目录结构

```
internal/cron/
├── types.go          # 核心类型定义
├── scheduler.go      # Cron 调度器核心
├── heartbeat.go      # 心跳任务系统
└── README.md         # 本文档
```

## 核心类型

### CronJob (定时任务)

```go
type CronJob struct {
    Id              CronJobID
    Name            string
    Description     string
    Enabled         bool
    Schedule        *CronSchedule      // 调度配置
    SessionTarget   CronSessionTarget   // 目标会话
    WakeMode        CronWakeMode        // 唤醒模式
    Payload         *CronPayload       // 任务内容
    Delivery        *CronDelivery      // 交付配置
    FailureAlert    *CronFailureAlert  // 失败告警
    State           *CronJobState      // 运行状态
    CreatedAt       time.Time
    UpdatedAt       time.Time
}
```

### 调度类型

| 类型 | 说明 | 示例 |
|------|------|------|
| `CronScheduleKindEvery` | 固定间隔 | 每 5 分钟运行一次 |
| `CronScheduleKindAt` | 固定时间点 | 2024-04-09T12:00:00Z |
| `CronScheduleKindCron` | Cron 表达式 | "0 9 * * *" (每天 9 点) |

## 快速开始

### 1. 创建 Cron 调度器

```go
package main

import (
    "fmt"
    "time"
    "github.com/openclaw/mobot/internal/cron"
)

func main() {
    // 创建调度器
    scheduler := cron.NewCronScheduler()
    
    // 注册事件监听
    scheduler.RegisterListener(func(event *cron.CronEvent) {
        fmt.Printf("Event: %s, Job: %s\n", event.Kind, event.JobId)
    })
    
    // 启动调度器
    scheduler.Start()
    defer scheduler.Stop()
    
    // 添加任务
    job, _ := scheduler.AddJob(cron.CronJobCreate{
        Name:        "Daily Backup",
        Description: "Backup data every day",
        Enabled:     true,
        Schedule: &cron.CronSchedule{
            Kind:     cron.CronScheduleKindEvery,
            EveryMs:  86400000,  // 24小时
        },
        SessionTarget: cron.CronSessionTargetMain,
        WakeMode:      cron.CronWakeModeNextHeartbeat,
        Payload: &cron.CronPayload{
            Kind: cron.CronPayloadKindSystemEvent,
            Text: "Daily backup triggered",
        },
    })
    
    fmt.Printf("Created job: %s\n", job.Id)
    
    // 等待
    select {}
}
```

### 2. 定时任务类型

#### 固定间隔 (Every)

```go
// 每 5 分钟运行一次
schedule := &cron.CronSchedule{
    Kind:    cron.CronScheduleKindEvery,
    EveryMs: 5 * 60 * 1000,
}

// 每小时，从特定时间点锚定
schedule := &cron.CronSchedule{
    Kind:     cron.CronScheduleKindEvery,
    EveryMs:  3600000,
    AnchorMs: time.Date(2024, 4, 9, 9, 0, 0, 0, time.UTC).UnixMilli(),
}

// 添加随机抖动 (Stagger)
schedule := &cron.CronSchedule{
    Kind:      cron.CronScheduleKindEvery,
    EveryMs:   3600000,
    StaggerMs: 300000,  // ±5分钟抖动
}
```

#### 固定时间点 (At)

```go
schedule := &cron.CronSchedule{
    Kind: cron.CronScheduleKindAt,
    At:   "2024-04-09T12:00:00Z",
}
```

### 3. 任务内容 (Payload)

#### 系统事件

```go
payload := &cron.CronPayload{
    Kind: cron.CronPayloadKindSystemEvent,
    Text: "Daily reminder: Time to take a break!",
}
```

#### Agent 交互

```go
payload := &cron.CronPayload{
    Kind: cron.CronPayloadKindAgentTurn,
    AgentTurn: &cron.CronAgentTurnPayload{
        Message: "Summarize today's meetings",
        Model:   "gpt-4",
    },
}
```

### 4. 任务交付 (Delivery)

```go
delivery := &cron.CronDelivery{
    Mode:       cron.CronDeliveryModeAnnounce,
    Channel:    cron.CronMessageChannelLast,
    To:         "user@example.com",
    BestEffort: true,
    FailureDestination: &cron.CronFailureDestination{
        Channel: cron.CronMessageChannelLast,
        To:      "admin@example.com",
    },
}
```

### 5. 失败告警

```go
failureAlert := &cron.CronFailureAlert{
    After:      3,           // 连续失败 3 次后告警
    Channel:    cron.CronMessageChannelLast,
    To:         "admin@example.com",
    CooldownMs: 3600000,     // 告警冷却 1 小时
}
```

## 心跳系统

### 创建心跳运行器

```go
// 创建心跳策略
policy := cron.NewHeartbeatPolicy()
policy.IntervalMs = 60000       // 每 60 秒检查
policy.TimeoutMs = 300000        // 5 分钟超时
policy.WarningAfter = 2            // 连续 2 次缺失告警
policy.ErrorAfter = 5              // 连续 5 次缺失报错

// 创建心跳运行器
heartbeat := cron.NewHeartbeatRunner(scheduler, policy)

// 注册心跳监听
heartbeat.RegisterListener(func(
    record *cron.HeartbeatRecord,
    oldState cron.HeartbeatState,
    newState cron.HeartbeatState,
) {
    fmt.Printf("Heartbeat %s: %s -> %s\n",
        record.JobId, oldState, newState)
})

// 启动心跳
heartbeat.Start()
defer heartbeat.Stop()
```

### 注册任务到心跳

```go
// 添加任务时同时注册到心跳
job, _ := scheduler.AddJob(create)
heartbeat.RegisterJob(job.Id)

// 任务运行时记录心跳
outcome, _ := scheduler.RunJob(job.Id, "due")
if outcome.Status == cron.CronRunStatusOk {
    heartbeat.RecordBeat(job.Id)
}
```

### 心跳状态

| 状态 | 说明 |
|------|------|
| `HeartbeatStateOk` | 正常 |
| `HeartbeatStateWarning` | 警告（连续缺失） |
| `HeartbeatStateError` | 错误（连续多次缺失） |
| `HeartbeatStateMissing` | 缺失 |

## 事件系统

### Cron 事件

```go
scheduler.RegisterListener(func(event *cron.CronEvent) {
    switch event.Kind {
    case cron.CronEventKindJobAdded:
        fmt.Println("Job added:", event.JobId)
    case cron.CronEventKindJobRun:
        fmt.Println("Job running:", event.JobId)
    case cron.CronEventKindJobSucceeded:
        fmt.Println("Job succeeded:", event.JobId)
    case cron.CronEventKindJobFailed:
        fmt.Println("Job failed:", event.JobId, event.Error)
    }
})
```

## API 参考

### CronScheduler

| 方法 | 说明 |
|------|------|
| `AddJob(create)` | 添加任务 |
| `UpdateJob(id, patch)` | 更新任务 |
| `RemoveJob(id)` | 删除任务 |
| `GetJob(id)` | 获取任务 |
| `ListJobs(options)` | 列出任务 |
| `RunJob(id, mode)` | 运行任务 |
| `Start()` | 启动调度器 |
| `Stop()` | 停止调度器 |
| `Status()` | 获取状态 |
| `WakeNow(text)` | 立即唤醒 |

### HeartbeatRunner

| 方法 | 说明 |
|------|------|
| `RegisterJob(id)` | 注册任务 |
| `UnregisterJob(id)` | 注销任务 |
| `RecordBeat(id)` | 记录心跳 |
| `GetRecord(id)` | 获取记录 |
| `GetAllRecords()` | 获取所有记录 |
| `ResetJob(id)` | 重置任务心跳 |
| `Start()` | 启动 |
| `Stop()` | 停止 |

## 与 OpenClaw 兼容性

本系统设计与 OpenClaw 完全兼容：

1. **相同的 CronJob 结构** - 支持相同的调度类型
2. **相同的 Payload 格式** - SystemEvent 和 AgentTurn
3. **相同的 Delivery 机制** - 支持 announce/webhook
4. **相同的心跳系统** - 完整的心跳监控
5. **相同的事件系统** - 支持相同的事件类型

## 示例：完整工作流

```go
package main

import (
    "fmt"
    "time"
    "github.com/openclaw/mobot/internal/cron"
)

func main() {
    // 1. 创建调度器
    scheduler := cron.NewCronScheduler()
    
    // 2. 创建心跳系统
    policy := cron.NewHeartbeatPolicy()
    heartbeat := cron.NewHeartbeatRunner(scheduler, policy)
    
    // 3. 注册事件监听
    scheduler.RegisterListener(handleCronEvent)
    heartbeat.RegisterListener(handleHeartbeatEvent)
    
    // 4. 启动
    scheduler.Start()
    heartbeat.Start()
    defer scheduler.Stop()
    defer heartbeat.Stop()
    
    // 5. 添加任务
    job, _ := scheduler.AddJob(cron.CronJobCreate{
        Name:        "Health Check",
        Enabled:     true,
        Schedule: &cron.CronSchedule{
            Kind:    cron.CronScheduleKindEvery,
            EveryMs: 300000,  // 5分钟
        },
        Payload: &cron.CronPayload{
            Kind: cron.CronPayloadKindSystemEvent,
            Text: "Health check",
        },
    })
    
    heartbeat.RegisterJob(job.Id)
    
    fmt.Println("Cron system running...")
    select {}
}

func handleCronEvent(event *cron.CronEvent) {
    if event.Kind == cron.CronEventKindJobSucceeded {
        fmt.Printf("✓ Job %s succeeded\n", event.JobId)
    }
}

func handleHeartbeatEvent(
    record *cron.HeartbeatRecord,
    oldState, newState cron.HeartbeatState,
) {
    if newState != cron.HeartbeatStateOk {
        fmt.Printf("⚠ Heartbeat %s: %s -> %s\n",
            record.JobId, oldState, newState)
    }
}
```
