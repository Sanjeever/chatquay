package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func (c *Client) Embed(parent context.Context, cfg workspace.Provider, key, model string, texts []string) ([][]float32, error) {
	if err := ValidateCustomization(cfg); err != nil {
		return nil, err
	}
	endpoint, err := Endpoint(cfg.Endpoint, cfg.API, true)
	if err != nil {
		return nil, err
	}
	body := object{"model": model, "input": texts}
	switch cfg.API {
	case workspace.Ollama:
		endpoint = strings.TrimSuffix(endpoint, "/tags") + "/embed"
		body["truncate"] = false
	case workspace.ChatCompletions, workspace.Responses:
		endpoint = strings.TrimSuffix(endpoint, "/models") + "/embeddings"
		body["encoding_format"] = "float"
	default:
		return nil, errors.New("unsupported embedding provider")
	}
	ctx, cancel := context.WithTimeout(parent, 60*time.Second)
	defer cancel()
	data, err := json.Marshal(body)
	if err != nil || len(data) > 1<<20 || len(texts) == 0 || len(texts) > 32 {
		return nil, errors.New("invalid embedding request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("invalid embedding endpoint")
	}
	req.Header.Set("Content-Type", "application/json")
	applyHeaders(req, cfg, key)
	resp, err := c.do(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxPayload+1))
	if err != nil || len(raw) > maxPayload {
		return nil, errors.New("invalid embedding response size")
	}
	var result struct {
		// Data is the indexed OpenAI response.
		Data []struct {
			// Index locates the corresponding input in the batch.
			Index int
			// Embedding represents the document or question.
			Embedding []float32
		}
		// Embeddings holds Ollama vectors in input order.
		Embeddings [][]float32
	}
	if json.Unmarshal(raw, &result) != nil {
		return nil, errors.New("invalid embedding response")
	}
	vectors := result.Embeddings
	if cfg.API != workspace.Ollama {
		vectors = make([][]float32, len(texts))
		for _, d := range result.Data {
			if d.Index < 0 || d.Index >= len(vectors) || vectors[d.Index] != nil {
				return nil, errors.New("invalid embedding index")
			}
			vectors[d.Index] = d.Embedding
		}
	}
	if len(vectors) != len(texts) {
		return nil, errors.New("incomplete embedding response")
	}
	for _, v := range vectors {
		if len(v) == 0 || len(v) > 8192 || len(v) != len(vectors[0]) {
			return nil, errors.New("invalid embedding dimension")
		}
	}
	return vectors, nil
}
