package ui

import (
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/project"
)

// addNewProject adds a command that makes a game, and a dialog about it.
func addNewProject(m *model) {
	n := newNewProject(m)
	m.addCommands(newProjectSection, command{id: newProjectCommand, label: "New Project…", stays: true, do: just(n.ask)})
	m.addDialog(n.open, n.dialog)
}

// newProject is the dialog that makes a game.
type newProject struct {
	m       *model
	open    *fluidui.Property[bool]
	busy    *fluidui.Property[bool]
	ready   fluidui.Ref[bool] // not busy
	name    *fluidui.Property[string]
	parent  *fluidui.Property[paths.OnDisk] // the folder that the game's own folder goes in
	place   fluidui.Ref[string]             // says where that will be
	problem *fluidui.Property[string]
}

func newNewProject(m *model) *newProject {
	n := &newProject{
		m: m, open: fluidui.NewProperty(false), busy: fluidui.NewProperty(false),
		name: fluidui.NewProperty(""), parent: fluidui.NewProperty(paths.Nowhere), problem: fluidui.NewProperty(""),
	}
	n.ready = fluidui.Computed(n.busy, func(busy bool) bool { return !busy })
	n.place = fluidui.Computed2(n.name, n.parent, func(name string, parent paths.OnDisk) string {
		return "Folder: " + filepath.Join(string(parent), project.FolderName(name))
	})
	return n
}

// ask opens the dialog, after asking about unsaved edits to the open game.
func (n *newProject) ask() {
	n.m.afterSaving(func() {
		if !n.busy.Get() {
			n.name.Set("")
			n.problem.Set("")
			n.parent.Set(n.m.newGamesIn())
		}
		n.open.Set(true)
	})
}

func (n *newProject) pickParent() {
	go func() { // the dialog blocks until the user is done
		dir, err := n.m.pickPlace()
		if err != nil {
			n.problem.Set(err.Error())
		} else if dir.IsSet() {
			n.parent.Set(dir)
		}
	}()
}

// create makes the game and opens it.
func (n *newProject) create() {
	m := n.m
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

func (n *newProject) dialog() fluidui.Element {
	const id = "new-project"
	return fluidui.Dialog(
		fluidui.Input().ID(id+"-name").AccessibleName("Name").BindValue(n.name).Fluid(), // Enter presses Create
		fluidui.FlexRow(
			fluidui.Text("").ID(id+"-place").BindText(n.place).Muted().Grow(1),
			fluidui.Button("Choose…").ID(id+"-choose").Variant(fluidui.Outline).OnClick(n.pickParent).BindEnabled(n.ready),
		).Gap(2*space).Align(fluidui.AlignCenter),
		fluidui.Text("").ID(id+"-problem").BindText(n.problem),
		fluidui.FlexRow(
			fluidui.Button("Cancel").ID(id+"-cancel").Variant(fluidui.Outline).CloseTarget(id),
			fluidui.Button("Create").ID(id+"-create").OnClick(n.create).BindEnabled(n.ready),
		).Gap(2*space).Justify(fluidui.JustifyEnd),
	).ID(id).Title("New project").Description("What is the game called?").BindOpen(n.open)
}
