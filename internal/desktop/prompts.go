package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode"

	"github.com/Sanjeever/chatquay/internal/generation"
	"github.com/Sanjeever/chatquay/internal/storage"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type promptTemplate struct {
	// Command is the unique shortcut typed after a slash.
	Command string `json:"command"`
	// Body is the editable template before variable expansion.
	Body string `json:"body"`
}

func loadPrompts(ctx context.Context, store *storage.Store) ([]promptTemplate, error) {
	raw, err := store.Setting(ctx, "prompt_library")
	if err != nil || raw == "" {
		return nil, err
	}
	var prompts []promptTemplate
	if json.Unmarshal([]byte(raw), &prompts) != nil {
		return nil, errors.New("invalid prompt library")
	}
	return prompts, nil
}

func (a *app) promptLibrary(c *conversation, input *ui.TextAreaElement) {
	open := ui.NewSignal(false)
	editor := ui.NewSignal[*promptTemplate](nil)
	label := a.words("Prompt library", "提示词库")
	iconButton(label, promptIcon).Disabled(c.preparing).OnClick(func() { open.Set(true) })
	expand := func(body string) string {
		model := c.chat.Peek().Model
		cfg, _ := a.providerFor(model)
		return generation.ExpandVariables(body, generation.Variables{Provider: cfg.Name, Model: model.ID})
	}
	input.OnTextKey(func(k ui.TextKey) bool {
		if k.Key != ui.KeyTab || k.Mods != 0 || input.Composing() || c.preparing.Peek() {
			return false
		}
		text := k.Text()
		pos := strings.LastIndexByte(text, '/')
		if pos < 0 || (pos > 0 && !strings.ContainsRune(" \r\n\t", rune(text[pos-1]))) {
			return false
		}
		command := text[pos+1:]
		for _, p := range a.prompts.Peek() {
			if strings.EqualFold(command, p.Command) {
				k.SetText(text[:pos] + expand(p.Body))
				return true
			}
		}
		return false
	})
	ui.Dialog(open, func(panel ui.Element) {
		panel.Label(label).Style(s.Width(480), s.MaxWidth(s.Percent(94)), s.MaxHeight(s.Percent(92)), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.Grow(1), s.FontSize(17), s.FontWeight(s.Semibold))
			ui.Button(a.words("New prompt", "新建提示词")).OnClick(func() { editor.Set(&promptTemplate{}) })
		})
		query := ui.NewSignal("")
		filter := a.words("Find a prompt", "查找提示词")
		ui.TextInput(query).Placeholder(filter).Label(filter).Style(s.Width(s.Fill)).Focus()
		matches := ui.NewMemoFunc(func() []promptTemplate {
			term := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(query.Get()), "/"))
			var list []promptTemplate
			for _, item := range a.prompts.Get() {
				if strings.Contains(strings.ToLower(item.Command), term) {
					list = append(list, item)
				}
			}
			return list
		}, nil)
		ui.Show(func() bool { return len(matches.Get()) == 0 }, func() {
			ui.Text(func() string {
				if len(a.prompts.Get()) == 0 {
					return a.words("Save a prompt to reuse it in any chat.", "保存提示词后，可在任意对话中使用。")
				}
				return a.words("No matching prompts", "没有匹配的提示词")
			}).Style(s.TextColor(muted))
		})
		ui.List(matches, func(p promptTemplate) promptTemplate { return p }, func(p promptTemplate, row ui.ListRow) {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.ButtonBase().Label("/"+p.Command).Style(quiet, s.Grow(1), s.MinWidth(0), s.Height(48), s.Padding(4, 8)).OnClick(func() {
					if c.preparing.Peek() {
						return
					}
					start, end := input.TextSelection()
					open.Set(false)
					input.ReplaceText(start, end, expand(p.Body))
					input.Focus()
				}).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						ui.Text("/"+p.Command).Style(s.FontWeight(s.Semibold), s.SingleLine(true))
						ui.Text(p.Body).Style(s.FontSize(12), s.TextColor(muted), s.SingleLine(true)).TooltipTruncated()
					})
				})
				iconButton(a.words("Edit prompt", "编辑提示词"), editIcon).OnClick(func() { editor.Set(&p) })
			})
		}).EstimatedRowHeight(48).Style(s.Width(s.Fill), s.Height(func() float32 { return float32(min(5, len(matches.Get())) * 48) }), s.Shrink(1))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(a.words("Type /command then Tab to expand.", "输入 /指令 后按 Tab 展开。")).Style(s.Grow(1), s.TextColor(muted), s.FontSize(12))
			ui.Button(a.words("Close", "关闭")).OnClick(func() { open.Set(false) })
		})
	})
	ui.DialogFor(editor, func(original *promptTemplate, panel ui.Element) {
		panel.Label(label).Style(s.Width(460), s.MaxWidth(s.Percent(94)), s.MaxHeight(s.Percent(94)), s.Gap(10))
		command, body := ui.NewSignal(original.Command), ui.NewSignal(original.Body)
		status := ui.NewSignal("")
		busy := ui.NewSignal(false)
		save := func(remove bool) {
			item := promptTemplate{Command: strings.TrimPrefix(strings.TrimSpace(command.Peek()), "/"), Body: body.Peek()}
			list := slices.DeleteFunc(slices.Clone(a.prompts.Peek()), func(p promptTemplate) bool { return p.Command == original.Command })
			if !remove {
				if item.Command == "" || len(item.Command) > 64 || strings.ContainsAny(item.Command, "/") || strings.IndexFunc(item.Command, unicode.IsSpace) >= 0 || strings.TrimSpace(item.Body) == "" {
					status.Set(a.words("Enter a short command without spaces and a prompt.", "请输入不含空格的简短指令和提示词。"))
					return
				}
				if slices.ContainsFunc(list, func(p promptTemplate) bool { return strings.EqualFold(p.Command, item.Command) }) {
					status.Set(a.words("Command already exists", "指令已存在"))
					return
				}
				list = append(list, item)
			}
			busy.Set(true)
			a.writePrompts(list, func(err error) {
				busy.Set(false)
				if err != nil {
					status.Set(a.words("Could not save the prompt library", "无法保存提示词库"))
					return
				}
				editor.Set(nil)
			})
		}
		inputField(a.words("Command", "指令"), "review", command).Focus()
		textField(a.words("Prompt", "提示词"), body, 3, 8)
		ui.Text("{{date}}  {{time}}  {{timezone}}  {{model}}  {{provider}}").Style(s.FontSize(12), s.TextColor(muted))
		ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(danger)) })
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			if original.Command != "" {
				ui.Button(a.words("Delete", "删除")).Disabled(busy).OnClick(func() {
					a.confirm(a.words("Delete prompt?", "删除提示词？"), "/"+original.Command, func() { save(true) })
				})
			}
			ui.Box().Style(s.Grow(1))
			ui.Button(a.words("Cancel", "取消")).OnClick(func() { editor.Set(nil) })
			ui.PrimaryButton(a.words("Save", "保存")).Disabled(busy).OnClick(func() { save(false) })
		})
	})
}

func (a *app) writePrompts(list []promptTemplate, done func(error)) {
	runJob(a, a.notice, func(ctx context.Context) (struct{}, error) {
		raw, err := json.Marshal(list)
		if err != nil {
			return struct{}{}, err
		}
		return struct{}{}, a.store.SetSetting(ctx, "prompt_library", string(raw))
	}, func(_ struct{}, err error) {
		if err == nil {
			a.prompts.Set(list)
		}
		done(err)
	})
}
