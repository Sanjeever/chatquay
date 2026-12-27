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
	history := History(cfg.API, []workspace.HistoryMessage{{Role: workspace.User, Text: text}})
	body := bodyFor(cfg.API, Input{Model: model, Instruction: instruction, Assistant: workspace.Assistant{MaxOutput: tokens}}, history)
	body["stream"] = false
	delete(body, "stream_options")
	resp, err := c.request(ctx, cfg, secret, body)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var answer strings.Builder
	receive := func(d Delta) error { answer.WriteString(d.Text); return nil }
	if cfg.API == workspace.Ollama {
		_, err = readOllama(ctx, io.LimitReader(resp.Body, 1<<20), receive)
	} else {
		_, err = readComplete(resp.Body, cfg.API, receive, 1<<20)
	}
	if err != nil {
		return "", err
	}
	out := strings.TrimSpace(answer.String())
	if out == "" {
		return "", errors.New("provider returned empty text")
	}
	return out, nil
}

func readComplete(reader io.Reader, api workspace.API, receive func(Delta) error, limit int64) (Round, error) {
	var round Round
	raw, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil || int64(len(raw)) > limit {
		return round, errors.New("cannot read complete response")
	}
	if api == workspace.Gemini {
		done, err := round.geminiChunk(raw, receive)
		if !done && err == nil {
			err = ErrInterrupted
		}
		return round, err
	}
	var answer struct {
		// Usage contains token counts for the complete round.
		Usage tokenUsage
		// Choices holds alternative Chat Completions replies.
		Choices []struct {
			// Finish identifies a truncated or filtered response.
			Finish string `json:"finish_reason"`
			// Message contains one complete assistant turn.
			Message struct {
				// Content is the visible answer.
				Content string
				// Reasoning is the provider's optional explanation.
				Reasoning string
				// ReasoningContent is used by compatible reasoning models.
				ReasoningContent string `json:"reasoning_content"`
				// Calls carries proposed tool invocations.
				Calls []callPart `json:"tool_calls"`
			}
		}
		// Content holds signed Anthropic blocks for the next round.
		Content []json.RawMessage
		// Output contains the Responses API's ordered items.
		Output []json.RawMessage
		// Status signals an incomplete Responses result.
		Status string
		// Stop identifies incomplete Anthropic turns.
		Stop string `json:"stop_reason"`
	}
	if json.Unmarshal(raw, &answer) != nil {
		return round, errors.New("invalid complete response")
	}
	round.updateUsage(answer.Usage)
	incomplete := false
	switch api {
	case workspace.ChatCompletions:
		if len(answer.Choices) == 0 {
			return round, ErrInterrupted
		}
		choice := answer.Choices[0]
		m := choice.Message
		round.text = m.Content
		if m.ReasoningContent != "" {
			m.Reasoning = m.ReasoningContent
		}
		if err := receive(Delta{Text: m.Content, Reasoning: m.Reasoning}); err != nil {
			return round, err
		}
		for _, c := range m.Calls {
			round.Calls = append(round.Calls, workspace.ToolCall{ID: c.ID, Name: c.Function.Name, Arguments: c.Function.Arguments})
		}
		incomplete = choice.Finish == "length" || choice.Finish == "content_filter"
	case workspace.Responses:
		round.items = answer.Output
		incomplete = answer.Status != "" && answer.Status != "completed"
	case workspace.Messages:
		round.items = answer.Content
		incomplete = answer.Stop == "max_tokens" || answer.Stop == "model_context_window_exceeded" || answer.Stop == "refusal"
	}
	for _, raw := range round.items {
		var item struct {
			contentBlock
			// Content contains Responses message parts.
			Content []struct{ Type, Text string }
			// Summary contains Responses reasoning summaries.
			Summary []struct{ Text string }
		}
		if json.Unmarshal(raw, &item) != nil {
			return round, errors.New("invalid complete content")
		}
		switch item.Type {
		case "function_call":
			round.Calls = append(round.Calls, workspace.ToolCall{ID: item.CallID, Name: item.Name, Arguments: item.Arguments})
		case "tool_use":
			round.Calls = append(round.Calls, workspace.ToolCall{ID: item.ID, Name: item.Name, Arguments: string(item.Input)})
		case "text", "thinking":
			if err := receive(Delta{Text: item.Text, Reasoning: item.Thinking}); err != nil {
				return round, err
			}
		case "message":
			for _, part := range item.Content {
				if part.Type == "output_text" {
					if err := receive(Delta{Text: part.Text}); err != nil {
						return round, err
					}
				}
			}
		case "reasoning":
			for _, part := range item.Summary {
				if err := receive(Delta{Reasoning: part.Text}); err != nil {
					return round, err
				}
			}
		}
	}
	if incomplete {
		return round, ErrInterrupted
	}
	return round, nil
}
