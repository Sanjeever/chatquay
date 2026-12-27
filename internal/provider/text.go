package provider

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func (c *Client) Text(ctx context.Context, cfg workspace.Provider, secret, model, instruction, text string, tokens int) (string, error) {
	history := History(cfg.API, []workspace.Message{{Role: workspace.User, Text: text}})
	body := bodyFor(cfg.API, Input{Model: model, Instruction: instruction, Assistant: workspace.Assistant{MaxOutput: tokens}}, history)
	body["stream"] = false
	delete(body, "stream_options")
	resp, err := c.request(ctx, cfg, secret, body)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if cfg.API == workspace.Ollama {
		var answer strings.Builder
		_, err := readOllama(ctx, io.LimitReader(resp.Body, 1<<20), func(d Delta) error {
			answer.WriteString(d.Text)
			return nil
		})
		if err != nil {
			return "", err
		}
		if answer.Len() == 0 {
			return "", errors.New("provider returned empty text")
		}
		return strings.TrimSpace(answer.String()), nil
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20+1))
	if err != nil || len(raw) > 1<<20 {
		return "", errors.New("cannot read provider text")
	}
	if cfg.API == workspace.Gemini {
		var round Round
		var text strings.Builder
		done, err := round.geminiChunk(raw, func(d Delta) error {
			text.WriteString(d.Text)
			return nil
		})
		if err != nil {
			return "", err
		}
		if !done || strings.TrimSpace(text.String()) == "" {
			return "", ErrInterrupted
		}
		return strings.TrimSpace(text.String()), nil
	}
	type part struct{ Text, Type string }
	var answer struct {
		Choices []struct{ Message struct{ Content string } }
		Content []part
		Output  []struct{ Content []part }
	}
	if err := json.Unmarshal(raw, &answer); err != nil {
		return "", errors.New("invalid provider text response")
	}
	texts := make([]string, 0, len(answer.Content))
	switch cfg.API {
	case workspace.ChatCompletions:
		if len(answer.Choices) > 0 {
			texts = append(texts, answer.Choices[0].Message.Content)
		}
	case workspace.Responses:
		for _, item := range answer.Output {
			for _, p := range item.Content {
				if p.Type == "output_text" {
					texts = append(texts, p.Text)
				}
			}
		}
	case workspace.Messages:
		for _, p := range answer.Content {
			if p.Type == "text" {
				texts = append(texts, p.Text)
			}
		}
	}
	out := strings.TrimSpace(strings.Join(texts, "\n"))
	if out == "" {
		return "", errors.New("provider returned empty text")
	}
	return out, nil
}
