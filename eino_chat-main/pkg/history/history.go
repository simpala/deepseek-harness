package history

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/afjoseph/RAKE.go"
	"github.com/cloudwego/eino/schema"
	"github.com/simpala/tkbin"
)

const (
	HistoryLib  = "history.bin"
	HistoryIdx  = "history.json"
	MaxKeywords = 8
	MaxResults  = 3
)

type Transaction struct {
	User      string    `json:"user"`
	Assistant string    `json:"assistant"`
	Timestamp time.Time `json:"timestamp"`
}

// ArchiveTransaction takes a user and assistant message pair and archives it.
func ArchiveTransaction(userMsg, assistantMsg *schema.Message) error {
	if userMsg == nil || assistantMsg == nil {
		return fmt.Errorf("invalid messages for archiving")
	}

	combinedText := userMsg.Content + " " + assistantMsg.Content
	candidates := rake.RunRake(combinedText)

	// Filter and sort candidates by score
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Value > candidates[j].Value
	})

	keywords := make([]string, 0, MaxKeywords)
	for i := 0; i < len(candidates) && len(keywords) < MaxKeywords; i++ {
		key := candidates[i].Key
		// The user asked for doubles and triplets primarily, RAKE naturally provides multi-word phrases.
		keywords = append(keywords, key)
	}

	tx := Transaction{
		User:      userMsg.Content,
		Assistant: assistantMsg.Content,
		Timestamp: time.Now(),
	}

	txData, err := json.Marshal(tx)
	if err != nil {
		return fmt.Errorf("failed to marshal transaction: %w", err)
	}

	// For archiving, we always use OpenPacker or NewPacker to ensure we append/create correctly.
	var p *tkbin.Packer
	if _, err := os.Stat(HistoryLib); os.IsNotExist(err) {
		p, err = tkbin.NewPacker()
	} else {
		p, err = tkbin.OpenPacker(HistoryLib, HistoryIdx)
	}

	if err != nil {
		return fmt.Errorf("failed to initialize packer: %w", err)
	}

	filename := fmt.Sprintf("tx_%d.json", tx.Timestamp.UnixNano())
	metadata := make(map[string]string)
	for i, kw := range keywords {
		metadata[fmt.Sprintf("kw_%d", i)] = kw
	}

	p.AddFile(filename, txData, metadata)
	return p.Save(HistoryLib, HistoryIdx)
}

// RetrieveRelevantHistory searches for relevant historical context based on a query.
func RetrieveRelevantHistory(query string) (string, error) {
	if _, err := os.Stat(HistoryLib); os.IsNotExist(err) {
		return "", nil // No history yet
	}

	lib, err := tkbin.Open(HistoryLib, HistoryIdx)
	if err != nil {
		return "", fmt.Errorf("failed to open history library: %w", err)
	}
	defer lib.Close()

	queryCandidates := rake.RunRake(query)
	// We want to extract keywords for matching.
	queryKeywords := make([]string, 0, len(queryCandidates))
	for _, c := range queryCandidates {
		queryKeywords = append(queryKeywords, strings.ToLower(c.Key))
	}

	if len(queryKeywords) == 0 {
		// Even if no RAKE keywords, the query itself might be a keyword.
		queryKeywords = append(queryKeywords, strings.ToLower(query))
	}

	type scoreResult struct {
		Filename string
		Score    int
	}
	var results []scoreResult

	for filename, entry := range lib.Index {
		score := 0
		// Check all keywords in metadata for matching.
		for _, kw := range entry.Metadata {
			kwLower := strings.ToLower(kw)
			for _, qk := range queryKeywords {
				// Exact match or contains for basic scoring.
				if strings.Contains(kwLower, qk) || strings.Contains(qk, kwLower) {
					score++
				}
			}
		}
		if score > 0 {
			results = append(results, scoreResult{filename, score})
		}
	}

	if len(results) == 0 {
		return "", nil
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].Filename > results[j].Filename // Take newer if same score? filename has timestamp.
		}
		return results[i].Score > results[j].Score
	})

	var contexts []string
	limit := MaxResults
	if len(results) < limit {
		limit = len(results)
	}

	for i := 0; i < limit; i++ {
		content, err := lib.GetContent(results[i].Filename)
		if err != nil {
			continue
		}
		var tx Transaction
		if err := json.Unmarshal([]byte(content), &tx); err != nil {
			continue
		}
		contexts = append(contexts, fmt.Sprintf("User: %s\nAssistant: %s", tx.User, tx.Assistant))
	}

	if len(contexts) == 0 {
		return "", nil
	}

	return fmt.Sprintf("---start_historical_context---\n%s\n---end_historical_context---", strings.Join(contexts, "\n\n")), nil
}
