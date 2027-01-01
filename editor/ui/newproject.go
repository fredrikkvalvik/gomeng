package ui

import (
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/project"
)

// newProject is the dialog that makes a game.
type newProject struct {
	open    *fluidui.Property[bool]
	busy    *fluidui.Property[bool]
	ready   fluidui.Ref[bool] // not busy
	name    *fluidui.Property[string]
	parent  *fluidui.Property[paths.OnDisk] // the folder that the game's own folder goes in
	place   fluidui.Ref[string]             // says where that will be
	problem *fluidui.Property[string]
}

func newNewProject() newProject {
	n := newProject{
		open: fluidui.NewProperty(false), busy: fluidui.NewProperty(false),
		name: fluidui.NewProperty(""), parent: fluidui.NewProperty(paths.Nowhere), problem: fluidui.NewProperty(""),
	}
	n.ready = fluidui.Computed(n.busy, func(busy bool) bool { return !busy })
	n.place = fluidui.Computed2(n.name, n.parent, func(name string, parent paths.OnDisk) string {
		return "Folder: " + filepath.Join(string(parent), project.FolderName(name))
	})
	return n
}

// askForProject opens the dialog, after asking about unsaved edits to the open game.
func (m *model) askForProject() {
	m.afterSaving(func() {
		if !m.creating.busy.Get() {
			m.creating.name.Set("")
			m.creating.problem.Set("")
			m.creating.parent.Set(m.newGamesIn())
		}
		m.creating.open.Set(true)
	})
}

func (m *model) pickParent() {
	go func() { // the dialog blocks until the user is done
		dir, err := m.pickPlace()
		if err != nil {
			m.creating.problem.Set(err.Error())
		} else if dir.IsSet() {
			m.creating.parent.Set(dir)
		}
	}()
}

// makeProject makes the game and opens it.
func (m *model) makeProject() {
	n := m.creating
	if n.busy.Get() {
		return
	}
	n.busy.Set(true)
	n.problem.Set("Getting the engine and its libraries…")
	go func() {
		defer n.busy.Set(false)
		dir, note, err := m.makeGame(n.parent.Get(), n.name.Get())
		if err != nil {
			n.problem.Set(err.Error())
			return
		}
		n.open.Set(false)
		m.switchTo(dir)
		if note != "" {
			m.note(note)
		}
	}()
}

func newProjectDialog(m *model) fluidui.Element {
	const id = "new-project"
	n := m.creating
	return fluidui.Dialog(
		fluidui.Input().ID(id+"-name").AccessibleName("Name").BindValue(n.name).Fluid(), // Enter presses Create
		fluidui.FlexRow(
			fluidui.Text("").ID(id+"-place").BindText(n.place).Muted().Grow(1),
			fluidui.Button("Choose…").ID(id+"-choose").Variant(fluidui.Outline).OnClick(m.pickParent).BindEnabled(n.ready),
		).Gap(2*space).Align(fluidui.AlignCenter),
		fluidui.Text("").ID(id+"-problem").BindText(n.problem),
		fluidui.FlexRow(
			fluidui.Button("Cancel").ID(id+"-cancel").Variant(fluidui.Outline).CloseTarget(id),
			fluidui.Button("Create").ID(id+"-create").OnClick(m.makeProject).BindEnabled(n.ready),
		).Gap(2*space).Justify(fluidui.JustifyEnd),
	).ID(id).Title("New project").Description("What is the game called?").BindOpen(n.open)
}
