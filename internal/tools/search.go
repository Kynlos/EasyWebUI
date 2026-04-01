package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// WebSearchTool defines the interface for web search providers
type WebSearchTool interface {
	Search(ctx context.Context, query string) (string, error)
}

// DuckDuckGoSearch implements a basic web search using DuckDuckGo HTML (no API key required)
// Note: This is a very basic scraper for demonstration. In production, use a real API like SearXNG or Tavily.
type DuckDuckGoSearch struct{}

func NewDuckDuckGoSearch() *DuckDuckGoSearch {
	return &DuckDuckGoSearch{}
}

func (s *DuckDuckGoSearch) Search(ctx context.Context, query string) (string, error) {
	searchURL := fmt.Sprintf("https://html.duckduckgo.com/html/?q=%s", url.QueryEscape(query))

	req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return "", err
	}

	// DDG requires a user agent
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("search failed with status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// Very naive extraction of snippet text from HTML
	// A real implementation would use an HTML parser like goquery
	html := string(body)
	var results []string

	// Simple string matching to find result snippets
	parts := strings.Split(html, "class=\"result__snippet")
	for i := 1; i < len(parts) && i <= 3; i++ { // Get top 3 results
		part := parts[i]
		start := strings.Index(part, ">")
		end := strings.Index(part, "</a>")
		if start != -1 && end != -1 && start < end {
			snippet := part[start+1 : end]
			// Clean up basic HTML tags
			snippet = strings.ReplaceAll(snippet, "<b>", "")
			snippet = strings.ReplaceAll(snippet, "</b>", "")
			results = append(results, strings.TrimSpace(snippet))
		}
	}

	if len(results) == 0 {
		return "No results found.", nil
	}

	return strings.Join(results, "\n\n"), nil
}

// SearXNGSearch implements search using a SearXNG instance
type SearXNGSearch struct {
	BaseURL string
}

func NewSearXNGSearch(baseURL string) *SearXNGSearch {
	return &SearXNGSearch{BaseURL: baseURL}
}

func (s *SearXNGSearch) Search(ctx context.Context, query string) (string, error) {
	searchURL := fmt.Sprintf("%s/search?q=%s&format=json", s.BaseURL, url.QueryEscape(query))

	req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return "", err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Results []struct {
			Title   string `json:"title"`
			Content string `json:"content"`
			URL     string `json:"url"`
		} `json:"results"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	var snippets []string
	for i, r := range result.Results {
		if i >= 3 { // Top 3
			break
		}
		snippets = append(snippets, fmt.Sprintf("%s: %s (%s)", r.Title, r.Content, r.URL))
	}

	return strings.Join(snippets, "\n\n"), nil
}
