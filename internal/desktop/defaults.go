package desktop

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/Sanjeever/chatquay/internal/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type modelRef struct {
	// Provider identifies the configured destination, never its credentials.
	Provider string `json:"provider_id"`
	// ID is the provider model or deployment name.
	ID string `json:"model_id"`
}

func (m modelRef) model() workspace.Model { return workspace.Model{ID: m.ID, ProviderID: m.Provider} }

type modelDefaults struct {
	// Chat selects the model for new chats without an assistant preference.
	Chat modelRef `json:"chat"`
	// Title receives excerpts of the first question and reply.
	Title modelRef `json:"title"`
	// Summary receives conversation text for manual and automatic summaries.
	Summary modelRef `json:"summary"`
	// Image selects the model for explicit image generation and edit requests.
	Image modelRef `json:"image"`
	// Embedding is offered for explicit document indexing and semantic retrieval.
	Embedding modelRef `json:"embedding"`
	// Voice receives recordings only after the user chooses Transcribe.
	Voice modelRef `json:"voice"`
	// Writing receives explicit translation or proofreading requests.
	Writing modelRef `json:"writing"`
	// DisableTitles keeps local titles without making naming requests.
	DisableTitles bool `json:"disable_titles"`
}

func (a *app) defaultModelsPage() {
	busy := ui.NewSignal(false)
	titles := ui.NewSignal(!a.defaults.Peek().DisableTitles)
	save := func(next modelDefaults) {
		busy.Set(true)
		a.notice.Set("")
		runJob(a, a.notice, func(ctx context.Context) (struct{}, error) {
			data, err := json.Marshal(next)
			if err != nil {
				return struct{}{}, err
			}
			return struct{}{}, a.store.SetSetting(ctx, "model_defaults", string(data))
		}, func(_ struct{}, err error) {
			busy.Set(false)
			if err != nil {
				titles.Set(!a.defaults.Peek().DisableTitles)
				a.notice.Set(a.words("Could not save model preferences", "无法保存默认模型"))
				return
			}
			a.defaults.Set(next)
		})
	}
	row := func(label, fallback string, field func(*modelDefaults) *modelRef) {
		current := func() modelRef { d := a.defaults.Get(); return *field(&d) }
		update := func(m workspace.Model) {
			d := a.defaults.Peek()
			*field(&d) = modelRef{Provider: m.ProviderID, ID: m.ID}
			save(d)
		}
		settingsRow(label, func() {
			ui.Button(func() string {
				m := current()
				if m.ID == "" {
					return fallback
				}
				providers := a.providers.Get()
				i := slices.IndexFunc(providers, func(p workspace.Provider) bool { return p.ID == m.Provider })
				if i < 0 {
					return a.words("Unavailable", "不可用") + " / " + m.ID
				}
				return providers[i].Name + " / " + m.ID
			}).Label(label).Style(s.MaxWidth(s.Percent(60)), s.SingleLine(true)).TooltipTruncated().Disabled(busy).OnClick(func() {
				a.modelChoice.Set(&modelSelection{initial: ui.Untrack(current).model(), choose: update})
			})
			ui.Show(func() bool { return current().ID != "" }, func() {
				iconButton(a.words("Reset ", "重置")+label, closeIcon).Disabled(busy).OnClick(func() { update(workspace.Model{}) })
			})
		})
	}
	row(a.words("New chats", "新对话"), a.words("Last used", "上次使用"), func(d *modelDefaults) *modelRef { return &d.Chat })
	row(a.words("Summaries", "摘要"), a.words("Chat model", "对话模型"), func(d *modelDefaults) *modelRef { return &d.Summary })
	row(a.words("Images", "图片"), a.words("Choose model", "选择模型"), func(d *modelDefaults) *modelRef { return &d.Image })
	row(a.words("Embeddings", "向量模型"), a.words("Choose model", "选择模型"), func(d *modelDefaults) *modelRef { return &d.Embedding })
	row(a.words("Voice input", "语音输入"), a.words("Choose model", "选择模型"), func(d *modelDefaults) *modelRef { return &d.Voice })
	row(a.words("Writing", "写作"), a.words("Chat model", "对话模型"), func(d *modelDefaults) *modelRef { return &d.Writing })
	settingsRow(a.words("Generate titles", "自动生成标题"), func() {
		ui.Switch(titles, "").Label(a.words("Generate titles", "自动生成标题")).Disabled(busy)
		watchEdits(titles, func(enabled bool) {
			d := a.defaults.Peek()
			if d.DisableTitles == enabled {
				d.DisableTitles = !enabled
				save(d)
			}
		})
	})
	ui.Show(func() bool { return !a.defaults.Get().DisableTitles }, func() {
		row(a.words("Chat titles", "对话标题"), a.words("Chat model", "对话模型"), func(d *modelDefaults) *modelRef { return &d.Title })
	})
	ui.Text(a.words("Title and summary requests send conversation excerpts to the selected providers.",
		"生成标题和摘要时，会将对话片段发送给对应的服务商。")).Style(s.Width(s.Fill), s.TextColor(muted))
}
