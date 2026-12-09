package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestValidateCustomization(t *testing.T) {
	if err := ValidateCustomization(workspace.Provider{
		Headers:      map[string]string{"X-Title": "ChatQuay"},
		Body:         map[string]json.RawMessage{"top_k": json.RawMessage("5")},
		KeyHeader:    "api-key",
		Capabilities: map[string]workspace.ModelCapability{"model": {Context: 128_000}},
	}); err != nil {
		t.Fatal(err)
	}
	for name, cfg := range map[string]workspace.Provider{
		"managed header":       {Headers: map[string]string{"Authorization": "token"}},
		"header newline":       {Headers: map[string]string{"X-Test": "a\r\nb"}},
		"managed body field":   {Body: map[string]json.RawMessage{"messages": json.RawMessage("[]")}},
		"invalid body field":   {Body: map[string]json.RawMessage{"top_k": json.RawMessage("{")}},
		"invalid capability":   {Capabilities: map[string]workspace.ModelCapability{"model": {Context: -1}}},
		"invalid key header":   {KeyHeader: "bad header"},
		"key header collision": {Headers: map[string]string{"X-Key": "static"}, KeyHeader: "x-key"},
	} {
		if err := ValidateCustomization(cfg); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestRequestCustomization(t *testing.T) {
	for _, tc := range []struct {
		name                                              string
		api                                               workspace.API
		keyHeader, keyPrefix, keyValue, version, response string
	}{
		{"chat key header", workspace.ChatCompletions, "x-goog-api-key", "", "secret", "",
			`{"choices":[{"message":{"content":"ok"}}]}`},
		{"messages key prefix", workspace.Messages, "api-key", "Key ", "Key secret", "2023-06-01",
			`{"content":[{"type":"text","text":"ok"}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var request struct {
				Header http.Header
				Body   map[string]json.RawMessage
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				request.Header = r.Header.Clone()
				json.NewDecoder(r.Body).Decode(&request.Body)
				io.WriteString(w, tc.response)
			}))
			defer server.Close()
			cfg := workspace.Provider{
				API: tc.api, Endpoint: server.URL, KeyHeader: tc.keyHeader, KeyPrefix: tc.keyPrefix,
				Headers: map[string]string{"X-Title": "ChatQuay"},
				Body:    map[string]json.RawMessage{"chat_template_kwargs": json.RawMessage(`{"enable_thinking":false}`)},
			}
			text, err := New().Text(t.Context(), cfg, "secret", "model", "", "hello", 8)
			if err != nil || text != "ok" {
				t.Fatalf("text = %q, %v", text, err)
			}
			if got := request.Header.Get(tc.keyHeader); got != tc.keyValue {
				t.Fatalf("%s = %q", tc.keyHeader, got)
			}
			if got := request.Header.Get("Authorization"); got != "" {
				t.Fatalf("unexpected Authorization header %q", got)
			}
			if got := request.Header.Get("X-Title"); got != "ChatQuay" {
				t.Fatalf("X-Title = %q", got)
			}
			if tc.version != "" && request.Header.Get("anthropic-version") != tc.version {
				t.Fatalf("anthropic-version = %q", request.Header.Get("anthropic-version"))
			}
			var kwargs struct{ EnableThinking bool }
			if err := json.Unmarshal(request.Body["chat_template_kwargs"], &kwargs); err != nil || kwargs.EnableThinking {
				t.Fatalf("chat_template_kwargs = %s, %v", request.Body["chat_template_kwargs"], err)
			}
		})
	}
}
