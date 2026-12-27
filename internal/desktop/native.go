package desktop

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"image/color"
	"image/png"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func workspaceFailure(cause error, smoke bool) error {
	message := "Unable to open the workspace. Check file access and database integrity."
	zh := "无法打开工作区，请检查文件访问权限和数据库完整性。"
	switch {
	case errors.Is(cause, storage.ErrWorkspaceFormat):
		message = "Unsupported workspace format. The original file has been kept. Open a supported ChatQuay workspace or restore a backup to a new file."
		zh = "不支持此工作区格式，原文件已保留。请打开支持的 ChatQuay 工作区，或将备份恢复到新文件。"
	case errors.Is(cause, storage.ErrWorkspaceOpen):
		message = "This workspace is already open. Switch to its existing window."
		zh = "工作区已打开，请切换至已有窗口。"
	}
	safe := errors.New(message)
	if smoke {
		return safe
	}
	mygo.App.WhenReady(func() {
		title, quit, choose := "Cannot open workspace", "Quit", "Choose workspace…"
		langs := mygo.App.PreferredLanguages()
		if strings.HasPrefix(mygo.App.Locale(), "zh") || len(langs) > 0 && strings.HasPrefix(langs[0], "zh") {
			message = zh
			title, quit, choose = "无法打开工作区", "退出", "选择工作区…"
		}
		var win *mygo.Window
		win = mygo.NewWindow(mygo.WindowOptions{Title: "ChatQuay", Width: 490, Height: 248, MinWidth: 420, MinHeight: 240, Content: ui.View(func() {
			setupThemes(ui.Current())
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Background(canvas)).Children(func() {
				ui.Text(title).Style(s.FontSize(19), s.FontWeight(s.Semibold))
				ui.Text(message).Style(s.Width(s.Fill), s.LineHeight(1.5), s.TextColor(muted))
				ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.End), s.Justify(s.End), s.Gap(8)).Children(func() {
					ui.Button(quit).OnClick(func() { mygo.App.Quit() })
					ui.PrimaryButton(choose).OnClick(func() {
						go func() {
							paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: choose})
							if err == nil && len(paths) == 0 {
								return
							}
							if err == nil {
								err = storage.Validate(context.Background(), paths[0])
							}
							if err != nil {
								mygo.Dialog.Message(mygo.MessageOptions{Parent: win, Type: mygo.MessageError, Message: title})
								return
							}
							mygo.App.Relaunch("--workspace", paths[0])
						}()
					})
				})
			})
		})})
		win.OnClosed(func() { mygo.App.Quit() })
		mygo.App.OnSecondInstance(func([]string, string) { win.Show(); win.Focus() })
		win.Show()
		win.Focus()
	})
	return errors.Join(safe, mygo.App.Run())
}

// MyGo keys the launch lock by app name. Separate workspaces and isolated
// profiles must not receive another workspace's activation.
func lockInstance(path string) (bool, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return false, err
	}
	if runtime.GOOS == "windows" {
		abs = strings.ToLower(abs)
	}
	id := sha256.Sum256([]byte(abs))
	mygo.App.SetName(fmt.Sprintf("ChatQuay-%x", id[:12]))
	defer mygo.App.SetName("ChatQuay")
	return mygo.App.RequestSingleInstanceLock(), nil
}

func (a *app) desktopItems() []*mygo.MenuItem {
	action := func(id, label string, run func()) *mygo.MenuItem {
		return &mygo.MenuItem{ID: id, Label: label, Click: func(*mygo.MenuItem, *mygo.Window) { run() }}
	}
	return []*mygo.MenuItem{
		action("show", a.words("Show ChatQuay", "显示 ChatQuay"), a.openMain),
		action("quick", a.words("Quick Chat", "快捷聊天"), a.toggleCompanion),
		action("new", a.words("New chat", "新对话"), func() { a.openMain(); a.newChat("", workspace.Assistant{}) }),
		action("images", a.words("Images", "图片"), func() { a.openMain(); a.settings.Set(false); a.images.open.Set(true) }),
		mygo.Separator(),
		action("settings", a.words("Settings…", "设置…"), func() { a.openSettings("preferences") }),
	}
}

func (a *app) trayMenu() *mygo.Menu {
	return mygo.NewMenu(append(a.desktopItems(), mygo.Separator(), &mygo.MenuItem{ID: "quit", Label: a.words("Quit ChatQuay", "退出 ChatQuay"), Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }}))
}

func (a *app) updateNativeMenus() {
	items := []*mygo.MenuItem{
		{Label: a.words("Chat", "对话"), Submenu: append(a.desktopItems(), mygo.Separator(), &mygo.MenuItem{Role: mygo.RoleClose})},
		{Role: mygo.RoleEditMenu}, {Role: mygo.RoleViewMenu}, {Role: mygo.RoleWindowMenu},
	}
	if runtime.GOOS == "darwin" {
		items = append([]*mygo.MenuItem{{Role: mygo.RoleAppMenu}}, items...)
	} else {
		items[0].Submenu = append(items[0].Submenu, mygo.Separator(), &mygo.MenuItem{Role: mygo.RoleQuit})
	}
	mygo.App.SetMenu(mygo.NewMenu(items))
	if a.tray != nil {
		a.tray.SetMenu(a.trayMenu())
	}
	if a.companion != nil {
		a.companion.SetTitle(a.words("Quick Chat", "快捷聊天"))
	}
}

func (a *app) setupTray() {
	if !a.showTray.Peek() {
		if a.tray != nil {
			a.tray.Destroy()
			a.tray = nil
		}
		return
	}
	if a.tray != nil {
		return
	}
	var icon bytes.Buffer
	err := png.Encode(&icon, brandIcon.Image(36, 36, color.Black))
	if err == nil {
		a.tray, err = mygo.NewTray(mygo.TrayOptions{ID: "chatquay", Icon: icon.Bytes(), IconIsTemplate: true, ToolTip: "ChatQuay", Menu: a.trayMenu()})
	}
	if err != nil {
		a.notice.Set(a.words("Could not create tray icon", "无法创建托盘图标"))
	}
}

func (a *app) desktopPreferences() {
	toggle := func(label, key string, on *ui.Signal[bool], apply func()) {
		settingsRow(label, func() {
			ui.Switch(on, "").Label(label)
			watchEdits(on, func(value bool) {
				state := "off"
				if value {
					state = "on"
				}
				if apply != nil {
					apply()
				}
				a.savePreference(key, state)
			})
		})
	}
	toggle(a.words("Show tray icon", "显示托盘图标"), "tray", a.showTray, a.setupTray)
	toggle(a.words("Open an empty chat on launch", "启动时打开空白对话"), "new_on_launch", a.newOnLaunch, nil)
	toggle(a.words("Notify on background replies", "后台回复通知"), "notifications", a.notifications, nil)
}

func (a *app) notifyReply(current *conversation, status workspace.Status) {
	if !a.notifications.Peek() || a.quitting {
		return
	}
	if a.active.Peek() == current && ((a.main != nil && a.main.IsFocused() && !a.settings.Peek()) || (a.companion != nil && a.companion.IsFocused())) {
		return
	}
	body := a.words("A reply is ready.", "回复已完成。")
	if status == workspace.Failed {
		body = a.words("A reply could not be completed.", "有一条回复未能完成。")
	}
	id := current.id
	n := mygo.NewNotification(mygo.NotificationOptions{ID: "reply-" + id, Title: "ChatQuay", Body: body, Silent: true})
	n.OnClick(func() {
		a.openMain()
		for _, chat := range a.chats.Peek() {
			if chat.ID == id {
				a.selectChat(chat, workspace.Anchor{})
				break
			}
		}
	})
	post := a.mainContext.Post
	a.workers.Go(func() {
		ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
		defer cancel()
		if err := n.ShowContext(ctx); err != nil && a.ctx.Err() == nil {
			post(func() {
				a.notice.Set(a.words("Could not deliver notification. Check system permissions.", "通知发送失败，请检查系统权限。"))
			})
		}
	})
}
