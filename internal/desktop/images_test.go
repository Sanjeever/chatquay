package desktop

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo/ui"
)

func TestImageStudio(t *testing.T) {
	ctx := t.Context()
	var bitmap bytes.Buffer
	if err := png.Encode(&bitmap, image.NewRGBA(image.Rect(0, 0, 32, 24))); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			var req map[string]string
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || r.URL.Path != "/v1/images/generations" || req["prompt"] != "harbor" || req["model"] != "image-fixture" || req["quality"] != "auto" {
				t.Error("unexpected generation request")
			}
		case 2:
			file, _, err := r.FormFile("image")
			if err != nil {
				t.Error(err)
				return
			}
			defer file.Close()
			data, err := io.ReadAll(file)
			if err != nil || !bytes.Equal(data, bitmap.Bytes()) || r.URL.Path != "/v1/images/edits" {
				t.Error("unexpected edit request")
			}
		case 3:
			io.Copy(io.Discard, r.Body)
			close(started)
			select {
			case <-r.Context().Done():
			case <-time.After(3 * time.Second):
				t.Error("image request was not canceled")
			}
			return
		case 4:
			io.WriteString(w, `{"data":[{"url":"http://`+r.Host+`/private"}]}`)
			return
		default:
			t.Error("unexpected external image request")
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"data": []map[string][]byte{{"b64_json": bitmap.Bytes()}}})
	}))
	defer server.Close()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "images.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	p, err := store.SaveProvider(ctx, workspace.Provider{Name: "Local", API: workspace.Responses, Endpoint: server.URL + "/v1", Models: []string{"image-fixture"}})
	if err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	a.defaults.Set(modelDefaults{Image: modelRef{Provider: p.ID, ID: "image-fixture"}})
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 1030, 760)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	flush := func() {
		a.workers.Wait()
		tt.Frame()
		for len(a.work) > 0 {
			job := <-a.work
			job()
			tt.Frame()
		}
	}
	click("Images")
	flush()
	click("Describe an image or edit")
	tt.Type("harbor")
	click("Generate")
	flush()
	click("Preview image")
	flush()
	if file := a.preview.Peek(); file == nil || !bytes.Equal(file.Data, bitmap.Bytes()) {
		t.Fatal("wrong preview")
	}
	click("Close preview")
	click("Image actions")
	click("Use as reference")
	flush()
	click("Edit image")
	flush()
	click("Remove reference")
	click("Generate")
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("missing image request")
	}
	click("Stop")
	flush()
	if a.images.status.Peek() != "Stopped" {
		t.Fatal(a.images.status.Peek())
	}
	click("Generate")
	flush()
	if calls.Load() != 4 || a.images.status.Peek() == "" {
		t.Fatal("URL-only response not rejected")
	}
	items, err := store.Images(ctx, math.MaxInt64)
	if err != nil || len(items) != 2 || items[0].Prompt != "harbor" || len(items[0].Thumbnail) == 0 {
		t.Fatal("unexpected gallery", len(items), err)
	}
	if !tt.HasExactText(time.UnixMilli(items[0].Created).Format("2006-01-02")) {
		t.Fatal("missing day group")
	}
	tt.Advance(400 * time.Millisecond)
	flush()
	reopened, err := loadApp(ctx, store, testSecrets{})
	if err != nil || reopened.images.prompt.Peek() != "harbor" || reopened.images.reference.Peek() != nil {
		t.Fatal("image draft not restored", err)
	}
	if err := store.DeleteImage(ctx, items[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Image(ctx, items[0].ID); err == nil {
		t.Fatal("deleted image retained")
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
