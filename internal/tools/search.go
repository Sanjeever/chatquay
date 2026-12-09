package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var searchHTTP = &http.Client{
	Timeout:       12 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type searchResult struct {
	Title, URL, Description, Content, Snippet, Text string
}

func search(ctx context.Context, engine, endpoint, key, query string) (string, error) {
	var req *http.Request
	var err error
	switch engine {
	case "brave":
		values := url.Values{"q": {query}, "count": {"5"}}
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, "https://api.search.brave.com/res/v1/web/search?"+values.Encode(), nil)
		if err == nil {
			req.Header.Set("X-Subscription-Token", key)
		}
	case "tavily":
		raw, _ := json.Marshal(map[string]any{"query": query, "max_results": 5})
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, "https://api.tavily.com/search", bytes.NewReader(raw))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+key)
		}
	case "exa":
		raw, _ := json.Marshal(map[string]any{"query": query, "numResults": 5, "contents": map[string]any{"text": true}})
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, "https://api.exa.ai/search", bytes.NewReader(raw))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("x-api-key", key)
		}
	case "perplexity":
		raw, _ := json.Marshal(map[string]any{"query": query, "max_results": 5})
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, "https://api.perplexity.ai/search", bytes.NewReader(raw))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+key)
		}
	case "searxng":
		base, endpointErr := searxngEndpoint(endpoint)
		if endpointErr != nil {
			return "", endpointErr
		}
		values := url.Values{"q": {query}, "format": {"json"}}
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, base+"?"+values.Encode(), nil)
	default:
		return "", errors.New("web search is disabled")
	}
	if err != nil {
		return "", errors.New("cannot create web search request")
	}
	resp, err := searchHTTP.Do(req)
	if err != nil {
		return "", errors.New("web search request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("web search provider returned an error")
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxMCPFrame+1))
	if err != nil || len(raw) > maxMCPFrame {
		return "", errors.New("web search response exceeded its limits")
	}
	var decoded struct {
		Results []searchResult
		Web     struct{ Results []searchResult }
	}
	if json.Unmarshal(raw, &decoded) != nil {
		return "", errors.New("invalid web search response")
	}
	results := decoded.Results
	if engine == "brave" {
		results = decoded.Web.Results
	}
	var out strings.Builder
	for _, item := range results[:min(5, len(results))] {
		body := item.Description
		if body == "" {
			body = item.Content
		}
		if body == "" {
			body = item.Snippet
		}
		if body == "" {
			body = item.Text
		}
		part := strings.Join([]string{item.Title, item.URL, body}, "\n")
		if out.Len()+len(part)+2 > maxResult {
			break
		}
		out.WriteString(part)
		out.WriteString("\n\n")
	}
	return out.String(), nil
}
