package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

const maxPayload = 16 << 20

type Client struct{ http *http.Client }

func New() *Client {
	return &Client{http: &http.Client{
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          32,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 90 * time.Second,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func Endpoint(base string, api workspace.API, models bool) (string, error) {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.ForceQuery || strings.Contains(base, "#") {
		return "", errors.New("invalid provider endpoint")
	}
	var suffix string
	switch api {
	case workspace.ChatCompletions:
		suffix = "/chat/completions"
	case workspace.Responses:
		suffix = "/responses"
	case workspace.Messages:
		suffix = "/messages"
	case workspace.Ollama:
		suffix = "/chat"
	case workspace.Gemini:
		suffix = "/models"
		if strings.Trim(u.Path, "/") == "" {
			u.Path = "/v1beta"
		}
	default:
		return "", errors.New("unknown provider protocol")
	}
	path := strings.TrimSuffix(strings.TrimRight(u.EscapedPath(), "/"), suffix)
	if api == workspace.Ollama && !strings.HasSuffix(path, "/api") {
		path += "/api"
	}
	if models {
		suffix = "/models"
		if api == workspace.Ollama {
			suffix = "/tags"
		}
	}
	u.RawPath = path + suffix
	u.Path, err = url.PathUnescape(u.RawPath)
	if err != nil {
		return "", errors.New("invalid provider endpoint path")
	}
	return u.String(), nil
}

func (c *Client) request(ctx context.Context, cfg workspace.Provider, secret string, body object) (*http.Response, error) {
	return c.requestPage(ctx, cfg, secret, body, "")
}

func (c *Client) requestPage(ctx context.Context, cfg workspace.Provider, secret string, body object, page string) (*http.Response, error) {
	if err := ValidateCustomization(cfg); err != nil {
		return nil, err
	}
	endpoint, err := Endpoint(cfg.Endpoint, cfg.API, body == nil)
	if err != nil {
		return nil, err
	}
	method := http.MethodGet
	stream := body["stream"] == true
	if cfg.API == workspace.Gemini {
		if body != nil {
			model, _ := body["model"].(string)
			model = strings.TrimPrefix(model, "models/")
			if model == "" || model == "." || model == ".." || strings.ContainsAny(model, "/\\?#:") {
				return nil, errors.New("invalid Gemini model")
			}
			endpoint += "/" + url.PathEscape(model)
			if stream {
				endpoint += ":streamGenerateContent?alt=sse"
			} else {
				endpoint += ":generateContent"
			}
			delete(body, "stream")
			delete(body, "model")
		} else if page != "" {
			endpoint += "?pageToken=" + url.QueryEscape(page)
		}
	}
	var reader io.Reader
	if body != nil {
		applyCustomBody(body, cfg)
		data, err := json.Marshal(body)
		if err != nil {
			return nil, errors.New("cannot encode provider request")
		}
		if len(data) > 64<<20 {
			return nil, errors.New("provider request exceeds 64 MiB")
		}
		method, reader = http.MethodPost, bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return nil, errors.New("invalid provider request")
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
		accept := "application/json"
		if stream {
			accept = "text/event-stream"
			if cfg.API == workspace.Ollama {
				accept = "application/x-ndjson"
			}
		}
		req.Header.Set("Accept", accept)
	}
	applyHeaders(req, cfg, secret)
	return c.do(ctx, req)
}

func (c *Client) do(ctx context.Context, req *http.Request) (*http.Response, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("cannot connect to provider")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, fmt.Errorf("provider returned HTTP %d", resp.StatusCode)
	}
	return resp, nil
}

func (c *Client) Models(ctx context.Context, cfg workspace.Provider, secret string) ([]string, error) {
	if cfg.API == workspace.Gemini {
		return c.geminiModels(ctx, cfg, secret)
	}
	resp, err := c.request(ctx, cfg, secret, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxPayload+1))
	if err != nil || len(raw) > maxPayload {
		return nil, errors.New("cannot read provider model list")
	}
	var result struct {
		Data   []struct{ ID string }
		Models []struct{ Name string }
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, errors.New("invalid provider model list")
	}
	models := make([]string, 0, len(result.Data))
	if cfg.API == workspace.Ollama {
		if result.Models == nil {
			return nil, errors.New("invalid Ollama model list")
		}
		for _, model := range result.Models {
			if model.Name != "" {
				models = append(models, model.Name)
			}
		}
	} else if result.Data == nil {
		return nil, errors.New("invalid provider model list")
	}
	for _, v := range result.Data {
		if v.ID != "" {
			models = append(models, v.ID)
		}
	}
	slices.Sort(models)
	return slices.Compact(models), nil
}
