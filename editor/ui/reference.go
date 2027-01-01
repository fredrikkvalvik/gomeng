package ui

import (
	"errors"
	"os"
	"path"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

var (
	sheetKind     = api.SheetTable.Kind()
	animationKind = api.RefKind{What: api.RefAnimation}
	templateKind  = api.RefKind{What: api.RefTemplate}
	sceneKind     = api.RefKind{What: api.RefScene}
	entityKind    = api.RefKind{What: api.RefEntity}
)

// inFolders says if what is of a kind can be in folders, which the user goes through.
func inFolders(kind api.RefKind) bool {
	return kind == anyKind || kind.IsFile() && kind != templateKind && kind != sceneKind
}

// asset is something that a field can refer to.
type asset struct {
	kind api.RefKind
	name api.RefName
}

func assetOf(to data.Target) asset { return asset{to.Kind, to.Name} }

// assetIn returns what the text in a field refers to.
func assetIn(kind api.RefKind, text string) asset { return asset{kind, api.NewRefName(text)} }

// pixelFont is the only file that is not in the game's folder.
var pixelFont = assetOf(data.TargetOf(api.PixelFont))

// inFolder says if it is a file in a folder that the user can go to.
func (a asset) inFolder() bool { return inFolders(a.kind) && a != pixelFont }

// title is what the user calls it.
func (a asset) title() string {
	if inFolders(a.kind) && a.name.IsSet() {
		return path.Base(string(a.name))
	}
	if kind, owner, ok := a.kind.Owner(a.name); ok && inFolders(kind) && owner != a.name {
		return string(a.kind.In(api.NewRefName(path.Base(string(owner))), a.name))
	}
	return string(a.name)
}

// assetsOf returns all that a field can refer to in a game.
func assetsOf(files []session.File, tables []session.Table, templates, scenes []paths.InGame) (all []asset) {
	for _, f := range files {
		all = append(all, asset{api.RefKind{What: f.Kind}, filekind.NameOf(f.Path)})
		for _, name := range f.Animations {
			all = append(all, assetOf(data.TargetOf(api.ModelAnimationOf(api.RefTo[api.ModelRef](string(f.Path)), name))))
		}
	}
	for _, t := range tables {
		if t.Name == api.SettingsTable {
			continue // which no field refers to
		}
		for _, e := range t.Entries {
			all = append(all, assetOf(session.TargetAt(session.Place{Table: t.Name, Key: e.Key})))
			for _, inside := range data.Inside(t.Name, e) {
				all = append(all, assetOf(inside))
			}
		}
	}
	for _, file := range slices.Concat(templates, scenes) {
		all = append(all, assetOf(session.TargetAt(session.Place{Scene: file})))
	}
	return all
}

// entityAssets returns the entities that a field can refer to.
func entityAssets(entities []session.Entity) []asset {
	all := make([]asset, len(entities))
	for i, e := range entities {
		all[i] = assetOf(data.TargetOf(e.ID.Ref()))
	}
	return all
}

// titleOf is what the user calls something that a field refers to. Only an entity has a name
// that is not what refers to it.
func (m *workbench) titleOf(a asset) string {
	if a.kind == entityKind {
		all := m.entities.Get()
		id := api.RefTo[api.EntityRef](string(a.name)).ID()
		if at := slices.IndexFunc(all, func(e session.Entity) bool { return e.ID == id }); at >= 0 {
			return all[at].Name
		}
	}
	return a.title()
}

// targetOf returns what fields have for an asset. An entity is in the open scene.
func (m *workbench) targetOf(a asset) data.Target {
	to := data.Target{Kind: a.kind, Name: a.name}
	if a.kind == entityKind {
		to.In = m.sceneFile.Get()
	}
	return to
}

// isMissing says if something that a field refers to is not there. known are the assets of
// the game.
func (m *workbench) isMissing(a asset, known []asset) bool {
	in := a.kind
	owner, name, inside := a.kind.Owner(a.name)
	if inside {
		in = owner
	}
	switch {
	case !a.name.IsSet() || a == pixelFont || slices.Contains(known, a):
		return false
	case inside && inFolders(owner): // the list only has the models in the folder for files
		return slices.Contains(known, asset{owner, name}) || m.isMissing(asset{owner, name}, known)
	case in.Table.IsSet():
		return m.tableNamed(in.Table).Name.IsSet() // or else the game has not said which entries there are
	case !inFolders(a.kind):
		return true
	}
	_, err := os.Stat(string(filekind.Path(a.kind.What, a.name).OnDisk(m.dir.Get())))
	return errors.Is(err, os.ErrNotExist)
}

// pictureOf returns an animation, or the first picture that an entry has. It is false if there
// is none.
func (m *workbench) pictureOf(a asset) (api.Sprite, bool) {
	if a.kind == animationKind {
		return api.Sprite{Animation: api.RefTo[api.AnimationRef](string(a.name))}, true
	}
	t := m.tableNamed(a.kind.Table)
	at := data.EntryIndex(t.Entries, a.kind.Entry(a.name).Key)
	if at < 0 {
		return api.Sprite{}, false
	}
	for _, f := range t.Fields {
		v := filled(data.ValueIn(t.Entries[at].Fields, f.Name), data.ValueIn(t.Fresh, f.Name))
		sprite := api.Sprite{}
		switch {
		case f.Shape.Sprite:
			sprite = spriteOf(v)
		case f.Shape.Refers == sheetKind:
			sprite.Sheet = api.RefTo[api.SheetRef](v.String)
		case f.Shape.Refers == animationKind:
			sprite.Animation = api.RefTo[api.AnimationRef](v.String)
		case f.Shape.Refers.What == api.RefImage:
			sprite.Image = api.RefTo[api.ImageRef](v.String)
		}
		if sprite.Shown().IsSet() || sprite.Image.IsSet() {
			return sprite, true
		}
	}
	return api.Sprite{}, false
}

// referenceElement shows what a field refers to. A click lets the user choose something else.
func referenceElement(m *workbench, r row, f *field) fluidui.Element {
	name := f.inputs[0].text
	mark := kindMark(r.refers)
	choice := describedAs(wideButton(r.key+"/choice", r.label, func() { f.choose(r) }), r.comment).Variant(fluidui.Outline)
	if choice.Widget.Disabled = r.readOnly; !r.readOnly && r.refers == entityKind {
		takeEntity(choice.Widget, f, r.refers)
	}
	button := fluidui.FlexRow(
		choice,
		fluidui.NewIcon(mark.icon, fluidui.IconOptions{Color: mark.ink}).Size(markSize, markSize),
		fluidui.Text("").BindText(fluidui.Computed2(name, m.assets, func(name string, _ []asset) string {
			if name == "" {
				return "None"
			}
			return m.titleOf(assetIn(r.refers, name))
		})).Truncate().Grow(1).Basis(fluidui.Px(0)),
		fluidui.NewIcon(lucide.ChevronDown, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}).Size(12, 12),
	).Gap(space).Padding(0, 2*space).Align(fluidui.AlignCenter).Height(fluidui.Px(rowHeight)).Grow(1).Basis(fluidui.Px(0))
	parts := []fluidui.Element{
		rowLabel(m, r), faded(button, f.missing),
		mistakeMark(r.key+"/missing", "There is no such "+r.refers.Title(), fluidui.Computed2(name, m.assets, func(name string, known []asset) bool {
			return m.isMissing(assetIn(r.refers, name), known)
		})),
	}
	if r.required {
		parts = append(parts, mistakeMark(r.key+"/empty", "It is empty", fluidui.Computed(name, func(name string) bool { return name == "" })))
	}
	to := func() (session.Place, bool) { return session.PlaceOf(m.targetOf(assetIn(r.refers, name.Get()))) }
	if _, ok := to(); ok {
		parts = append(parts, iconButton(r.key+"/go", lucide.ArrowRight, "Go to it", func() {
			at, _ := to()
			m.follow(at)
		}).
			AccessibleName("Go to "+r.label).
			BindEnabled(fluidui.Computed2(name, m.assets, func(name string, known []asset) bool { return slices.Contains(known, assetIn(r.refers, name)) })))
	}
	if r.template.IsSet() {
		parts = append(parts, followButton(r, f))
	}
	return lineOf(r, parts...)
}

// takeEntity lets an entity of the list be dropped on a field.
func takeEntity(on *fluidui.Widget, f *field, kind api.RefKind) {
	on.DropTypes = []string{entityDrag}
	onEvent := on.OnEvent
	on.OnEvent = func(event fluidui.Event) {
		if drag, _ := event.Value.(fluidui.DragEvent); event.Type == fluidui.Drop {
			if id, ok := drag.Data.(string); ok {
				f.commit(kind.Value(api.NewRefName(id)))
			}
			return
		}
		if onEvent != nil {
			onEvent(event)
		}
	}
}

// mistakeMark shows that what a field refers to is not right.
func mistakeMark(id elementID, what string, visible fluidui.Ref[bool]) fluidui.Element {
	return fluidui.NewIcon(lucide.TriangleAlert, fluidui.IconOptions{Color: fluidui.ColorDestructive}).ID(string(id)).Size(14, 14).
		WithTooltip(what).BindVisible(visible)
}

// choose lets the user choose what the field of a row refers to.
func (f *field) choose(r row) {
	f.mu.Lock()
	now, start := f.current().String, f.start
	f.mu.Unlock()
	ask := choice{title: f.name, now: assetIn(r.refers, now), take: func(name api.RefName) { f.commit(chosenValue(r.refers.Value(name), start)) }}
	if r.owner != (session.Place{}) && r.refers.Table.IsSet() {
		ask.add = func() { f.model.addReferred(r.owner, r.path, r.refers.Table) }
	}
	f.model.picker.ask(ask)
}

// choice is what the user is asked to choose.
type choice struct {
	title string                 // of what gets it
	now   asset                  // what it refers to now; without a name if that is nothing
	take  func(name api.RefName) // gets the name of another asset, or nothing
	add   func()                 // makes a new one and takes that; nil if it cannot be made here
}

// assetPicker is the dialog that chooses what a field or a cell refers to. It is for the UI
// thread, except for its properties.
type assetPicker struct {
	open   *fluidui.Property[bool]
	title  *fluidui.Property[string]
	canAdd *fluidui.Property[bool]
	// One of these shows what there is.
	browser    *fileBrowser
	entities   *entityPicker
	ofEntities *fluidui.Property[bool]
	asked      choice
}

const assetBrowserID elementID = "pick-asset"

func newAssetPicker(m *workbench) *assetPicker {
	p := &assetPicker{open: fluidui.NewProperty(false), title: fluidui.NewProperty(""), canAdd: fluidui.NewProperty(false), ofEntities: fluidui.NewProperty(false)}
	p.entities = newEntityPicker(m, func(id string) { p.choose(api.NewRefName(id)) })
	all := fluidui.Computed(m.assets, func(all []asset) []asset { return append([]asset{pixelFont}, all...) })
	p.browser = newFileBrowser(m, assetBrowserID, all, func(a asset) { p.choose(a.name) })
	p.open.Watch(func(open bool) {
		if !open && p.asked.now.kind.What == api.RefSound {
			_ = m.playSound(paths.Nowhere) // which cannot fail; nothing here could stop it any more
		}
	})
	return p
}

// ask opens the dialog.
func (p *assetPicker) ask(c choice) {
	p.asked = c
	p.title.Set("Choose " + c.title)
	p.canAdd.Set(c.add != nil)
	if p.ofEntities.Set(c.now.kind == entityKind); p.ofEntities.Get() {
		p.entities.start(string(c.now.name))
	} else {
		p.browser.start(c.now.kind, c.now.name)
	}
	p.open.Set(true)
}

// choose ends the dialog with the name of an asset, or none if that is empty.
func (p *assetPicker) choose(name api.RefName) {
	p.open.Set(false)
	if name != p.asked.now.name {
		p.asked.take(name)
	}
}

func assetPickerDialog(m *workbench) fluidui.Element {
	const id = "asset-picker"
	p := m.picker
	return fluidui.Dialog(
		p.browser.element().Height(fluidui.Px(380)).BindVisible(fluidui.Computed(p.ofEntities, func(entities bool) bool { return !entities })),
		p.entities.element().Height(fluidui.Px(380)).BindVisible(p.ofEntities),
		fluidui.FlexRow(
			fluidui.Button("New").ID(id+"-new").Variant(fluidui.Outline).BindVisible(p.canAdd).OnClick(func() {
				p.open.Set(false)
				p.asked.add()
			}),
			fluidui.Button("None").ID(id+"-none").Variant(fluidui.Outline).OnClick(func() { p.choose(api.NoRefName) }),
			fluidui.Button("Cancel").ID(id+"-cancel").Variant(fluidui.Outline).CloseTarget(id),
		).Gap(2*space).Justify(fluidui.JustifyEnd),
	).ID(id).BindTitle(p.title).BindOpen(p.open).Width(fluidui.Px(640))
}
