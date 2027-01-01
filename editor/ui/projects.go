package ui

import (
	"errors"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/project"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// noProject takes what the user does while no project is open.
type noProject struct{}

var errNoProject = errors.New("open a project first")

func (noProject) Run()                                                                        {}
func (noProject) Stop()                                                                       {}
func (noProject) Select(api.EntityID)                                                         {}
func (noProject) SetPlaying(bool)                                                             {}
func (noProject) StandStill(bool)                                                             {}
func (noProject) ShowPictures(protocol.Show)                                                  {}
func (noProject) ShowOverlays(settings.Overlays)                                              {}
func (noProject) ShowPreview(protocol.ShowPreview)                                            {}
func (noProject) DrawThumbnail(paths.InGame, int)                                             {}
func (noProject) Preview(scene.Edit)                                                          {}
func (noProject) Follow(api.EntityID, int, api.FieldName) error                               { return errNoProject }
func (noProject) FollowAll(api.EntityID) error                                                { return errNoProject }
func (noProject) MakeTemplate(api.EntityID, api.TemplateRef) error                            { return errNoProject }
func (noProject) Unlink(api.EntityID) error                                                   { return errNoProject }
func (noProject) TemplateIs3D(api.TemplateRef) (bool, error)                                  { return false, errNoProject }
func (noProject) Edit(scene.Edit) error                                                       { return errNoProject }
func (noProject) Pick(api.Vec2, func(*protocol.Placement))                                    {}
func (noProject) Measure(func(scene.Extent))                                                  {}
func (noProject) UseTool(session.ToolPlace, api.ToolCall, bool, func(api.ToolAnswer, string)) {}
func (noProject) Touch(api.EntityID, []api.Vec2, func([]api.Vec3))                            {}
func (noProject) Add(session.New) (api.EntityID, error)                                       { return api.NoEntity, errNoProject }
func (noProject) Duplicate(api.EntityID) (api.EntityID, error)                                { return api.NoEntity, errNoProject }
func (noProject) Move(api.EntityID, scene.Destination) error                                  { return errNoProject }
func (noProject) Undo() (session.Place, bool)                                                 { return session.Place{}, false }
func (noProject) Redo() (session.Place, bool)                                                 { return session.Place{}, false }
func (noProject) Save(bool) error                                                             { return errNoProject }
func (noProject) Revert() error                                                               { return errNoProject }
func (noProject) EditData(session.Place, ...data.Edit) error                                  { return errNoProject }
func (noProject) AddEntry(api.TableName) (api.EntryKey, error)                                { return api.NoKey, errNoProject }
func (noProject) AddPart(api.DataID, api.FieldPath) (api.EntryKey, error) {
	return api.NoKey, errNoProject
}
func (noProject) PartsOf(api.DataID) ([]api.DataID, error) { return nil, errNoProject }
func (noProject) DuplicateEntry(api.DataID, bool) (api.EntryKey, error) {
	return api.NoKey, errNoProject
}
func (noProject) RenameEntry(api.DataID, api.EntryKey) error { return errNoProject }
func (noProject) Uses() ([]session.Use, error)               { return nil, errNoProject }
func (noProject) ScriptCode(api.ScriptName) (session.CodeLine, error) {
	return session.CodeLine{}, errNoProject
}
func (noProject) NewScript(string, api.EntityID) (project.Script, error) {
	return project.Script{}, errNoProject
}
func (noProject) OpenCode(string, session.CodeLine) error    { return errNoProject }
func (noProject) OpenScene(paths.InGame) error               { return errNoProject }
func (noProject) PutUnder(bool, string, string) error        { return errNoProject }
func (noProject) NewScene(api.SceneRef, bool) error          { return errNoProject }
func (noProject) DeleteScene(paths.InGame) error             { return errNoProject }
func (noProject) CopyScene(paths.InGame, api.SceneRef) error { return errNoProject }
func (noProject) NewTemplate(api.TemplateRef) error          { return errNoProject }
func (noProject) Export() (paths.OnDisk, error)              { return paths.Nowhere, errNoProject }
func (noProject) OpenEntry(api.DataID, session.Output) (*session.Workbench, error) {
	return nil, errNoProject
}
func (noProject) OwnerOf(api.DataID) *session.Workbench { return nil }

// pickProject lets the user choose a folder to open.
func (m *model) pickProject() {
	go func() { // the dialog blocks until the user is done
		dir, err := m.pickFolder()
		if err != nil {
			m.report(err)
		} else if dir.IsSet() {
			m.openProject(dir)
		}
	}()
}

// openProject opens the game in dir, after asking about unsaved edits.
func (m *model) openProject(dir paths.OnDisk) {
	m.afterSaving(func() { go m.switchTo(dir) }) // the old game takes a moment to end
}

// switchTo opens a project in place of the last one. If it is not a game, that
// one stays.
func (m *model) switchTo(dir paths.OnDisk) {
	m.switching.Lock()
	defer m.switching.Unlock()
	opened, err := m.open(dir)
	m.report(err)
	if err != nil {
		return
	}
	m.closeWindows() // they are about the old one
	m.connect(opened)
	m.panel.clear()
	m.shownEntry.clear()
	m.selected.Set(api.NoEntity)
	m.clearSearch()
	m.closeTable()
	m.trail.clear()
	m.outside.Set(false)
	m.recent.Set(m.recentProjects())
}

// loadSettings takes over those of the game in a directory.
func (m *model) loadSettings(dir paths.OnDisk) {
	settings := m.settingsOf(dir)
	m.panel.snapping.keep = settings.KeepSnapping
	m.panel.snapping.load(settings.Snapping())
	m.colorWay.keep = settings.KeepColors
	m.colorWay.now.Set(settings.Colors().Numbers)
	m.panels.follow(settings.LayoutOf("", m.panels.first))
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

// projectName is how a project's directory is shown.
func projectName(dir paths.OnDisk) string {
	return string(dir.Base()) + " (" + string(dir.Folder()) + ")"
}
