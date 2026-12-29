package ui

import (
	"strings"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// workbench is a window of the editor. What is in here, every window has one of.
type workbench struct {
	*shared

	ui    atomic.Pointer[fluidui.UI] // nil until the window shows
	title *fluidui.Property[string]

	mistake    *fluidui.Property[string] // what is wrong with what the user typed
	problem    fluidui.Ref[string]       // that, and the trouble of the game
	hasProblem fluidui.Ref[bool]

	// The text field with the focus, for the UI thread only.
	active      *field
	activeInput int
	inField     atomic.Bool     // active is set; for other threads
	tabbed      bool            // the last key was Tab
	trying      bool            // edits are only shown; see tryOut
	dragged     *numberDrag     // the number that the user drags, or nil; see holdNumber
	covering    *fluidui.Widget // lies over the whole window
	density     float64         // how many pixels of the display there are for each point, for the UI thread only
	passKeys    bool            // shortcuts are for the text field now
	clicks      clicks

	tables *fluidui.Property[[]session.Table]
	// What the inspector shows: an entry of a table, unless table is empty.
	table    *fluidui.Property[string]
	entry    *fluidui.Property[string]  // a key
	opened   fluidui.Ref[session.Table] // that table, without a name if there is none
	hasTable fluidui.Ref[bool]
	hasEntry fluidui.Ref[bool]          // one is selected that can be edited
	preview  fluidui.Ref[session.Place] // the selected entry, if the game can show it by itself
	rows     *fluidui.Property[[]row]

	shownEntry *previewPanel
	panels     *panels
	picker     *filePicker

	mu       sync.Mutex // guards the fields below
	types    api.Types
	folded   map[string]bool     // by the label of the header, for all there is
	fields   map[string]*field   // by row key; kept, because old rows may still show
	refs     map[string]*refList // by row key too
	found    usesFound
	tools    toolbox
	tablesOf *session.Table // the first one of the newest view, to see if there are others
}

func newWorkbench(of *shared) *workbench {
	w := &workbench{
		shared:  of,
		density: 1,
		title:   fluidui.NewProperty("Gomeng"),
		mistake: fluidui.NewProperty(""),
		tables:  fluidui.NewProperty([]session.Table(nil)),
		table:   fluidui.NewProperty(""),
		entry:   fluidui.NewProperty(""),
		rows:    fluidui.NewProperty([]row(nil)),
		folded:  map[string]bool{},
		fields:  map[string]*field{},
		refs:    map[string]*refList{},
	}
	w.opened = fluidui.Computed2(w.tables, w.table, tableIn)
	w.hasTable = fluidui.Computed(w.opened, func(t session.Table) bool { return t.Name != "" })
	w.hasEntry = fluidui.Computed2(w.opened, w.entry, canEditEntry)
	w.preview = fluidui.Computed2(w.opened, w.entry, previewed)
	w.problem = fluidui.Computed2(w.mistake, w.trouble, func(mistake, trouble string) string {
		return strings.TrimSpace(mistake + "\n" + trouble)
	})
	w.hasProblem = fluidui.Computed(w.problem, func(p string) bool { return p != "" })
	return w
}

// enterField notes that input i of a field got the focus.
func (w *workbench) enterField(f *field, i int) {
	w.active, w.activeInput = f, i
	w.inField.Store(true)
	f.begin(i)
}

// leaveField is called when the active text field lost the focus.
func (w *workbench) leaveField() {
	if w.active != nil {
		w.active.end(w.activeInput)
		w.active = nil
		w.inField.Store(false)
	}
}

// report shows an error, or clears the last one.
func (w *workbench) report(err error) {
	if err != nil {
		w.mistake.Set(err.Error())
		return
	}
	w.mistake.Set("")
}
