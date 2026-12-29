package ui

import (
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// This file makes the workbench of an entry of data, in a window of its own. The surface is
// the preview of the entry, and a panel has its fields and tools.

// entryWorkbench is one of the windows besides the main one.
type entryWorkbench struct {
	*workbench
	owner  *session.Workbench
	window SystemWindow
	closed bool // the mu of the main one guards it
}

// entryWork is what the window of an entry does to a session.
type entryWork struct {
	*session.Workbench
	project controls
}

func (w entryWork) Uses() ([]session.Use, error) { return w.project.Uses() }

func (w entryWork) UsesInCode(key string) ([]session.CodeLine, error) {
	return w.project.UsesInCode(key)
}

// openAlone opens an entry in a window of its own. If it is in one already, that comes to the
// front.
func (m *model) openAlone(at session.Place) {
	if owner := m.session().OwnerOf(at.Table, at.Key); owner != nil {
		for _, w := range m.windows() {
			if w.owner == owner {
				w.window.Focus()
				return
			}
		}
	}
	if !m.finishTyping() {
		return
	}
	w := &entryWorkbench{workbench: newWorkbench(m.shared, at)}
	owner, err := m.session().OpenEntry(at.Table, at.Key, session.Output{
		Changed: w.show, PreviewPictured: w.shownEntry.takePreview,
		Gone: func() { m.ui.Load().Post(func() { m.closeWindow(w) }) }, // the session waits for this to end
	})
	m.report(err)
	if err != nil {
		return
	}
	w.owner = owner
	var on work = entryWork{owner, m.session()}
	w.on.Store(&on)
	w.register(m)
	w.look(at)
	width, height := 1040, 640
	switch {
	case w.tableNamed(at.Table).Workbench != nil:
		width, height = 1180, 760
	case w.preview.Get() == (session.Place{}):
		width = 420
	}
	w.window = m.openWindow(Content{
		Title: at.Table + " " + at.Key + " – " + m.projectName.Get() + " – Gomeng", Width: width, Height: height,
		Element: func() fluidui.Element { return w.element(nil, nil, nil) }, MayClose: func() bool { return w.mayClose(m) },
	})
	m.mu.Lock()
	m.beside = append(m.beside, w)
	m.mu.Unlock()
	m.showMenu() // it got the focus before it was one of the windows
}

// register is that of the main workbench, for an entry.
func (w *entryWorkbench) register(m *model) {
	fields := func() fluidui.Element { return inspector(w.workbench) }
	own, hasPreview := w.tableNamed(w.of.Table).Workbench, w.preview.Get() != session.Place{}
	if !hasPreview && own == nil {
		w.setSurface(surface{element: func() fluidui.Element {
			return fluidui.FlexColumn(fields()).AccessibleName("Inspector")
		}, view: func() *viewControls { return nil }})
	} else {
		p := w.shownEntry
		p.inMiddle, p.controls = true, p.large
		w.setSurface(surface{element: func() fluidui.Element { return p.element(p.large) }, view: func() *viewControls { return p.large }})
	}
	switch {
	case own != nil:
		w.registerOwn(m, own.Name)
	case hasPreview:
		w.addPanel(panelView{name: inspectorView, title: "Inspector", home: rightPanel, content: func(*fluidui.UI) fluidui.Element { return fields() }})
		w.panels.reveal(inspectorView)
		w.panels.first = w.panels.layout.Get()
	}
	if own != nil || hasPreview {
		w.addActions(panelMenu, panelActions(w.workbench)...)
	}
	w.addActions(fileMenu,
		action{id: "save", label: "Save", key: fluidui.KeyS, do: func() { m.save() }},
		action{id: "close", label: "Close Window", key: "w", do: func() { w.leave(m) }},
	)
	w.addActions(editMenu, editActions(w.workbench)...)
	w.addActions(viewMenu, viewActions(w.workbench)...)
	// These are for the entries of a list of references that has the focus.
	w.addActions(entryMenu,
		action{id: "add", label: "Add", key: fluidui.KeyN, lists: true},
		action{id: "duplicate", label: "Duplicate", key: fluidui.KeyD, lists: true},
		action{id: "delete", label: "Delete", lists: true},
		action{id: "move-up", label: "Move Up", lists: true},
		action{id: "move-down", label: "Move Down", lists: true},
	)
	w.followActions()
	w.visit = func(at session.Place) {
		if at.Table != "" && m.session().OwnerOf(at.Table, at.Key) == w.owner {
			w.look(at)
			return
		}
		m.toFront()
		m.ui.Load().Post(func() { m.visit(at) })
	}
}

// look shows an entry in the inspector, or the one of the window if that is gone.
func (w *entryWorkbench) look(at session.Place) {
	if entryIndex(w.tableNamed(at.Table), at.Key) < 0 {
		at = w.of
	}
	w.lookAt(at.Table, at.Key)
}

// show takes over a new view of the session.
func (w *entryWorkbench) show(v session.View) {
	w.workbench.show(v)
	if w.followActions() {
		go w.showMenu() // it waits for the main thread, which may be waiting for the session
	}
	if at := (session.Place{Table: w.table.Get(), Key: w.entry.Get()}); at.Table != "" {
		w.look(at)
	}
}

// mayClose says if the window can close now. If not, it first counts what the user types, and
// closes then.
func (w *entryWorkbench) mayClose(m *model) bool {
	m.mu.Lock()
	closed := w.closed
	m.mu.Unlock()
	if closed {
		return true
	}
	if ui := w.ui.Load(); ui == nil || !ui.Post(func() { w.leave(m) }) {
		m.closeWindow(w) // it has not been seen yet
	}
	return false
}

func (w *entryWorkbench) leave(m *model) {
	if w.finishTyping() {
		m.closeWindow(w)
	}
}

// windows returns those that are open besides the main one.
func (m *model) windows() []*entryWorkbench {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.beside)
}

// workbenches returns those of all windows.
func (m *model) workbenches() []*workbench {
	all := []*workbench{m.workbench}
	for _, w := range m.windows() {
		all = append(all, w.workbench)
	}
	return all
}

func (m *model) closeWindow(w *entryWorkbench) {
	m.mu.Lock()
	closed := w.closed
	w.closed = true
	m.beside = slices.DeleteFunc(m.beside, func(other *entryWorkbench) bool { return other == w })
	m.mu.Unlock()
	if !closed {
		w.owner.Close()
		w.window.Close()
	}
}

func (m *model) closeWindows() {
	for _, w := range m.windows() {
		m.closeWindow(w)
	}
}

// finishAllTyping is finishTyping for every window. The one with a text that does not fit
// comes to the front.
func (m *model) finishAllTyping() bool {
	for _, w := range m.windows() {
		if !w.finishTyping() {
			w.window.Focus()
			return false
		}
	}
	if !m.finishTyping() {
		m.toFront()
		return false
	}
	return true
}
