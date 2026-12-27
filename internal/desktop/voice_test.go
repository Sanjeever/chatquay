package desktop

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/plugins/audiocapture"
	"github.com/egoist/mygo/ui"
)

func TestVoiceDraft(t *testing.T) {
	ctx := t.Context()
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		file, _, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()
		raw, err := io.ReadAll(file)
		if err != nil || r.FormValue("model") != "speech" || r.URL.Path != "/v1/audio/transcriptions" {
			t.Error("invalid transcription request")
			return
		}
		decoder, format, err := audio.NewDecoder(bytes.NewReader(raw))
		if err != nil || decoder == nil || format != "wav" {
			t.Errorf("invalid audio: %s %v", format, err)
		}
		io.WriteString(w, `{"text":"测试语音"}`)
	}))
	defer server.Close()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "voice.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	p, err := store.SaveProvider(ctx, workspace.Provider{Name: "Local", API: workspace.ChatCompletions, Endpoint: server.URL + "/v1"})
	if err != nil {
		t.Fatal(err)
	}
	a, err := loadApp(ctx, store, testSecrets{})
	if err != nil {
		t.Fatal(err)
	}
	a.microphone = audiocapture.NewToneBackend(400, 0.3, audiocapture.PresetSpeech, 16000, false)
	a.defaults.Set(modelDefaults{Voice: modelRef{Provider: p.ID, ID: "speech"}})
	tt := ui.NewTester(func() { a.mainContext = ui.Current(); a.view(false) }, 980, 650)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Message")
	tt.Type("Draft: ")
	click("Voice input")
	click("Record")
	a.workers.Wait()
	tt.Frame()
	if count.Load() != 0 {
		t.Fatal("uploaded recording before explicit request")
	}
	click("Transcribe")
	a.workers.Wait()
	tt.Frame()
	if count.Load() != 1 || a.active.Peek().draft.Peek() != "Draft: 测试语音" || a.active.Peek().busy.Peek() {
		t.Fatal(count.Load(), a.active.Peek().draft.Peek())
	}
	if len(tt.Untracked())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.StaticEffects())
	}
}
