package ui

import (
	"errors"
	"image"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// noProject takes the actions while no project is open.
type noProject struct{}

var errNoProject = errors.New("open a project first")

func (noProject) Run()                                                {}
func (noProject) Stop()                                               {}
func (noProject) Select(string)                                       {}
func (noProject) SetPlaying(bool)                                     {}
func (noProject) ShowPictures(protocol.Show)                          {}
func (noProject) ShowEntry(session.Place, image.Point, scene.Rect)    {}
func (noProject) Preview(scene.Edit)                                  {}
func (noProject) Follow(string, int, string) error                    { return errNoProject }
func (noProject) FollowAll(string) error                              { return errNoProject }
func (noProject) MakeTemplate(string, string) error                   { return errNoProject }
func (noProject) Unlink(string) error                                 { return errNoProject }
func (noProject) TemplateIs3D(string) (bool, error)                   { return false, errNoProject }
func (noProject) Edit(scene.Edit) error                               { return errNoProject }
func (noProject) Pick(api.Vec2, func(*protocol.Placement))            {}
func (noProject) Measure(func(scene.Extent))                          {}
func (noProject) Add(session.New) (string, error)                     { return "", errNoProject }
func (noProject) Duplicate(string) (string, error)                    { return "", errNoProject }
func (noProject) Move(string, string, string) error                   { return errNoProject }
func (noProject) Undo() (session.Place, bool)                         { return session.Place{}, false }
func (noProject) Redo() (session.Place, bool)                         { return session.Place{}, false }
func (noProject) Save(bool) error                                     { return errNoProject }
func (noProject) Revert() error                                       { return errNoProject }
func (noProject) EditData(session.Place, ...data.Edit) error          { return errNoProject }
func (noProject) AddEntry(string) (string, error)                     { return "", errNoProject }
func (noProject) AddPart(string, string, string) (string, error)      { return "", errNoProject }
func (noProject) PartsOf(string, string) ([]session.Part, error)      { return nil, errNoProject }
func (noProject) DuplicateEntry(string, string, bool) (string, error) { return "", errNoProject }
func (noProject) RenameEntry(string, string, string) error            { return errNoProject }
func (noProject) Uses() ([]session.Use, error)                        { return nil, errNoProject }
func (noProject) UsesInCode(string) ([]session.CodeLine, error)       { return nil, errNoProject }
func (noProject) ScriptCode(string) (session.CodeLine, error) {
	return session.CodeLine{}, errNoProject
}
func (noProject) OpenCode(string, session.CodeLine) error { return errNoProject }
func (noProject) OpenScene(string) error                  { return errNoProject }
func (noProject) NewScene(string, bool) error             { return errNoProject }
func (noProject) NewTemplate(string) error                { return errNoProject }
func (noProject) Export() (string, error)                 { return "", errNoProject }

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
	m.shownEntry.clear()
	m.emptyLog()
	m.selected.Set("")
	m.search.Set("")
	m.closeTable()
	m.recent.Set(m.recentProjects())
}

// startPage is what there is to see while no project is open.
func startPage(m *model) fluidui.Element {
	page := fluidui.FlexColumn(
		fluidui.Text("Gomeng").FontSize(20).Weight(600),
		fluidui.Text("Make a game, or open the folder of one to edit it.").Muted(),
		fluidui.FlexRow(
			fluidui.Button("New Project…").ID("start-new-project").OnClick(m.askForProject),
			fluidui.Button("Open Project…").ID("open-project").Variant(fluidui.Outline).OnClick(m.pickProject),
		).Gap(2*space),
	).Gap(3 * space).Align(fluidui.AlignCenter).Justify(fluidui.JustifyCenter).Grow(1)
	return fluidui.FlexColumn(page).ID("start").Grow(1).BindVisible(m.noProject)
}

// These are not file names, because they have no extension.
const (
	newSceneChoice    = "new"
	newTemplateChoice = "new-template"
)

// sceneMenu shows which scene is open, and opens others.
func sceneMenu(m *model) fluidui.Element {
	menu := fluidui.NewDropdownMenu("", fluidui.DropdownMenuProps{Variant: fluidui.Outline, OnAction: m.pickScene}).
		ID("scenes").Icon("chevron-down").BindText(fluidui.Computed(m.sceneFile, session.SceneTitle)).BindOptions(m.sceneChoices).BindEnabled(m.hasScene).Grow(1)
	return fluidui.FlexRow(menu).Padding(space, space, 0, space).NoShrink()
}

func sceneChoices(scenes, templates []string) []fluidui.SelectOption {
	var options []fluidui.SelectOption
	for _, name := range scenes {
		options = append(options, fluidui.SelectOption{Value: name, Label: session.SceneTitle(name)})
	}
	if len(templates) > 0 {
		options = append(options, fluidui.SelectOption{Kind: fluidui.MenuSeparator})
	}
	for _, name := range templates {
		options = append(options, fluidui.SelectOption{Value: name, Label: session.SceneTitle(name)})
	}
	return append(options,
		fluidui.SelectOption{Kind: fluidui.MenuSeparator},
		fluidui.SelectOption{Value: newSceneChoice, Label: "New Scene…"},
		fluidui.SelectOption{Value: newTemplateChoice, Label: "New Template…"})
}

// markUnsaved puts a dot after the scenes and templates with unsaved edits.
func markUnsaved(choices []fluidui.SelectOption, unsaved []string) []fluidui.SelectOption {
	choices = slices.Clone(choices)
	for i := range choices {
		if slices.Contains(unsaved, choices[i].Value) {
			choices[i].Label += " •"
		}
	}
	return choices
}

func (m *model) pickScene(choice string) {
	switch choice {
	case m.sceneFile.Get():
	case newSceneChoice:
		m.newScene()
	case newTemplateChoice:
		m.askForName(true)
	default:
		m.openScene(choice)
	}
}

func (m *model) newScene() { m.askForName(false) }

// askForName asks for the name of a new scene or template.
func (m *model) askForName(template bool) {
	if m.hasScene.Get() && m.finishTyping() {
		m.showNaming(template, "", "")
	}
}

// askForTemplateName asks for the name of the template to make of the selected entity.
func (m *model) askForTemplateName() {
	id := m.selected.Get()
	i := slices.IndexFunc(m.entities.Get(), func(e session.Entity) bool { return e.ID == id && !e.Running })
	if i < 0 {
		return
	}
	m.showNaming(true, id, strings.ToLower(m.entities.Get()[i].Name))
}

// showNaming asks for a name. of is what templateOf becomes.
func (m *model) showNaming(template bool, of, name string) {
	m.newTemplate.Set(template)
	m.templateOf.Set(of)
	m.sceneName.Set(name)
	m.newScene3D.Set(false)
	m.nameProblem.Set("")
	m.naming.Set(true)
}

func (m *model) makeScene() {
	create := func(name string) error { return m.session().NewScene(name, m.newScene3D.Get()) }
	if m.newTemplate.Get() {
		create = m.session().NewTemplate
	}
	if of := m.templateOf.Get(); of != "" {
		create = func(name string) error { return m.session().MakeTemplate(of, name) }
	}
	if err := create(m.sceneName.Get()); err != nil {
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
		fluidui.FlexRow(
			fluidui.Switch().ID(id+"-3d").AccessibleName("In 3D").BindChecked(m.newScene3D),
			fluidui.Text("In 3D, with a camera, a sun and a ground"),
		).Gap(2*space).Align(fluidui.AlignCenter).BindVisible(fluidui.Computed(m.newTemplate, func(template bool) bool { return !template })),
		fluidui.Text("The entity and all that moves with it go into the template, and a linked one takes their place. Undo brings them back, but the template stays.").Muted().
			BindVisible(fluidui.Computed(m.templateOf, func(of string) bool { return of != "" })),
		fluidui.Text("").ID(id+"-problem").BindText(m.nameProblem).Tone(fluidui.ToneDestructive),
		fluidui.FlexRow(
			fluidui.Button("Cancel").ID(id+"-cancel").Variant(fluidui.Outline).CloseTarget(id),
			fluidui.Button("Create").ID(id+"-create").OnClick(m.makeScene),
		).Gap(2*space).Justify(fluidui.JustifyEnd),
	).ID(id).BindTitle(m.newTitle).Description("What should it be called?").BindOpen(m.naming)
}

// projectName is how a project's directory is shown.
func projectName(dir string) string {
	return filepath.Base(dir) + " (" + filepath.Dir(dir) + ")"
}
