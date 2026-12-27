package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func (c *Client) geminiModels(ctx context.Context, cfg workspace.Provider, key string) ([]string, error) {
	var models []string
	token := ""
	remaining := int64(maxPayload)
	for range 32 {
		resp, err := c.requestPage(ctx, cfg, key, nil, token)
		if err != nil {
			return nil, err
		}
		raw, err := io.ReadAll(io.LimitReader(resp.Body, remaining+1))
		resp.Body.Close()
		remaining -= int64(len(raw))
		if err != nil || remaining < 0 {
			return nil, errors.New("cannot read Gemini model list")
		}
		var page struct {
			// Models is the current page of model metadata.
			Models []struct {
				// Name is the qualified model resource name.
				Name string
				// SupportedGenerationMethods distinguishes chat from embedding models.
				SupportedGenerationMethods []string
			}
			// NextPageToken is opaque and never changes the destination host.
			NextPageToken string
		}
		if json.Unmarshal(raw, &page) != nil || page.Models == nil {
			return nil, errors.New("invalid Gemini model list")
		}
		for _, model := range page.Models {
			if model.Name != "" && slices.Contains(model.SupportedGenerationMethods, "generateContent") {
				models = append(models, strings.TrimPrefix(model.Name, "models/"))
			}
		}
		token = page.NextPageToken
		if token == "" {
			slices.Sort(models)
			return slices.Compact(models), nil
		}
	}
	return nil, errors.New("too many Gemini model pages")
}

func geminiHistory(messages []workspace.HistoryMessage) []any {
	history := make([]any, 0, len(messages))
	for _, msg := range messages {
		role := "user"
		if msg.Role == workspace.AssistantRole {
			role = "model"
		}
		var parts []object
		if msg.Text != "" {
			parts = append(parts, object{"text": msg.Text})
		}
		for _, file := range msg.Attachments {
			if strings.HasPrefix(file.MIME, "image/") {
				parts = append(parts, object{"inlineData": object{"mimeType": file.MIME, "data": base64.StdEncoding.EncodeToString(file.Data)}})
			} else {
				parts = append(parts, object{"text": fmt.Sprintf("Attachment %s\n\n%s", file.Name, file.Data)})
			}
		}
		if len(parts) > 0 {
			history = append(history, object{"role": role, "parts": parts})
		}
	}
	return history
}

func geminiBody(input Input, history []any) object {
	body := object{"model": input.Model, "stream": true, "contents": history}
	if input.Instruction != "" {
		body["systemInstruction"] = object{"parts": []object{{"text": input.Instruction}}}
	}
	cfg := object{}
	if input.Assistant.Temperature != nil {
		cfg["temperature"] = *input.Assistant.Temperature
	}
	if input.Assistant.TopP != nil {
		cfg["topP"] = *input.Assistant.TopP
	}
	if input.Assistant.MaxOutput > 0 {
		cfg["maxOutputTokens"] = input.Assistant.MaxOutput
	}
	if input.Effort != "" {
		if input.Effort == "none" {
			cfg["thinkingConfig"] = object{"thinkingBudget": 0}
		} else {
			cfg["thinkingConfig"] = object{"includeThoughts": true, "thinkingLevel": strings.ToUpper(input.Effort)}
		}
	}
	if len(cfg) > 0 {
		body["generationConfig"] = cfg
	}
	if len(input.Tools) > 0 {
		defs := make([]object, 0, len(input.Tools))
		for _, tool := range input.Tools {
			defs = append(defs, object{"name": tool.Name, "description": tool.Description, "parametersJsonSchema": tool.Schema})
		}
		body["tools"] = []object{{"functionDeclarations": defs}}
	}
	return body
}

func (r *Round) geminiChunk(raw []byte, receive func(Delta) error) (bool, error) {
	var chunk struct {
		// Error marks an in-band server error.
		Error json.RawMessage
		// Candidates contains alternate model responses.
		Candidates []struct {
			// FinishReason marks the last response chunk.
			FinishReason string
			// Content preserves signed parts exactly for tool replay.
			Content struct {
				// Parts are ordered response fragments.
				Parts []json.RawMessage
			}
		}
		// UsageMetadata reports cumulative counts for this request.
		UsageMetadata struct {
			// PromptTokenCount includes the prompt and history.
			PromptTokenCount int64
			// CachedContentTokenCount is included in prompt usage.
			CachedContentTokenCount int64
			// CandidatesTokenCount counts generated output.
			CandidatesTokenCount int64
			// ThoughtsTokenCount counts reasoning tokens separately.
			ThoughtsTokenCount int64
			// TotalTokenCount includes all categories reported by the model.
			TotalTokenCount int64
		}
	}
	if json.Unmarshal(raw, &chunk) != nil || len(chunk.Error) > 0 {
		return false, errors.New("invalid Gemini response or model error")
	}
	u := chunk.UsageMetadata
	r.Usage.CacheRead = max(r.Usage.CacheRead, u.CachedContentTokenCount)
	r.updateUsage(tokenUsage{Input: u.PromptTokenCount, Output: u.CandidatesTokenCount + u.ThoughtsTokenCount, Total: u.TotalTokenCount})
	if len(chunk.Candidates) == 0 {
		return false, nil
	}
	candidate := chunk.Candidates[0]
	for _, rawPart := range candidate.Content.Parts {
		var part struct {
			// Text is visible or reasoning text depending on Thought.
			Text string
			// Thought identifies a reasoning summary.
			Thought bool
			// FunctionCall requests an invocation for the current round.
			FunctionCall *struct {
				// ID is an optional provider call identifier.
				ID string
				// Name selects a tool.
				Name string
				// Args is the function input object.
				Args json.RawMessage
			}
		}
		if json.Unmarshal(rawPart, &part) != nil {
			return false, errors.New("invalid Gemini part")
		}
		if len(r.items) >= 65536 {
			return false, errors.New("too many Gemini response parts")
		}
		r.items = append(r.items, rawPart)
		if call := part.FunctionCall; call != nil {
			if len(r.Calls) >= 1024 || call.Name == "" || len(call.Args) == 0 || call.Args[0] != '{' {
				return false, errors.New("invalid Gemini tool call")
			}
			r.Calls = append(r.Calls, workspace.ToolCall{ID: call.ID, Name: call.Name, Arguments: string(call.Args)})
			r.callIDs = append(r.callIDs, call.ID)
		}
		if part.Text != "" {
			delta := Delta{Text: part.Text}
			if part.Thought {
				delta = Delta{Reasoning: part.Text}
			}
			if err := receive(delta); err != nil {
				return false, err
			}
		}
	}
	switch candidate.FinishReason {
	case "":
		return false, nil
	case "STOP":
		return true, nil
	default:
		return false, ErrInterrupted
	}
}
