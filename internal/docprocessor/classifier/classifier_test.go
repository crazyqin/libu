package classifier_test

import (
	"context"
	"testing"

	"github.com/mrafter/libu/internal/docprocessor/classifier"
)

func TestKeywordClassifier_Classify(t *testing.T) {
	classifier := classifier.NewKeywordClassifier()
	ctx := context.Background()

	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "技术文档",
			content:  "这是一个关于API接口开发的技术文档，包含了数据库设计和服务器架构的说明。",
			expected: "技术文档",
		},
		{
			name:     "商业文档",
			content:  "本合同规定了双方的商业合作协议，包括财务条款和利润分配方式。",
			expected: "商业文档",
		},
		{
			name:     "学术论文",
			content:  "本研究通过实验数据分析了机器学习算法的性能，得出了重要结论。",
			expected: "学术论文",
		},
		{
			name:     "空内容",
			content:  "",
			expected: "未知",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := classifier.Classify(ctx, tt.content)
			if err != nil {
				t.Fatalf("Classify() error = %v", err)
			}

			if result.Category != tt.expected {
				t.Errorf("Classify() category = %v, want %v", result.Category, tt.expected)
			}

			if result.Confidence < 0 || result.Confidence > 1 {
				t.Errorf("Classify() confidence = %v, want between 0 and 1", result.Confidence)
			}
		})
	}
}

func TestKeywordClassifier_AddCategory(t *testing.T) {
	classifier := classifier.NewKeywordClassifier()
	ctx := context.Background()

	// Add custom category
	err := classifier.AddCategory("自定义", []string{"自定义", "测试", "示例"})
	if err != nil {
		t.Fatalf("AddCategory() error = %v", err)
	}

	// Test classification with custom category
	content := "这是一个自定义的测试示例文档"
	result, err := classifier.Classify(ctx, content)
	if err != nil {
		t.Fatalf("Classify() error = %v", err)
	}

	if result.Category != "自定义" {
		t.Errorf("Classify() category = %v, want 自定义", result.Category)
	}
}
