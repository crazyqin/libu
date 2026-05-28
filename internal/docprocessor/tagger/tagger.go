package tagger

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/mrafter/libu/internal/docprocessor"
)

// KeywordTagger implements tag recommendation based on keyword extraction and analysis.
type KeywordTagger struct {
	tagCategories map[string][]string
}

// NewKeywordTagger creates a new KeywordTagger with default tag categories.
func NewKeywordTagger() *KeywordTagger {
	t := &KeywordTagger{
		tagCategories: make(map[string][]string),
	}

	// Initialize with common tag categories
	t.tagCategories = map[string][]string{
		"技术":     {"api", "sdk", "开发", "编程", "代码", "架构", "数据库", "服务器", "前端", "后端"},
		"业务":     {"产品", "运营", "市场", "销售", "客户", "用户", "需求", "功能", "服务"},
		"管理":     {"项目", "团队", "流程", "规范", "制度", "管理", "计划", "执行", "考核"},
		"文档":     {"报告", "方案", "设计", "说明", "手册", "指南", "规范", "标准", "模板"},
		"数据":     {"数据", "分析", "统计", "报表", "指标", "监控", "日志", "指标"},
		"安全":     {"安全", "权限", "认证", "加密", "防护", "风险", "合规", "审计"},
		"运维":     {"部署", "配置", "监控", "告警", "故障", "恢复", "备份", "升级"},
		"人工智能": {"机器学习", "深度学习", "神经网络", "模型", "训练", "预测", "分类", "聚类"},
	}

	return t
}

// RecommendTags suggests tags for document content.
func (t *KeywordTagger) RecommendTags(ctx context.Context, content string) (*docprocessor.TagRecommendation, error) {
	if len(content) == 0 {
		return &docprocessor.TagRecommendation{
			Tags:      []docprocessor.Tag{},
			CreatedAt: time.Now(),
		}, nil
	}

	// Extract keywords from content
	keywords := extractKeywords(content)

	// Find matching tags
	tagScores := make(map[string]float64)
	tagSources := make(map[string]string)

	// Match against tag categories
	for category, categoryKeywords := range t.tagCategories {
		for _, keyword := range keywords {
			for _, tagKeyword := range categoryKeywords {
				if strings.Contains(strings.ToLower(keyword), strings.ToLower(tagKeyword)) ||
					strings.Contains(strings.ToLower(tagKeyword), strings.ToLower(keyword)) {
					tagScores[category] += 1.0
					tagSources[category] = "keyword"
					break
				}
			}
		}
	}

	// Also extract direct keywords as tags
	for _, keyword := range keywords {
		if len(keyword) >= 2 && !isStopWord(keyword) {
			tagScores[keyword] += 0.5
			tagSources[keyword] = "keyword"
		}
	}

	// Calculate confidence scores
	maxScore := 0.0
	for _, score := range tagScores {
		if score > maxScore {
			maxScore = score
		}
	}

	// Create tag list
	var tags []docprocessor.Tag
	for name, score := range tagScores {
		confidence := score / maxScore
		if confidence > 0.1 { // Minimum threshold
			tags = append(tags, docprocessor.Tag{
				Name:       name,
				Confidence: math.Round(confidence*100) / 100,
				Source:     tagSources[name],
			})
		}
	}

	// Sort by confidence
	sort.Slice(tags, func(i, j int) bool {
		return tags[i].Confidence > tags[j].Confidence
	})

	// Limit to top 10 tags
	if len(tags) > 10 {
		tags = tags[:10]
	}

	return &docprocessor.TagRecommendation{
		Tags:      tags,
		CreatedAt: time.Now(),
	}, nil
}

// AddTagCategory adds a new tag category with keywords.
func (t *KeywordTagger) AddTagCategory(name string, keywords []string) {
	t.tagCategories[name] = keywords
}

// extractKeywords extracts important keywords from text.
func extractKeywords(text string) []string {
	// Tokenize
	words := tokenize(text)

	// Calculate word frequency
	freq := make(map[string]int)
	for _, word := range words {
		freq[word]++
	}

	// Calculate TF scores
	type wordScore struct {
		word  string
		score float64
	}

	var scores []wordScore
	totalWords := float64(len(words))

	for word, count := range freq {
		// TF score
		tf := float64(count) / totalWords

		// Word length bonus (longer words are often more meaningful)
		lengthBonus := math.Log(float64(len(word))) / 5

		score := tf + lengthBonus
		scores = append(scores, wordScore{word, score})
	}

	// Sort by score
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].score > scores[j].score
	})

	// Return top keywords
	keywords := make([]string, 0, min(20, len(scores)))
	for i := 0; i < min(20, len(scores)); i++ {
		keywords = append(keywords, scores[i].word)
	}

	return keywords
}

// tokenize splits text into meaningful tokens.
func tokenize(text string) []string {
	// Convert to lowercase
	text = strings.ToLower(text)

	// Split by whitespace and punctuation
	var tokens []string
	var current strings.Builder

	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' {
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
		"for": true, "yet": true,
		"so": true, "if": true, "then": true, "else": true, "when": true,
	}

	return stopWords[word]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
