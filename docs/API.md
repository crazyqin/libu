# 智能文档处理中心 API 文档

## 概述

智能文档处理中心提供以下功能：
- 文档智能分类
- 文档自动摘要
- 文档版本对比
- 标签智能推荐
- 批量处理

## 基础信息

- **Base URL**: `http://localhost:8080`
- **Content-Type**: `application/json`

## API 端点

### 1. 文档分类

对文档内容进行智能分类。

**端点**: `POST /api/v1/documents/classify`

**请求体**:
```json
{
  "path": "/path/to/document.txt",  // 文件路径（可选）
  "content": "文档内容..."           // 或直接提供内容
}
```

**响应**:
```json
{
  "category": "技术文档",
  "confidence": 0.85,
  "categories": [
    {"category": "技术文档", "confidence": 0.85},
    {"category": "产品说明", "confidence": 0.45}
  ]
}
```

### 2. 文档摘要

自动生成文档摘要。

**端点**: `POST /api/v1/documents/summarize`

**请求体**:
```json
{
  "path": "/path/to/document.txt",
  "content": "文档内容...",
  "max_length": 500
}
```

**响应**:
```json
{
  "document_id": "document.txt",
  "summary": "这是生成的摘要内容...",
  "keywords": ["关键词1", "关键词2", "关键词3"],
  "length": 1024,
  "created_at": "2024-01-01T00:00:00Z"
}
```

### 3. 文档对比

对比两个文档版本的差异。

**端点**: `POST /api/v1/documents/compare`

**请求体**:
```json
{
  "old_path": "/path/to/old.txt",
  "new_path": "/path/to/new.txt",
  "old_content": "旧版本内容...",
  "new_content": "新版本内容..."
}
```

**响应**:
```json
{
  "old_doc_id": "old.txt",
  "new_doc_id": "new.txt",
  "additions": [
    {"content": "新增的行", "start_line": 5, "end_line": 5, "context": "..."}
  ],
  "deletions": [
    {"content": "删除的行", "start_line": 3, "end_line": 3, "context": "..."}
  ],
  "modifications": [],
  "similarity": 0.85,
  "summary": "文档变更：新增 1 行，删除 1 行。相似度：85.0%"
}
```

### 4. 标签推荐

为文档推荐相关标签。

**端点**: `POST /api/v1/documents/tags`

**请求体**:
```json
{
  "path": "/path/to/document.txt",
  "content": "文档内容..."
}
```

**响应**:
```json
{
  "document_id": "document.txt",
  "tags": [
    {"name": "技术", "confidence": 0.9, "source": "keyword"},
    {"name": "api", "confidence": 0.8, "source": "keyword"},
    {"name": "开发", "confidence": 0.7, "source": "keyword"}
  ],
  "created_at": "2024-01-01T00:00:00Z"
}
```

### 5. 批量处理

批量处理多个文档。

**端点**: `POST /api/v1/documents/batch`

**请求体**:
```json
{
  "document_ids": ["doc1.txt", "doc2.txt", "doc3.txt"],
  "operations": ["classify", "summarize", "tag"]
}
```

**响应**:
```json
{
  "total": 3,
  "processed": 3,
  "failed": 0,
  "results": [
    {
      "document_id": "doc1.txt",
      "classification": {...},
      "summary": {...},
      "tags": {...}
    }
  ],
  "errors": []
}
```

### 6. 完整处理

对文档执行所有处理操作。

**端点**: `POST /api/v1/documents/process`

**请求体**:
```json
{
  "path": "/path/to/document.txt",
  "content": "文档内容..."
}
```

**响应**:
```json
{
  "classification": {...},
  "summary": {...},
  "tags": {...}
}
```

### 7. 健康检查

检查服务状态。

**端点**: `GET /health`

**响应**:
```json
{
  "status": "healthy",
  "service": "docprocessor"
}
```

## 支持的文件格式

| 格式 | 扩展名 | MIME Type |
|------|--------|-----------|
| 纯文本 | .txt | text/plain |
| Markdown | .md | text/markdown |
| CSV | .csv | text/csv |
| PDF | .pdf | application/pdf |
| Word | .docx | application/vnd.openxmlformats-officedocument.wordprocessingml.document |

## 错误响应

所有错误响应格式：
```json
{
  "error": "错误描述"
}
```

常见 HTTP 状态码：
- `200`: 成功
- `400`: 请求错误（参数无效）
- `405`: 方法不允许
- `500`: 服务器内部错误

## 使用示例

### 使用 curl

```bash
# 文档分类
curl -X POST http://localhost:8080/api/v1/documents/classify \
  -H "Content-Type: application/json" \
  -d '{"content": "这是一个API接口开发文档"}'

# 文档摘要
curl -X POST http://localhost:8080/api/v1/documents/summarize \
  -H "Content-Type: application/json" \
  -d '{"content": "长文档内容...", "max_length": 200}'

# 文档对比
curl -X POST http://localhost:8080/api/v1/documents/compare \
  -H "Content-Type: application/json" \
  -d '{"old_content": "Hello World", "new_content": "Hello Go World"}'
```

### 使用 Go 客户端

```go
package main

import (
    "bytes"
    "encoding/json"
    "net/http"
)

func main() {
    reqBody := map[string]string{
        "content": "这是一个API接口开发文档",
    }
    
    body, _ := json.Marshal(reqBody)
    
    resp, err := http.Post(
        "http://localhost:8080/api/v1/documents/classify",
        "application/json",
        bytes.NewBuffer(body),
    )
    
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()
    
    // 处理响应...
}
```

## 配置

服务启动参数：
- `-port`: 服务端口（默认 8080）

```bash
# 启动服务
./docprocessor -port 9090
```
