package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	keyNewChat = iota
	keySearch
	keySettings
	keyModel
	keyImages
	keyManage
	keyCount
)

type shortcutMap [keyCount]ui.KeyShortcut

var commands = [keyCount]struct{ key, en, zh, initial string }{
	keyNewChat:  {"new_chat", "New chat", "新对话", "CmdOrCtrl+N"},
	keySearch:   {"search", "Search", "搜索", "CmdOrCtrl+K"},
	keySettings: {"settings", "Settings", "设置", "CmdOrCtrl+Comma"},
	keyModel:    {"model", "Choose model", "选择模型", "CmdOrCtrl+Shift+M"},
	keyImages:   {"images", "Images", "图片", ""},
	keyManage:   {"organize", "Manage chats", "管理对话", ""},
}

func readShortcuts(raw string) (shortcutMap, error) {
	var out shortcutMap
	var custom map[string]string
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &custom); err != nil {
			return out, err
		}
	}
	for i, cmd := range commands {
		value, ok := custom[cmd.key]
		if !ok {
			value = cmd.initial
		}
		key, err := ui.ParseKeyShortcut(value)
		if err != nil {
			return out, err
		}
		out[i] = key
	}
	return out, nil
}

func (a *app) bindShortcut(index int, action func()) {
	ui.Dynamic(func() {
		key := a.shortcuts.Get()[index]
		if !key.IsZero() {
			ui.Shortcut(key.Mods, key.Key, action)
		}
	})
}

func (a *app) conflict(index int, key ui.KeyShortcut, keys shortcutMap) error {
	if key.IsZero() {
		return nil
	}
	for i, v := range keys {
		if index != i && key == v {
			return fmt.Errorf(a.words("Already used by %s", "已用于%s"), a.words(commands[i].en, commands[i].zh))
		}
	}
	if key.Mods == ui.Cmd && (key.Key == ui.KeyW || key.Key == ui.KeyEnter) {
		return errors.New(a.words("Reserved for closing or sending", "该组合用于关闭窗口或发送消息"))
	}
	if index >= 0 {
		global, err := ui.ParseKeyShortcut(a.hotkey.Peek())
		if err == nil && global == key {
			return errors.New(a.words("Already used for Quick Chat", "该组合已用于快捷聊天"))
		}
	}
	return nil
}

func (a *app) shortcutsPage() {
	keys := a.shortcuts.Peek()
	var fields [keyCount]*ui.Signal[ui.KeyShortcut]
	busy := ui.NewSignal(false)
	values := func() shortcutMap {
		var v shortcutMap
		for i, field := range fields {
			v[i] = field.Peek()
		}
		return v
	}
	for i, cmd := range commands {
		label := a.words(cmd.en, cmd.zh)
		fields[i] = ui.NewSignal(keys[i])
		settingsRow(label, func() {
			ui.ShortcutRecorder(fields[i]).Label(label).Placeholder(a.words("Record shortcut", "录制快捷键")).Validate(func(key ui.KeyShortcut) error {
				return a.conflict(i, key, values())
			}).Disabled(busy)
		})
	}
	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.Button(a.words("Restore defaults", "恢复默认值")).Disabled(busy).OnClick(func() {
			defaults, err := readShortcuts("")
			if err != nil {
				a.notice.Set(a.words("Could not load defaults", "无法加载默认值"))
				return
			}
			for i, field := range fields {
				field.Set(defaults[i])
			}
		})
		ui.PrimaryButton(a.words("Apply shortcuts", "应用快捷键")).Disabled(busy).OnClick(func() {
			next := values()
			custom := map[string]string{}
			for i, key := range next {
				if err := a.conflict(i, key, next); err != nil {
					a.notice.Set(err.Error())
					return
				}
				custom[commands[i].key] = key.Accelerator()
			}
			busy.Set(true)
			runJob(a, a.notice, func(ctx context.Context) (struct{}, error) {
				data, err := json.Marshal(custom)
				if err != nil {
					return struct{}{}, err
				}
				return struct{}{}, a.store.SetSetting(ctx, "shortcuts", string(data))
			}, func(_ struct{}, err error) {
				busy.Set(false)
				if err != nil {
					a.notice.Set(a.words("Could not save shortcuts", "无法保存快捷键"))
					return
				}
				a.notice.Set("")
				a.shortcuts.Set(next)
			})
		})
	})
}
