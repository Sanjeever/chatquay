package desktop

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"image/color"
	"image/png"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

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
