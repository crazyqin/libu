# 智能文档处理中心 (Intelligent Document Processing Center)

一个基于 Go 语言开发的智能文档处理系统，提供文档分类、摘要、版本对比和标签推荐等功能。

## 功能特性

### 核心功能
- **智能分类** - 基于内容自动分类文档（技术文档、商业文档、学术论文等）
- **文档摘要** - 自动生成文档摘要，提取关键词
- **版本对比** - 智能对比文档版本差异，生成变更报告
- **标签推荐** - 自动推荐相关标签

### 技术特点
- 支持多种文档格式（TXT、PDF、DOCX）
- 基于关键词和统计的文本分析
- 余弦相似度和 Jaccard 相似度计算
- 批量处理支持
- RESTful API 接口

## 项目结构

```
libu/
├── cmd/
│   └── docprocessor/
│       └── main.go                 # 主程序入口
├── internal/
│   └── docprocessor/
│       ├── docprocessor.go         # 核心接口定义
│       ├── processor.go            # 处理器实现
│       ├── classifier/
│       │   ├── classifier.go       # 文档分类器
│       │   └── classifier_test.go
│       ├── summarizer/
│       │   ├── summarizer.go       # 文档摘要器
│       │   └── summarizer_test.go
│       ├── differ/
│       │   ├── differ.go           # 文档对比器
│       │   └── differ_test.go
│       ├── tagger/
│       │   ├── tagger.go           # 标签推荐器
│       │   └── tagger_test.go
│       ├── similarity/
│       │   ├── similarity.go       # 相似度计算
│       │   └── similarity_test.go
│       ├── parser/
│       │   ├── txt/
│       │   │   ├── parser.go       # TXT 解析器
│       │   │   └── parser_test.go
│       │   ├── pdf/
│       │   │   └── parser.go       # PDF 解析器
│       │   └── docx/
│       │       └── parser.go       # DOCX 解析器
│       └── api/
│           └── handler.go          # API 处理器
├── docs/
│   └── API.md                      # API 文档
├── go.mod
├── go.sum
└── README.md
```

## 快速开始

### 安装

```bash
# 克隆项目
git clone https://github.com/mrafter/libu.git
cd libu

# 编译
go build -o bin/docprocessor ./cmd/docprocessor
```

### 运行

```bash
# 启动服务（默认端口 8080）
./bin/docprocessor

# 指定端口
./bin/docprocessor -port 9090
```

### 使用示例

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

# 标签推荐
curl -X POST http://localhost:8080/api/v1/documents/tags \
  -H "Content-Type: application/json" \
  -d '{"content": "这是一个关于机器学习的技术文档"}'
```

## 测试

```bash
# 运行所有测试
go test ./internal/docprocessor/... -v

# 运行特定包的测试
go test ./internal/docprocessor/classifier/... -v
go test ./internal/docprocessor/summarizer/... -v
go test ./internal/docprocessor/differ/... -v
go test ./internal/docprocessor/tagger/... -v
go test ./internal/docprocessor/similarity/... -v
```

## API 文档

详细的 API 文档请参考 [docs/API.md](docs/API.md)

## 支持的文档格式

| 格式 | 扩展名 | MIME Type |
|------|--------|-----------|
| 纯文本 | .txt | text/plain |
| Markdown | .md | text/markdown |
| CSV | .csv | text/csv |
| PDF | .pdf | application/pdf |
| Word | .docx | application/vnd.openxmlformats-officedocument.wordprocessingml.document |

## 技术实现

### 文档分类
- 基于关键词匹配的分类算法
- 支持自定义分类类别
- 置信度评分

### 文档摘要
- 基于句子评分的抽取式摘要
- 考虑词频、位置、句子长度等因素
- 自动提取关键词

### 版本对比
- 基于 LCS（最长公共子序列）的差异检测
- 支持添加、删除、修改检测
- 生成人类可读的变更摘要

### 标签推荐
- 基于关键词提取的标签推荐
- 支持自定义标签类别
- 置信度排序

### 相似度计算
- 余弦相似度（Cosine Similarity）
- Jaccard 相似度
- 支持文档相似性搜索

## 依赖

- Go 1.21+
- 无外部依赖（纯标准库实现）

## 许可证

MIT License

## 作者

mrafter
