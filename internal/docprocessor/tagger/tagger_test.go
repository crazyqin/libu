package tagger_test

import (
	"context"
	"testing"

	"github.com/mrafter/libu/internal/docprocessor/tagger"
)

func TestKeywordTagger_RecommendTags(t *testing.T) {
	tagger := tagger.NewKeywordTagger()
	ctx := context.Background()

	tests := []struct {
		name     string
		content  string
		wantTags bool
	}{
		{
			name:     "技术文档",
			content:  "这是一个关于API开发和数据库架构的技术文档。使用了Python和Go语言进行编程开发。",
			wantTags: true,
		},
		{
			name:     "业务文档",
			content:  "本产品面向企业客户，提供运营管理解决方案。通过市场推广获取更多用户。",
			wantTags: true,
		},
		{
			name:     "空内容",
			content:  "",
			wantTags: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tagger.RecommendTags(ctx, tt.content)
			if err != nil {
				t.Fatalf("RecommendTags() error = %v", err)
			}

			if result == nil {
				t.Fatal("RecommendTags() returned nil result")
			}

			if tt.wantTags && len(result.Tags) == 0 {
				t.Error("RecommendTags() returned no tags for non-empty content")
			}

			if !tt.wantTags && len(result.Tags) > 0 {
				t.Error("RecommendTags() returned tags for empty content")
			}

			// Check tag structure
			for _, tag := range result.Tags {
				if tag.Name == "" {
					t.Error("RecommendTags() returned tag with empty name")
				}
				if tag.Confidence < 0 || tag.Confidence > 1 {
					t.Errorf("RecommendTags() tag confidence = %v, want between 0 and 1", tag.Confidence)
				}
				if tag.Source == "" {
					t.Error("RecommendTags() returned tag with empty source")
				}
			}
		})
	}
}

func TestKeywordTagger_AddTagCategory(t *testing.T) {
	tagger := tagger.NewKeywordTagger()
	ctx := context.Background()

	// Add custom category
	tagger.AddTagCategory("自定义", []string{"自定义", "测试", "示例"})

	content := "这是一个自定义的测试示例"
	result, err := tagger.RecommendTags(ctx, content)
	if err != nil {
		t.Fatalf("RecommendTags() error = %v", err)
	}

	// Check if custom category tag is present
	found := false
	for _, tag := range result.Tags {
		if tag.Name == "自定义" {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("RecommendTags() tags = %v, want to contain 自定义", result.Tags)
	}
}
