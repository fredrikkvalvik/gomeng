package editortest

import (
	"slices"
	"strings"
)

// Tool is a tool of the game that is open in the inspector, with its controls. What it does
// with the names of controls is up to the game.
type Tool struct {
	*Scope
}

// Tool opens a tool for the entry, which it selects.
func (y *Entry) Tool(name string, test func(*Tool)) {
	y.table.e.t.Helper()
	y.Select()
	y.table.e.tool(name, test)
}

// Tool opens a tool for the entity, which it selects.
func (x *Entity) Tool(name string, test func(*Tool)) {
	x.e.t.Helper()
	x.Select()
	x.e.tool(name, test)
}

func (e *Editor) tool(name string, test func(*Tool)) {
	e.t.Helper()
	in := e.part("Inspector", isPart)
	e.scrollTo(in, name)
	in.Click(name)
	// Its controls can have the names of fields that the inspector shows too.
	controls := &Scope{e: e, inside: func() ([]node, string) {
		return slices.DeleteFunc(e.inView(), func(n node) bool {
			return !strings.Contains(n.WidgetID, "/tool/") && !isMenuItem(n)
		}), ""
	}}
	e.enter(name, func() { test(&Tool{controls}) })
}
