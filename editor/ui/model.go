package ui

import (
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

// controls is what the window does to a session.
type controls interface {
	Run()
	Stop()
	Select(id api.EntityID)
	SetPlaying(playing bool)
	ShowPictures(show protocol.Show)
	StandStill(on bool)
	ShowOverlays(overlays settings.Overlays)
	ShowPreview(show protocol.ShowPreview)
	DrawThumbnail(file paths.InGame, side int)
	Pick(at api.Vec2, picked func(*protocol.Placement))
	Measure(measured func(scene.Extent))
	UseTool(at session.ToolPlace, call api.ToolCall, try bool, answered func(answer api.ToolAnswer, problem string))
	Touch(entity api.EntityID, at []api.Vec2, touched func(places []api.Vec3))
	Preview(edit scene.Edit)
	Edit(edit scene.Edit) error
	Follow(entity api.EntityID, component int, field api.FieldName) error
	FollowAll(entity api.EntityID) error
	Unlink(entity api.EntityID) error
	MakeTemplate(entity api.EntityID, as api.TemplateRef) error
	TemplateIs3D(template api.TemplateRef) (bool, error)
	Add(what session.New) (id api.EntityID, err error)
	Duplicate(entity api.EntityID) (id api.EntityID, err error)
	Move(entity api.EntityID, to scene.Destination) error
	Undo() (at session.Place, ok bool)
	Redo() (at session.Place, ok bool)
	Save(replace bool) error
	Revert() error
	OpenScene(file paths.InGame) error
	PutUnder(template bool, name, under string) error
	NewScene(as api.SceneRef, in3D bool) error
	CopyScene(of paths.InGame, as api.SceneRef) error
	DeleteScene(file paths.InGame) error
	NewTemplate(as api.TemplateRef) error
	Export() (folder paths.OnDisk, err error)
	EditData(at session.Place, edits ...data.Edit) error
	AddEntry(table api.TableName) (key api.EntryKey, err error)
	AddPart(owner api.DataID, path api.FieldPath) (key api.EntryKey, err error)
	PartsOf(id api.DataID) ([]api.DataID, error)
	DuplicateEntry(original api.DataID, withParts bool) (key api.EntryKey, err error)
	RenameEntry(id api.DataID, to api.EntryKey) error
	Uses() ([]session.Use, error)
	ScriptCode(name api.ScriptName) (session.CodeLine, error)
	NewScript(typed string, entity api.EntityID) (project.Script, error)
	OpenCode(command string, at session.CodeLine) error
	OpenEntry(of api.DataID, out session.Output) (*session.Workbench, error)
	OwnerOf(id api.DataID) *session.Workbench
}

// model is what the window shows. The session updates it through show, and the
// widgets follow its properties.
type model struct {
	*workbench

	selected  *fluidui.Property[api.EntityID]
	has3D     fluidui.Ref[bool]       // something of the scene is in the 3D world
	ownEye    *fluidui.Property[bool] // the user looks at that with an eye of their own
	lentFocus bool                    // the scene has the focus of the list while F is held
	ownView3D fluidui.Ref[bool]       // that is so now: never while the game plays
	brushText *fluidui.Property[string]
	hasEntity *fluidui.Property[bool] // one is selected that can be edited
	// The table that is in the middle in place of the scene, or nothing.
	middle        *fluidui.Property[api.TableName]
	tableInMiddle fluidui.Ref[bool]
	sceneInMiddle fluidui.Ref[bool]
	sheet         fluidui.Ref[openSheet]

	// The dialogs that are open.
	leaving  *fluidui.Property[bool] // about unsaved edits; next has what comes after
	conflict *fluidui.Property[bool]
	goesOn   bool                      // keeping the edits in a conflict ends what leaving has asked about; for the UI thread only
	renaming *fluidui.Property[bool]   // what else changes; next does it
	copying  *fluidui.Property[bool]   // whether to copy the parts too
	clearing *fluidui.Property[bool]   // whether to clear the build cache
	question *fluidui.Property[string] // what those three say
	share    func()                    // the other answer to copying, for the UI thread only

	exporting exporting
	creating  newProject
	browser   *fileBrowser
	finder    *finder
	snapping  *snapping

	overlays   *fluidui.Property[settings.Overlays]
	overlaysOn fluidui.Ref[bool] // some show

	handledHeader *fluidui.Property[elementID] // the key of the header of the component that is handled

	outside *fluidui.Property[bool]   // the user has left the inside of the scene
	inside  fluidui.Ref[bool]         // the project view shows that
	search  *fluidui.Property[string] // what the names in the entity list must have

	shownLog     fluidui.Ref[[]session.LogLine]
	onlyProblems *fluidui.Property[bool]

	panel     *scenePanel
	tree      *entityTree
	list      *projectList
	newScript *newScript
	adding    *componentPicker
	trail     *trail
	data      *dataTable // the one in the middle
	sheets    *sheetEditor

	panelTables map[api.TableName]*dataTable // those that a panel shows; for the UI thread only

	// The mu of the workbench guards these.
	next     func()                // what to do when unsaved edits are saved or given up
	state    *protocol.EntityState // what the rows show while no table is open
	handled  handled               // the component of that with the gizmos
	name     string                // of that entity
	readOnly bool                  // it is not in the scene being edited
	link     *session.Link         // nil if it does not come from a placed template
	brush    *brush                // nil if the user does not paint
	beside   []*entryWorkbench     // the other windows
}

func newModel() *model {
	m := &model{
		workbench:    newWorkbench(newShared(), session.Place{}),
		selected:     fluidui.NewProperty(api.NoEntity),
		hasEntity:    fluidui.NewProperty(false),
		brushText:    fluidui.NewProperty(""),
		middle:       fluidui.NewProperty(api.NoTable),
		leaving:      fluidui.NewProperty(false),
		conflict:     fluidui.NewProperty(false),
		renaming:     fluidui.NewProperty(false),
		copying:      fluidui.NewProperty(false),
		clearing:     fluidui.NewProperty(false),
		question:     fluidui.NewProperty(""),
		exporting:    newExporting(),
		creating:     newNewProject(),
		outside:      fluidui.NewProperty(false),
		search:       fluidui.NewProperty(""),
		ownEye:       fluidui.NewProperty(true),
		onlyProblems: fluidui.NewProperty(false),
		panelTables:  map[api.TableName]*dataTable{},
		overlays:     fluidui.NewProperty(settings.Overlays{}),

		handledHeader: fluidui.NewProperty(noElement),
	}
	m.overlaysOn = fluidui.Computed(m.overlays, func(o settings.Overlays) bool { return o.On && o.Any() })
	m.thumbnails = newThumbnails(func() {
		for _, w := range m.workbenches() {
			w.wake()
		}
	}, func(file paths.InGame) { m.session().DrawThumbnail(file, thumbnailSide) })
	m.snapping = newSnapping()
	m.browser = newFileBrowser(m.workbench, filesID, m.assets, m.openCard)
	m.finder = newFinder(m)
	m.browser.drags, m.browser.about = true, m.cardThing
	m.panel = newScenePanel(m)
	m.surfaces = append(m.surfaces, &m.panel.gripped)
	m.tree = &entityTree{model: m, unfolded: map[string]bool{}, renaming: fluidui.NewProperty(api.NoEntity), name: fluidui.NewProperty("")}
	m.list = newProjectList(m)
	m.newScript = newNewScript(m)
	m.adding = newComponentPicker(m)
	m.trail = newTrail()
	m.data = newDataTable(m, gridID, m.middle)
	m.tableInMiddle = fluidui.Computed(m.data.opened, func(t session.Table) bool { return t.Name.IsSet() })
	m.sceneInMiddle = fluidui.Computed(m.data.opened, func(t session.Table) bool { return !t.Name.IsSet() })
	m.inside = fluidui.Computed2(fluidui.Computed2(m.sceneInMiddle, m.outside, func(scene, outside bool) bool { return scene && !outside }), m.hasScene, func(in, open bool) bool { return in && open })
	m.inside.Watch(func(bool) { m.clearSearch() }) // it was about the other list
	m.sheet = fluidui.Computed2(m.data.opened, m.data.entry, sheetIn)
	m.sheets = newSheetEditor(m)
	m.elsewhere = func(table api.TableName, field api.FieldName) bool {
		return table == api.SheetTable && field == animationsField
	}
	m.selected.Watch(func(id api.EntityID) {
		m.session().Select(id)
		m.newScript.entity.Set(api.NoEntity) // it was for the one before
		if id.IsSet() {
			m.closeTable()
		}
	})
	m.entry.Watch(func(api.EntryKey) { m.followEntry() })
	m.has3D = fluidui.Computed(m.entities, in3D)
	both := func(a, b bool) bool { return a && b }
	m.ownView3D = fluidui.Computed2(fluidui.Computed2(m.has3D, m.ownEye, both), m.playing, func(own, playing bool) bool { return own && !playing })
	m.shownLog = fluidui.Computed2(m.logged, m.onlyProblems, filterLog)
	m.register()
	return m
}

// session is where the main window sends what the user does, also what only it can do.
func (m *model) session() controls { return m.shared.session() }

func (m *model) run() { m.session().Run() }

func (m *model) stop() { m.session().Stop() }

func (m *model) play() { m.session().SetPlaying(true) }

func (m *model) pause() { m.session().SetPlaying(false) }

// show takes over a new view of the session.
func (m *model) show(v session.View) {
	m.shared.show(v)
	m.title.Set(titleOf(v))
	m.followOverlays(v)
	m.showState(v)
	m.workbench.show(v)
	if ui := m.ui.Load(); ui != nil && m.finder.open.Get() {
		ui.Post(m.finder.refresh)
	}
}

func titleOf(v session.View) string {
	title := v.Project + " – Gomeng"
	switch {
	case !v.SceneFile.IsSet():
		return title
	case v.Unsaved:
		return session.SceneTitle(v.SceneFile) + " (unsaved) – " + title
	}
	return session.SceneTitle(v.SceneFile) + " – " + title
}
