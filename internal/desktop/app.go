package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/Sanjeever/chatquay/assets"
	"github.com/Sanjeever/chatquay/internal/credentials"
	"github.com/Sanjeever/chatquay/internal/generation"
	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/tools"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/audiocapture"
	"github.com/egoist/mygo/ui"
)

type app struct {
	store   *storage.Store
	secrets credentials.Store
	client  *provider.Client
	gen     *generation.Service
	work    chan func()
	workers sync.WaitGroup
	ctx     context.Context
	cancel  context.CancelFunc

	main, companion *mygo.Window
	tray            *mygo.Tray
	showTray        *ui.Signal[bool]
	newOnLaunch     *ui.Signal[bool]
	notifications   *ui.Signal[bool]
	mainContext     *ui.Context
	mainInput       *ui.TextAreaElement
	panelInput      *ui.TextAreaElement
	quitting        bool
	registered      string
	hotkey          *ui.Signal[string]
	shortcuts       *ui.Signal[shortcutMap]
	hotkeyError     *ui.Signal[bool]
	language        *ui.Signal[string]
	theme           *ui.Signal[string]
	reading         *ui.Signal[readingOptions]
	sendWithEnter   *ui.Signal[bool]
	attachPastes    *ui.Signal[bool]
	settings        *ui.Signal[bool]
	configPage      *ui.Signal[string]
	edit            *ui.Signal[*textEdit]
	preview         *ui.Signal[*workspace.Attachment]
	artifact        *ui.Signal[*artifact]
	textTask        *ui.Signal[*textTask]
	images          *imageStudio
	microphone      audiocapture.Backend
	recording       *ui.Signal[bool]
	modelChoice     *ui.Signal[*modelSelection]
	chatOptions     *ui.Signal[*workspace.Assistant]
	versions        *ui.Signal[*branchSelection]
	notice          *ui.Signal[string]
	restored        *ui.Signal[string]
	toolConfig      *ui.Signal[tools.Config]
	chats           *ui.Signal[[]workspace.Chat]
	running         *ui.Set[string]
	manageChats     *ui.Signal[bool]
	providers       *ui.Signal[[]workspace.Provider]
	defaults        *ui.Signal[modelDefaults]
	favorites       *ui.Set[workspace.Model]
	savingFavorites *ui.Signal[bool]
	assistants      *ui.Signal[[]workspace.Assistant]
	projects        *ui.Signal[[]workspace.Project]
	libraries       *ui.Signal[[]storage.Library]
	skills          *ui.Signal[[]workspace.Skill]
	active          *ui.Signal[*conversation]
	sessions        map[string]*conversation
	navigation      uint64
	memory          *ui.Signal[string]
	prompts         *ui.Signal[[]promptTemplate]
	imported        *ui.Signal[string]
}

type conversation struct {
	id           string
	chat         *ui.Signal[workspace.Chat]
	draft        *ui.Signal[string]
	attachments  *ui.Signal[[]workspace.Attachment]
	rows         *ui.Signal[[]*messageRow]
	busy         *ui.Signal[bool]
	preparing    *ui.Signal[bool]
	pending      *ui.Signal[[]workspace.Pending]
	paused       *ui.Signal[bool]
	queueWrite   *ui.Signal[bool]
	directory    *ui.Signal[string]
	program      *ui.Signal[string]
	approval     *ui.Signal[*agentApproval]
	savingModel  *ui.Signal[int]
	paging       *ui.Signal[bool]
	summarizing  *ui.Signal[bool]
	stopSummary  context.CancelFunc
	exporting    *ui.Signal[bool]
	stopExport   context.CancelFunc
	summaryDraft *ui.Signal[*workspace.Summary]
	more         *ui.Signal[bool]
	newer        *ui.Signal[bool]
	notice       *ui.Signal[string]
	jump         *ui.Signal[workspace.Anchor]
	draftDirty   bool
	draftEpoch   uint64
	anchor       workspace.Anchor
	panelAnchor  workspace.Anchor
	visited      uint64
	liveReply    *messageRow
	pageRequest  uint64
}

type messageRow struct {
	id       int64
	message  *ui.Signal[workspace.Message]
	toolOpen map[string]*ui.Signal[bool]
}

func newRow(m workspace.Message) *messageRow {
	return &messageRow{id: m.ID, message: ui.NewSignalFunc(m, nil), toolOpen: make(map[string]*ui.Signal[bool])}
}

func newConversation(c workspace.Chat, d workspace.Draft, messages []workspace.Message, anchor workspace.Anchor) *conversation {
	rows := make([]*messageRow, 0, len(messages))
	for _, m := range messages {
		rows = append(rows, newRow(m))
	}
	return &conversation{
		exporting: ui.NewSignal(false),
		id:        c.ID, chat: ui.NewSignalFunc(c, nil), draft: ui.NewSignal(d.Text), attachments: ui.NewSignalFunc(d.Attachments, nil),
		rows: ui.NewSignalFunc(rows, nil), busy: ui.NewSignal(false), preparing: ui.NewSignal(false),
		pending: ui.NewSignalFunc([]workspace.Pending(nil), nil), paused: ui.NewSignal(false), queueWrite: ui.NewSignal(false),
		directory: ui.NewSignal(""), program: ui.NewSignal(""), approval: ui.NewSignal[*agentApproval](nil),
		savingModel: ui.NewSignal(0),
		paging:      ui.NewSignal(false), more: ui.NewSignal(len(rows) > 0 && messages[0].Position > 1), newer: ui.NewSignal(false),
		summarizing:  ui.NewSignal(false),
		summaryDraft: ui.NewSignal[*workspace.Summary](nil),
		notice:       ui.NewSignal(""), jump: ui.NewSignal(workspace.Anchor{}), anchor: anchor,
	}
}

const defaultHotkey = "CmdOrCtrl+Shift+Space"

func Run(path string, smoke bool) error {
	mygo.App.SetName("ChatQuay")
	if err := ui.RegisterFont(assets.Geist, "Geist"); err != nil {
		return err
	}
	if err := ui.RegisterFont(assets.GeistMono, "Geist Mono"); err != nil {
		return err
	}
	profile := os.Getenv("CHATQUAY_DATA_DIR")
	if smoke && (profile == "" || path != "") {
		return errors.New("smoke test requires CHATQUAY_DATA_DIR and a default workspace")
	}
	if profile == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		profile = filepath.Join(dir, "com.chatquay.desktop.go")
	}
	mygo.App.SetPath(mygo.PathUserData, profile)
	create := path == ""
	if create {
		path = filepath.Join(profile, "chatquay-go.sqlite")
	}
	if !smoke {
		primary, err := lockInstance(path)
		if err != nil || !primary {
			return err
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store, err := storage.Open(ctx, path, create)
	if err != nil {
		return workspaceFailure(err, smoke)
	}
	defer store.Close()
	secrets, err := credentials.Open()
	if err != nil {
		return err
	}
	a, err := loadApp(ctx, store, secrets)
	if err != nil {
		return workspaceFailure(err, smoke)
	}
	a.cancel = cancel
	a.workers.Go(func() {
		for job := range a.work {
			job()
		}
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true })
	mygo.App.OnQuitCanceled(func() { a.quitting = false })
	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		if !a.quitting {
			a.openMain()
		}
	})
	mygo.App.OnActivate(func(visible bool) {
		if !visible && !a.quitting {
			a.openMain()
		}
	})
	var smokeResult <-chan error
	mygo.App.WhenReady(func() {
		applyTheme(a.theme.Peek())
		a.openMain()
		a.applyLanguage()
		a.setupTray()
		if smoke {
			smokeResult = checkNativeWindow(a.main)
		} else {
			a.registerHotkey(a.hotkey.Peek())
		}
	})
	err = mygo.App.Run()
	a.cancel()
	a.gen.Close()
	close(a.work)
	a.workers.Wait()
	if a.images.open.Peek() {
		err = errors.Join(err, a.store.SetSetting(context.Background(), "image_draft", a.images.prompt.Peek()))
	}
	for _, chat := range a.sessions {
		if chat.draftDirty {
			// Read signals on the main goroutine after the event loop ends.
			err = errors.Join(err, a.store.SaveDraft(context.Background(), chat.id,
				workspace.Draft{Text: chat.draft.Peek(), Attachments: chat.attachments.Peek()}))
		}
	}
	if smoke {
		select {
		case result := <-smokeResult:
			err = errors.Join(err, result)
		default:
			err = errors.Join(err, errors.New("native smoke test ended before the first frame"))
		}
	}
	return err
}

func checkNativeWindow(window *mygo.Window) <-chan error {
	result := make(chan error, 1)
	var once sync.Once
	finish := func(err error) {
		once.Do(func() {
			result <- err
			mygo.App.Quit()
		})
	}
	timeout := time.AfterFunc(15*time.Second, func() { finish(errors.New("native window timed out")) })
	window.OnReadyToShow(func() {
		go func() {
			if window.Page() != nil {
				finish(errors.New("expected a native window"))
				return
			}
			png, err := window.CapturePage()
			if len(png) == 0 {
				err = errors.Join(err, errors.New("native window captured no pixels"))
			}
			timeout.Stop()
			finish(err)
		}()
	})
	return result
}

func loadApp(ctx context.Context, s *storage.Store, secrets credentials.Store) (*app, error) {
	a := &app{
		store: s, secrets: secrets, client: provider.New(), ctx: ctx, work: make(chan func(), 64),
		settings: ui.NewSignal(false), configPage: ui.NewSignal("providers"), notice: ui.NewSignal(""),
		edit: ui.NewSignal[*textEdit](nil), modelChoice: ui.NewSignal[*modelSelection](nil), versions: ui.NewSignal[*branchSelection](nil),
		hotkeyError: ui.NewSignal(false), active: ui.NewSignal[*conversation](nil), sessions: make(map[string]*conversation),
	}
	a.gen = generation.New(s, secrets, a.client)
	tray, err := s.Setting(ctx, "tray")
	if err != nil {
		return nil, err
	}
	notifications, err := s.Setting(ctx, "notifications")
	if err != nil {
		return nil, err
	}
	a.showTray = ui.NewSignal(tray != "off")
	startup, err := s.Setting(ctx, "new_on_launch")
	if err != nil {
		return nil, err
	}
	a.newOnLaunch = ui.NewSignal(startup == "on")
	a.notifications = ui.NewSignal(notifications == "on")
	a.chatOptions = ui.NewSignal[*workspace.Assistant](nil)
	a.preview = ui.NewSignal[*workspace.Attachment](nil)
	a.artifact = ui.NewSignal[*artifact](nil)
	a.textTask = ui.NewSignal[*textTask](nil)
	a.restored = ui.NewSignal("")
	a.imported = ui.NewSignal("")
	raw, err := s.Setting(ctx, "tools")
	if err != nil {
		return nil, err
	}
	cfg, err := tools.Decode(raw)
	if err != nil {
		return nil, err
	}
	a.toolConfig = ui.NewSignalFunc(cfg, nil)
	a.manageChats = ui.NewSignal(false)
	a.running = ui.NewSet[string]()
	chats, err := s.ChatIndex(ctx)
	if err != nil {
		return nil, err
	}
	providers, err := s.Providers(ctx)
	if err != nil {
		return nil, err
	}
	assistants, err := s.Assistants(ctx)
	if err != nil {
		return nil, err
	}
	projects, err := s.Projects(ctx)
	if err != nil {
		return nil, err
	}
	memory, err := s.Setting(ctx, "memory")
	if err != nil {
		return nil, err
	}
	a.memory = ui.NewSignal(memory)
	prompts, err := loadPrompts(ctx, s)
	if err != nil {
		return nil, err
	}
	a.prompts = ui.NewSignalFunc(prompts, nil)
	a.chats, a.providers = ui.NewSignalFunc(chats, nil), ui.NewSignalFunc(providers, nil)
	a.assistants, a.projects = ui.NewSignalFunc(assistants, nil), ui.NewSignalFunc(projects, nil)
	libraries, err := s.Libraries(ctx)
	if err != nil {
		return nil, err
	}
	a.libraries = ui.NewSignalFunc(libraries, nil)
	skills, err := s.Skills(ctx)
	if err != nil {
		return nil, err
	}
	a.skills = ui.NewSignalFunc(skills, nil)
	modelSettings, err := s.Setting(ctx, "model_defaults")
	if err != nil {
		return nil, err
	}
	defaults, err := parseObject[modelDefaults](modelSettings)
	if err != nil {
		return nil, err
	}
	a.defaults = ui.NewSignal(defaults)
	favoritesRaw, err := s.Setting(ctx, "favorite_models")
	if err != nil {
		return nil, err
	}
	favorites, err := parseObject[[]modelRef](favoritesRaw)
	if err != nil {
		return nil, err
	}
	a.favorites = ui.NewSet[workspace.Model]()
	for _, m := range favorites {
		a.favorites.Add(m.model())
	}
	a.savingFavorites = ui.NewSignal(false)
	readingRaw, err := s.Setting(ctx, "reading")
	if err != nil {
		return nil, err
	}
	reading, err := parseObject[readingOptions](readingRaw)
	if err != nil {
		return nil, err
	}
	a.reading = ui.NewSignal(reading)
	a.images = newImageStudio()
	imageDraft, err := s.Setting(ctx, "image_draft")
	if err != nil {
		return nil, err
	}
	a.images.prompt.Set(imageDraft)
	a.recording = ui.NewSignal(false)
	language, err := s.Setting(ctx, "language")
	if err != nil {
		return nil, err
	}
	theme, err := s.Setting(ctx, "theme")
	if err != nil {
		return nil, err
	}
	hotkey, err := s.Setting(ctx, "hotkey")
	if err != nil {
		return nil, err
	}
	sendKey, err := s.Setting(ctx, "send_key")
	if err != nil {
		return nil, err
	}
	if hotkey == "" {
		hotkey = defaultHotkey
	}
	a.theme, a.language = ui.NewSignal(theme), ui.NewSignal(language)
	a.hotkey, a.sendWithEnter = ui.NewSignal(hotkey), ui.NewSignal(sendKey == "enter")
	pasteMode, err := s.Setting(ctx, "paste_mode")
	if err != nil {
		return nil, err
	}
	a.attachPastes = ui.NewSignal(pasteMode != "inline")
	rawKeys, err := s.Setting(ctx, "shortcuts")
	if err != nil {
		return nil, err
	}
	keys, err := readShortcuts(rawKeys)
	if err != nil {
		return nil, err
	}
	a.shortcuts = ui.NewSignal(keys)
	recent, err := s.Setting(ctx, "active_chat")
	if err != nil {
		return nil, err
	}
	if a.newOnLaunch.Peek() {
		recent, err = s.EmptyChat(ctx)
		if err != nil {
			return nil, err
		}
	}
	if len(chats) == 0 || (a.newOnLaunch.Peek() && recent == "") {
		p, err := s.CreateChat(ctx, workspace.Chat{Model: a.defaultModel()})
		if err != nil {
			return nil, err
		}
		recent = p.ID
		a.upsertChat(p)
		chats = a.chats.Peek()
	}
	if a.newOnLaunch.Peek() {
		if err := s.SetSetting(ctx, "active_chat", recent); err != nil {
			return nil, err
		}
	}
	index := slices.IndexFunc(chats, func(chat workspace.Chat) bool { return chat.ID == recent })
	selected, err := s.Chat(ctx, chats[max(0, index)].ID)
	if err != nil {
		return nil, err
	}
	data, err := a.loadConversation(ctx, selected, 0)
	if err != nil {
		return nil, err
	}
	current := data.mount()
	a.sessions[current.id] = current
	a.active.Set(current)
	return a, nil
}

func (a *app) openMain() {
	if a.main != nil {
		if a.main.IsMinimized() {
			a.main.Restore()
		}
		a.main.Show()
		a.main.Focus()
		return
	}
	a.main = mygo.NewWindow(mygo.WindowOptions{
		Title: "ChatQuay", Width: 1160, Height: 790, MinWidth: 620, MinHeight: 480, StateKey: "main",
		TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: titleBarHeight,
		TrafficLightPosition: &mygo.Point{X: 16, Y: 22},
		Content: ui.View(func() {
			a.mainContext = ui.Current()
			watchEdits(a.theme, applyTheme)
			a.view(false)
		}),
	})
	a.main.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting && (a.registered != "" || a.tray != nil) {
			e.PreventDefault()
			a.main.Hide()
		}
	})
	a.main.OnClosed(func() {
		a.main = nil
		if !a.quitting {
			mygo.App.Quit()
		}
	})
}

func (a *app) registerHotkey(accelerator string) bool {
	if a.registered == accelerator {
		a.hotkeyError.Set(false)
		return true
	}
	if accelerator != "off" {
		if err := mygo.GlobalShortcut.Register(accelerator, a.toggleCompanion); err != nil {
			a.hotkeyError.Set(true)
			return false
		}
	}
	if a.registered != "" {
		mygo.GlobalShortcut.Unregister(a.registered)
	}
	a.registered = ""
	if accelerator != "off" {
		a.registered = accelerator
	}
	a.hotkeyError.Set(false)
	return true
}

func (a *app) toggleCompanion() {
	if a.companion == nil {
		a.companion = mygo.NewWindow(mygo.WindowOptions{
			Title: a.words("Quick Chat", "快捷聊天"), Width: 580, Height: 420, MinWidth: 420, MinHeight: 320,
			Panel: true, Hidden: true, Frameless: true, Content: ui.View(func() { a.view(true) }),
		})
		a.companion.OnClose(func(e *mygo.CloseEvent) {
			if !a.quitting {
				e.PreventDefault()
				a.companion.Hide()
			}
		})
	}
	if a.companion.IsVisible() {
		a.companion.Hide()
		return
	}
	display := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	w, h := a.companion.Size()
	area := display.WorkArea
	a.companion.SetPosition(area.X+(area.Width-w)/2, area.Y+(area.Height-h)/3)
	a.companion.Show()
	if a.panelInput != nil {
		a.panelInput.Focus()
	}
}

func runJob[T any](a *app, notice *ui.Signal[string], fn func(context.Context) (T, error), done func(T, error)) {
	post := a.mainContext.Post
	job := func() {
		v, err := fn(a.ctx)
		if a.ctx.Err() == nil {
			post(func() { done(v, err) })
		}
	}
	select {
	case a.work <- job:
	default:
		notice.Set(a.words("Workspace is busy", "工作区繁忙"))
		var empty T
		done(empty, errors.New("workspace is busy"))
	}
}

func (a *app) write(notice *ui.Signal[string], errorText string, fn func(context.Context) error, saved func()) {
	runJob(a, notice, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	}, func(_ struct{}, err error) {
		if err != nil {
			notice.Set(errorText)
		} else if saved != nil {
			saved()
		}
	})
}
