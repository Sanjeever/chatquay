package provider

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func ollamaHistory(messages []workspace.HistoryMessage) []any {
	history := make([]any, 0, len(messages))
	for _, m := range messages {
		var text strings.Builder
		text.WriteString(m.Text)
		var images []string
		for _, file := range m.Attachments {
			if strings.HasPrefix(file.MIME, "image/") {
				images = append(images, base64.StdEncoding.EncodeToString(file.Data))
			} else {
				fmt.Fprintf(&text, "\n\nAttachment %s\n\n%s", file.Name, file.Data)
			}
		}
		if text.Len() == 0 && len(images) == 0 {
			continue
		}
		message := object{"role": m.Role, "content": text.String()}
		if len(images) > 0 {
			message["images"] = images
		}
		history = append(history, message)
	}
	return history
}

func ollamaBody(input Input, history []any) object {
	if input.Instruction != "" {
		history = append([]any{object{"role": "system", "content": input.Instruction}}, history...)
	}
	body := object{"model": input.Model, "messages": history, "stream": true}
	options := object{}
	if input.Assistant.Temperature != nil {
		options["temperature"] = *input.Assistant.Temperature
	}
	if input.Assistant.TopP != nil {
		options["top_p"] = *input.Assistant.TopP
	}
	if input.Assistant.MaxOutput > 0 {
		options["num_predict"] = input.Assistant.MaxOutput
	}
	if len(options) != 0 {
		body["options"] = options
	}
	switch input.Effort {
	case "none", "false":
		body["think"] = false
	case "true":
		body["think"] = true
	case "":
	default:
		body["think"] = input.Effort
	}
	if len(input.Tools) > 0 {
		tools := make([]object, 0, len(input.Tools))
		for _, tool := range input.Tools {
			tools = append(tools, object{"type": "function", "function": object{
				"name": tool.Name, "description": tool.Description, "parameters": tool.Schema,
			}})
		}
		body["tools"] = tools
	}
	return body
}

func readOllama(ctx context.Context, source io.Reader, receive func(Delta) error) (Round, error) {
	var result Round
	var text, thinking strings.Builder
	var calls []json.RawMessage
	scan := bufio.NewScanner(source)
	scan.Buffer(make([]byte, 16<<10), maxPayload)
	total := 0
	for scan.Scan() {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		total += len(scan.Bytes()) + 1
		if total > 64<<20 {
			return result, errors.New("Ollama stream exceeds 64 MiB")
		}
		var frame struct {
			// Done marks the final record even for a non-streaming request.
			Done bool
			// Reason distinguishes normal completion from a length cutoff.
			Reason string `json:"done_reason"`
			// Error is never returned to diagnostics.
			Error string
			// Input counts evaluated prompt tokens.
			Input int64 `json:"prompt_eval_count"`
			// Output counts generated tokens.
			Output int64 `json:"eval_count"`
			// Message holds this increment of the assistant response.
			Message struct {
				// Content is the visible output.
				Content string
				// Thinking is the optional reasoning stream.
				Thinking string
				// Calls retains the original objects for the next tool round.
				Calls []json.RawMessage `json:"tool_calls"`
			}
		}
		if json.Unmarshal(scan.Bytes(), &frame) != nil || frame.Error != "" {
			return result, errors.New("invalid Ollama response or model error")
		}
		m := frame.Message
		if m.Content != "" || m.Thinking != "" {
			text.WriteString(m.Content)
			thinking.WriteString(m.Thinking)
			if err := receive(Delta{Text: m.Content, Reasoning: m.Thinking}); err != nil {
				return result, err
			}
		}
		for _, raw := range m.Calls {
			var call struct {
				// Function describes the tool invocation requested by the model.
				Function struct {
					// Name selects an enabled tool.
					Name string
					// Arguments carries the JSON object passed to the tool.
					Arguments json.RawMessage
				}
			}
			if len(calls) >= 1024 || json.Unmarshal(raw, &call) != nil || call.Function.Name == "" ||
				len(call.Function.Arguments) == 0 || call.Function.Arguments[0] != '{' {
				return result, errors.New("invalid Ollama tool call")
			}
			calls = append(calls, raw)
			result.Calls = append(result.Calls, workspace.ToolCall{Name: call.Function.Name, Arguments: string(call.Function.Arguments)})
		}
		if frame.Done {
			result.updateUsage(tokenUsage{Input: frame.Input, Output: frame.Output})
			if frame.Reason == "length" {
				return result, ErrInterrupted
			}
			if len(calls) > 0 {
				message := object{"role": "assistant", "content": text.String(), "tool_calls": calls}
				if thinking.Len() != 0 {
					message["thinking"] = thinking.String()
				}
				raw, err := json.Marshal(message)
				if err != nil {
					return result, err
				}
				result.items = []json.RawMessage{raw}
			}
			return result, nil
		}
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if scan.Err() != nil {
		return result, errors.New("cannot read Ollama stream")
	}
	return result, ErrInterrupted
}
