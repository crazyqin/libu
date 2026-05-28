package similarity_test

import (
	"context"
	"testing"

	"github.com/mrafter/libu/internal/docprocessor"
	"github.com/mrafter/libu/internal/docprocessor/similarity"
)

func TestCosineSimilarity_Calculate(t *testing.T) {
	calc := similarity.NewCosineSimilarity()

	tests := []struct {
		name  string
		text1 string
		text2 string
		min   float64
		max   float64
	}{
		{
			name:  "相同文本",
			text1: "Hello World",
			text2: "Hello World",
			min:   1.0,
			max:   1.0,
		},
		{
			name:  "完全不同的文本",
			text1: "Hello World",
			text2: "Foo Bar Baz",
			min:   0.0,
			max:   0.0,
		},
		{
			name:  "相似文本",
			text1: "Hello World",
			text2: "Hello Go World",
			min:   0.5,
			max:   1.0,
		},
		{
			name:  "空文本",
			text1: "",
			text2: "Hello",
			min:   0.0,
			max:   0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calc.Calculate(tt.text1, tt.text2)
			if result < tt.min || result > tt.max {
				t.Errorf("Calculate() = %v, want between %v and %v", result, tt.min, tt.max)
			}
		})
	}
}

func TestCosineSimilarity_FindSimilar(t *testing.T) {
	calc := similarity.NewCosineSimilarity()
	ctx := context.Background()

	documents := []*docprocessor.Document{
		{ID: "1", Content: "Hello World this is a test"},
		{ID: "2", Content: "Foo Bar Baz"},
		{ID: "3", Content: "Hello World another test"},
	}

	content := "Hello World test"
	threshold := 0.5

	result, err := calc.FindSimilar(ctx, content, documents, threshold)
	if err != nil {
		t.Fatalf("FindSimilar() error = %v", err)
	}

	if len(result) == 0 {
		t.Error("FindSimilar() returned no similar documents")
	}

	// Check that returned documents meet threshold
	for _, doc := range result {
		sim := calc.Calculate(content, doc.Content)
		if sim < threshold {
			t.Errorf("FindSimilar() returned document with similarity %v, want >= %v", sim, threshold)
		}
	}
}

func TestJaccardSimilarity_Calculate(t *testing.T) {
	calc := similarity.NewJaccardSimilarity()

	tests := []struct {
		name  string
		text1 string
		text2 string
		min   float64
		max   float64
	}{
		{
			name:  "相同文本",
			text1: "Hello World",
			text2: "Hello World",
			min:   1.0,
			max:   1.0,
		},
		{
			name:  "完全不同",
			text1: "Hello World",
			text2: "Foo Bar",
			min:   0.0,
			max:   0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calc.Calculate(tt.text1, tt.text2)
			if result < tt.min || result > tt.max {
				t.Errorf("Calculate() = %v, want between %v and %v", result, tt.min, tt.max)
			}
		})
	}
}
