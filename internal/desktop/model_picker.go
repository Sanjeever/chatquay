package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type listedModel struct {
	model      workspace.Model
	provider   string
	capability workspace.ModelCapability
	known      bool
}

func (a *app) capabilityLabel(provider string, capability workspace.ModelCapability, known bool) string {
	if !known {
		return provider
	}
	parts := []string{provider}
	if capability.Context > 0 {
		parts = append(parts, compactTokens(capability.Context)+a.words(" ctx", " 上下文"))
	}
	if capability.Vision != nil && *capability.Vision {
		parts = append(parts, a.words("vision", "视觉"))
	}
	if capability.Tools != nil && *capability.Tools {
		parts = append(parts, a.words("tools", "工具"))
	}
	if capability.Reasoning != nil && *capability.Reasoning {
		parts = append(parts, a.words("reasoning", "推理"))
	}
	return strings.Join(parts, " · ")
}

const modelRowHeight = 46

func (a *app) toggleFavorite(model workspace.Model) {
	if a.savingFavorites.Peek() {
		return
	}
	items := a.favorites.PeekKeys()
	if i := slices.Index(items, model); i >= 0 {
		items = slices.Delete(items, i, i+1)
	} else {
		items = append(items, model)
	}
	a.savingFavorites.Set(true)
	runJob(a, a.notice, func(ctx context.Context) (struct{}, error) {
		refs := make([]modelRef, 0, len(items))
		for _, m := range items {
			refs = append(refs, modelRef{Provider: m.ProviderID, ID: m.ID})
		}
		data, err := json.Marshal(refs)
		if err != nil {
			return struct{}{}, err
		}
		return struct{}{}, a.store.SetSetting(ctx, "favorite_models", string(data))
	}, func(_ struct{}, err error) {
		a.savingFavorites.Set(false)
		if err != nil {
			a.notice.Set(a.words("Could not save favorites", "无法保存收藏"))
			return
		}
		a.favorites.Replace(items...)
	})
}

func (a *app) composerModel(current *conversation, addProvider func()) {
	open := ui.NewSignal(false)
	manual := ui.NewSignal(false)
	setup := func() bool { return addProvider != nil && len(a.providers.Get()) == 0 }
	value := func() workspace.Model { return current.chat.Get().Model }
	label := func() string {
		if setup() {
			return a.words("Add your first provider", "添加首个服务商")
		}
		if model := value(); model.ID != "" {
			return model.ID
		}
		return a.words("Choose model", "选择模型")
	}
	choose := func(model workspace.Model) {
		chat := current.chat.Peek()
		if model != chat.Model {
			chat.Model = model
			a.updateChat(current, chat)
		}
	}
	disabled := func() bool { return current.preparing.Get() || current.savingModel.Get() > 0 }
	trigger := ui.ButtonBase().Label(label).Tooltip(label).
		Style(quiet, s.MaxWidth(220), s.MinWidth(64), s.Padding(0, 10), s.Gap(6), s.Shrink(1), s.Overflow(s.Clip),
			s.FontSize(13), s.FontWeight(s.Medium), s.When(setup, s.Background(surface), s.BorderColor(line), s.BorderWidth(1)),
			s.When(open, s.Background(hover))).
		Disabled(disabled).OnClick(func() {
		if ui.Untrack(setup) {
			addProvider()
			return
		}
		open.Set(!open.Peek())
	}).
		Children(func() {
			ui.Icon(func() *ui.SVG {
				if setup() {
					return addIcon
				}
				return modelIcon
			}).Style(s.Width(16), s.Height(16), s.NoShrink(true))
			ui.Text(label).Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true)).TooltipTruncated()
			ui.Icon(chevronIcon).Hidden(setup).Style(s.Width(14), s.Height(14), s.TextColor(muted), s.NoShrink(true))
		})
	a.bindShortcut(keyModel, func() {
		if !ui.Untrack(disabled) {
			open.Set(true)
		}
	})
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		panel.Label(a.words("Choose model", "选择模型")).Style(popupPanel, popupMotion(), s.Width(270))
		a.modelChoices(value, func(model workspace.Model) {
			open.Set(false)
			choose(model)
		}, func() { open.Set(false); manual.Set(true) }, func() { open.Set(false) })
	}, ui.Placement{Side: ui.SideTop, Align: s.End, Offset: 7})
	a.customModelDialog(manual, value, choose)
}

func (a *app) modelDialog(open *ui.Signal[bool], value func() workspace.Model, choose func(workspace.Model), dismiss func()) {
	manual := ui.NewSignal(false)
	ui.Watch(func() bool { return open.Get() || manual.Get() }, func(visible, _ bool) {
		if !visible {
			dismiss()
		}
	})
	ui.Dialog(open, func(panel ui.Element) {
		panel.Label(a.words("Choose model", "选择模型")).Style(s.Width(360), popupMotion())
		a.modelChoices(value, func(model workspace.Model) {
			open.Set(false)
			choose(model)
		}, func() { open.Set(false); manual.Set(true) }, func() { open.Set(false) })
	})
	a.customModelDialog(manual, value, choose)
}

func (a *app) modelChoices(value func() workspace.Model, pick func(workspace.Model), custom, close func()) {
	c := ui.Current()
	hasProviders := func() bool { return len(a.providers.Get()) != 0 }
	ui.Show(hasProviders, func() {
		query := ui.NewSignal("")
		highlight := ui.NewSignal(ui.Untrack(value))
		all := ui.NewMemoFunc(func() []listedModel {
			current := value()
			var items []listedModel
			seen := make(map[workspace.Model]bool)
			favorites := a.favorites.Keys()
			for _, provider := range a.providers.Get() {
				models := provider.Models
				for _, m := range favorites {
					if m.ProviderID == provider.ID && !slices.Contains(models, m.ID) {
						models = append(slices.Clone(models), m.ID)
					}
				}
				if current.ProviderID == provider.ID && current.ID != "" && !slices.Contains(models, current.ID) {
					models = append(slices.Clone(models), current.ID)
				}
				for _, name := range models {
					model := workspace.Model{ID: name, ProviderID: provider.ID}
					if !seen[model] {
						capability, known := provider.Capabilities[name]
						items = append(items, listedModel{model: model, provider: provider.Name, capability: capability, known: known})
						seen[model] = true
					}
				}
			}
			slices.SortStableFunc(items, func(x, y listedModel) int {
				left, right := a.favorites.PeekHas(x.model), a.favorites.PeekHas(y.model)
				if left == right {
					return 0
				}
				if left {
					return -1
				}
				return 1
			})
			return items
		}, nil)
		items := ui.NewMemoFunc(func() []listedModel {
			term := strings.ToLower(strings.TrimSpace(query.Get()))
			models := all.Get()
			if term == "" {
				return models
			}
			var matches []listedModel
			for _, item := range models {
				if strings.Contains(strings.ToLower(item.model.ID), term) || strings.Contains(strings.ToLower(item.provider), term) {
					matches = append(matches, item)
				}
			}
			return matches
		}, nil)
		index := func(matches []listedModel, model workspace.Model) int {
			return slices.IndexFunc(matches, func(item listedModel) bool { return item.model == model })
		}
		choose := func() {
			matches := items.Peek()
			if len(matches) > 0 {
				pick(matches[max(0, index(matches, highlight.Peek()))].model)
			}
		}
		label := a.words("Filter models", "筛选模型")
		input := ui.TextInput(query).Placeholder(label).OnSubmit(choose)
		input.Label(label).Style(s.Width(s.Fill), s.MinHeight(32), s.Padding(5, 8)).Focus()
		list := ui.List(items, func(item listedModel) workspace.Model { return item.model },
			func(item listedModel, row ui.ListRow) {
				detail := a.capabilityLabel(item.provider, item.capability, item.known)
				row.Element().Label(item.model.ID + ", " + detail).OnClick(func() { pick(item.model) })
				ui.Row().Style(s.Width(s.Fill), s.Padding(5, 8), s.Align(s.Center), s.Gap(8)).Children(func() {
					starred := func() bool { return a.favorites.Has(item.model) }
					favoriteLabel := func() string {
						if starred() {
							return a.words("Remove favorite ", "取消收藏 ") + item.model.ID
						}
						return a.words("Favorite ", "收藏 ") + item.model.ID
					}
					ui.ButtonBase().Label(favoriteLabel).Tooltip(favoriteLabel).Checked(starred).Disabled(a.savingFavorites).
						Style(quiet, s.MinHeight(28), s.Width(28), s.Height(28), s.NoShrink(true), s.TextColor(muted), s.When(starred, s.TextColor(focus))).
						OnClick(func() { a.toggleFavorite(item.model) }).Children(func() {
						ui.Icon(func() *ui.SVG {
							if starred() {
								return starFilledIcon
							}
							return starIcon
						}).Style(s.Width(15), s.Height(15))
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
						ui.Text(item.model.ID).Style(s.NoWrap(true)).TooltipTruncated()
						ui.Text(detail).Style(s.NoWrap(true), s.TextColor(muted), s.FontSize(12))
					})
					ui.Show(func() bool { return item.model == value() }, func() {
						ui.Icon(checkIcon).Style(s.Width(16), s.Height(16), s.TextColor(focus))
					})
				})
			}).EstimatedRowHeight(modelRowHeight).Select(highlight).OnActivate(func(item listedModel) { pick(item.model) })
		list.Label(a.words("Models", "模型")).Hidden(func() bool { return len(items.Get()) == 0 }).
			Style(s.Width(s.Fill), s.Height(func() float32 {
				return min(float32(len(items.Get())*modelRowHeight), max(2*modelRowHeight, min(6*modelRowHeight, c.Size().Get().Height-160)))
			}))
		if pos := index(items.Peek(), ui.Untrack(value)); pos >= 0 {
			list.ScrollTo(pos, s.Start)
		}
		watchEdits(query, func(_ string) {
			if matches := items.Peek(); len(matches) > 0 {
				highlight.Set(matches[0].model)
				list.ScrollTo(0, s.Start)
			} else {
				highlight.Set(workspace.Model{})
			}
		})
		input.OnKey(func(event ui.KeyEvent) bool {
			if input.Composing() || event.Key != ui.KeyUp && event.Key != ui.KeyDown {
				return false
			}
			matches := items.Peek()
			if len(matches) > 0 {
				pos := index(matches, highlight.Peek())
				next := min(pos+1, len(matches)-1)
				if event.Key == ui.KeyUp {
					next = max(pos-1, 0)
				}
				highlight.Set(matches[next].model)
				list.Reveal(next, 0, modelRowHeight)
			}
			return true
		})
		ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
			ui.Text(func() string {
				if strings.TrimSpace(query.Get()) == "" {
					return a.words("No models listed", "暂无已配置模型")
				}
				return a.words("No matching models", "没有匹配的模型")
			}).Style(s.TextColor(muted), s.Padding(8))
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(line))
		navButton(a.words("Enter model ID…", "输入模型 ID…"), addIcon, "").OnClick(custom)
	}, func() {
		navButton(a.words("Add provider", "添加服务商"), addIcon, "").OnClick(func() {
			close()
			if a.companion != nil {
				a.companion.Hide()
			}
			a.openSettings("providers")
		}).Focus()
	})
}

func (a *app) customModelDialog(open *ui.Signal[bool], value func() workspace.Model, choose func(workspace.Model)) {
	ui.Dialog(open, func(panel ui.Element) {
		title := a.words("Enter model ID", "输入模型 ID")
		panel.Label(title).Style(s.Width(370), popupMotion())
		providers := a.providers.Peek()
		if len(providers) == 0 {
			ui.Button(a.words("Close", "关闭")).OnClick(func() { open.Set(false) })
			return
		}
		current := ui.Untrack(value)
		names := make([]string, len(providers))
		counts := make(map[string]int)
		for _, p := range providers {
			counts[p.Name]++
		}
		selected := 0
		for i, p := range providers {
			names[i] = p.Name
			if counts[p.Name] > 1 {
				names[i] = fmt.Sprintf("%s (%d)", p.Name, i+1)
			}
			if current.ProviderID == p.ID {
				selected = i
			}
		}
		ui.Text(title).Style(s.FontSize(17), s.FontWeight(s.Semibold))
		provider := ui.NewSignal(names[selected])
		settingsRow(a.words("Provider", "服务商"), func() {
			ui.Select(provider, names).Label(a.words("Provider", "服务商")).Style(s.MaxWidth(190))
		})
		id := ui.NewSignal(current.ID)
		valid := func() bool { return strings.TrimSpace(id.Get()) != "" }
		finish := func() {
			selected := slices.Index(names, provider.Peek())
			if selected >= 0 && ui.Untrack(valid) {
				open.Set(false)
				choose(workspace.Model{ProviderID: providers[selected].ID, ID: strings.TrimSpace(id.Peek())})
			}
		}
		inputField(a.words("Model ID", "模型 ID"), "model-id", id).OnSubmit(finish).Focus()
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(a.words("Cancel", "取消")).Style(quiet).OnClick(func() { open.Set(false) })
			ui.PrimaryButton(a.words("Use model", "使用模型")).Style(filledButton).
				Disabled(func() bool { return !valid() }).OnClick(finish)
		})
	})
}
