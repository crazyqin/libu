package docx

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mrafter/libu/internal/docprocessor"
)

// Parser implements document parsing for DOCX files.
type Parser struct{}

// NewParser creates a new DOCX Parser.
func NewParser() *Parser {
	return &Parser{}
}

// Parse extracts content from a DOCX file.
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
	if ext != ".docx" {
		return nil, fmt.Errorf("invalid file extension: %s, expected .docx", ext)
	}

	// Open DOCX file (which is a ZIP archive)
	reader, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open docx file: %w", err)
	}
	defer reader.Close()

	// Find and parse document.xml
	var content string
	for _, file := range reader.File {
		if file.Name == "word/document.xml" {
			content, err = extractTextFromXML(file)
			if err != nil {
				return nil, fmt.Errorf("failed to extract text from document: %w", err)
			}
			break
		}
	}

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
		MimeType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		Size:     info.Size(),
		Metadata: map[string]string{
			"format": "docx",
		},
		CreatedAt: info.ModTime(),
		UpdatedAt: info.ModTime(),
	}, nil
}

// SupportedTypes returns the MIME types this parser supports.
func (p *Parser) SupportedTypes() []string {
	return []string{
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/msword",
	}
}

// DocumentXML represents the structure of word/document.xml
type DocumentXML struct {
	XMLName xml.Name `xml:"document"`
	Body    Body     `xml:"body"`
}

// Body represents the body element in document.xml
type Body struct {
	Paragraphs []Paragraph `xml:"p"`
}

// Paragraph represents a paragraph element
type Paragraph struct {
	Runs []Run `xml:"r"`
}

// Run represents a run element containing text
type Run struct {
	Text string `xml:"t"`
}

// extractTextFromXML extracts text from a DOCX XML file.
func extractTextFromXML(file *zip.File) (string, error) {
	fc, err := file.Open()
	if err != nil {
		return "", err
	}
	defer fc.Close()

	// Read the XML content
	data, err := io.ReadAll(fc)
	if err != nil {
		return "", err
	}

	// Parse XML
	var doc DocumentXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		// If XML parsing fails, try to extract text manually
		return extractTextManually(data), nil
	}

	// Extract text from paragraphs
	var texts []string
	for _, para := range doc.Body.Paragraphs {
		var paraText strings.Builder
		for _, run := range para.Runs {
			paraText.WriteString(run.Text)
		}
		if paraText.Len() > 0 {
			texts = append(texts, paraText.String())
		}
	}

	return strings.Join(texts, "\n"), nil
}

// extractTextManually extracts text from XML using simple string parsing.
func extractTextManually(data []byte) string {
	content := string(data)
	var texts []string

	// Find all <w:t>...</w:t> tags
	for {
		startIdx := strings.Index(content, "<w:t")
		if startIdx == -1 {
			break
		}

		// Find the closing > of the opening tag
		tagEnd := strings.Index(content[startIdx:], ">")
		if tagEnd == -1 {
			break
		}

		// Find the closing </w:t> tag
		closeTag := "</w:t>"
		closeIdx := strings.Index(content[startIdx+tagEnd+1:], closeTag)
		if closeIdx == -1 {
			break
		}

		// Extract text between tags
		textStart := startIdx + tagEnd + 1
		textEnd := textStart + closeIdx
		text := strings.TrimSpace(content[textStart:textEnd])

		if len(text) > 0 {
			texts = append(texts, text)
		}

		// Move past this tag
		content = content[textEnd+len(closeTag):]
	}

	return strings.Join(texts, " ")
}

// generateID generates a unique ID for a document based on its path.
func generateID(path string) string {
	return filepath.Base(path)
}
