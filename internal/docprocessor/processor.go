package docprocessor

import (
	"context"
	"fmt"
	"sync"
)

// DefaultProcessor implements the Processor interface with all document processing capabilities.
type DefaultProcessor struct {
	classifier Classifier
	summarizer Summarizer
	differ     Differ
	tagger     Tagger
	parsers    map[string]Parser
	mu         sync.RWMutex
}

// NewProcessor creates a new DefaultProcessor with the provided components.
func NewProcessor(classifier Classifier, summarizer Summarizer, differ Differ, tagger Tagger) *DefaultProcessor {
	return &DefaultProcessor{
		classifier: classifier,
		summarizer: summarizer,
		differ:     differ,
		tagger:     tagger,
		parsers:    make(map[string]Parser),
	}
}

// RegisterParser registers a document parser for specific MIME types.
func (p *DefaultProcessor) RegisterParser(parser Parser) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, mimeType := range parser.SupportedTypes() {
		p.parsers[mimeType] = parser
	}
}

// Classify categorizes a document based on its content.
func (p *DefaultProcessor) Classify(ctx context.Context, doc *Document) (*Classification, error) {
	if doc == nil {
		return nil, fmt.Errorf("document cannot be nil")
	}

	if p.classifier == nil {
		return nil, fmt.Errorf("classifier not configured")
	}

	return p.classifier.Classify(ctx, doc.Content)
}

// Summarize generates a summary of the document.
func (p *DefaultProcessor) Summarize(ctx context.Context, doc *Document) (*Summary, error) {
	if doc == nil {
		return nil, fmt.Errorf("document cannot be nil")
	}

	if p.summarizer == nil {
		return nil, fmt.Errorf("summarizer not configured")
	}

	summary, err := p.summarizer.Summarize(ctx, doc.Content, 500)
	if err != nil {
		return nil, fmt.Errorf("failed to summarize: %w", err)
	}

	summary.DocumentID = doc.ID
	return summary, nil
}

// Compare compares two document versions and returns the differences.
func (p *DefaultProcessor) Compare(ctx context.Context, oldDoc, newDoc *Document) (*DiffResult, error) {
	if oldDoc == nil || newDoc == nil {
		return nil, fmt.Errorf("both documents must be provided")
	}

	if p.differ == nil {
		return nil, fmt.Errorf("differ not configured")
	}

	result, err := p.differ.Compare(ctx, oldDoc.Content, newDoc.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to compare: %w", err)
	}

	result.OldDocID = oldDoc.ID
	result.NewDocID = newDoc.ID
	return result, nil
}

// RecommendTags suggests tags for a document.
func (p *DefaultProcessor) RecommendTags(ctx context.Context, doc *Document) (*TagRecommendation, error) {
	if doc == nil {
		return nil, fmt.Errorf("document cannot be nil")
	}

	if p.tagger == nil {
		return nil, fmt.Errorf("tagger not configured")
	}

	recommendation, err := p.tagger.RecommendTags(ctx, doc.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to recommend tags: %w", err)
	}

	recommendation.DocumentID = doc.ID
	return recommendation, nil
}

// ProcessBatch processes multiple documents with specified operations.
func (p *DefaultProcessor) ProcessBatch(ctx context.Context, req *BatchRequest) (*BatchResult, error) {
	if req == nil {
		return nil, fmt.Errorf("batch request cannot be nil")
	}

	result := &BatchResult{
		Total:   len(req.DocumentIDs),
		Results: make([]DocumentResult, 0, len(req.DocumentIDs)),
		Errors:  make([]BatchError, 0),
	}

	// Process documents concurrently with a semaphore for rate limiting
	sem := make(chan struct{}, 10) // Limit to 10 concurrent operations
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, docID := range req.DocumentIDs {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			sem <- struct{}{} // Acquire semaphore
			defer func() { <-sem }() // Release semaphore

			docResult := DocumentResult{DocumentID: id}

			// Note: In a real implementation, you would fetch the document from storage
			// For now, we'll process with placeholder operations
			for _, op := range req.Operations {
				switch op {
				case "classify":
					// Would fetch document and classify
				case "summarize":
					// Would fetch document and summarize
				case "tag":
					// Would fetch document and recommend tags
				}
			}

			mu.Lock()
			result.Results = append(result.Results, docResult)
			result.Processed++
			mu.Unlock()
		}(docID)
	}

	wg.Wait()
	return result, nil
}
