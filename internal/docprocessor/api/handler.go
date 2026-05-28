package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/mrafter/libu/internal/docprocessor"
	"github.com/mrafter/libu/internal/docprocessor/classifier"
	"github.com/mrafter/libu/internal/docprocessor/differ"
	"github.com/mrafter/libu/internal/docprocessor/parser/docx"
	"github.com/mrafter/libu/internal/docprocessor/parser/pdf"
	"github.com/mrafter/libu/internal/docprocessor/parser/txt"
	"github.com/mrafter/libu/internal/docprocessor/summarizer"
	"github.com/mrafter/libu/internal/docprocessor/tagger"
)

// Handler handles HTTP requests for document processing operations.
type Handler struct {
	processor *docprocessor.DefaultProcessor
}

// NewHandler creates a new API Handler with all parsers registered.
func NewHandler() *Handler {
	// Create processor components
	classifier := classifier.NewKeywordClassifier()
	summarizer := summarizer.NewExtractiveSummarizer()
	differ := differ.NewLineDiff()
	tagger := tagger.NewKeywordTagger()

	// Create processor
	processor := docprocessor.NewProcessor(classifier, summarizer, differ, tagger)

	// Register parsers
	processor.RegisterParser(txt.NewParser())
	processor.RegisterParser(pdf.NewParser())
	processor.RegisterParser(docx.NewParser())

	return &Handler{
		processor: processor,
	}
}

// RegisterRoutes registers the API routes with the given mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/documents/classify", h.handleClassify)
	mux.HandleFunc("/api/v1/documents/summarize", h.handleSummarize)
	mux.HandleFunc("/api/v1/documents/compare", h.handleCompare)
	mux.HandleFunc("/api/v1/documents/tags", h.handleTags)
	mux.HandleFunc("/api/v1/documents/batch", h.handleBatch)
	mux.HandleFunc("/api/v1/documents/process", h.handleProcess)
}

// handleClassify handles document classification requests.
func (h *Handler) handleClassify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get document content
	doc, err := h.getDocument(req.Path, req.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Classify document
	result, err := h.processor.Classify(r.Context(), doc)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return result
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleSummarize handles document summarization requests.
func (h *Handler) handleSummarize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Path      string `json:"path"`
		Content   string `json:"content"`
		MaxLength int    `json:"max_length"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get document content
	doc, err := h.getDocument(req.Path, req.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Summarize document
	result, err := h.processor.Summarize(r.Context(), doc)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return result
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleCompare handles document comparison requests.
func (h *Handler) handleCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		OldPath    string `json:"old_path"`
		NewPath    string `json:"new_path"`
		OldContent string `json:"old_content"`
		NewContent string `json:"new_content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get old document
	oldDoc, err := h.getDocument(req.OldPath, req.OldContent)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get old document: %v", err), http.StatusBadRequest)
		return
	}

	// Get new document
	newDoc, err := h.getDocument(req.NewPath, req.NewContent)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get new document: %v", err), http.StatusBadRequest)
		return
	}

	// Compare documents
	result, err := h.processor.Compare(r.Context(), oldDoc, newDoc)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return result
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleTags handles tag recommendation requests.
func (h *Handler) handleTags(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get document content
	doc, err := h.getDocument(req.Path, req.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Get tag recommendations
	result, err := h.processor.RecommendTags(r.Context(), doc)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return result
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleBatch handles batch processing requests.
func (h *Handler) handleBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req docprocessor.BatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Process batch
	result, err := h.processor.ProcessBatch(r.Context(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return result
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleProcess handles full document processing requests (all operations).
func (h *Handler) handleProcess(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get document content
	doc, err := h.getDocument(req.Path, req.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Process document with all operations
	result := make(map[string]interface{})

	// Classify
	classification, err := h.processor.Classify(r.Context(), doc)
	if err == nil {
		result["classification"] = classification
	}

	// Summarize
	summary, err := h.processor.Summarize(r.Context(), doc)
	if err == nil {
		result["summary"] = summary
	}

	// Tags
	tags, err := h.processor.RecommendTags(r.Context(), doc)
	if err == nil {
		result["tags"] = tags
	}

	// Return result
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// getDocument gets a document from path or content.
func (h *Handler) getDocument(path, content string) (*docprocessor.Document, error) {
	if content != "" {
		// Use provided content
		return &docprocessor.Document{
			ID:       "inline",
			Title:    "Inline Document",
			Content:  content,
			MimeType: "text/plain",
		}, nil
	}

	if path == "" {
		return nil, fmt.Errorf("either path or content must be provided")
	}

	// Determine MIME type from extension
	ext := strings.ToLower(filepath.Ext(path))
	mimeType := getMimeType(ext)

	// Parse document
	parser := h.getParser(mimeType)
	if parser == nil {
		return nil, fmt.Errorf("unsupported file type: %s", ext)
	}

	return parser.Parse(nil, path)
}

// getParser returns the appropriate parser for the given MIME type.
func (h *Handler) getParser(mimeType string) docprocessor.Parser {
	// This is a simplified version - in production, use the processor's parser registry
	switch mimeType {
	case "text/plain":
		return txt.NewParser()
	case "application/pdf":
		return pdf.NewParser()
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return docx.NewParser()
	default:
		return nil
	}
}

// getMimeType returns the MIME type for a file extension.
func getMimeType(ext string) string {
	mimeTypes := map[string]string{
		".txt":  "text/plain",
		".md":   "text/markdown",
		".csv":  "text/csv",
		".pdf":  "application/pdf",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".doc":  "application/msword",
	}

	if mimeType, ok := mimeTypes[ext]; ok {
		return mimeType
	}

	return "application/octet-stream"
}
