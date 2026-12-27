package provider

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

type Tool struct {
	Name, Description string
	Schema            json.RawMessage
}

type Input struct {
	// Sources records retrieved passages included in the latest prompt.
	Sources                    []workspace.Source
	Model, Instruction, Effort string
	Assistant                  workspace.Assistant
	History                    []workspace.HistoryMessage
	Tools                      []Tool
}

type object = map[string]any

func bodyFor(api workspace.API, input Input, history []any) object {
	if api == workspace.Gemini {
		return geminiBody(input, history)
	}
	if api == workspace.Ollama {
		return ollamaBody(input, history)
	}
	body := object{"model": input.Model, "stream": true}
	historyKey, instructionKey, outputKey := "messages", "system", "max_tokens"
	if api == workspace.Responses {
		historyKey, instructionKey, outputKey = "input", "instructions", "max_output_tokens"
		body["store"] = false
	}
	if api == workspace.ChatCompletions {
		body["stream_options"] = object{"include_usage": true}
		if input.Instruction != "" {
			history = append([]any{object{"role": "system", "content": input.Instruction}}, history...)
		}
	} else if input.Instruction != "" {
		body[instructionKey] = input.Instruction
	}
	body[historyKey] = history
	if input.Assistant.Temperature != nil {
		body["temperature"] = *input.Assistant.Temperature
	}
	if input.Assistant.TopP != nil {
		body["top_p"] = *input.Assistant.TopP
	}
	if input.Assistant.MaxOutput > 0 {
		body[outputKey] = input.Assistant.MaxOutput
	} else if api == workspace.Messages {
		body[outputKey] = 4096
	}
	if input.Effort != "" {
		switch api {
		case workspace.ChatCompletions:
			body["reasoning_effort"] = input.Effort
		case workspace.Responses:
			body["reasoning"] = object{"effort": input.Effort, "summary": "auto"}
		case workspace.Messages:
			kind := "disabled"
			if input.Effort != "none" {
				kind = "adaptive"
				body["output_config"] = object{"effort": input.Effort}
			}
			body["thinking"] = object{"type": kind}
		}
	}
	if len(input.Tools) > 0 {
		definitions := make([]object, 0, len(input.Tools))
		for _, tool := range input.Tools {
			def := object{"name": tool.Name, "description": tool.Description, "parameters": tool.Schema}
			switch api {
			case workspace.ChatCompletions:
				def = object{"type": "function", "function": def}
			case workspace.Responses:
				def["type"] = "function"
			case workspace.Messages:
				delete(def, "parameters")
				def["input_schema"] = tool.Schema
			}
			definitions = append(definitions, def)
		}
		body["tools"] = definitions
	}
	return body
}

func History(api workspace.API, messages []workspace.HistoryMessage) []any {
	if api == workspace.Gemini {
		return geminiHistory(messages)
	}
	if api == workspace.Ollama {
		return ollamaHistory(messages)
	}
	result := make([]any, 0, len(messages))
	for _, message := range messages {
		content := make([]object, 0, len(message.Attachments)+1)
		kind := "text"
		if api == workspace.Responses {
			kind = "input_text"
			if message.Role == workspace.AssistantRole {
				kind = "output_text"
			}
		}
		if message.Text != "" {
			content = append(content, object{"type": kind, "text": message.Text})
		}
		for _, file := range message.Attachments {
			if !strings.HasPrefix(file.MIME, "image/") {
				content = append(content, object{"type": kind, "text": fmt.Sprintf("Attachment %s\n\n%s", file.Name, file.Data)})
				continue
			}
			encoded := base64.StdEncoding.EncodeToString(file.Data)
			dataURL := "data:" + file.MIME + ";base64," + encoded
			switch api {
			case workspace.ChatCompletions:
				content = append(content, object{"type": "image_url", "image_url": object{"url": dataURL}})
			case workspace.Responses:
				content = append(content, object{"type": "input_image", "image_url": dataURL})
			case workspace.Messages:
				content = append(content, object{"type": "image", "source": object{"type": "base64", "media_type": file.MIME, "data": encoded}})
			}
		}
		if len(content) == 0 {
			continue
		}
		var value any = content
		if api == workspace.ChatCompletions && len(content) == 1 && content[0]["type"] == "text" {
			value = content[0]["text"]
		}
		result = append(result, object{"role": message.Role, "content": value})
	}
	return result
}
