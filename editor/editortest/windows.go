package editortest

import (
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/ui"
)

// window stands in for a window of the system. The mu of the Editor guards its fields, apart
// from ui, which belongs to the test.
type window struct {
	e       *Editor
	ui      *fluidui.UI
	content ui.Content
	title   string
	preview int // the ID of its preview in the game
	closed  bool
	// A real window draws a frame only for a reason. due is how many it still draws for the
	// last thing that the user did in it or that the editor had to show, and woken says that
	// the editor has something again.
	due    int
	woken  atomic.Bool
	frames int // that it drew
}

// afterNews is how many frames a window draws for something new: one that paints it, and two
// in which FluidUI looks if that goes on.
const afterNews = 3

// openWindow is for the editor.
func (e *Editor) openWindow(content ui.Content) ui.SystemWindow {
	w := &window{e: e, ui: fluidui.NewUI(), content: content, title: content.Title}
	w.ui.MeasureWidget = measure
	w.ui.SetWake(func() { w.woken.Store(true) })
	require.NoError(e.t, w.ui.AddTree(content.Element()))
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.at == nil {
		e.at, e.ui = w, w.ui // the main one
	} else {
		e.opened++
		w.preview = e.opened
	}
	e.windows, e.front = append(e.windows, w), w
	return w
}

func (w *window) Focus() {
	w.e.mu.Lock()
	if !w.closed {
		w.e.front = w
	}
	w.e.mu.Unlock()
	w.e.editor.SetFocused(true)
}

func (w *window) HasFocus() bool {
	w.e.mu.Lock()
	defer w.e.mu.Unlock()
	return w.e.front == w
}

func (w *window) SetTitle(title string) {
	w.e.mu.Lock()
	defer w.e.mu.Unlock()
	w.title = title
}

// Close is what the system does when the user or the editor closes a window.
func (w *window) Close() {
	if !w.content.MayClose() {
		return
	}
	e := w.e
	e.mu.Lock()
	defer e.mu.Unlock()
	w.closed = true
	if e.front == w {
		e.front = e.windows[0]
	}
	if w == e.windows[0] {
		e.Outside.Quit = true
	}
}

// open returns the open windows, the main one first, and lets go of those that have closed.
func (e *Editor) open() []*window {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.windows = slices.DeleteFunc(e.windows, func(w *window) bool {
		if w.closed && w != e.windows[0] {
			w.ui.Close()
			return true
		}
		return false
	})
	return slices.Clone(e.windows)
}

// frame draws a frame, if the window has a reason for one: the user, the editor, or something
// that moves in it. It returns true if something happened.
func (w *window) frame() bool {
	e := w.e
	e.t.Helper()
	if w.woken.Swap(false) {
		w.due = afterNews
	}
	if w.due == 0 && !w.ui.HasPendingTimers() && !w.ui.HasPendingSurfaceUpdates() {
		return false
	}
	w.due = max(w.due-1, 0)
	w.frames++
	busy := w.ui.Flush()
	w.ui.Update(time.Since(e.began))
	w.ui.StepScroll(frameTime.Seconds())
	w.ui.StepMenus()
	if e.read {
		w.ui.AccessibilityTree()
	}
	require.NoError(e.t, w.ui.Layout(fluidui.Rect{W: w.width(), H: float64(w.content.Height)}))
	return busy || w.ui.Scrolling()
}

func (w *window) width() float64 { return float64(w.content.Width) }

// Windows returns the titles of the open windows, the main one first.
func (e *Editor) Windows() (titles []string) {
	for _, w := range e.open() {
		e.mu.Lock()
		titles = append(titles, w.title)
		e.mu.Unlock()
	}
	return titles
}

// Drawing returns the titles of the windows that go on drawing by themselves: a real window
// with nothing of that kind draws only when the user does something or the editor has news.
func (e *Editor) Drawing() (titles []string) {
	for _, w := range e.open() {
		if w.ui.HasPendingTimers() || w.ui.HasPendingSurfaceUpdates() {
			e.mu.Lock()
			titles = append(titles, w.title)
			e.mu.Unlock()
		}
	}
	return titles
}

// Frames returns how many frames the window has drawn. A real one draws only when the user
// does something in it, when the editor has something new to show in it, and while
// something moves in it.
func (e *Editor) Frames() int { return e.at.frames }

// Front returns the title of the window with the focus, or nothing if another program has it.
func (e *Editor) Front() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.front == nil {
		return ""
	}
	return e.front.title
}

// Window goes to another window, by what its title begins with, and runs a test in it. All that
// the Editor does and sees is in that one then. After that, the user goes back.
func (e *Editor) Window(title string, test func()) {
	e.t.Helper()
	var found []*window
	for _, w := range e.open() {
		if strings.HasPrefix(w.title, title) {
			found = append(found, w)
		}
	}
	if len(found) != 1 {
		e.fail("%d windows begin with %q, of %q", len(found), title, e.Windows())
	}
	was := e.at
	defer e.goTo(was)
	e.goTo(found[0])
	e.enter("the window "+title, test)
}

// Elsewhere runs a test while another program has the focus, such as the game. After that, the
// user goes back.
func (e *Editor) Elsewhere(test func()) {
	e.t.Helper()
	e.step("go to another program")
	e.mu.Lock()
	e.front = nil
	e.mu.Unlock()
	e.editor.SetFocused(false)
	e.settle()
	test()
	e.goTo(e.at)
	e.settle()
}

// Workbench is Window for that of an entry.
func (e *Editor) Workbench(table, key string, test func(entry *Entry)) {
	e.t.Helper()
	e.Window(table+" "+key+" ", func() { test(&Entry{table: &Table{e.Scope, table}, key: key, alone: true}) })
}

// goTo clicks on the title of a window.
func (e *Editor) goTo(w *window) {
	e.at, e.ui = w, w.ui
	w.Focus()
	time.Sleep(clickTime)
}

// needFront ends the test if the keyboard is for another window.
func (e *Editor) needFront() {
	e.t.Helper()
	if !e.at.HasFocus() {
		e.fail("the window %q has the focus", e.Front())
	}
}

// Close closes the window, as far as the editor lets it. For the main one, that is the end.
func (e *Editor) Close() {
	e.t.Helper()
	e.step("close the window")
	e.at.Close()
	e.settle()
}
