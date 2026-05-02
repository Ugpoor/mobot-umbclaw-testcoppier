# Memory System

mobot Memory 系统使用 **chromem-go** 实现，与 OpenClaw 的 LanceDB 架构保持一致。

## 架构对比

```
OpenClaw (TypeScript)              mobot (Go)
─────────────────────              ────────────
LanceDB (embedded)        ──→      chromem-go (embedded)
SQLite (metadata)         ──→      chromem metadata
Vector search             ──→      Vector search
FTS5 (hybrid)             ──→      Vector only (chromem)
```

## 核心组件

| 文件 | 功能 |
|------|------|
| `types.go` | 类型定义 (MemoryChunk, SearchResult, EmbeddingProvider) |
| `chromem_store.go` | chromem 向量存储实现 |
| `manager_chromem.go` | chromem Memory Manager |
| `embedding_provider.go` | Embedding 提供商 (OpenAI, Mistral, Anthropic) |

## 快速开始

```go
package main

import (
    "github.com/openclaw/mobot/internal/memory"
)

func main() {
    // 1. 创建 Embedding 提供商
    embedding := memory.NewOpenAIEmbeddingProvider("your-api-key", "text-embedding-3-small")
    
    // 2. 创建 Memory Manager (使用 chromem)
    mgr, err := memory.CreateMemoryManager(
        "./chromem-db",      // 数据库路径
        "default",           // collection 名称
        embedding,
    )
    if err != nil {
        panic(err)
    }
    defer mgr.Close()
    
    // 3. 添加文档
    chunk := memory.MemoryChunk{
        ID:      "doc-1",
        Content: "mobot 是一个混合插件架构的 AI 助手",
    }
    mgr.AddChunk(chunk)
    
    // 4. 搜索
    results, _ := mgr.Search("什么是 mobot?")
    for _, r := range results {
        fmt.Printf("Score: %.2f, Content: %s\n", r.Score, r.Chunk.Content)
    }
}
```

## chromem-go 特性

- ✅ **纯 Go 实现** - 零第三方依赖
- ✅ **嵌入式** - 类似 SQLite，无需外部服务
- ✅ **持久化** - 自动保存到磁盘
- ✅ **向量搜索** - HNSW 近似最近邻搜索
- ✅ **Metadata 过滤** - 支持按 metadata 过滤

## 配置

```go
config := memory.MemorySearchConfig{
    MaxResults:   10,    // 最大结果数
    MinScore:     0.1,   // 最低相似度分数
}
```

## 与 OpenClaw 的差异

| 特性 | OpenClaw (LanceDB) | mobot (chromem) |
|------|-------------------|-------------------|
| 向量数据库 | LanceDB | chromem-go |
| 全文搜索 | FTS5 | 不支持 (纯向量) |
| 混合搜索 | 向量 + FTS | 纯向量 |
| 存储格式 | Lance 文件 | JSON 文件 |
| 语言 | TypeScript | Go |

**注意**: chromem-go 专注于向量搜索，不像 LanceDB 那样支持全文搜索。如果需要混合搜索，可以使用之前的 SQLite 实现。
