package differ

import (
	"context"
	"fmt"
	"strings"

	"github.com/mrafter/libu/internal/docprocessor"
	"github.com/mrafter/libu/internal/docprocessor/similarity"
)

// LineDiff implements document comparison using line-based diff algorithm.
type LineDiff struct {
	similarityCalc *similarity.CosineSimilarity
}

// NewLineDiff creates a new LineDiff instance.
func NewLineDiff() *LineDiff {
	return &LineDiff{
		similarityCalc: similarity.NewCosineSimilarity(),
	}
}

// Compare compares two documents and returns the differences.
func (d *LineDiff) Compare(ctx context.Context, oldContent, newContent string) (*docprocessor.DiffResult, error) {
	if oldContent == newContent {
		return &docprocessor.DiffResult{
			Additions:     []docprocessor.DiffChunk{},
			Deletions:     []docprocessor.DiffChunk{},
			Modifications: []docprocessor.DiffChunk{},
			Similarity:    1.0,
			Summary:       "文档内容完全相同",
		}, nil
	}

	oldLines := strings.Split(oldContent, "\n")
	newLines := strings.Split(newContent, "\n")

	// Calculate LCS (Longest Common Subsequence) for line matching
	lcs := calculateLCS(oldLines, newLines)

	// Find differences
	additions, deletions, modifications := findDifferences(oldLines, newLines, lcs)

	// Calculate similarity
	similarityScore := d.similarityCalc.Calculate(oldContent, newContent)

	// Generate diff summary
	summary := generateDiffSummary(additions, deletions, modifications, similarityScore)

	return &docprocessor.DiffResult{
		Additions:     additions,
		Deletions:     deletions,
		Modifications: modifications,
		Similarity:    similarityScore,
		Summary:       summary,
	}, nil
}

// LCSNode represents a node in the LCS calculation.
type LCSNode struct {
	length int
	prev   *LCSNode
	i, j   int
}

// calculateLCS calculates the Longest Common Subsequence of two line slices.
func calculateLCS(oldLines, newLines []string) []LCSNode {
	m := len(oldLines)
	n := len(newLines)

	// Create DP table
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	// Fill DP table
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if strings.TrimSpace(oldLines[i-1]) == strings.TrimSpace(newLines[j-1]) {
				dp[i][j] = dp[i-1][j-1] + 1
			} else {
				dp[i][j] = max(dp[i-1][j], dp[i][j-1])
			}
		}
	}

	// Backtrack to find the LCS
	var lcs []LCSNode
	i, j := m, n
	for i > 0 && j > 0 {
		if strings.TrimSpace(oldLines[i-1]) == strings.TrimSpace(newLines[j-1]) {
			lcs = append([]LCSNode{{i: i - 1, j: j - 1}}, lcs...)
			i--
			j--
		} else if dp[i-1][j] > dp[i][j-1] {
			i--
		} else {
			j--
		}
	}

	return lcs
}

// findDifferences finds additions, deletions, and modifications between two documents.
func findDifferences(oldLines, newLines []string, lcs []LCSNode) (
	additions []docprocessor.DiffChunk,
	deletions []docprocessor.DiffChunk,
	modifications []docprocessor.DiffChunk,
) {
	oldIdx := 0
	newIdx := 0
	lcsIdx := 0

	for lcsIdx < len(lcs) {
		lcsNode := lcs[lcsIdx]

		// Process deletions (lines in old not in LCS)
		for oldIdx < lcsNode.i {
			deletions = append(deletions, docprocessor.DiffChunk{
				Content:   oldLines[oldIdx],
				StartLine: oldIdx + 1,
				EndLine:   oldIdx + 1,
				Context:   getContext(oldLines, oldIdx),
			})
			oldIdx++
		}

		// Process additions (lines in new not in LCS)
		for newIdx < lcsNode.j {
			additions = append(additions, docprocessor.DiffChunk{
				Content:   newLines[newIdx],
				StartLine: newIdx + 1,
				EndLine:   newIdx + 1,
				Context:   getContext(newLines, newIdx),
			})
			newIdx++
		}

		// Check for modifications (similar but not identical lines)
		if oldIdx < len(oldLines) && newIdx < len(newLines) {
			oldLine := strings.TrimSpace(oldLines[oldIdx])
			newLine := strings.TrimSpace(newLines[newIdx])

			if oldLine != newLine {
				// Calculate line similarity
				sim := calculateLineSimilarity(oldLine, newLine)
				if sim > 0.3 && sim < 0.95 {
					modifications = append(modifications, docprocessor.DiffChunk{
						Content:   fmt.Sprintf("- %s\n+ %s", oldLines[oldIdx], newLines[newIdx]),
						StartLine: oldIdx + 1,
						EndLine:   newIdx + 1,
						Context:   getContext(oldLines, oldIdx),
					})
				}
			}
		}

		oldIdx++
		newIdx++
		lcsIdx++
	}

	// Process remaining lines
	for oldIdx < len(oldLines) {
		deletions = append(deletions, docprocessor.DiffChunk{
			Content:   oldLines[oldIdx],
			StartLine: oldIdx + 1,
			EndLine:   oldIdx + 1,
			Context:   getContext(oldLines, oldIdx),
		})
		oldIdx++
	}

	for newIdx < len(newLines) {
		additions = append(additions, docprocessor.DiffChunk{
			Content:   newLines[newIdx],
			StartLine: newIdx + 1,
			EndLine:   newIdx + 1,
			Context:   getContext(newLines, newIdx),
		})
		newIdx++
	}

	return additions, deletions, modifications
}

// getContext gets surrounding lines for context.
func getContext(lines []string, index int) string {
	start := max(0, index-2)
	end := min(len(lines), index+3)

	var context strings.Builder
	for i := start; i < end; i++ {
		if i == index {
			context.WriteString(">>> ")
		}
		context.WriteString(lines[i])
		if i < end-1 {
			context.WriteString("\n")
		}
	}

	return context.String()
}

// calculateLineSimilarity calculates similarity between two lines.
func calculateLineSimilarity(line1, line2 string) float64 {
	if line1 == line2 {
		return 1.0
	}

	// Simple character-based similarity
	words1 := strings.Fields(line1)
	words2 := strings.Fields(line2)

	if len(words1) == 0 || len(words2) == 0 {
		return 0.0
	}

	// Count common words
	common := 0
	for _, w1 := range words1 {
		for _, w2 := range words2 {
			if w1 == w2 {
				common++
				break
			}
		}
	}

	// Jaccard similarity
	union := len(words1) + len(words2) - common
	if union == 0 {
		return 0.0
	}

	return float64(common) / float64(union)
}

// generateDiffSummary generates a human-readable summary of the differences.
func generateDiffSummary(additions, deletions, modifications []docprocessor.DiffChunk, similarity float64) string {
	var parts []string

	if len(additions) > 0 {
		parts = append(parts, fmt.Sprintf("新增 %d 行", len(additions)))
	}
	if len(deletions) > 0 {
		parts = append(parts, fmt.Sprintf("删除 %d 行", len(deletions)))
	}
	if len(modifications) > 0 {
		parts = append(parts, fmt.Sprintf("修改 %d 处", len(modifications)))
	}

	if len(parts) == 0 {
		return "文档内容完全相同"
	}

	summary := fmt.Sprintf("文档变更：%s。相似度：%.1f%%",
		strings.Join(parts, "，"),
		similarity*100)

	return summary
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
