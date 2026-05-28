package differ_test

import (
	"context"
	"testing"

	"github.com/mrafter/libu/internal/docprocessor/differ"
)

func TestLineDiff_Compare(t *testing.T) {
	differ := differ.NewLineDiff()
	ctx := context.Background()

	tests := []struct {
		name        string
		oldContent  string
		newContent  string
		wantAdd     int
		wantDelete  int
		wantModify  int
		wantSimilar float64
	}{
		{
			name:        "相同文档",
			oldContent:  "Hello World\nThis is a test",
			newContent:  "Hello World\nThis is a test",
			wantAdd:     0,
			wantDelete:  0,
			wantModify:  0,
			wantSimilar: 1.0,
		},
		{
			name:        "添加内容",
			oldContent:  "Hello World",
			newContent:  "Hello World\nThis is new",
			wantAdd:     1,
			wantDelete:  0,
			wantModify:  0,
			wantSimilar: 0.7,
		},
		{
			name:        "删除内容",
			oldContent:  "Hello World\nThis will be deleted",
			newContent:  "Hello World",
			wantAdd:     0,
			wantDelete:  1,
			wantModify:  0,
			wantSimilar: 0.7,
		},
		{
			name:        "修改内容",
			oldContent:  "Hello World",
			newContent:  "Hello Go",
			wantAdd:     1,
			wantDelete:  1,
			wantModify:  0,
			wantSimilar: 0.3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := differ.Compare(ctx, tt.oldContent, tt.newContent)
			if err != nil {
				t.Fatalf("Compare() error = %v", err)
			}

			if len(result.Additions) != tt.wantAdd {
				t.Errorf("Compare() additions = %v, want %v", len(result.Additions), tt.wantAdd)
			}

			if len(result.Deletions) != tt.wantDelete {
				t.Errorf("Compare() deletions = %v, want %v", len(result.Deletions), tt.wantDelete)
			}

			// Similarity should be approximately correct (within 0.3 tolerance)
			if result.Similarity < tt.wantSimilar-0.3 || result.Similarity > tt.wantSimilar+0.3 {
				t.Errorf("Compare() similarity = %v, want approximately %v", result.Similarity, tt.wantSimilar)
			}

			if result.Summary == "" {
				t.Error("Compare() returned empty summary")
			}
		})
	}
}

func TestLineDiff_EmptyDocuments(t *testing.T) {
	differ := differ.NewLineDiff()
	ctx := context.Background()

	result, err := differ.Compare(ctx, "", "")
	if err != nil {
		t.Fatalf("Compare() error = %v", err)
	}

	if result.Similarity != 1.0 {
		t.Errorf("Compare() similarity = %v, want 1.0 for empty documents", result.Similarity)
	}
}
