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
