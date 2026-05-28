package pdf

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mrafter/libu/internal/docprocessor"
)

// Parser implements document parsing for PDF files.
// Note: This is a simplified implementation. For production use,
// integrate with a proper PDF parsing library like pdfcpu or unidoc.
type Parser struct{}

// NewParser creates a new PDF Parser.
func NewParser() *Parser {
	return &Parser{}
}

// Parse extracts content from a PDF file.
// This is a placeholder implementation that reads raw PDF content.
// For proper PDF parsing, integrate with a library like github.com/pdfcpu/pdfcpu-api
func (p *Parser) Parse(ctx context.Context, path string) (*docprocessor.Document, error) {
	// Validate file exists
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to access file: %w", err)
	}

	// Check if it's a regular file
	if info.IsDir() {
		return nil, fmt.Errorf("path is a directory, not a file")
	}

	// Check file extension
	ext := filepath.Ext(path)
	if ext != ".pdf" {
		return nil, fmt.Errorf("invalid file extension: %s, expected .pdf", ext)
	}

	// Read raw file content (simplified - in production, use proper PDF parsing)
	rawContent, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Extract text content (simplified - this would need proper PDF parsing)
	content := extractTextFromRaw(rawContent)

	// Extract title from filename
	title := filepath.Base(path)
	if ext != "" {
		title = title[:len(title)-len(ext)]
	}

	return &docprocessor.Document{
		ID:       generateID(path),
		Title:    title,
		Content:  content,
		Path:     path,
		MimeType: "application/pdf",
		Size:     info.Size(),
		Metadata: map[string]string{
			"format": "pdf",
		},
		CreatedAt: info.ModTime(),
		UpdatedAt: info.ModTime(),
	}, nil
}

// SupportedTypes returns the MIME types this parser supports.
func (p *Parser) SupportedTypes() []string {
	return []string{"application/pdf"}
}

// extractTextFromRaw extracts readable text from raw PDF bytes.
// This is a simplified implementation.
func extractTextFromRaw(data []byte) string {
	// In a real implementation, you would:
	// 1. Parse PDF structure
	// 2. Extract text streams
	// 3. Decode text content
	// For now, return a placeholder
	return fmt.Sprintf("[PDF Content - %d bytes]", len(data))
}

// generateID generates a unique ID for a document based on its path.
func generateID(path string) string {
	return filepath.Base(path)
}
