package summarizer

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/mrafter/libu/internal/docprocessor"
)

// ExtractiveSummarizer implements document summarization using extractive methods.
type ExtractiveSummarizer struct {
	stopWords map[string]bool
}

// NewExtractiveSummarizer creates a new ExtractiveSummarizer with default stop words.
func NewExtractiveSummarizer() *ExtractiveSummarizer {
	stopWords := map[string]bool{
		"的": true, "了": true, "在": true, "是": true, "我": true,
		"有": true, "和": true, "就": true, "都": true, "而": true,
		"及": true, "与": true, "或": true, "这": true, "那": true,
		"被": true, "比": true, "等": true, "会": true, "能": true,
		"the": true, "a": true, "an": true, "is": true, "are": true,
		"was": true, "were": true, "be": true, "been": true, "being": true,
		"have": true, "has": true, "had": true, "do": true, "does": true,
		"did": true, "will": true, "would": true, "could": true, "should": true,
		"may": true, "might": true, "shall": true, "can": true, "to": true,
		"of": true, "in": true, "for": true, "on": true, "with": true,
		"at": true, "by": true, "from": true, "as": true, "into": true,
		"about": true, "between": true, "through": true, "during": true,
	}

	return &ExtractiveSummarizer{
		stopWords: stopWords,
	}
}

// Summarize generates a summary of the content using extractive summarization.
func (s *ExtractiveSummarizer) Summarize(ctx context.Context, content string, maxLength int) (*docprocessor.Summary, error) {
	if len(content) == 0 {
		return &docprocessor.Summary{
			Summary:   "",
			Keywords:  []string{},
			Length:    0,
			CreatedAt: time.Now(),
		}, nil
	}

	// Split content into sentences
	sentences := splitSentences(content)
	if len(sentences) == 0 {
		return &docprocessor.Summary{
			Summary:   content[:min(len(content), maxLength)],
			Keywords:  extractKeywords(content, s.stopWords),
			Length:    len(content),
			CreatedAt: time.Now(),
		}, nil
	}

	// Calculate sentence scores
	sentenceScores := s.scoreSentences(sentences, content)

	// Select top sentences for summary
	type sentenceScore struct {
		sentence string
		score    float64
		index    int
	}

	scored := make([]sentenceScore, len(sentences))
	for i, sent := range sentences {
		scored[i] = sentenceScore{
			sentence: sent,
			score:    sentenceScores[i],
			index:    i,
		}
	}

	// Sort by score
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	// Select sentences until maxLength is reached
	var summaryParts []string
	currentLength := 0
	selectedIndices := make(map[int]bool)

	for _, ss := range scored {
		if currentLength+len(ss.sentence) > maxLength && len(summaryParts) > 0 {
			break
		}
		summaryParts = append(summaryParts, ss.sentence)
		selectedIndices[ss.index] = true
		currentLength += len(ss.sentence)

		// Limit to 5 sentences for readability
		if len(summaryParts) >= 5 {
			break
		}
	}

	// Sort selected sentences by original order
	sort.Slice(summaryParts, func(i, j int) bool {
		// Find original indices
		idxI, idxJ := -1, -1
		for idx, sent := range sentences {
			if sent == summaryParts[i] {
				idxI = idx
			}
			if sent == summaryParts[j] {
				idxJ = idx
			}
		}
		return idxI < idxJ
	})

	summary := strings.Join(summaryParts, "。")
	if len(summary) > 0 && !strings.HasSuffix(summary, "。") {
		summary += "。"
	}

	return &docprocessor.Summary{
		Summary:   summary,
		Keywords:  extractKeywords(content, s.stopWords),
		Length:    len(content),
		CreatedAt: time.Now(),
	}, nil
}

// scoreSentences scores each sentence based on multiple factors.
func (s *ExtractiveSummarizer) scoreSentences(sentences []string, fullContent string) []float64 {
	scores := make([]float64, len(sentences))

	// Calculate word frequencies in full content
	wordFreq := calculateWordFrequency(fullContent, s.stopWords)

	// Calculate position weights (first and last sentences are often important)
	positionWeights := make([]float64, len(sentences))
	for i := range sentences {
		if i == 0 {
			positionWeights[i] = 1.0
		} else if i == len(sentences)-1 {
			positionWeights[i] = 0.8
		} else {
			positionWeights[i] = 0.5 + 0.5*(1-float64(i)/float64(len(sentences)))
		}
	}

	for i, sent := range sentences {
		// Word frequency score
		words := tokenize(sent, s.stopWords)
		freqScore := 0.0
		for _, word := range words {
			freqScore += wordFreq[word]
		}
		if len(words) > 0 {
			freqScore /= float64(len(words))
		}

		// Length score (prefer medium-length sentences)
		lengthScore := 1.0 - math.Abs(float64(len(sent))-100)/100
		if lengthScore < 0 {
			lengthScore = 0
		}

		// Combine scores
		scores[i] = (freqScore * 0.5) + (positionWeights[i] * 0.3) + (lengthScore * 0.2)
	}

	return scores
}

// splitSentences splits text into sentences.
func splitSentences(text string) []string {
	// Split by common sentence delimiters
	delimiters := []string{"。", "！", "？", ".", "!", "?"}
	var sentences []string
	current := text

	for _, delim := range delimiters {
		parts := strings.Split(current, delim)
		if len(parts) > 1 {
			for _, part := range parts[:len(parts)-1] {
				trimmed := strings.TrimSpace(part)
				if len(trimmed) > 10 { // Filter out very short fragments
					sentences = append(sentences, trimmed+delim)
				}
			}
			current = parts[len(parts)-1]
		}
	}

	// Add remaining content if it's substantial
	remaining := strings.TrimSpace(current)
	if len(remaining) > 20 {
		sentences = append(sentences, remaining)
	}

	return sentences
}

// calculateWordFrequency calculates word frequencies in the text.
func calculateWordFrequency(text string, stopWords map[string]bool) map[string]float64 {
	words := tokenize(text, stopWords)
	freq := make(map[string]float64)

	for _, word := range words {
		freq[word]++
	}

	// Normalize frequencies
	maxFreq := 0.0
	for _, f := range freq {
		if f > maxFreq {
			maxFreq = f
		}
	}

	if maxFreq > 0 {
		for word := range freq {
			freq[word] /= maxFreq
		}
	}

	return freq
}

// tokenize splits text into words, removing stop words.
func tokenize(text string, stopWords map[string]bool) []string {
	// Convert to lowercase and split by whitespace/punctuation
	var words []string
	var current strings.Builder

	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			current.WriteRune(r)
		} else if current.Len() > 0 {
			word := current.String()
			if !stopWords[word] && len(word) > 1 {
				words = append(words, word)
			}
			current.Reset()
		}
	}

	if current.Len() > 0 {
		word := current.String()
		if !stopWords[word] && len(word) > 1 {
			words = append(words, word)
		}
	}

	return words
}

// extractKeywords extracts key words from the text.
func extractKeywords(text string, stopWords map[string]bool) []string {
	wordFreq := calculateWordFrequency(text, stopWords)

	type wordScore struct {
		word  string
		score float64
	}

	var scores []wordScore
	for word, freq := range wordFreq {
		scores = append(scores, wordScore{word, freq})
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].score > scores[j].score
	})

	// Return top 10 keywords
	keywords := make([]string, 0, min(10, len(scores)))
	for i := 0; i < min(10, len(scores)); i++ {
		keywords = append(keywords, scores[i].word)
	}

	return keywords
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
