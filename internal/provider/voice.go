package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func (c *Client) Transcribe(ctx context.Context, cfg workspace.Provider, secret, model string, wav []byte) (string, error) {
	if cfg.API != workspace.ChatCompletions && cfg.API != workspace.Responses {
		return "", errors.New("unsupported transcription provider")
	}
	if err := ValidateCustomization(cfg); err != nil {
		return "", err
	}
	url, err := Endpoint(cfg.Endpoint, cfg.API, true)
	if err != nil {
		return "", err
	}
	if len(wav) == 0 || len(wav) > maxPayload {
		return "", errors.New("invalid recording length")
	}
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if err := writer.WriteField("model", model); err != nil {
		return "", err
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="voice.wav"`)
	header.Set("Content-Type", "audio/wav")
	part, err := writer.CreatePart(header)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(wav); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(url, "/models")+"/audio/transcriptions", &buf)
	if err != nil {
		return "", errors.New("invalid transcription endpoint")
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	applyHeaders(req, cfg, secret)
	resp, err := c.do(ctx, req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20+1))
	var result struct {
		// Text is the editable transcript returned by the service.
		Text string
	}
	if err != nil || len(raw) > 1<<20 || json.Unmarshal(raw, &result) != nil || strings.TrimSpace(result.Text) == "" {
		return "", errors.New("invalid transcript")
	}
	return strings.TrimSpace(result.Text), nil
}
