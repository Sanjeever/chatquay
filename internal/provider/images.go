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

type ImageRequest struct {
	// Model is the image generation model or deployment ID.
	Model string
	// Prompt describes the new image or requested edit.
	Prompt string
	// Size is an API-supported resolution or auto.
	Size string
	// Quality selects the requested rendering quality.
	Quality string
	// Reference contains an explicitly selected local image for edits.
	Reference *workspace.Attachment
}

func (c *Client) Image(ctx context.Context, cfg workspace.Provider, key string, in ImageRequest) ([]byte, error) {
	if cfg.API != workspace.ChatCompletions && cfg.API != workspace.Responses {
		return nil, errors.New("requires an OpenAI image endpoint")
	}
	if err := ValidateCustomization(cfg); err != nil {
		return nil, err
	}
	models, err := Endpoint(cfg.Endpoint, cfg.API, true)
	if err != nil {
		return nil, err
	}
	base := strings.TrimSuffix(models, "/models")
	fields := map[string]string{"model": in.Model, "prompt": in.Prompt, "size": in.Size, "quality": in.Quality}
	var buf bytes.Buffer
	endpoint, contentType := base+"/images/generations", "application/json"
	if in.Reference == nil {
		if err := json.NewEncoder(&buf).Encode(fields); err != nil {
			return nil, err
		}
	} else {
		endpoint = base + "/images/edits"
		w := multipart.NewWriter(&buf)
		contentType = w.FormDataContentType()
		for name, value := range fields {
			if err := w.WriteField(name, value); err != nil {
				return nil, err
			}
		}
		file := in.Reference
		ext := map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp"}[file.MIME]
		if ext == "" || len(file.Data) > maxPayload {
			return nil, errors.New("invalid image reference")
		}
		header := make(textproto.MIMEHeader)
		header.Set("Content-Type", file.MIME)
		header.Set("Content-Disposition", `form-data; name="image"; filename="reference.`+ext+`"`)
		part, err := w.CreatePart(header)
		if err != nil {
			return nil, err
		}
		if _, err := part.Write(file.Data); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &buf)
	if err != nil {
		return nil, errors.New("invalid image endpoint")
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")
	applyHeaders(req, cfg, key)
	resp, err := c.do(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 24<<20+1))
	if err != nil || len(raw) > 24<<20 {
		return nil, errors.New("cannot read image response")
	}
	var response struct {
		// Data contains inline results. External URLs are never followed.
		Data []struct {
			// Bytes holds the decoded raster image.
			Bytes []byte `json:"b64_json"`
		}
	}
	if json.Unmarshal(raw, &response) != nil || len(response.Data) != 1 || len(response.Data[0].Bytes) == 0 || len(response.Data[0].Bytes) > maxPayload {
		return nil, errors.New("expected one inline image")
	}
	return response.Data[0].Bytes, nil
}
