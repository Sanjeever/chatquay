package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

// Headers ChatQuay fills itself. Custom headers may not replace them, and
// credentials belong in the operating system credential store.
var managedHeaders = map[string]bool{
	"host": true, "content-length": true, "transfer-encoding": true, "connection": true,
	"accept": true, "content-type": true, "authorization": true, "proxy-authorization": true,
	"x-api-key": true, "api-key": true, "x-goog-api-key": true, "cookie": true, "set-cookie": true,
}

// Body fields carry the protocol envelope. Extra fields may change generation
// parameters but not the history, model, tools or streaming mode.
var managedBodyFields = map[string]bool{
	"model": true, "messages": true, "input": true, "instructions": true, "system": true,
	"tools": true, "stream": true, "stream_options": true,
	"contents": true, "systeminstruction": true, "system_instruction": true,
}

const (
	maxHeaders      = 32
	maxBodyFields   = 32
	maxBodyValue    = 16 << 10
	maxCapabilities = 1024
	maxCapabilityID = 512
	maxHeaderValue  = 4096
	maxKeyPrefix    = 256
)

func ValidateCustomization(p workspace.Provider) error {
	if len(p.Headers) > maxHeaders {
		return fmt.Errorf("provider defines more than %d additional headers", maxHeaders)
	}
	for name, value := range p.Headers {
		if !validHeaderName(name) {
			return fmt.Errorf("invalid additional header name %q", name)
		}
		if managedHeaders[strings.ToLower(name)] {
			return fmt.Errorf("header %q is managed by ChatQuay", name)
		}
		if p.KeyHeader != "" && strings.EqualFold(name, p.KeyHeader) {
			return fmt.Errorf("header %q also carries the API key", name)
		}
		if len(value) > maxHeaderValue || strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf("invalid value for header %q", name)
		}
	}
	if len(p.Body) > maxBodyFields {
		return fmt.Errorf("provider defines more than %d additional body fields", maxBodyFields)
	}
	for key, raw := range p.Body {
		if key == "" || len(key) > 128 {
			return fmt.Errorf("invalid additional body field name %q", key)
		}
		if managedBodyFields[strings.ToLower(key)] {
			return fmt.Errorf("body field %q is managed by ChatQuay", key)
		}
		if len(raw) > maxBodyValue || !json.Valid(raw) {
			return fmt.Errorf("invalid value for body field %q", key)
		}
	}
	if p.KeyHeader != "" && !validHeaderName(p.KeyHeader) {
		return fmt.Errorf("invalid API key header %q", p.KeyHeader)
	}
	if len(p.KeyPrefix) > maxKeyPrefix || strings.ContainsAny(p.KeyPrefix, "\r\n") {
		return fmt.Errorf("invalid API key prefix")
	}
	if len(p.Capabilities) > maxCapabilities {
		return fmt.Errorf("provider defines capabilities for more than %d models", maxCapabilities)
	}
	for id, capability := range p.Capabilities {
		if strings.TrimSpace(id) == "" || len(id) > maxCapabilityID {
			return fmt.Errorf("invalid model capability id")
		}
		if capability.Context < 0 || capability.Context > 2_000_000 {
			return fmt.Errorf("invalid context window for model %q", id)
		}
	}
	return nil
}

func validHeaderName(name string) bool {
	if name == "" || len(name) > 128 {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case strings.ContainsRune("!#$%&'*+-.^_`|~", r):
		default:
			return false
		}
	}
	return true
}

func applyCustomBody(body object, p workspace.Provider) {
	for key, raw := range p.Body {
		body[key] = raw
	}
}

func applyHeaders(req *http.Request, p workspace.Provider, secret string) {
	if p.API == workspace.Messages {
		req.Header.Set("anthropic-version", "2023-06-01")
	}
	switch {
	case p.KeyHeader != "":
		if secret != "" {
			req.Header.Set(p.KeyHeader, p.KeyPrefix+secret)
		}
	case p.API == workspace.Gemini:
		if secret != "" {
			req.Header.Set("x-goog-api-key", p.KeyPrefix+secret)
		}
	case p.API == workspace.Messages:
		if secret != "" {
			req.Header.Set("x-api-key", p.KeyPrefix+secret)
		}
	case secret != "":
		prefix := p.KeyPrefix
		if prefix == "" {
			prefix = "Bearer "
		}
		req.Header.Set("Authorization", prefix+secret)
	}
	for name, value := range p.Headers {
		req.Header.Set(name, value)
	}
}
