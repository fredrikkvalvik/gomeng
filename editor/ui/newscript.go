package ui

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// newScript is the name of a new script, which the user types in the place of the button Add
// component.
type newScript struct {
	m      *model
	entity *fluidui.Property[api.EntityID] // the one that gets the script, or none while there is no name to type
	name   *fluidui.Property[string]
}

const scriptNameID elementID = "new-script-name"

func newNewScript(m *model) *newScript {
	return &newScript{m: m, entity: fluidui.NewProperty(api.NoEntity), name: fluidui.NewProperty("")}
}

func (n *newScript) begin(entity api.EntityID) {
	n.name.Set("")
	n.entity.Set(entity)
	if ui := n.m.ui.Load(); ui != nil {
		ui.Post(func() { _ = ui.Focus(string(scriptNameID)) }) // it fails only if the entity is not selected any more
	}
}

// finish makes the script. If that cannot be done, the window says why, and the name stays.
// Without a name, nothing is made.
func (n *newScript) finish() {
	m, name, entity := n.m, strings.TrimSpace(n.name.Get()), n.entity.Get()
	if !entity.IsSet() {
		return
	}
	if name == "" {
		n.end()
		return
	}
	made, err := m.session().NewScript(name, entity)
	m.report(err)
	if err != nil {
		return
	}
	n.end()
	if made.Note != "" {
		m.note(made.Note)
	}
	m.openScript(made.Name)
}

func (n *newScript) end() {
	n.entity.Set(api.NoEntity)
	n.m.focusLater(treeID)
}

func (n *newScript) nameField() fluidui.Element {
	input := fluidui.Input().ID(string(scriptNameID)).AccessibleName("Name of the new script").BindValue(n.name).Height(fluidui.Px(rowHeight)).Grow(1).
		BindVisible(fluidui.Computed(n.entity, api.EntityID.IsSet))
	input.Widget.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
		switch key {
		case fluidui.KeyEnter:
			n.finish()
		case fluidui.KeyEscape:
			n.m.report(nil)
			n.end()
		default:
			return false
		}
		return true
	}
	return input
}
