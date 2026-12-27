package desktop

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Sanjeever/chatquay/internal/credentials"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo/plugins/audiocapture"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func captureVoice(ctx context.Context, backend audiocapture.Backend) ([]byte, time.Duration, error) {
	sound, err := audiocapture.RecordToSound(ctx, audiocapture.Options{Format: audiocapture.PresetSpeech, HighPass: true, Backend: backend})
	if err != nil {
		return nil, 0, err
	}
	d := sound.Duration()
	if d < 200*time.Millisecond {
		return nil, 0, errors.New("recording too short")
	}
	var buf bytes.Buffer
	err = sound.WriteWAV(&buf)
	return buf.Bytes(), d, err
}

func (a *app) voiceInput(current *conversation, input *ui.TextAreaElement) {
	c := ui.Current()
	open := ui.NewSignal(false)
	label := a.words("Voice input", "语音输入")
	iconButton(label, microphoneIcon).Disabled(current.preparing).OnClick(func() { open.Set(true) })
	ui.Dialog(open, func(panel ui.Element) {
		panel.Label(label).Style(s.Width(432), s.MaxWidth(s.Percent(94)), s.Gap(10))
		ui.Text(label).Style(s.FontSize(17), s.FontWeight(s.Semibold))
		model := a.defaults.Peek().Voice
		cfg, ok := a.providerFor(model.model())
		if !ok || cfg.API != workspace.ChatCompletions && cfg.API != workspace.Responses {
			ui.Text(a.words("Choose an OpenAI-compatible transcription model in Default models.", "请在默认模型中选择兼容 OpenAI 转写接口的模型。")).Style(s.Width(s.Fill))
			ui.Button(a.words("Default models", "默认模型")).OnClick(func() {
				open.Set(false)
				if c != a.mainContext && a.companion != nil {
					a.companion.Hide()
				}
				a.openSettings("models")
			})
			return
		}
		ui.Text(cfg.Name+" / "+model.ID).Style(s.Width(s.Fill), s.SingleLine(true)).TooltipTruncated()
		ui.Text(fmt.Sprintf(a.words("Record up to 2 minutes. Transcribe sends the audio to %s.", "最多录制 2 分钟。点击转写后将音频发送至 %s。"), cfg.Endpoint)).Style(s.Width(s.Fill), s.TextColor(muted))
		status := ui.NewSignal("")
		recording, uploading, ready := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		var data []byte
		var stop context.CancelFunc
		live := true
		ui.OnCleanup(func() {
			live = false
			if stop != nil {
				stop()
			}
		})
		ui.Watch(c.WindowActive().Get, func(active, _ bool) {
			if !active && recording.Peek() {
				stop()
			}
		})
		ui.Text(status).Style(s.Width(s.Fill), s.TextColor(muted))
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Button(a.words("Cancel", "取消")).OnClick(func() { open.Set(false) })
			ui.Box().Style(s.Grow(1))
			ui.Show(recording, func() {
				ui.Button(a.words("Stop recording", "停止录音")).OnClick(func() { stop() })
			}, func() {
				ui.Button(a.words("Record", "录音")).Disabled(func() bool { return uploading.Get() || a.recording.Get() }).OnClick(func() {
					ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
					stop = cancel
					ready.Set(false)
					recording.Set(true)
					a.recording.Set(true)
					status.Set(a.words("Recording…", "正在录音…"))
					post := a.mainContext.Post
					a.workers.Go(func() {
						defer cancel()
						raw, d, err := captureVoice(ctx, a.microphone)
						post(func() {
							a.recording.Set(false)
							if !live {
								return
							}
							recording.Set(false)
							if err != nil {
								status.Set(a.words("Check microphone permission and record at least 0.2 seconds.", "请检查麦克风权限，录制至少 0.2 秒。"))
								return
							}
							data = raw
							ready.Set(true)
							status.Set(fmt.Sprintf(a.words("Recorded %.1f seconds", "已录制 %.1f 秒"), d.Seconds()))
						})
					})
				})
			})
			ui.PrimaryButton(a.words("Transcribe", "转写")).Disabled(func() bool { return !ready.Get() || uploading.Get() }).OnClick(func() {
				ctx, cancel := context.WithTimeout(a.ctx, 90*time.Second)
				stop = cancel
				uploading.Set(true)
				status.Set(a.words("Transcribing…", "正在转写…"))
				post := c.Post
				a.workers.Go(func() {
					defer cancel()
					key, err := a.secrets.Get(cfg.ID)
					if errors.Is(err, credentials.ErrNotFound) {
						key, err = "", nil
					}
					var text string
					if err == nil {
						text, err = a.client.Transcribe(ctx, cfg, key, model.ID, data)
					}
					post(func() {
						if !live {
							return
						}
						uploading.Set(false)
						if err != nil {
							status.Set(a.words("Transcription failed. Check your model or retry.", "转写失败，请检查模型或重试。"))
							return
						}
						open.Set(false)
						start, end := input.TextSelection()
						input.ReplaceText(start, end, text)
						input.Focus()
					})
				})
			})
		})
	})
}
