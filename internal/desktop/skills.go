package desktop

import (
	"context"
	"slices"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) skillsPage() {
	type editSkill struct {
		skill workspace.Skill
		body  string
	}
	editor := ui.NewSignal[*editSkill](nil)
	ui.Button(a.words("New skill", "新建技能")).Style(s.AlignSelf(s.Start)).OnClick(func() { editor.Set(&editSkill{}) })
	ui.Text(a.words("Enable skills in conversation or assistant settings. The model sees their names and descriptions and can request full instructions.",
		"在对话或助手设置中启用技能。模型会看到名称和描述，可按需请求完整指令。")).Style(s.Width(s.Fill), s.TextColor(muted))
	ui.Dynamic(func() {
		for _, skill := range a.skills.Get() {
			settingsRow(skill.Name, func() {
				ui.Text(skill.Description).Style(s.SingleLine(true), s.TextColor(muted), s.MaxWidth(s.Percent(45))).TooltipTruncated()
				ui.Button(a.words("Edit", "编辑")).OnClick(func() {
					runJob(a, a.notice, func(ctx context.Context) (string, error) { return a.store.SkillBody(ctx, skill.ID) }, func(body string, err error) {
						if err != nil {
							a.notice.Set(a.words("Could not open skill", "无法打开技能"))
							return
						}
						editor.Set(&editSkill{skill, body})
					})
				})
			})
		}
	})
	ui.DialogFor(editor, func(edit *editSkill, panel ui.Element) {
		panel.Label(a.words("Skill", "技能")).Style(s.Width(506), s.MaxHeight(s.Percent(92)), s.Gap(10))
		name, description, body := ui.NewSignal(edit.skill.Name), ui.NewSignal(edit.skill.Description), ui.NewSignal(edit.body)
		status := ui.NewSignal("")
		busy := ui.NewSignal(false)
		inputField(a.words("Skill name", "技能名称"), "", name).Focus()
		inputField(a.words("When to use", "使用场景"), "", description)
		textField(a.words("Instructions (Markdown)", "指令（Markdown）"), body, 4, 8)
		ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(danger)) })
		apply := func(saved workspace.Skill, remove bool) {
			all := slices.DeleteFunc(slices.Clone(a.skills.Peek()), func(s workspace.Skill) bool { return s.ID == saved.ID })
			if !remove {
				all = append(all, saved)
			}
			a.skills.Set(all)
			editor.Set(nil)
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			if edit.skill.ID != "" {
				ui.Button(a.words("Delete", "删除")).Disabled(busy).OnClick(func() {
					a.confirm(a.words("Delete skill?", "删除技能？"), edit.skill.Name, func() {
						a.write(status, a.words("Could not delete skill", "无法删除技能"), func(ctx context.Context) error { return a.store.DeleteSkill(ctx, edit.skill.ID) }, func() { apply(edit.skill, true) })
					})
				})
			}
			ui.Box().Style(s.Grow(1))
			ui.Button(a.words("Cancel", "取消")).OnClick(func() { editor.Set(nil) })
			ui.PrimaryButton(a.words("Save", "保存")).Disabled(busy).OnClick(func() {
				item := workspace.Skill{ID: edit.skill.ID, Name: strings.TrimSpace(name.Peek()), Description: strings.TrimSpace(description.Peek())}
				text := body.Peek()
				busy.Set(true)
				runJob(a, status, func(ctx context.Context) (workspace.Skill, error) { return a.store.SaveSkill(ctx, item, text) }, func(saved workspace.Skill, err error) {
					busy.Set(false)
					if err != nil {
						status.Set(a.words("Check the unique name, description and instructions (up to 32 KiB).", "请检查名称是否重复，并填写描述和指令（最多 32 KiB）。"))
						return
					}
					apply(saved, false)
				})
			})
		})
	})
}
