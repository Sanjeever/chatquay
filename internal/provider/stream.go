package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

var ErrInterrupted = errors.New("provider disconnected before completing the reply")

type Delta struct{ Text, Reasoning string }

type Round struct {
	Usage workspace.Usage
	Calls []workspace.ToolCall
	text  string
	items []json.RawMessage
	// callIDs preserves optional Gemini IDs before the tool runner assigns local IDs.
	callIDs []string
}

type tokenUsage struct {
	// CacheRead and CacheWrite are counted separately from uncached Anthropic input.
	CacheRead int64 `json:"cache_read_input_tokens"`
	// CacheWrite counts input used to populate Anthropic's cache.
	CacheWrite int64 `json:"cache_creation_input_tokens"`
	// PromptDetails reports cache hits already included in Chat Completions input.
	PromptDetails cacheDetails `json:"prompt_tokens_details"`
	// InputDetails reports cache hits already included in Responses input.
	InputDetails cacheDetails `json:"input_tokens_details"`
	Input        int64        `json:"input_tokens"`
	Output       int64        `json:"output_tokens"`
	Total        int64        `json:"total_tokens"`
	Prompt       int64        `json:"prompt_tokens"`
	Completion   int64        `json:"completion_tokens"`
}

type cacheDetails struct {
	// Cached is the number of tokens read from the prompt cache.
	Cached int64 `json:"cached_tokens"`
}

type callPart struct {
	Index    int
	ID       string
	Function struct{ Name, Arguments string }
}

type event struct {
	Type, Text, Thinking string
	Error                json.RawMessage
	Index                int
	OutputIndex          int `json:"output_index"`
	Usage                tokenUsage
	Choices              []struct {
		Finish  *string `json:"finish_reason"`
		Message struct{ Content string }
		Delta   struct {
			Content, Reasoning string
			ReasoningContent   string     `json:"reasoning_content"`
			ToolCalls          []callPart `json:"tool_calls"`
		}
	}
	Message  struct{ Usage tokenUsage }
	Response struct{ Usage tokenUsage }
	Block    json.RawMessage `json:"content_block"`
	Item     json.RawMessage
	Delta    json.RawMessage
}

type contentBlock struct {
	Type, ID, Name, Text, Thinking, Signature, Arguments string
	CallID                                               string `json:"call_id"`
	Input                                                json.RawMessage
}

func (c *Client) Stream(ctx context.Context, cfg workspace.Provider, secret string, input Input, history []any, receive func(Delta) error) (Round, error) {
	body := bodyFor(cfg.API, input, history)
	if cfg.Buffered {
		body["stream"] = false
		delete(body, "stream_options")
	}
	resp, err := c.request(ctx, cfg, secret, body)
	if err != nil {
		return Round{}, err
	}
	defer resp.Body.Close()
	if cfg.API == workspace.Ollama {
		return readOllama(ctx, resp.Body, receive)
	}
	if cfg.Buffered {
		return readComplete(resp.Body, cfg.API, receive, maxPayload)
	}
	return readStream(ctx, resp.Body, cfg.API, receive)
}

func readStream(ctx context.Context, source io.Reader, api workspace.API, receive func(Delta) error) (Round, error) {
	var out Round
	incomplete := false
	calls := make(map[int]workspace.ToolCall)
	items := make(map[int]json.RawMessage)
	blocks := make(map[int]contentBlock)
	complete, terminal := false, false
	var reply bytes.Buffer
	scanner := bufio.NewScanner(source)
	scanner.Buffer(make([]byte, 16<<10), maxPayload)
	scanner.Split(sseLine)
	var data bytes.Buffer
	first := true
	consume := func() error {
		raw := bytes.TrimSpace(data.Bytes())
		defer data.Reset()
		if len(raw) == 0 {
			return nil
		}
		if api == workspace.Gemini {
			finished, err := out.geminiChunk(raw, receive)
			complete = complete || finished
			return err
		}
		if bytes.Equal(raw, []byte("[DONE]")) {
			terminal, complete = api == workspace.ChatCompletions, api == workspace.ChatCompletions
			return nil
		}
		var e event
		if raw[0] != '{' || json.Unmarshal(raw, &e) != nil {
			return errors.New("invalid provider stream event")
		}
		if e.Type == "response.incomplete" {
			out.updateUsage(e.Response.Usage)
			return ErrInterrupted
		}
		if (len(e.Error) != 0 && !bytes.Equal(e.Error, []byte("null"))) || e.Type == "error" || e.Type == "response.failed" {
			return errors.New("provider reported a stream error")
		}
		var delta Delta
		switch api {
		case workspace.ChatCompletions:
			out.updateUsage(e.Usage)
			if len(e.Choices) > 0 {
				choice := e.Choices[0]
				delta.Text = choice.Delta.Content
				if delta.Text == "" {
					delta.Text = choice.Message.Content
				}
				delta.Reasoning = choice.Delta.ReasoningContent
				if delta.Reasoning == "" {
					delta.Reasoning = choice.Delta.Reasoning
				}
				for _, piece := range choice.Delta.ToolCalls {
					part := calls[piece.Index]
					part.ID += piece.ID
					part.Name += piece.Function.Name
					part.Arguments += piece.Function.Arguments
					calls[piece.Index] = part
				}
				complete = complete || choice.Finish != nil
				if choice.Finish != nil && (*choice.Finish == "length" || *choice.Finish == "content_filter") {
					incomplete = true
				}
			}
		case workspace.Responses:
			switch e.Type {
			case "response.output_text.delta":
				if json.Unmarshal(e.Delta, &delta.Text) != nil {
					return errors.New("invalid response text")
				}
			case "response.reasoning_summary_text.delta", "response.reasoning_text.delta":
				if json.Unmarshal(e.Delta, &delta.Reasoning) != nil {
					return errors.New("invalid reasoning text")
				}
			case "response.output_item.done":
				var b contentBlock
				if err := json.Unmarshal(e.Item, &b); err != nil {
					return errors.New("invalid response output item")
				}
				if b.Type == "function_call" {
					calls[e.OutputIndex] = workspace.ToolCall{ID: b.CallID, Name: b.Name, Arguments: b.Arguments}
				}
				items[e.OutputIndex] = e.Item
			case "response.completed":
				complete, terminal = true, true
				out.updateUsage(e.Response.Usage)
			}
		case workspace.Messages:
			switch e.Type {
			case "message_start":
				out.updateUsage(e.Message.Usage)
			case "message_delta":
				out.updateUsage(e.Usage)
				if len(e.Delta) > 0 {
					var stop struct {
						Reason string `json:"stop_reason"`
					}
					if json.Unmarshal(e.Delta, &stop) != nil {
						return errors.New("invalid message completion")
					}
					if stop.Reason == "max_tokens" || stop.Reason == "model_context_window_exceeded" || stop.Reason == "refusal" {
						incomplete = true
					}
				}
			case "message_stop":
				complete, terminal = true, true
			case "content_block_start":
				var b contentBlock
				if err := json.Unmarshal(e.Block, &b); err != nil {
					return errors.New("invalid message content block")
				}
				blocks[e.Index] = b
				delta = Delta{Text: b.Text, Reasoning: b.Thinking}
			case "content_block_delta":
				var part struct {
					Text, Thinking, Signature string
					PartialJSON               string `json:"partial_json"`
				}
				if err := json.Unmarshal(e.Delta, &part); err != nil {
					return errors.New("invalid message content delta")
				}
				b := blocks[e.Index]
				b.Text += part.Text
				b.Thinking += part.Thinking
				b.Signature += part.Signature
				b.Arguments += part.PartialJSON
				blocks[e.Index] = b
				delta = Delta{Text: part.Text, Reasoning: part.Thinking}
			}
		}
		if len(calls)+len(items)+len(blocks) > 1024 {
			return errors.New("provider returned too many stream items")
		}
		if delta.Text != "" || delta.Reasoning != "" {
			reply.WriteString(delta.Text)
			return receive(delta)
		}
		return nil
	}
	var bytesRead int
	for scanner.Scan() {
		line := scanner.Bytes()
		bytesRead += len(line) + 1
		if bytesRead > 64<<20 {
			return out, errors.New("provider stream exceeds 64 MiB")
		}
		if first {
			first = false
			line = bytes.TrimPrefix(line, []byte("\xef\xbb\xbf"))
		}
		if len(line) == 0 {
			if err := consume(); err != nil {
				return out, err
			}
			if terminal {
				break
			}
		} else if field, value, ok := bytes.Cut(line, []byte(":")); ok && bytes.Equal(field, []byte("data")) {
			if data.Len()+len(value)+1 > maxPayload {
				return out, errors.New("provider stream event exceeds 16 MiB")
			}
			data.Write(bytes.TrimPrefix(value, []byte(" ")))
			data.WriteByte('\n')
		}
	}
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	if scanner.Err() != nil {
		return out, errors.New("cannot read provider stream")
	}
	if err := consume(); err != nil {
		return out, err
	}
	if !complete || incomplete {
		return out, ErrInterrupted
	}
	for index, b := range blocks {
		var item object
		switch b.Type {
		case "text":
			item = object{"type": b.Type, "text": b.Text}
		case "thinking":
			item = object{"type": b.Type, "thinking": b.Thinking, "signature": b.Signature}
		case "tool_use":
			args := json.RawMessage(b.Arguments)
			if len(args) == 0 {
				args = b.Input
			}
			if !json.Valid(args) {
				return out, errors.New("invalid provider tool arguments")
			}
			calls[index] = workspace.ToolCall{ID: b.ID, Name: b.Name, Arguments: string(args)}
			item = object{"type": b.Type, "id": b.ID, "name": b.Name, "input": args}
		}
		if item != nil {
			raw, err := json.Marshal(item)
			if err != nil {
				return out, errors.New("invalid provider content")
			}
			items[index] = raw
		}
	}
	out.text = reply.String()
	for _, key := range sortedKeys(calls) {
		out.Calls = append(out.Calls, calls[key])
	}
	for _, key := range sortedKeys(items) {
		out.items = append(out.items, items[key])
	}
	return out, nil
}

func sortedKeys[T any](m map[int]T) []int {
	keys := make([]int, 0, len(m))
	for index := range m {
		keys = append(keys, index)
	}
	slices.Sort(keys)
	return keys
}

func (r *Round) updateUsage(u tokenUsage) {
	r.Usage.CacheRead = max(r.Usage.CacheRead, u.CacheRead, u.PromptDetails.Cached, u.InputDetails.Cached)
	r.Usage.CacheWrite = max(r.Usage.CacheWrite, u.CacheWrite)
	if input := max(u.Input+u.CacheRead+u.CacheWrite, u.Prompt); input > 0 {
		r.Usage.Input = input
	}
	if output := max(u.Output, u.Completion); output > 0 {
		r.Usage.Output = output
	}
	r.Usage.Total = max(u.Total, r.Usage.Input+r.Usage.Output)
}

func sseLine(data []byte, eof bool) (int, []byte, error) {
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		end := i + 1
		if data[i] == '\r' {
			if end == len(data) && !eof {
				return 0, nil, nil
			}
			if end < len(data) && data[end] == '\n' {
				end++
			}
		}
		return end, data[:i], nil
	}
	if eof && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func (r Round) Continue(api workspace.API, history []any) ([]any, error) {
	switch api {
	case workspace.Gemini:
		results := make([]object, 0, len(r.Calls))
		for i, call := range r.Calls {
			response := object{"name": call.Name, "response": object{"output": call.Output}}
			if i < len(r.callIDs) && r.callIDs[i] != "" {
				response["id"] = r.callIDs[i]
			}
			results = append(results, object{"functionResponse": response})
		}
		history = append(history, object{"role": "model", "parts": r.items}, object{"role": "user", "parts": results})
	case workspace.Ollama:
		for _, item := range r.items {
			history = append(history, item)
		}
		for _, call := range r.Calls {
			history = append(history, object{"role": "tool", "tool_name": call.Name, "content": call.Output})
		}
	case workspace.ChatCompletions:
		calls := make([]object, 0, len(r.Calls))
		for _, c := range r.Calls {
			calls = append(calls, object{"id": c.ID, "type": "function", "function": object{"name": c.Name, "arguments": c.Arguments}})
		}
		history = append(history, object{"role": "assistant", "content": r.text, "tool_calls": calls})
		for _, c := range r.Calls {
			history = append(history, object{"role": "tool", "tool_call_id": c.ID, "content": c.Output})
		}
	case workspace.Responses:
		for _, item := range r.items {
			history = append(history, item)
		}
		for _, c := range r.Calls {
			history = append(history, object{"type": "function_call_output", "call_id": c.ID, "output": c.Output})
		}
	case workspace.Messages:
		results := make([]object, 0, len(r.Calls))
		for _, c := range r.Calls {
			results = append(results, object{"type": "tool_result", "tool_use_id": c.ID, "content": c.Output, "is_error": c.Status == workspace.ToolFailed})
		}
		history = append(history, object{"role": "assistant", "content": r.items}, object{"role": "user", "content": results})
	default:
		return nil, fmt.Errorf("unknown provider protocol %q", api)
	}
	return history, nil
}
