package ui

import (
	"strings"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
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
}

func newWorkbench(of *shared) *workbench {
	w := &workbench{
		shared:  of,
		density: 1,
		title:   fluidui.NewProperty("Gomeng"),
		mistake: fluidui.NewProperty(""),
	}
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
