package txt

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mrafter/libu/internal/docprocessor"
)

// Parser implements document parsing for plain text files.
type Parser struct{}

// NewParser creates a new TXT Parser.
func NewParser() *Parser {
	return &Parser{}
}

// Parse extracts content from a text file.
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

	// Open and read file
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Read content
	var content string
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	content = joinLines(lines)

	// Extract title from filename
	title := filepath.Base(path)
	ext := filepath.Ext(title)
	if ext != "" {
		title = title[:len(title)-len(ext)]
	}

	return &docprocessor.Document{
		ID:        generateID(path),
		Title:     title,
		Content:   content,
		Path:      path,
		MimeType:  "text/plain",
		Size:      info.Size(),
		Metadata:  map[string]string{"encoding": "utf-8"},
		CreatedAt: info.ModTime(),
		UpdatedAt: info.ModTime(),
	}, nil
}

// SupportedTypes returns the MIME types this parser supports.
func (p *Parser) SupportedTypes() []string {
	return []string{"text/plain", "text/markdown", "text/csv"}
}

// joinLines joins lines with newlines.
func joinLines(lines []string) string {
	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}

// generateID generates a unique ID for a document based on its path.
func generateID(path string) string {
	// Use filename as ID for simplicity
	return filepath.Base(path)
}
