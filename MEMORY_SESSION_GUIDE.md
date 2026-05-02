# Memory & Session 系统使用指南

## 概述

mobot 已按照 OpenClaw 的架构实现了完整的 Memory 和 Session 系统。

## Memory 系统

### 核心特性

| 特性 | 说明 |
|------|------|
| SQLite 存储 | 本地持久化 |
| 混合搜索 | 向量 + FTS (BM25) |
| Embedding 缓存 | 避免重复计算 |
| 可配置权重 | 向量 70% + FTS 30% |
| 多 Embedding 提供商 | OpenAI, Mistral, Anthropic |

### 快速开始

```go
package main

import (
	"github.com/openclaw/mobot/internal/memory"
)

func main() {
	// 1. 创建 Embedding 提供商
	embedding := memory.NewMockEmbeddingProvider(1536)
	// 或使用 OpenAI:
	// embedding := memory.NewOpenAIEmbeddingProvider("your-api-key", "text-embedding-3-small")

	// 2. 创建 Memory Manager
	mgr, err := memory.NewMemoryIndexManager(
		"./memory.db",
		embedding,
		memory.DefaultMemorySearchConfig(),
	)
	if err != nil {
		panic(err)
	}
	defer mgr.Close()

	// 3. 添加文档
	chunk := memory.MemoryChunk{
		ID:         "doc-1",
		SourceID:   "source-1",
		Content:    "mobot 是一个混合插件架构的 AI 助手",
		Keywords:   memory.ExtractKeywords("mobot 是一个混合插件架构的 AI 助手"),
		CreatedAt:  time.Now(),
		ModifiedAt: time.Now(),
	}

	// 自动生成 Embedding
	if chunk.Vector == nil {
		chunk.Vector, _ = embedding.Embed(chunk.Content)
	}

	mgr.AddChunk(chunk)

	// 4. 搜索
	results, _ := mgr.Search("什么是 mobot?")
	for _, r := range results {
		fmt.Printf("Score: %.2f, Content: %s\n", r.Score, r.Chunk.Content)
	}
}
```

### 搜索配置

```go
config := memory.MemorySearchConfig{
	VectorWeight: 0.7,    // 向量搜索权重
	FTSWeight:    0.3,    // 全文搜索权重
	MaxResults:   10,     // 最大结果数
	MinScore:     0.1,    // 最低分数
	EnableHybrid: true,   // 启用混合搜索
}
```

### Embedding 提供商工厂

```go
factory := memory.NewEmbeddingProviderFactory()

// 注册多个提供商
factory.RegisterProvider(memory.EmbeddingProviderOpenAI, 
    memory.NewOpenAIEmbeddingProvider("key", "text-embedding-3-small"))
factory.RegisterProvider(memory.EmbeddingProviderMistral,
    memory.NewMockEmbeddingProvider(1024))

// 获取指定提供商
provider, _ := factory.GetProvider(memory.EmbeddingProviderOpenAI)

// 获取默认提供商
defaultProvider := factory.GetDefaultProvider()
```

---

## Session 系统

### 核心特性

| 特性 | 说明 |
|------|------|
| SQLite 持久化 | 会话数据安全存储 |
| 生命周期事件 | Created, Modified, Deleted, Accessed |
| 会话密钥 | 通过 key 访问会话 |
| 对话历史 | 完整的 transcript |
| 自动清理 | Prune 旧会话 |

### 快速开始

```go
package main

import (
	"github.com/openclaw/mobot/internal/session"
)

func main() {
	// 1. 创建 Session Store
	store, err := session.NewSQLiteSessionStore("./sessions.db")
	if err != nil {
		panic(err)
	}
	defer store.Close()

	// 2. 创建 Session Manager
	mgr := session.NewSessionManager(store)

	// 3. 注册事件处理器
	mgr.RegisterHandler(func(event session.SessionLifecycleEvent, s *session.Session) {
		fmt.Printf("Session %s: %s\n", s.ID, event)
	})

	// 4. 创建会话
	sess := &session.Session{
		Key:   session.SessionKey("my-session"),
		Label: session.SessionLabel("My Chat"),
	}
	mgr.Create(sess)

	// 5. 添加消息
	mgr.AddMessage(sess.ID, session.Message{
		Role:    session.MessageRoleUser,
		Content: "你好！",
	})

	mgr.AddMessage(sess.ID, session.Message{
		Role:    session.MessageRoleAssistant,
		Content: "你好！有什么我可以帮助你的吗？",
	})

	// 6. 获取对话历史
	transcript, _ := mgr.GetTranscript(sess.ID)
	for _, msg := range transcript.Messages {
		fmt.Printf("[%s] %s: %s\n", msg.Timestamp, msg.Role, msg.Content)
	}
}
```

### 会话管理

```go
// 通过 ID 获取
sess, _ := mgr.Get(session.SessionID("20240101-abc123"))

// 通过 Key 获取
sess, _ := mgr.GetByKey(session.SessionKey("my-session"))

// 列出所有会话
sessions, _ := mgr.List()

// 更新会话
sess.Label = "Updated Label"
mgr.Update(sess)

// 删除会话
mgr.Delete(sess.ID)

// 检查是否存在
exists, _ := mgr.Exists(sess.ID)
```

### 清理旧会话

```go
// 删除 30 天未访问的会话，保留最近 100 个
store.Prune(30*24*time.Hour, 100)
```

---

## 与 OpenClaw 的对比

| 功能 | OpenClaw | mobot |
|------|----------|---------|
| Memory 存储 | SQLite + LanceDB | SQLite (FTS5) |
| 向量搜索 | LanceDB | 余弦相似度 |
| 全文搜索 | FTS5 | FTS5 |
| 混合搜索 | ✅ | ✅ |
| Embedding 缓存 | ✅ | ✅ |
| Session 存储 | 文件系统 + SQLite | SQLite |
| 会话生命周期事件 | ✅ | ✅ |
| 语言 | TypeScript | Go |

### 架构继承

mobot 完全继承了 OpenClaw 的核心设计：

1. **Memory 架构**
   - Chunk 存储
   - 混合搜索（向量 + FTS）
   - Embedding 缓存
   - 多提供商支持

2. **Session 架构**
   - 完整的会话生命周期
   - Transcript 历史记录
   - 事件驱动机制
   - 可插拔存储接口

---

## 目录结构

```
internal/
├── memory/
│   ├── types.go             # 类型定义
│   ├── manager.go           # Memory Manager (SQLite + 混合搜索)
│   └── embedding_provider.go # Embedding 提供商
└── session/
    ├── types.go             # 类型定义 + Session Manager
    └── sqlite_store.go      # SQLite 存储实现
```
