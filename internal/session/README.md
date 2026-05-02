# Session 系统完整指南

本系统完全继承 OpenClaw 的会话管理设计，提供完整的会话生命周期管理。

## 功能对比

| 功能 | OpenClaw | mobot | 状态 |
|------|----------|---------|------|
| Session 创建/管理 | ✅ | ✅ | 完整实现 |
| Session 持久化 | ✅ | ✅ | SQLite + JSONL |
| Session 历史记录 | ✅ | ✅ | JSONL 文件 |
| Session 转录管理 | ✅ | ✅ | 修复 + 迁移 |
| Session 生命周期 | ✅ | ✅ | 事件系统 |
| 会话密钥解析 | ✅ | ✅ | 已实现 |

## 架构

```
┌─────────────────────────────────────────────────────────┐
│                    Session Manager                       │
├─────────────────────────────────────────────────────────┤
│                                                           │
│  ┌─────────────────┐    ┌─────────────────────────┐    │
│  │  SessionStore   │◄──►│  TranscriptFileStore   │    │
│  │   (SQLite)      │    │   (JSONL Files)        │    │
│  └─────────────────┘    └─────────────────────────┘    │
│         │                          │                     │
│         ▼                          ▼                     │
│  ┌─────────────────┐    ┌─────────────────────────┐    │
│  │  Event Buses    │    │  TranscriptRepairer     │    │
│  │  - Lifecycle    │    │  TranscriptMigrator     │    │
│  │  - Transcript   │    │                         │    │
│  └─────────────────┘    └─────────────────────────┘    │
│                                                           │
└─────────────────────────────────────────────────────────┘
```

## 文件结构

```
internal/session/
├── types.go              # 核心类型定义
├── sqlite_store.go        # SQLite 存储实现
├── transcript_files.go    # JSONL 文件存储
├── transcript_events.go   # 事件总线系统
├── transcript_repair.go   # 修复和迁移工具
├── session_test.go        # 单元测试
└── README.md              # 本文档
```

## 核心类型

### Session

```go
type Session struct {
    ID               SessionID
    Key              SessionKey
    Label            SessionLabel
    SessionFile      string           // JSONL 文件路径
    AgentID          string
    CreatedAt        time.Time
    ModifiedAt       time.Time
    LastAccessed     time.Time
    Transcript       Transcript
    Metadata         map[string]interface{}
    IsArchived       bool
    ArchiveReason    SessionArchiveReason
}
```

### Transcript

```go
type Transcript struct {
    Messages []Message
}

type Message struct {
    ID        string
    Role      MessageRole  // user, assistant, system, tool
    Content   string
    Timestamp time.Time
    Metadata  map[string]interface{}
}
```

## 使用示例

### 基础使用

```go
package main

import (
    "github.com/openclaw/mobot/internal/session"
)

func main() {
    // 初始化存储
    sqliteStore, _ := session.NewSQLiteSessionStore("./sessions.db")
    defer sqliteStore.Close()
    
    // 初始化 Session Manager
    mgr := session.NewSessionManager(sqliteStore, "./sessions")
    
    // 创建会话
    sess := &session.Session{
        Key:   session.SessionKey("my-session"),
        Label: session.SessionLabel("Chat Session"),
    }
    mgr.Create(sess)
    
    // 添加消息
    mgr.AddMessage(sess.ID, session.Message{
        Role:    session.MessageRoleUser,
        Content: "Hello!",
    })
    
    // 获取会话
    retrieved, _ := mgr.Get(sess.ID)
}
```

### JSONL 文件存储

```go
// 初始化文件存储
fileStore := session.NewTranscriptFileStore("./sessions")

// 保存 transcript
transcript := session.Transcript{
    Messages: []session.Message{...},
}
fileStore.SaveTranscript("./sessions/session-1.jsonl", transcript)

// 加载 transcript
loaded, _ := fileStore.LoadTranscript("./sessions/session-1.jsonl")

// 追加消息
msg := session.Message{...}
fileStore.AppendMessage("./sessions/session-1.jsonl", msg)
```

### 事件监听

```go
// 注册生命周期事件
unregister := session.RegisterGlobalLifecycleHandler(
    func(event session.SessionLifecycleEvent, sess *session.Session, data *session.SessionLifecycleEventData) {
        switch event {
        case session.SessionCreated:
            fmt.Println("Session created:", sess.Key)
        case session.SessionModified:
            fmt.Println("Session modified:", sess.Key)
        }
    },
)
defer unregister()

// 注册 transcript 事件
unregisterTranscript := session.RegisterGlobalTranscriptListener(
    func(update session.SessionTranscriptUpdate) {
        fmt.Println("Transcript updated:", update.SessionFile)
    },
)
defer unregisterTranscript()
```

### Transcript 修复

```go
// 初始化修复器
repairer := session.NewTranscriptRepairer(fileStore)

// 修复单个 transcript
result := repairer.RepairTranscript("./sessions/broken.jsonl")
fmt.Printf("Repaired: %d, Failed: %d\n", result.RepairedCount, result.FailedCount)

// 批量修复
results, _ := repairer.BatchRepairTranscripts("./sessions")
```

### 迁移工具

```go
// 初始化迁移器
migrator := session.NewTranscriptMigrator(fileStore, sqliteStore)

// 从文件导入
migrator.ImportTranscriptFromFile(sessionID, "./sessions/import.jsonl")

// 导出到文件
migrator.ExportTranscriptToFile(sessionID, "./sessions/export.jsonl")

// 从 SQLite 迁移到文件
migrator.MigrateTranscriptFromSQLiteToFile(sessionID, "agent-1")
```

### 归档功能

```go
// 归档会话 transcript
archived, _ := fileStore.ArchiveSessionTranscripts(
    sessionID,
    "./sessions/sessions.db",
    "",  // sessionFile
    "agent-1",
    session.SessionArchiveReset,
    true,  // 限制在 store 目录内
)

for _, entry := range archived {
    fmt.Printf("Archived: %s -> %s\n", entry.SourcePath, entry.ArchivedPath)
}
```

## Transcript Candidate 解析

```go
// 解析 transcript 候选文件
candidates := fileStore.ResolveTranscriptCandidates(
    sessionID,
    storePath,
    sessionFile,
    agentID,
)

for _, path := range candidates {
    state := fileStore.ClassifyTranscriptCandidate(sessionID, path)
    fmt.Printf("%s: %s\n", path, state)  // current, stale, custom
}
```

## 配置

### 会话目录结构

```
sessions/
├── sessions.db              # SQLite 元数据
├── agent-1/
│   ├── session-1.jsonl      # 会话 transcript
│   ├── session-1.jsonl.reset.20240409120000  # 归档
│   └── session-2.jsonl
└── agent-2/
    └── session-3.jsonl
```

### JSONL 格式

每一行是一个 Message 的 JSON：

```jsonl
{"ID":"msg-1","Role":"user","Content":"Hello","Timestamp":"2024-04-09T12:00:00Z","Metadata":{}}
{"ID":"msg-2","Role":"assistant","Content":"Hi!","Timestamp":"2024-04-09T12:00:01Z","Metadata":{}}
```

## 与 OpenClaw 兼容性

本系统设计与 OpenClaw 完全兼容：

1. **Transcript 文件格式** - 相同的 JSONL 格式
2. **Session 元数据** - 相同的字段结构
3. **事件系统** - 相同的事件类型
4. **归档机制** - 相同的归档命名规则

可以直接从 OpenClaw 迁移会话数据！
