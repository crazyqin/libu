package classifier

import (
	"context"
	"math"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/mrafter/libu/internal/docprocessor"
)

// KeywordClassifier implements document classification based on keyword matching.
type KeywordClassifier struct {
	categories map[string][]string
	mu         sync.RWMutex
}

// NewKeywordClassifier creates a new KeywordClassifier with default categories.
func NewKeywordClassifier() *KeywordClassifier {
	c := &KeywordClassifier{
		categories: make(map[string][]string),
	}

	// Add default categories
	defaultCategories := map[string][]string{
		"技术文档": {"api", "接口", "函数", "代码", "开发", "编程", "数据库", "服务器", "架构", "算法"},
		"商业文档": {"合同", "协议", "商业", "财务", "报表", "预算", "利润", "收入", "成本", "投资"},
		"学术论文": {"研究", "分析", "实验", "数据", "方法", "结论", "摘要", "参考文献", "论文", "学术"},
		"法律文件": {"法律", "条款", "规定", "权利", "义务", "责任", "诉讼", "仲裁", "法规", "合规"},
		"新闻报道": {"报道", "新闻", "记者", "消息", "事件", "发生", "发布", "宣布", "声明", "采访"},
		"产品说明": {"产品", "功能", "特性", "使用", "说明", "安装", "配置", "操作", "指南", "手册"},
		"会议纪要": {"会议", "讨论", "决议", "参会", "议题", "总结", "行动项", "负责人", "截止日期"},
		"邮件通信": {"您好", "此致", "敬礼", "附件", "抄送", "主题", "收件人", "发件人", "回复"},
	}

	for name, keywords := range defaultCategories {
		c.categories[name] = keywords
	}

	return c
}

// Classify categorizes document content based on keyword matching.
func (c *KeywordClassifier) Classify(ctx context.Context, content string) (*docprocessor.Classification, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(content) == 0 {
		return &docprocessor.Classification{
			Category:   "未知",
			Confidence: 0,
		}, nil
	}

	// Normalize content
	normalizedContent := normalizeText(content)
	words := strings.Fields(normalizedContent)

	scores := make(map[string]float64)
	totalWords := float64(len(words))

	for category, keywords := range c.categories {
		matchCount := 0
		for _, keyword := range keywords {
			keyword = strings.ToLower(keyword)
			for _, word := range words {
				if strings.Contains(word, keyword) || strings.Contains(keyword, word) {
					matchCount++
					break
				}
			}
		}

		if matchCount > 0 {
			// Calculate score based on keyword matches and document length
			score := float64(matchCount) / float64(len(keywords))
			// Normalize by document length (longer documents may have more matches)
			lengthFactor := math.Log(totalWords+1) / 10
			if lengthFactor > 1 {
				lengthFactor = 1
			}
			scores[category] = score * lengthFactor
		}
	}

	if len(scores) == 0 {
		return &docprocessor.Classification{
			Category:   "其他",
			Confidence: 0.5,
		}, nil
	}

	// Sort categories by score
	type categoryScore struct {
		name  string
		score float64
	}
	var sorted []categoryScore
	for name, score := range scores {
		sorted = append(sorted, categoryScore{name, score})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].score > sorted[j].score
	})

	// Normalize scores to get confidence
	maxScore := sorted[0].score
	categories := make([]docprocessor.CategoryScore, 0, len(sorted))
	for _, cs := range sorted {
		confidence := cs.score / maxScore
		categories = append(categories, docprocessor.CategoryScore{
			Category:   cs.name,
			Confidence: math.Round(confidence*100) / 100,
		})
	}

	return &docprocessor.Classification{
		Category:   sorted[0].name,
		Confidence: math.Round((sorted[0].score/maxScore)*100) / 100,
		Categories: categories,
	}, nil
}

// AddCategory adds a new category with its keywords.
func (c *KeywordClassifier) AddCategory(name string, keywords []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.categories[name] = keywords
	return nil
}

// normalizeText normalizes text for comparison.
func normalizeText(text string) string {
	// Convert to lowercase
	text = strings.ToLower(text)

	// Remove punctuation and special characters
	var result strings.Builder
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsSpace(r) || unicode.IsNumber(r) {
			result.WriteRune(r)
		} else {
			result.WriteRune(' ')
		}
	}

	return result.String()
}
