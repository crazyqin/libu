package summarizer_test

import (
	"context"
	"strings"
	"testing"

	"github.com/mrafter/libu/internal/docprocessor/summarizer"
)

func TestExtractiveSummarizer_Summarize(t *testing.T) {
	summarizer := summarizer.NewExtractiveSummarizer()
	ctx := context.Background()

	tests := []struct {
		name      string
		content   string
		maxLength int
		wantErr   bool
	}{
		{
			name: "正常文档",
			content: `文档处理中心是一个智能系统。它能够自动分析文档内容。
系统支持多种文档格式，包括PDF、Word和TXT。用户可以上传文档进行处理。
处理完成后，系统会返回分析结果。这些结果包括分类、摘要和标签。`,
			maxLength: 500,
			wantErr:   false,
		},
		{
			name:      "空内容",
			content:   "",
			maxLength: 500,
			wantErr:   false,
		},
		{
			name:      "短文档",
			content:   "这是一个简短的文档。",
			maxLength: 500,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := summarizer.Summarize(ctx, tt.content, tt.maxLength)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Summarize() error = %v, wantErr %v", err, tt.wantErr)
			}

			if result == nil {
				t.Fatal("Summarize() returned nil result")
			}

			if len(tt.content) > 0 && result.Summary == "" {
				t.Error("Summarize() returned empty summary for non-empty content")
			}

			if result.Length != len(tt.content) {
				t.Errorf("Summarize() length = %v, want %v", result.Length, len(tt.content))
			}
		})
	}
}

func TestExtractiveSummarizer_Keywords(t *testing.T) {
	summarizer := summarizer.NewExtractiveSummarizer()
	ctx := context.Background()

	content := `人工智能技术正在快速发展。机器学习和深度学习是人工智能的核心技术。
这些技术在图像识别、自然语言处理等领域有广泛应用。`

	result, err := summarizer.Summarize(ctx, content, 500)
	if err != nil {
		t.Fatalf("Summarize() error = %v", err)
	}

	if len(result.Keywords) == 0 {
		t.Error("Summarize() returned no keywords")
	}

	// Check if some expected keywords are present or content-related keywords
	found := false
	for _, kw := range result.Keywords {
		if strings.Contains(kw, "人工智能") || strings.Contains(kw, "机器学习") || strings.Contains(kw, "深度学习") || strings.Contains(kw, "技术") {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("Summarize() keywords = %v, want to contain technical terms", result.Keywords)
	}
}
