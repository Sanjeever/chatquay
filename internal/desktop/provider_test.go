package desktop

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

type savedProviderKey struct{ testSecrets }

func (savedProviderKey) Get(string) (string, error) { return "original", nil }

func TestAzurePreset(t *testing.T) {
	for _, p := range providerPresets {
		if p.Name != "Azure OpenAI" {
			continue
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, err := io.ReadAll(r.Body)
			if err != nil || r.URL.Path != "/openai/v1/responses" || r.Header.Get("api-key") != "fixture" || !strings.Contains(string(raw), `"model":"deployment"`) {
				t.Error("incorrect Azure request")
			}
			io.WriteString(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"OK\"}\n\ndata: {\"type\":\"response.completed\"}\n\n")
		}))
		defer server.Close()
		p.Endpoint = server.URL + "/openai/v1"
		p.Models = []string{"deployment"}
		a := &app{client: provider.New()}
		if _, err := a.probeProvider(t.Context(), workspace.Provider{}, p, "fixture", true); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatal("missing Azure preset")
}

func TestProviderProbe(t *testing.T) {
	a := &app{secrets: savedProviderKey{}, client: provider.New()}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer replacement" {
			t.Error("unexpected credential")
		}
		if r.URL.Path == "/models" {
			io.WriteString(w, `{"data":[{"id":"local"}]}`)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(body), `"model":"first"`) || strings.Contains(string(body), "private") || strings.Contains(string(body), `"tools"`) {
			t.Error("unexpected test payload")
		}
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"OK\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	original := workspace.Provider{ID: "saved", API: workspace.ChatCompletions, Endpoint: "https://example.invalid"}
	cfg := original
	cfg.Endpoint = server.URL
	cfg.Models = []string{"first", "private"}
	for _, test := range []bool{false, true} {
		if _, err := a.probeProvider(t.Context(), original, cfg, "", test); !errors.Is(err, errKeyDestination) {
			t.Fatal(err)
		}
		ids, err := a.probeProvider(t.Context(), original, cfg, "replacement", test)
		if err != nil || (!test && strings.Join(ids, ",") != "local") {
			t.Fatal(ids, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := a.probeProvider(ctx, original, cfg, "replacement", true); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
