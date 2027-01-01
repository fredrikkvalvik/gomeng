package ui

import (
	"fmt"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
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
	ShowOverlays(overlays session.Overlays)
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

	overlays   *fluidui.Property[session.Overlays]
	overlaysOn fluidui.Ref[bool] // some show

	handledHeader *fluidui.Property[string] // the key of the header of the component that is handled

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
		overlays:     fluidui.NewProperty(session.Overlays{}),

		handledHeader: fluidui.NewProperty(""),
	}
	m.overlaysOn = fluidui.Computed(m.overlays, func(o session.Overlays) bool { return o.On && o.Any() })
	m.thumbnails = newThumbnails(func() {
		for _, w := range m.workbenches() {
			w.wake()
		}
	}, func(file paths.InGame) { m.session().DrawThumbnail(file, thumbnailSide) })
	m.snapping = newSnapping()
	m.browser = newFileBrowser(m.workbench, "files", m.assets, m.openCard)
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

// showState takes over the state of the selected entity.
func (m *model) showState(v session.View) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state, m.name, m.readOnly, m.link = v.Selected, "", false, v.Link
	for _, e := range v.Entities {
		if v.Selected != nil && e.ID == v.Selected.ID {
			m.name, m.readOnly = e.Name, e.Running
		}
	}
	m.hasEntity.Set(v.Selected != nil && !m.readOnly)
	m.followHandled()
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

// showEntity updates the fields of the selected entity, and returns its rows. Call it with
// mu held.
func (m *model) showEntity() []row {
	m.keepBrush()
	state := m.state
	if state == nil {
		return nil
	}
	entity := state.ID
	form := &form{m: m.workbench, readOnly: m.readOnly, linked: m.link != nil}
	show := func(key string, of scene.OwnField, kind rowKind, v api.Value, known api.FieldShape, edit func(api.Value) scene.Edit) {
		if known.Hidden {
			return
		}
		name := of.Field
		low, high := sliderOf(known)
		ofScript := of.Component != scene.TransformIndex && state.Components[of.Component].Script.IsSet()
		form.add(rowSpec{limits: limitsOf(known), low: low, high: high, strict: ofScript, link: m.linkRow(state, of), key: key, name: inWords(name), comment: m.comments.Get().Of(known), kind: kind, options: optionsFor(known.Shape, v), refers: known.Shape.Refers, required: !known.Optional, value: v, change: func(v api.Value) error {
			return m.edit(edit(v))
		}, changeItem: func(v api.Value, item int) error {
			made := edit(v)
			if set, ok := made.(scene.SetField); ok && set.Field == name { // or else it is not that vector
				set.Item = item
				made = set
			}
			return m.edit(made)
		}})
	}
	// known has the shapes of the fields, as far as there are any.
	add := func(component int, known []api.FieldShape, name api.FieldName, v api.Value) {
		kind, shape := kindOf(v), api.FieldShape{}
		if at := slices.IndexFunc(known, func(f api.FieldShape) bool { return f.Name == name }); at >= 0 {
			shape = known[at]
			kind = kindOfShape(shape.Shape)
		}
		show(fmt.Sprintf("%s/%d/%s", state.ID, component, name), scene.OwnField{Component: component, Field: name}, kind, v, shape, func(v api.Value) scene.Edit {
			return scene.SetField{Entity: entity, Component: component, Field: name, Value: v}
		})
	}
	header := func(component int, label, comment string, script api.ScriptName, overlays []string) {
		form.header(row{label: label, comment: comment, script: script, entity: state.ID, component: component, overlays: overlays, key: fmt.Sprintf("%s/%d", state.ID, component)})
	}

	show(string(entity)+"/name", scene.OwnField{Component: scene.TransformIndex, Field: api.NameField}, stringRow, api.Value{Kind: api.KindString, String: m.name}, api.FieldShape{}, func(v api.Value) scene.Edit {
		return scene.Rename{Entity: entity, Name: scene.EntityName(v.String)}
	})
	form.rows = append(form.rows, m.templateRows(state.ID)...)
	header(scene.TransformIndex, "Transform", m.comments.Get().OfType(scene.TransformFields()[0].In), api.NoScript, nil)
	in3D := slices.ContainsFunc(state.Components, func(c protocol.ComponentState) bool { return c.Type == api.Transform3DComponent })
	for _, f := range transformFields(state.Transform) {
		if in3D && slices.Contains([]api.FieldName{api.PositionField, api.RotationField, api.ScaleField}, f.Name) {
			continue // its Transform3D has those that count
		}
		add(scene.TransformIndex, scene.TransformFields(), f.Name, f.Value)
	}
	for i, c := range state.Components {
		label := m.components.Title(c.Type)
		if c.Script.IsSet() {
			label += ": " + string(c.Script)
		}
		header(i, label, componentComment(m.comments.Get(), m.components, m.types.Scripts, c.Type, c.Script), c.Script, m.overlaysFor(c.Type, c.Script))
		if c.Type == api.TilemapComponent {
			tiles, key := tilemapOf(c), fmt.Sprintf("%s/%d", state.ID, i)
			for _, f := range c.Fields {
				switch {
				case f.Name == api.RowsField:
					show(key+"/Rows", scene.OwnField{Component: i, Field: api.SizeField}, vectorRow, sizeOf(tiles), api.FieldShape{Limits: &scene.MapLimits}, m.resize(entity, i))
				default:
					add(i, m.components.Fields(c.Type), f.Name, f.Value)
				}
			}
			if m.brush != nil && m.brush.component == i && m.brush.tile > 0 && tiles.Sheet.IsSet() {
				form.add(m.groupsRow(key, tiles.Sheet, m.brush.tile))
			}
			if !form.folded && !m.readOnly && m.link == nil {
				form.rows = append(form.rows, row{kind: paletteRow, key: key + "/palette", entity: state.ID, component: i})
			}
			continue
		}
		if m.told && !m.components.Has(c.Type) && !form.folded {
			form.rows = append(form.rows, row{kind: problemRow, key: fmt.Sprintf("%s/%d/problem", state.ID, i), label: "The game has no " + string(c.Type)})
		}
		known := m.components.Fields(c.Type)
		if c.Script.IsSet() {
			known = m.scriptFields(c.Script)
		}
		on := m.scriptTarget(i, known, in3D)
		form.addTools(m.toolsOfScript(c.Script), on)
		if c.Type == api.SpriteComponent {
			form.add(rowSpec{
				key: fmt.Sprintf("%s/%d/picture", state.ID, i), name: "Picture", kind: spriteRow, value: api.Value{Kind: api.KindStruct, Fields: c.Fields},
				change: func(v api.Value) error { return m.edit(spriteEdits(state.ID, i, c.Fields, v.Fields)) },
			})
		}
		for _, f := range c.Fields {
			inner, ok := on.all.At(on.types, api.PathTo(f.Name))
			if ok && c.Script.IsSet() && len(inner.Shape.Tools) == 0 && (isItems(inner.Shape) || isGroup(inner.Shape)) {
				form.addField(on, api.PathTo(f.Name), rowSpec{key: on.place + "/" + string(f.Name), link: m.linkRow(state, scene.OwnField{Component: i, Field: f.Name})})
				continue
			}
			add(i, known, f.Name, f.Value)
			if ok {
				form.addTools(inner.Shape.Tools, on.ofField(f.Name))
			}
		}
	}
	if m.readOnly || m.link != nil {
		return form.rows
	}
	return append(form.rows, row{kind: addRow, label: "Add component", key: string(entity) + "/add"})
}

// scriptTarget returns the target for a component of the selected entity, whose fields known
// describes. Call it with mu held.
func (m *model) scriptTarget(i int, known []api.FieldShape, in3D bool) target {
	id, c := m.state.ID, m.state.Components[i]
	return target{
		at: session.ToolPlace{Place: session.Place{Entity: id}, Component: i}, in3D: in3D, place: fmt.Sprintf("%s/%d", id, i),
		all: data.SpotOf(known, c.Fields, nil), types: m.types,
		set: func(field api.FieldName, v api.Value) error {
			return m.edit(scene.SetField{Entity: id, Component: i, Field: field, Value: v})
		},
		now: func() (target, bool) {
			if m.state == nil || m.state.ID != id || i >= len(m.state.Components) || m.state.Components[i].Script != c.Script {
				return target{}, false
			}
			return m.scriptTarget(i, m.scriptFields(c.Script), in3D), true
		},
	}
}

// scriptFields describes the fields of a script, if its name is not empty and the
// game has it. Call it with mu held.
func (m *model) scriptFields(name api.ScriptName) []api.FieldShape {
	if at := slices.IndexFunc(m.types.Scripts, func(t api.ScriptType) bool { return t.Name == name }); at >= 0 {
		return m.types.Scripts[at].Fields
	}
	return nil
}

// removeComponent takes the component under a header off the selected entity.
func (m *model) removeComponent(header row) {
	_ = m.edit(scene.RemoveComponent{Entity: header.entity, Index: header.component}) // edit shows the error
}

// edit makes an edit, or says why it could not be made.
func (m *model) edit(edit scene.Edit) error {
	if m.trying {
		m.session().Preview(edit)
		return nil
	}
	err := m.session().Edit(edit)
	m.report(err)
	return err
}
