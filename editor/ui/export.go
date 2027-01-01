package ui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// addExport adds a command that makes releases of the game, and a dialog about them.
func addExport(m *model) {
	e := newExporting(m)
	m.addCommands(exportSection, command{id: exportCommand, label: "Export…", do: just(e.start)})
	m.addDialog(e.open, e.dialog)
}

// exporting is the dialog about releases of the game.
type exporting struct {
	m      *model
	open   *fluidui.Property[bool]
	busy   *fluidui.Property[bool]
	folder *fluidui.Property[paths.OnDisk] // where the releases are, once they are made
	made   fluidui.Ref[bool]
	text   *fluidui.Property[string]
}

func newExporting(m *model) *exporting {
	e := &exporting{
		m: m, open: fluidui.NewProperty(false), busy: fluidui.NewProperty(false),
		folder: fluidui.NewProperty(paths.Nowhere), text: fluidui.NewProperty(""),
	}
	e.made = fluidui.Computed(e.folder, paths.OnDisk.IsSet)
	return e
}

// start makes releases of the game, after asking about unsaved edits, because it takes
// what is in the files. If it is already doing so, it only shows that.
func (e *exporting) start() {
	m := e.m
	if m.noProject.Get() {
		m.report(errNoProject)
		return
	}
	if e.busy.Get() {
		e.open.Set(true)
		return
	}
	m.afterSaving(func() {
		e.busy.Set(true)
		e.folder.Set(paths.Nowhere)
		e.text.Set("Checking the game, and making releases for Linux, Windows and this computer…")
		e.open.Set(true)
		project := m.session()
		go func() {
			folder, err := project.Export()
			if err != nil {
				e.text.Set(err.Error())
			} else {
				e.text.Set("The releases are in " + string(folder) + ". Each is a single file that needs nothing else.")
				e.folder.Set(folder)
			}
			e.busy.Set(false)
		}()
	})
}

func (e *exporting) showReleases() { e.m.report(e.m.showFolder(e.folder.Get())) }

func (e *exporting) dialog() fluidui.Element {
	const id = "export"
	return fluidui.Dialog(
		fluidui.ScrollArea(
			fluidui.FlexColumn(fluidui.Text("").ID(id+"-text").BindText(e.text)).Width(fluidui.Percent(100)).Padding(space),
		).ID(id+"-scroll").Height(fluidui.Px(120)).Width(fluidui.Percent(100)),
		fluidui.FlexRow(
			fluidui.Button("Show Folder").ID(id+"-show").Variant(fluidui.Outline).OnClick(e.showReleases).BindEnabled(e.made),
			fluidui.Button("Close").ID(id+"-close").CloseTarget(id),
		).Gap(2*space).Justify(fluidui.JustifyEnd),
	).ID(id).Title("Export").BindOpen(e.open)
}
