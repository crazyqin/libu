package similarity

import (
	"context"
	"math"
	"strings"
	"unicode"

	"github.com/mrafter/libu/internal/docprocessor"
)

// CosineSimilarity implements text similarity calculation using cosine similarity.
type CosineSimilarity struct{}

// NewCosineSimilarity creates a new CosineSimilarity instance.
func NewCosineSimilarity() *CosineSimilarity {
	return &CosineSimilarity{}
}

// Calculate returns the cosine similarity between two texts (0.0 to 1.0).
func (c *CosineSimilarity) Calculate(text1, text2 string) float64 {
	if text1 == text2 {
		return 1.0
	}

	if len(text1) == 0 || len(text2) == 0 {
		return 0.0
	}

	// Tokenize and create word frequency vectors
	words1 := tokenize(text1)
	words2 := tokenize(text2)

	// Build vocabulary
	vocabulary := make(map[string]bool)
	for _, word := range words1 {
		vocabulary[word] = true
	}
	for _, word := range words2 {
		vocabulary[word] = true
	}

	// Create frequency vectors
	vec1 := make(map[string]float64)
	vec2 := make(map[string]float64)

	for _, word := range words1 {
		vec1[word]++
	}
	for _, word := range words2 {
		vec2[word]++
	}

	// Calculate cosine similarity
	dotProduct := 0.0
	magnitude1 := 0.0
	magnitude2 := 0.0

	for word := range vocabulary {
		v1 := vec1[word]
		v2 := vec2[word]
		dotProduct += v1 * v2
		magnitude1 += v1 * v1
		magnitude2 += v2 * v2
	}

	if magnitude1 == 0 || magnitude2 == 0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(magnitude1) * math.Sqrt(magnitude2))
}

// FindSimilar finds documents similar to the given content.
func (c *CosineSimilarity) FindSimilar(ctx context.Context, content string, documents []*docprocessor.Document, threshold float64) ([]*docprocessor.Document, error) {
	if len(content) == 0 || len(documents) == 0 {
		return []*docprocessor.Document{}, nil
	}

	var similar []*docprocessor.Document

	for _, doc := range documents {
		similarity := c.Calculate(content, doc.Content)
		if similarity >= threshold {
			similar = append(similar, doc)
		}
	}

	return similar, nil
}

// tokenize splits text into normalized tokens.
func tokenize(text string) []string {
	// Convert to lowercase
	text = strings.ToLower(text)

	// Split by whitespace and punctuation
	var tokens []string
	var current strings.Builder

	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			current.WriteRune(r)
		} else if current.Len() > 0 {
			token := current.String()
			if len(token) >= 2 && !isStopWord(token) {
				tokens = append(tokens, token)
			}
			current.Reset()
		}
	}

	if current.Len() > 0 {
		token := current.String()
		if len(token) >= 2 && !isStopWord(token) {
			tokens = append(tokens, token)
		}
	}

	return tokens
}

// isStopWord checks if a word is a stop word.
func isStopWord(word string) bool {
	stopWords := map[string]bool{
		"的": true, "了": true, "在": true, "是": true, "我": true,
		"有": true, "和": true, "就": true, "都": true, "而": true,
		"the": true, "a": true, "an": true, "is": true, "are": true,
		"was": true, "were": true, "be": true, "been": true, "being": true,
		"have": true, "has": true, "had": true, "do": true, "does": true,
		"did": true, "will": true, "would": true, "could": true, "should": true,
		"this": true, "that": true, "these": true, "those": true,
		"and": true, "but": true, "or": true, "nor": true, "not": true,
	}

	return stopWords[word]
}

// JaccardSimilarity implements Jaccard similarity for text comparison.
type JaccardSimilarity struct{}

// NewJaccardSimilarity creates a new JaccardSimilarity instance.
func NewJaccardSimilarity() *JaccardSimilarity {
	return &JaccardSimilarity{}
}

// Calculate returns the Jaccard similarity between two texts (0.0 to 1.0).
func (j *JaccardSimilarity) Calculate(text1, text2 string) float64 {
	if text1 == text2 {
		return 1.0
	}

	if len(text1) == 0 || len(text2) == 0 {
		return 0.0
	}

	// Create word sets
	set1 := make(map[string]bool)
	set2 := make(map[string]bool)

	for _, word := range tokenize(text1) {
		set1[word] = true
	}
	for _, word := range tokenize(text2) {
		set2[word] = true
	}

	// Calculate intersection
	intersection := 0
	for word := range set1 {
		if set2[word] {
			intersection++
		}
	}

	// Calculate union
	union := len(set1) + len(set2) - intersection

	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

// FindSimilar finds documents similar to the given content.
func (j *JaccardSimilarity) FindSimilar(ctx context.Context, content string, documents []*docprocessor.Document, threshold float64) ([]*docprocessor.Document, error) {
	if len(content) == 0 || len(documents) == 0 {
		return []*docprocessor.Document{}, nil
	}

	var similar []*docprocessor.Document

	for _, doc := range documents {
		similarity := j.Calculate(content, doc.Content)
		if similarity >= threshold {
			similar = append(similar, doc)
		}
	}

	return similar, nil
}
