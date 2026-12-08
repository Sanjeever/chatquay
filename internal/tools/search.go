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

func search(ctx context.Context, engine, key, query string) (string, error) {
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
	type result struct{ Title, URL, Description, Content string }
	var decoded struct {
		Results []result
		Web     struct{ Results []result }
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
		part := strings.Join([]string{item.Title, item.URL, item.Description + item.Content}, "\n")
		if out.Len()+len(part)+2 > maxResult {
			break
		}
		out.WriteString(part)
		out.WriteString("\n\n")
	}
	return out.String(), nil
}
