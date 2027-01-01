package ui

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// Registered is what tests outside of this package know of a command.
type Registered struct {
	ID, Label string
	Stays     bool // Undo does not take it back
}

var kindNames = map[kind]string{
	wholeWindow: "window", anEntity: "entity", anEntry: "entry", aRow: "row", aReference: "reference", aField: "field",
	aTable: "table", aScene: "scene", aTemplate: "template", someScenes: "scenes", someTemplates: "templates", theProject: "project",
	aFile: "file",
}

// CommandsOfMain returns the commands of the main window, by the name of what they are about.
func CommandsOfMain() map[string][]Registered {
	all := map[string][]Registered{}
	for of, registered := range newModel().commands.by {
		name, ok := kindNames[of]
		if !ok {
			panic(fmt.Sprint("a kind of thing without a name for tests: ", of))
		}
		for _, c := range registered {
			all[name] = append(all[name], Registered{ID: string(c.id), Label: c.labelFor(thing{at: session.Place{Scene: "scenes/boss.toml"}}), Stays: c.stays})
		}
	}
	return all
}

// registries returns the commands of the main window, and of one for an entry.
func registries() map[string]map[kind][]command {
	m := newModel()
	w := &entryWorkbench{workbench: newWorkbench(m.shared, session.Place{})}
	w.register(m)
	return map[string]map[kind][]command{"main": m.commands.by, "entry": w.commands.by}
}
