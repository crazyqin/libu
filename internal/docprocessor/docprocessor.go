// Package docprocessor provides intelligent document processing capabilities
// including classification, summarization, version comparison, and tag recommendation.
package docprocessor

import (
	"context"
	"time"
)

// Document represents a parsed document with its metadata and content.
type Document struct {
	ID        string            `json:"id"`
	Title     string            `json:"title"`
	Content   string            `json:"content"`
	Path      string            `json:"path"`
	MimeType  string            `json:"mime_type"`
	Size      int64             `json:"size"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// Classification represents the classification result of a document.
type Classification struct {
	Category    string             `json:"category"`
	Confidence  float64            `json:"confidence"`
	Categories  []CategoryScore    `json:"categories,omitempty"`
}

// CategoryScore represents a category with its confidence score.
type CategoryScore struct {
	Category   string  `json:"category"`
	Confidence float64 `json:"confidence"`
}

// Summary represents a document summary.
type Summary struct {
	DocumentID string    `json:"document_id"`
	Summary    string    `json:"summary"`
	Keywords   []string  `json:"keywords,omitempty"`
	Length     int       `json:"length"`
	CreatedAt  time.Time `json:"created_at"`
}

// DiffResult represents the comparison between two document versions.
type DiffResult struct {
	OldDocID    string      `json:"old_doc_id"`
	NewDocID    string      `json:"new_doc_id"`
	Additions   []DiffChunk `json:"additions"`
	Deletions   []DiffChunk `json:"deletions"`
	Modifications []DiffChunk `json:"modifications"`
	Similarity  float64     `json:"similarity"`
	Summary     string      `json:"summary"`
}

// DiffChunk represents a changed section in a document.
type DiffChunk struct {
	Content   string `json:"content"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
	Context   string `json:"context,omitempty"`
}

// TagRecommendation represents recommended tags for a document.
type TagRecommendation struct {
	DocumentID string        `json:"document_id"`
	Tags       []Tag         `json:"tags"`
	CreatedAt  time.Time     `json:"created_at"`
}

// Tag represents a recommended tag with confidence.
type Tag struct {
	Name       string  `json:"name"`
	Confidence float64 `json:"confidence"`
	Source     string  `json:"source"` // "keyword", "semantic", "category"
}

// BatchRequest represents a batch processing request.
type BatchRequest struct {
	DocumentIDs []string `json:"document_ids"`
	Operations  []string `json:"operations"` // "classify", "summarize", "tag"
}

// BatchResult represents the result of a batch processing operation.
type BatchResult struct {
	Total      int                `json:"total"`
	Processed  int                `json:"processed"`
	Failed     int                `json:"failed"`
	Results    []DocumentResult   `json:"results"`
	Errors     []BatchError       `json:"errors,omitempty"`
}

// DocumentResult represents the processing result for a single document.
type DocumentResult struct {
	DocumentID     string          `json:"document_id"`
	Classification *Classification `json:"classification,omitempty"`
	Summary        *Summary        `json:"summary,omitempty"`
	Tags           *TagRecommendation `json:"tags,omitempty"`
}

// BatchError represents an error that occurred during batch processing.
type BatchError struct {
	DocumentID string `json:"document_id"`
	Operation  string `json:"operation"`
	Error      string `json:"error"`
}

// Processor is the main interface for document processing operations.
type Processor interface {
	// Classify categorizes a document based on its content.
	Classify(ctx context.Context, doc *Document) (*Classification, error)

	// Summarize generates a summary of the document.
	Summarize(ctx context.Context, doc *Document) (*Summary, error)

	// Compare compares two document versions and returns the differences.
	Compare(ctx context.Context, oldDoc, newDoc *Document) (*DiffResult, error)

	// RecommendTags suggests tags for a document.
	RecommendTags(ctx context.Context, doc *Document) (*TagRecommendation, error)

	// ProcessBatch processes multiple documents with specified operations.
	ProcessBatch(ctx context.Context, req *BatchRequest) (*BatchResult, error)
}

// Parser is the interface for document parsing.
type Parser interface {
	// Parse extracts content from a document file.
	Parse(ctx context.Context, path string) (*Document, error)

	// SupportedTypes returns the MIME types this parser supports.
	SupportedTypes() []string
}

// Classifier is the interface for document classification.
type Classifier interface {
	// Classify categorizes document content.
	Classify(ctx context.Context, content string) (*Classification, error)

	// AddCategory adds a new category to the classifier.
	AddCategory(name string, keywords []string) error
}

// Summarizer is the interface for document summarization.
type Summarizer interface {
	// Summarize generates a summary of the content.
	Summarize(ctx context.Context, content string, maxLength int) (*Summary, error)
}

// Differ is the interface for document comparison.
type Differ interface {
	// Compare compares two documents and returns differences.
	Compare(ctx context.Context, oldContent, newContent string) (*DiffResult, error)
}

// Tagger is the interface for tag recommendation.
type Tagger interface {
	// RecommendTags suggests tags for content.
	RecommendTags(ctx context.Context, content string) (*TagRecommendation, error)
}

// SimilarityCalculator is the interface for text similarity calculation.
type SimilarityCalculator interface {
	// Calculate returns the similarity score between two texts (0.0 to 1.0).
	Calculate(text1, text2 string) float64

	// FindSimilar finds documents similar to the given content.
	FindSimilar(ctx context.Context, content string, documents []*Document, threshold float64) ([]*Document, error)
}
