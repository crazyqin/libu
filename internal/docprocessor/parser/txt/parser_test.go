package txt_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/mrafter/libu/internal/docprocessor/parser/txt"
)

func TestParser_Parse(t *testing.T) {
	parser := txt.NewParser()
	ctx := context.Background()

	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	testContent := "Hello World\nThis is a test document.\n第三行内容。"

	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Parse the file
	doc, err := parser.Parse(ctx, testFile)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Verify document
	if doc.ID == "" {
		t.Error("Parse() returned empty ID")
	}

	if doc.Title != "test" {
		t.Errorf("Parse() title = %v, want test", doc.Title)
	}

	if doc.Content != testContent {
		t.Errorf("Parse() content = %v, want %v", doc.Content, testContent)
	}

	if doc.Path != testFile {
		t.Errorf("Parse() path = %v, want %v", doc.Path, testFile)
	}

	if doc.MimeType != "text/plain" {
		t.Errorf("Parse() mimeType = %v, want text/plain", doc.MimeType)
	}
}

func TestParser_Parse_NonExistentFile(t *testing.T) {
	parser := txt.NewParser()
	ctx := context.Background()

	_, err := parser.Parse(ctx, "/nonexistent/file.txt")
	if err == nil {
		t.Error("Parse() expected error for non-existent file")
	}
}

func TestParser_Parse_Directory(t *testing.T) {
	parser := txt.NewParser()
	ctx := context.Background()

	tmpDir := t.TempDir()
	_, err := parser.Parse(ctx, tmpDir)
	if err == nil {
		t.Error("Parse() expected error for directory")
	}
}

func TestParser_SupportedTypes(t *testing.T) {
	parser := txt.NewParser()

	types := parser.SupportedTypes()
	if len(types) == 0 {
		t.Error("SupportedTypes() returned empty list")
	}

	found := false
	for _, typ := range types {
		if typ == "text/plain" {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("SupportedTypes() = %v, want to contain text/plain", types)
	}
}
