package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// written returns a line for everything in a menu: its label and shortcut, or ---.
func written(menu *application.Menu, indent string) string {
	sameEverywhere := strings.NewReplacer("Ctrl", "Cmd", "Alt", "Option") // Wails writes them as the system does
	var lines strings.Builder
	for i := 0; menu.ItemAt(i) != nil; i++ {
		item := menu.ItemAt(i)
		switch {
		case item.IsSeparator():
			lines.WriteString(indent + "---\n")
			continue
		case item.Label() == "Window": // it is the system's
			continue
		}
		lines.WriteString(strings.TrimRight(indent+item.Label()+"  "+sameEverywhere.Replace(item.GetAccelerator()), " ") + "\n")
		if item.IsSubmenu() {
			lines.WriteString(written(item.GetSubmenu(), indent+"\t"))
		}
	}
	return lines.String()
}

func TestTheMenuBarOfTheMainWindow(t *testing.T) {
	m := newModel()
	m.system = "linux" // macOS has a menu of its own before these
	m.recent.Set([]paths.OnDisk{"/games/bird"})
	m.followOverlays(session.View{Types: api.Types{Overlays: []api.OverlayType{{Name: "Colliders"}, {Name: "Paths"}}}})
	assert.Equal(t, `File
	New Project…
	Open Project…  Cmd+O
	New Scene
	New Template
	Save  Cmd+S
	Export…
	Settings…  Cmd+,
	Open Recent
		bird (/games)
Edit
	Undo  Cmd+Z
	Redo  Cmd+Shift+Z
	---
	Cut  Cmd+X
	Copy  Cmd+C
	Paste  Cmd+V
	Select All  Cmd+A
View
	Back  Cmd+Option+LEFT
	Forward  Cmd+Option+RIGHT
	Go to Anything…  Cmd+P
	Search the List  Cmd+F
	Show the Selection (F)
	Show Everything (Shift+F)
	Fit in the Window  Cmd+0
	---
	Overlays
		Show Overlays
		---
		Colliders
		Paths
		---
		Hide Pictures
	---
	Left Panel  Cmd+1
	Bottom Panel  Cmd+2
	Right Panel  Cmd+3
	Reset the Panels
	Use These Panels for the Project
Entity
	Add  Cmd+N
	Add Child  Cmd+Shift+N
	Duplicate  Cmd+D
	Delete
	Rename  Cmd+R
	Make Template
	---
	Used by…
Data
	Move Up
	Move Down
	---
	Open Workbench  Cmd+E
`, written(menuBar(m.workbench, m), ""))
}

// An entry has fewer commands, and the game can have some of its own.
func TestTheMenuBarOfAWorkbench(t *testing.T) {
	m := newModel()
	m.system = "linux"
	var notes []string
	m.note = func(text string) { notes = append(notes, text) }
	w := &entryWorkbench{workbench: newWorkbench(m.shared, session.Place{Table: "gates", Key: "north"})}
	w.tables.Set([]session.Table{{Name: "gates", Workbench: &api.WorkbenchType{
		Name:     "Gate",
		Commands: []api.CommandType{{Name: "Open"}, {Name: "Fit", Shortcut: api.Shortcut{Key: "0"}}, {Name: "Copy It", Shortcut: api.Shortcut{Key: "D"}}},
	}}})
	w.register(m)
	assert.Equal(t, `File
	Save  Cmd+S
	Close Window  Cmd+W
Edit
	Undo  Cmd+Z
	Redo  Cmd+Shift+Z
	---
	Cut  Cmd+X
	Copy  Cmd+C
	Paste  Cmd+V
	Select All  Cmd+A
View
	Show the Selection (F)
	Show Everything (Shift+F)
	Fit in the Window  Cmd+0
	---
	Left Panel  Cmd+1
	Bottom Panel  Cmd+2
	Right Panel  Cmd+3
	Reset the Panels
Data
	Add  Cmd+N
	Duplicate
	Delete
	Move Up
	Move Down
Gate
	Open
	Fit
	Copy It  Cmd+D
`, written(menuBar(w.workbench, m), ""))
	assert.Len(t, notes, 1, "Fit has no shortcut, because the editor needs it")
}

// Without a preview, the window has only the inspector, and no panels.
func TestTheMenuViewWithoutPanels(t *testing.T) {
	m := newModel()
	w := &entryWorkbench{workbench: newWorkbench(m.shared, session.Place{Table: "waves", Key: "first"})}
	w.register(m)
	view := menuBar(w.workbench, m).FindByLabel(string(viewMenu))
	assert.Equal(t, `Show the Selection (F)
Show Everything (Shift+F)
Fit in the Window  Cmd+0
`, written(view.GetSubmenu(), ""))
}

func TestTheSectionsDecideTheOrderInTheMenus(t *testing.T) {
	w := newWorkbench(newShared(), session.Place{})
	w.addCommands(lookSection, command{label: "Look"})
	w.addCommands(saveSection, command{label: "Save"}, command{label: "Close"})
	w.addCommands(historySection, command{label: "Back"})
	var labels []string
	for _, c := range w.menuItems() {
		labels = append(labels, c.label)
	}
	assert.Equal(t, []string{"Save", "Close", "Back", "Look"}, labels)
}
