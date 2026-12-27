package ui

import (
	"errors"
	"image"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// noProject takes the actions while no project is open.
type noProject struct{}

var errNoProject = errors.New("open a project first")

func (noProject) Run()                                     {}
func (noProject) Stop()                                    {}
func (noProject) Select(string)                            {}
func (noProject) SetPlaying(bool)                          {}
func (noProject) ShowPictures(image.Point)                 {}
func (noProject) Preview(scene.Edit)                       {}
func (noProject) Edit(scene.Edit) error                    { return errNoProject }
func (noProject) Pick(api.Vec2, func(*protocol.Placement)) {}
func (noProject) Add(string) (string, error)               { return "", errNoProject }
func (noProject) Duplicate(string) (string, error)         { return "", errNoProject }
func (noProject) Move(string, string, string) error        { return errNoProject }
func (noProject) Undo()                                    {}
func (noProject) Redo()                                    {}
func (noProject) Save(bool) error                          { return errNoProject }
func (noProject) Revert() error                            { return errNoProject }
func (noProject) OpenScene(string) error                   { return errNoProject }
func (noProject) NewScene(string) error                    { return errNoProject }

// pickProject lets the user choose a folder to open.
func (m *model) pickProject() {
	go func() { // the dialog blocks until the user is done
		dir, err := m.pickFolder()
		if err != nil {
			m.report(err)
		} else if dir != "" {
			m.openProject(dir)
		}
	}()
}

// openProject opens the game in dir, after asking about unsaved edits.
func (m *model) openProject(dir string) {
	m.afterSaving(func() { go m.switchTo(dir) }) // the old game takes a moment to end
}

// switchTo opens a project in place of the last one. If it is not a game, that
// one stays.
func (m *model) switchTo(dir string) {
	m.switching.Lock()
	defer m.switching.Unlock()
	opened, err := m.open(dir)
	m.report(err)
	if err != nil {
		return
	}
	m.connect(opened)
	m.panel.clear()
	m.emptyLog()
	m.selected.Set("")
	m.recent.Set(m.recentProjects())
}

// startPage is what there is to see while no project is open.
func startPage(m *model) fluidui.Element {
	page := fluidui.FlexColumn(
		fluidui.Text("Gomeng").FontSize(20).Weight(600),
		fluidui.Text("Open the folder of a game to edit it.").Muted(),
		fluidui.Button("Open Project…").ID("open-project").OnClick(m.pickProject),
	).Gap(3 * space).Align(fluidui.AlignCenter).Justify(fluidui.JustifyCenter).Grow(1)
	return fluidui.FlexColumn(page).ID("start").Grow(1).BindVisible(m.noProject)
}

// newSceneChoice is not a file name, because it has no extension.
const newSceneChoice = "new"

// sceneMenu shows which scene is open, and opens others.
func sceneMenu(m *model) fluidui.Element {
	menu := fluidui.NewDropdownMenu("", fluidui.DropdownMenuProps{Variant: fluidui.Outline, OnAction: m.pickScene}).
		ID("scenes").Icon("chevron-down").BindText(m.sceneFile).BindOptions(m.sceneChoices).BindEnabled(m.hasScene).Grow(1)
	return fluidui.FlexRow(menu).Padding(space, space, 0, space).NoShrink()
}

func sceneChoices(files []string) []fluidui.SelectOption {
	var options []fluidui.SelectOption
	for _, name := range files {
		options = append(options, fluidui.SelectOption{Value: name, Label: name})
	}
	return append(options,
		fluidui.SelectOption{Kind: fluidui.MenuSeparator},
		fluidui.SelectOption{Value: newSceneChoice, Label: "New Scene…"})
}

func (m *model) pickScene(choice string) {
	switch choice {
	case m.sceneFile.Get():
	case newSceneChoice:
		m.newScene()
	default:
		m.afterSaving(func() { m.report(m.session().OpenScene(choice)) })
	}
}

// newScene asks for a name, after asking about unsaved edits.
func (m *model) newScene() {
	if !m.hasScene.Get() {
		return
	}
	m.afterSaving(func() {
		m.sceneName.Set("")
		m.nameProblem.Set("")
		m.naming.Set(true)
	})
}

func (m *model) makeScene() {
	if err := m.session().NewScene(m.sceneName.Get()); err != nil {
		m.nameProblem.Set(err.Error())
		return
	}
	m.report(nil)
	m.naming.Set(false)
}

func newSceneDialog(m *model) fluidui.Element {
	const id = "new-scene"
	return fluidui.Dialog(
		fluidui.Input().ID(id+"-name").AccessibleName("Name").BindValue(m.sceneName).Fluid(), // Enter presses Create
		fluidui.Text("").ID(id+"-problem").BindText(m.nameProblem).Tone(fluidui.ToneDestructive),
		fluidui.FlexRow(
			fluidui.Button("Cancel").ID(id+"-cancel").Variant(fluidui.Outline).CloseTarget(id),
			fluidui.Button("Create").ID(id+"-create").OnClick(m.makeScene),
		).Gap(2*space).Justify(fluidui.JustifyEnd),
	).ID(id).Title("New scene").Description("What should it be called?").BindOpen(m.naming)
}

// projectName is how a project's directory is shown.
func projectName(dir string) string {
	return filepath.Base(dir) + " (" + filepath.Dir(dir) + ")"
}
