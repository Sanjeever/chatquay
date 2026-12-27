package desktop

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type navEntry struct {
	// Key separates headings, projects and conversation IDs.
	Key string
	// Label is visible text for this row.
	Label string
	// Chat is populated for selectable conversations.
	Chat string
	// Project is populated for project menus.
	Project string
	// Pinned controls the row icon.
	Pinned bool
}

func (a *app) sidebarList(run func(func()) func()) {
	items := ui.NewMemoFunc(func() []navEntry {
		chats, projects := a.chats.Get(), a.projects.Get()
		list := make([]navEntry, 0, len(chats)+len(projects)+3)
		if len(projects) > 0 {
			list = append(list, navEntry{Key: "projects", Label: a.words("Projects", "项目")})
			for _, p := range projects {
				list = append(list, navEntry{Key: "project/" + p.ID, Project: p.ID, Label: p.Name})
			}
		}
		groups := make(map[string][]navEntry)
		var keys []string
		for _, chat := range chats {
			if chat.Archived {
				continue
			}
			key := "recent"
			if chat.Pinned {
				key = "pinned"
			} else if chat.Folder != "" {
				key = "folder/" + chat.Folder
			}
			if _, ok := groups[key]; !ok {
				keys = append(keys, key)
			}
			groups[key] = append(groups[key], navEntry{Key: "chat/" + chat.ID, Label: a.chatTitle(chat.Title), Chat: chat.ID, Pinned: chat.Pinned})
		}
		slices.SortFunc(keys, func(x, y string) int {
			if x == y {
				return 0
			}
			if x == "pinned" || y == "recent" {
				return -1
			}
			if x == "recent" || y == "pinned" {
				return 1
			}
			return strings.Compare(x, y)
		})
		for _, key := range keys {
			label := strings.TrimPrefix(key, "folder/")
			if key == "pinned" {
				label = a.words("Pinned", "置顶")
			}
			if key == "recent" {
				label = a.words("Recent", "最近")
			}
			list = append(list, navEntry{Key: key, Label: label})
			list = append(list, groups[key]...)
		}
		return list
	}, nil)
	list := ui.List(items, func(item navEntry) string { return item.Key }, func(item navEntry, row ui.ListRow) {
		row.Element().Style(s.Padding(0, 12))
		switch {
		case item.Project != "":
			ui.MenuButton(item.Label, func(menu *ui.Menu) {
				menu.Item(a.words("New chat", "新对话")).OnClick(run(func() { a.newChat(item.Project, workspace.Assistant{}) }))
				menu.Item(a.words("Project settings", "项目设置")).OnClick(run(func() { a.openSettings("projects") }))
			}).Style(quiet, s.Width(s.Fill), s.Justify(s.Start), s.SingleLine(true))
		case item.Chat != "":
			icon := chatIcon
			if item.Pinned {
				icon = pinIcon
			}
			active := func() bool { return a.active.Get() != nil && a.active.Get().id == item.Chat }
			ui.ButtonBase().Label(item.Label).AccessSelected(active).
				Style(quiet, s.Width(s.Fill), s.Justify(s.Start), s.Padding(0, 8), s.Gap(8), s.TextColor(muted),
					s.When(active, s.Background(selected), s.TextColor(focus), s.Hover(s.Background(selected)))).
				OnClick(run(func() { a.selectChat(workspace.Chat{ID: item.Chat}, workspace.Anchor{}) })).Children(func() {
				ui.Icon(icon).Style(s.Width(16), s.Height(16), s.NoShrink(true))
				ui.Text(item.Label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(ink)).TooltipTruncated()
				ui.Show(func() bool { return a.running.Has(item.Chat) }, func() {
					current := a.sessions[item.Chat]
					ui.Text(func() string {
						if current.approval.Get() != nil {
							return a.words("Review", "待审批")
						}
						if n := len(current.pending.Get()); n > 0 {
							return fmt.Sprintf(a.words("Queued %d", "排队 %d"), n)
						}
						return a.words("Running", "生成中")
					}).Style(s.NoShrink(true), s.FontSize(11), s.TextColor(focus))
				})
			})
		default:
			ui.Text(item.Label).Style(s.TextColor(muted), s.FontSize(12), s.Padding(12, 8, 3), s.SingleLine(true)).TooltipTruncated()
		}
	}).RowHeight(36)
	list.Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	ui.Watch(func() int {
		active := a.active.Get()
		if active == nil {
			return -1
		}
		return slices.IndexFunc(items.Get(), func(row navEntry) bool { return row.Chat == active.id })
	}, func(i, _ int) {
		if i < 0 {
			return
		}
		// Keep the folder label visible when it fits above the active row.
		visible := int(list.LayoutBounds().H / 36)
		for j := i - 1; j >= 0 && i-j < visible; j-- {
			if items.Peek()[j].Chat == "" {
				list.ScrollTo(j, s.Start)
				return
			}
		}
		list.Reveal(i, 0, 36)
	})
}

func (a *app) organize(ids []string, folder *string, archive *bool, notice *ui.Signal[string], done func(bool)) {
	runJob(a, notice, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, a.store.Organize(ctx, ids, folder, archive)
	}, func(_ struct{}, err error) {
		if done != nil {
			defer done(err == nil)
		}
		if err != nil {
			notice.Set(a.words("Could not update selected chats", "无法更新所选对话"))
			return
		}
		selection := make(map[string]bool, len(ids))
		for _, id := range ids {
			selection[id] = true
		}
		chats := slices.Clone(a.chats.Peek())
		for i := range chats {
			chat := &chats[i]
			if !selection[chat.ID] {
				continue
			}
			if folder != nil {
				chat.Folder = *folder
			}
			if archive != nil {
				chat.Archived = *archive
			}
			if current := a.sessions[chat.ID]; current != nil {
				latest := current.chat.Peek()
				latest.Folder, latest.Archived = chat.Folder, chat.Archived
				current.chat.Set(latest)
			}
		}
		a.sortChats(chats)
	})
}

func (a *app) organizer(panel ui.Element) {
	title := a.words("Manage chats", "管理对话")
	panel.Label(title).Style(s.Width(580), s.MaxWidth(s.Percent(94)), s.Height(s.Percent(85)), s.MaxHeight(640), s.Gap(10))
	archived, busy := ui.NewSignal(false), ui.NewSignal(false)
	term, folder, status := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	selection := ui.NewSet[string]()
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Text(title).Style(s.Grow(1), s.FontSize(17), s.FontWeight(s.Semibold))
		ui.Checkbox(archived, a.words("Archived", "已归档")).Disabled(busy)
		iconButton(a.words("Close", "关闭"), closeIcon).OnClick(func() { a.manageChats.Set(false) })
	})
	label := a.words("Filter by title or folder", "按标题或文件夹筛选")
	ui.TextInput(term).Placeholder(label).Label(label).Style(s.Width(s.Fill)).Focus()
	watchEdits(archived, func(bool) { selection.Clear() })
	watchEdits(term, func(string) { selection.Clear() })
	matches := ui.NewMemoFunc(func() []navEntry {
		filter := strings.ToLower(strings.TrimSpace(term.Get()))
		show := archived.Get()
		var items []navEntry
		for _, chat := range a.chats.Get() {
			if chat.Archived != show {
				continue
			}
			label := a.chatTitle(chat.Title)
			if chat.Folder != "" {
				label = chat.Folder + " / " + label
			}
			if filter == "" || strings.Contains(strings.ToLower(label), filter) {
				items = append(items, navEntry{Key: chat.ID, Label: label})
			}
		}
		return items
	}, nil)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		ui.Button(a.words("Select all", "全选")).Style(quiet).Disabled(busy).OnClick(func() {
			var ids []string
			for _, item := range matches.Peek() {
				ids = append(ids, item.Key)
			}
			selection.Replace(ids...)
		})
		ui.Button(a.words("Clear selection", "取消选择")).Style(quiet).Disabled(busy).OnClick(func() { selection.Clear() })
		ui.Box().Style(s.Grow(1))
		ui.Text(func() string { return fmt.Sprintf(a.words("%d selected", "已选 %d 项"), selection.Len()) }).Style(s.TextColor(muted))
	})
	ui.Show(func() bool { return len(matches.Get()) == 0 }, func() { ui.Text(a.words("No matching chats", "没有匹配的对话")).Style(s.TextColor(muted)) })
	ui.List(matches, func(item navEntry) string { return item.Key }, func(item navEntry, row ui.ListRow) {
		checked := func() bool { return selection.Has(item.Key) }
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.ButtonBase().Role(ui.RoleCheckBox).Checked(checked).Label(item.Label).Style(quiet, s.Grow(1), s.MinWidth(0), s.Justify(s.Start), s.Padding(0, 8), s.Gap(6), s.When(checked, s.Background(selected))).
				Disabled(busy).OnClick(func() { selection.Toggle(item.Key) }).Children(func() {
				ui.Icon(checkIcon).Style(s.Width(16), s.Height(16), s.Radius(4), s.BorderWidth(1), s.BorderColor(controlLine), s.TextColor(s.Transparent), s.When(checked, s.Background(filled), s.TextColor(onFilled)))
				ui.Text(item.Label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).TooltipTruncated()
			})
			ui.Button(a.words("Open", "打开")).Style(quiet).OnClick(func() { a.manageChats.Set(false); a.selectChat(workspace.Chat{ID: item.Key}, workspace.Anchor{}) })
		})
	}).RowHeight(36).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	disabled := func() bool { return busy.Get() || selection.Len() == 0 }
	apply := func(target *string, move *bool) {
		status.Set("")
		busy.Set(true)
		a.organize(selection.PeekKeys(), target, move, status, func(ok bool) {
			busy.Set(false)
			if ok {
				selection.Clear()
			}
		})
	}
	ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(danger)) })
	ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.TextInput(folder).Placeholder(a.words("Folder (blank to remove)", "文件夹（留空移出）")).Label(a.words("Folder", "文件夹")).Style(s.Grow(1), s.MinWidth(0))
		ui.Button(a.words("Move", "移动")).Disabled(disabled).OnClick(func() { value := strings.TrimSpace(folder.Peek()); apply(&value, nil) })
		ui.Button(func() string {
			if archived.Get() {
				return a.words("Unarchive", "取消归档")
			}
			return a.words("Archive", "归档")
		}).Disabled(disabled).OnClick(func() { value := !archived.Peek(); apply(nil, &value) })
	})
}
