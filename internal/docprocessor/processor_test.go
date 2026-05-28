package docprocessor_test

import (
	"context"
	"testing"

	"github.com/mrafter/libu/internal/docprocessor"
	"github.com/mrafter/libu/internal/docprocessor/classifier"
	"github.com/mrafter/libu/internal/docprocessor/differ"
	"github.com/mrafter/libu/internal/docprocessor/summarizer"
	"github.com/mrafter/libu/internal/docprocessor/tagger"
)

func TestDefaultProcessor_Classify(t *testing.T) {
	proc := createTestProcessor()
	ctx := context.Background()

	doc := &docprocessor.Document{
		ID:      "test-1",
		Content: "这是一个API接口开发文档，包含数据库设计说明。",
	}

	result, err := proc.Classify(ctx, doc)
	if err != nil {
		t.Fatalf("Classify() error = %v", err)
	}

	if result.Category == "" {
		t.Error("Classify() returned empty category")
	}

	if result.Confidence < 0 || result.Confidence > 1 {
		t.Errorf("Classify() confidence = %v, want between 0 and 1", result.Confidence)
	}
}

func TestDefaultProcessor_Classify_NilDoc(t *testing.T) {
	proc := createTestProcessor()
	ctx := context.Background()

	_, err := proc.Classify(ctx, nil)
	if err == nil {
		t.Error("Classify() expected error for nil document")
	}
}

func TestDefaultProcessor_Summarize(t *testing.T) {
	proc := createTestProcessor()
	ctx := context.Background()

	doc := &docprocessor.Document{
		ID:      "test-2",
		Content: "文档处理中心能够自动分析文档内容。系统支持多种格式。",
	}

	result, err := proc.Summarize(ctx, doc)
	if err != nil {
		t.Fatalf("Summarize() error = %v", err)
	}

	if result.DocumentID != doc.ID {
		t.Errorf("Summarize() documentID = %v, want %v", result.DocumentID, doc.ID)
	}

	if result.Summary == "" {
		t.Error("Summarize() returned empty summary")
	}
}

func TestDefaultProcessor_Compare(t *testing.T) {
	proc := createTestProcessor()
	ctx := context.Background()

	oldDoc := &docprocessor.Document{
		ID:      "old-1",
		Content: "Hello World",
	}

	newDoc := &docprocessor.Document{
		ID:      "new-1",
		Content: "Hello Go World",
	}

	result, err := proc.Compare(ctx, oldDoc, newDoc)
	if err != nil {
		t.Fatalf("Compare() error = %v", err)
	}

	if result.OldDocID != oldDoc.ID {
		t.Errorf("Compare() oldDocID = %v, want %v", result.OldDocID, oldDoc.ID)
	}

	if result.NewDocID != newDoc.ID {
		t.Errorf("Compare() newDocID = %v, want %v", result.NewDocID, newDoc.ID)
	}

	if result.Similarity < 0 || result.Similarity > 1 {
		t.Errorf("Compare() similarity = %v, want between 0 and 1", result.Similarity)
	}
}

func TestDefaultProcessor_RecommendTags(t *testing.T) {
	proc := createTestProcessor()
	ctx := context.Background()

	doc := &docprocessor.Document{
		ID:      "test-3",
		Content: "这是一个关于机器学习和深度学习的技术文档。",
	}

	result, err := proc.RecommendTags(ctx, doc)
	if err != nil {
		t.Fatalf("RecommendTags() error = %v", err)
	}

	if result.DocumentID != doc.ID {
		t.Errorf("RecommendTags() documentID = %v, want %v", result.DocumentID, doc.ID)
	}

	if len(result.Tags) == 0 {
		t.Error("RecommendTags() returned no tags")
	}
}

func createTestProcessor() *docprocessor.DefaultProcessor {
	c := classifier.NewKeywordClassifier()
	s := summarizer.NewExtractiveSummarizer()
	d := differ.NewLineDiff()
	t := tagger.NewKeywordTagger()

	return docprocessor.NewProcessor(c, s, d, t)
}
