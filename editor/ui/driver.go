package ui

import (
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Driver is a program that uses the editor in place of a person, such as cmd/profile. The
// windows are real, but the pointer goes through them, and only Window.SetFocused says if one
// has the focus.
type Driver struct {
	Folders settings.Folders    // in place of those of the user
	Drive   func(*Window) error // does everything; after it, the editor closes
	Frame   func()              // hears of each frame of a window

	app *application.App
}

// Run opens the editor on the game in dir, as the function Run does.
func (d *Driver) Run(dir paths.OnDisk) error { return run(dir, d.Folders, d) }

func (d *Driver) drive(app *application.App, w *Window) {
	d.app = app
	if err := d.Drive(w); err != nil {
		app.QuitWithError(err)
		return
	}
	app.Quit()
}

// InView says if something of every window can be seen. The system lets one that is covered draw
// less.
func (d *Driver) InView() bool {
	return !slices.ContainsFunc(d.app.Window.GetAll(), func(w application.Window) bool { return !w.IsVisible() })
}

// watched lets Frame hear of the frames that an element is in.
func (d *Driver) watched(content func() fluidui.Element) func() fluidui.Element {
	return func() fluidui.Element {
		return inFrames(content(), func(*fluidui.UI) bool { d.Frame(); return false }, nil)
	}
}

// Status returns what the main window says about the game, such as Paused, and what is wrong
// with it. The status is empty until the window is on the screen and knows the types of the game.
func (w *Window) Status() (status, problem string) {
	w.m.mu.Lock()
	told := w.m.told
	w.m.mu.Unlock()
	if told && w.m.ui.Load() != nil {
		status = w.m.status.Get()
	}
	return status, joined(w.m.failed.Get(), w.m.trouble.Get())
}

// SetPlaying does what the buttons Play and Pause do.
func (w *Window) SetPlaying(playing bool) { w.m.session().SetPlaying(playing) }

// Select selects an entity, or none. The main window has to be on the screen.
func (w *Window) Select(entity api.EntityID) { w.m.ui.Load().Post(func() { w.m.selected.Set(entity) }) }

// OpenWorkbench opens that of an entry. The main window has to be on the screen.
func (w *Window) OpenWorkbench(at session.Place) {
	w.m.ui.Load().Post(func() { w.m.openWorkbench(at) })
}

// ShowsPreviews says if there are workbenches of entries, and all have a picture of theirs.
func (w *Window) ShowsPreviews() bool {
	open := w.m.windows()
	return len(open) > 0 && !slices.ContainsFunc(open, func(of *entryWorkbench) bool {
		p := of.shownEntry
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.newest == nil
	})
}
