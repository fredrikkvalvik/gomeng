// Package ui is the editor's window. It is the only package that knows
// FluidUI, and it holds no more than what is on screen: the state is in
// session.
package ui

import (
	"fmt"
	"log/slog"
	"runtime"
	"slices"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"

	"github.com/fredrikkvalvik/gomeng/editor/player"
	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/project"
)

// Outside is what the window uses of the computer it is on.
type Outside struct {
	System     string           // the name that Go has for it, such as darwin
	Folders    settings.Folders // of the user
	Cache      session.Cache
	Games      session.Games
	NewGame    session.NewGame
	Quit       func()
	PickFolder func() (paths.OnDisk, error)  // for a project to open; paths.Nowhere if the user has cancelled
	PickPlace  func() (paths.OnDisk, error)  // the same for where a new game goes
	ShowFolder func(dir paths.OnDisk) error  // outside the editor
	PlaySound  func(file paths.OnDisk) error // or stop it, if it plays; without a file, stop what plays
	OpenWindow func(Content) SystemWindow
	Fault      func(text string) // hears what is wrong in the editor itself, which the log has too; can be nil
}

// Content is what the editor puts in a window of the system.
type Content struct {
	Title         string
	Width, Height int
	Element       func() fluidui.Element
	// MayClose is asked before the window closes. If the answer is false, the editor closes it
	// later, or not at all.
	MayClose func() bool
}

// SystemWindow is a window of the system.
type SystemWindow interface {
	Focus() // brings it to the front
	HasFocus() bool
	SetTitle(title string)
	Close()
}

// Window is what is in the editor's main window, which opens the others.
type Window struct {
	m        *model
	projects *session.Workspace
}

// NewWindow returns a window without an open project.
func NewWindow(out Outside) *Window {
	m := newModel()
	m.system = out.System
	log := session.NewLog(m.log.lines.Set)
	projects := session.NewWorkspace(out.Folders, out.Games, AllSettings, session.Output{Log: log, Changed: m.show, Pictured: m.panel.pictured, PreviewPictured: m.shownEntry.takePreview, ThumbnailDrawn: m.thumbnails.take})
	m.quit, m.pickFolder, m.pickPlace, m.showFolder, m.playSound, m.openWindow = out.Quit, out.PickFolder, out.PickPlace, out.ShowFolder, out.PlaySound, out.OpenWindow
	m.log.clear, m.note, m.cache = log.Clear, log.Note, out.Cache
	m.fault = func(text string) {
		log.Fault(text)
		if out.Fault != nil {
			out.Fault(text)
		}
	}
	m.settingsOf = projects.SettingsOf
	m.recentProjects = projects.Recent
	m.newGamesIn = projects.NewGamesIn
	m.makeGame = func(parent paths.OnDisk, name string) (dir paths.OnDisk, note string, err error) {
		return projects.Create(out.NewGame, parent, name)
	}
	m.open = func(dir paths.OnDisk) (controls, error) { return projects.Open(dir) }
	m.recent.Set(projects.Recent())
	return &Window{m: m, projects: projects}
}

// Open opens the game in dir. The window shows what is wrong if it cannot.
func (w *Window) Open(dir paths.OnDisk) { w.m.switchTo(dir) }

// Show opens the main window.
func (w *Window) Show() {
	m := w.m
	window := m.openWindow(Content{Title: m.title.Get(), Width: 1180, Height: 720, Element: m.element, MayClose: w.MayClose})
	m.toFront = window.Focus
	m.title.Watch(func(string) {
		// This waits for the main thread, which may be waiting for the session.
		go func() { window.SetTitle(m.title.Get()) }()
	})
}

// inFront returns the workbench whose window has the focus, or the main one if none has.
func (w *Window) inFront() *workbench {
	for _, other := range w.m.windows() {
		if other.window.HasFocus() {
			return other.workbench
		}
	}
	return w.m.workbench
}

// SetFocused says if any window of the editor has the focus. Until the first call, one has.
func (w *Window) SetFocused(focused bool) {
	w.m.unfocused.Store(!focused)
	w.m.followFocus()
	for _, other := range w.m.windows() {
		if ui := other.workbench.ui.Load(); ui != nil && !other.window.HasFocus() {
			ui.Post(func() { other.workbench.holdView(nil) }) // nobody tells it when Space is up
		}
	}
}

// Command does what an item of the menu bar does, in the window with the focus. It returns
// false if there is no such item.
func (w *Window) Command(label string) bool {
	m := w.inFront()
	items := m.menuItems()
	i := slices.IndexFunc(items, func(c command) bool { return c.label == label })
	if i >= 0 {
		m.fromMenuBar(items[i])
	}
	return i >= 0
}

// MayClose says if the editor can close now. If so, the other windows close. If not, it asks the
// user, and the answer closes it with Quit.
func (w *Window) MayClose() bool { return w.m.mayLeave() }

// Close ends the game of the open project.
func (w *Window) Close() { w.projects.Close() }

// realWindow is a SystemWindow.
type realWindow struct {
	*application.WebviewWindow
	app *application.App
}

func (w realWindow) Focus() { w.WebviewWindow.Focus() }

func (w realWindow) HasFocus() bool {
	now := w.app.Window.Current()
	return now != nil && now.ID() == w.ID()
}

func (w realWindow) SetTitle(title string) { w.WebviewWindow.SetTitle(title) }

// Close does not wait, because it may be called on the thread that has to do it.
func (w realWindow) Close() { go w.WebviewWindow.Close() }

// Run opens the editor on the game in dir, or on no game if that is paths.Nowhere. On macOS it
// does not return.
func Run(dir paths.OnDisk) error {
	folders, err := settings.UserFolders(session.CodeCommand)
	if err != nil {
		return err
	}
	return run(dir, folders, nil)
}

// run is Run with the folders of a user. A driver uses the editor in their place, unless it is
// nil.
func run(dir paths.OnDisk, folders settings.Folders, driver *Driver) error {
	quietTerminal()
	theme, err := loadTheme()
	if err != nil {
		return fmt.Errorf("load the editor's theme: %w", err)
	}
	cache, err := session.UserCache()
	if err != nil {
		return fmt.Errorf("find where to build games: %w", err)
	}
	var (
		app    *application.App
		sounds player.Player
		w      *Window
	)
	// An event only makes it look again: the focus can have gone to another window of the
	// editor, and on Windows also to what is in the same one.
	var focus sync.Mutex
	followFocus := func(*application.WindowEvent) {
		focus.Lock()
		defer focus.Unlock()
		w.SetFocused(slices.ContainsFunc(app.Window.GetAll(), application.Window.IsFocused))
	}
	ask := func(title string, places bool) (paths.OnDisk, error) {
		dir, err := app.Dialog.OpenFile().SetTitle(title).CanChooseDirectories(true).CanCreateDirectories(places).CanChooseFiles(false).PromptForSingleSelection()
		return paths.NewOnDisk(dir), err
	}
	w = NewWindow(Outside{
		System:  runtime.GOOS,
		Folders: folders, Cache: cache, Games: session.FromSource, NewGame: project.New,
		Quit:       func() { app.Quit() },
		PickFolder: func() (paths.OnDisk, error) { return ask("Open Project", false) },
		PickPlace:  func() (paths.OnDisk, error) { return ask("Where to Put the Game", true) },
		ShowFolder: func(dir paths.OnDisk) error { return app.Env.OpenFileManager(string(dir), false) },
		PlaySound:  sounds.Play,
		OpenWindow: func(c Content) SystemWindow {
			if driver != nil {
				c.Element = driver.watched(c.Element)
			}
			win := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
				Title: c.Title, Width: c.Width, Height: c.Height, MinWidth: min(c.Width, 560), MinHeight: 320,
				Content: window.Content(c.Element, window.Theme(theme)), IgnoreMouseEvents: driver != nil,
			})
			win.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
				if !c.MayClose() {
					event.Cancel()
				}
			})
			win.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) { w.m.showMenu() })
			if driver == nil { // it says itself where the focus is
				win.OnWindowEvent(events.Common.WindowFocus, followFocus)
				win.OnWindowEvent(events.Common.WindowLostFocus, followFocus)
			}
			return realWindow{win, app}
		},
	})
	m := w.m
	if dir.IsSet() {
		w.Open(dir)
	}
	app = application.New(application.Options{
		Name:       "Gomeng",
		LogLevel:   slog.LevelWarn, // of Wails itself; nobody needs to know which version it has
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		ShouldQuit: w.MayClose,
		OnShutdown: w.Close,
	})
	app.Menu.Set(menuBar(w.inFront(), m))
	// One at a time, and once more after the last change, or an older menu could be put in place
	// after a newer one. Nobody waits, because this waits for the main thread.
	menus := make(chan struct{}, 1)
	go func() {
		for range menus {
			app.Menu.Set(menuBar(w.inFront(), m))
		}
	}()
	m.showMenu = func() {
		select {
		case menus <- struct{}{}:
		default:
		}
	}
	m.recent.Watch(func([]paths.OnDisk) { m.showMenu() })
	w.Show()
	hearReleases()
	if driver != nil {
		go driver.drive(app, w)
	}
	return app.Run()
}
