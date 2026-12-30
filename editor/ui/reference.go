package ui

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// assetKind is what a field can refer to: the entries of a table, or the files of a kind. A
// field that refers to nothing has the zero value.
type assetKind struct {
	table string
	file  string // one of filekind, api.FileTemplate or api.FileScene
}

var (
	sheetKind    = assetKind{table: api.SheetTable}
	templateKind = assetKind{file: api.FileTemplate}
	sceneKind    = assetKind{file: api.FileScene}
)

// referredBy returns what a value of a shape refers to.
func referredBy(shape api.Shape) assetKind { return assetKind{table: shape.RefersTo, file: shape.File} }

// inFolders says if what is of a kind can be in folders, which the user goes through.
func (k assetKind) inFolders() bool {
	return k.table == "" && k != templateKind && k != sceneKind
}

// asset is something that a field can refer to.
type asset struct {
	kind assetKind
	name string // as the field has it: a key, the name of a scene or template, or the path of a file
}

// pixelFont is the only file that is not in the game's folder.
var pixelFont = asset{assetKind{file: api.FileFont}, api.PixelFont}

// inFolder says if it is a file in a folder that the user can go to.
func (a asset) inFolder() bool { return a.kind.inFolders() && a != pixelFont }

// title is what the user calls it.
func (a asset) title() string {
	if a.kind.inFolders() && a.name != "" {
		return path.Base(a.name)
	}
	return a.name
}

// assetsOf returns all that a field can refer to in a game.
func assetsOf(files []session.File, tables []session.Table, templates, scenes []string) (all []asset) {
	for _, f := range files {
		all = append(all, asset{assetKind{file: f.Kind}, f.Path})
	}
	for _, t := range tables {
		for _, e := range t.Entries {
			all = append(all, asset{assetKind{table: t.Name}, e.Key})
		}
	}
	for _, name := range templates {
		all = append(all, asset{templateKind, templateName(name)})
	}
	for _, name := range scenes {
		all = append(all, asset{sceneKind, session.SceneTitle(name)})
	}
	return all
}

// isMissing says if something that a field refers to is not there. known are the assets of
// the game.
func (m *workbench) isMissing(a asset, known []asset) bool {
	switch {
	case a.name == "" || a == pixelFont || slices.Contains(known, a):
		return false
	case a.kind.table != "":
		return m.tableNamed(a.kind.table).Name != "" // or else the game has not said which entries there are
	case !a.kind.inFolders():
		return true
	}
	_, err := os.Stat(filepath.Join(m.dir.Get(), filepath.FromSlash(a.name)))
	return errors.Is(err, os.ErrNotExist)
}

// pictureOf returns the first picture that an entry has, or false if it has none.
func (m *workbench) pictureOf(entry asset) (api.Sprite, bool) {
	t := m.tableNamed(entry.kind.table)
	at := entryIndex(t, entry.name)
	if at < 0 {
		return api.Sprite{}, false
	}
	for _, f := range t.Fields {
		v := filled(valueIn(t.Entries[at].Fields, f.Name), valueIn(t.Fresh, f.Name))
		sprite := api.Sprite{}
		switch {
		case f.Shape.Sprite:
			sprite = spriteOf(v)
		case referredBy(f.Shape) == sheetKind:
			sprite.Sheet = api.SheetRef(v.String)
		case f.Shape.File == api.FileImage:
			sprite.Image = api.ImageFile(v.String)
		}
		if sprite.Sheet != "" || sprite.Image != "" {
			return sprite, true
		}
	}
	return api.Sprite{}, false
}

// referenceElement shows what a field refers to. A click lets the user choose something else.
func referenceElement(m *workbench, r row, f *field) fluidui.Element {
	name := f.inputs[0].text
	mark := r.refers.mark()
	button := fluidui.FlexRow(
		wideButton(r.key+"/choice", r.label, func() { f.choose(r) }).Variant(fluidui.Outline),
		fluidui.NewIcon(mark.icon, fluidui.IconOptions{Color: mark.ink}).Size(markSize, markSize),
		fluidui.Text("").BindText(fluidui.Computed(name, func(name string) string {
			if name == "" {
				return "None"
			}
			return asset{r.refers, name}.title()
		})).Truncate().Grow(1).Basis(fluidui.Px(0)),
		fluidui.NewIcon(lucide.ChevronDown, fluidui.IconOptions{Color: fluidui.ColorMutedForeground}).Size(12, 12),
	).Gap(space).Padding(0, 2*space).Align(fluidui.AlignCenter).Height(fluidui.Px(rowHeight)).Grow(1).Basis(fluidui.Px(0))
	parts := []fluidui.Element{rowLabel(r), faded(button, f.missing), missingMark(m, r, f)}
	if r.refers.table != "" {
		parts = append(parts, iconButton(r.key+"/go", "arrow-right", "Go to it", func() { m.follow(session.Place{Table: r.refers.table, Key: name.Get()}) }).
			AccessibleName("Go to "+r.label).
			BindEnabled(fluidui.Computed2(name, m.assets, func(name string, known []asset) bool { return slices.Contains(known, asset{r.refers, name}) })))
	}
	if r.template != "" {
		parts = append(parts, followButton(r, f))
	}
	return lineOf(r, parts...)
}

// missingMark shows when there is nothing with the name that a field has.
func missingMark(m *workbench, r row, f *field) fluidui.Element {
	missing := fluidui.Computed2(f.inputs[0].text, m.assets, func(name string, known []asset) bool {
		return m.isMissing(asset{r.refers, name}, known)
	})
	what := "There is no such file"
	if r.refers.table != "" {
		what = "There is no such entry"
	}
	return fluidui.NewIcon(lucide.TriangleAlert, fluidui.IconOptions{Color: fluidui.ColorDestructive}).ID(r.key+"/missing").Size(14, 14).
		WithTooltip(what).BindVisible(missing)
}

// choose lets the user choose what the field of a row refers to.
func (f *field) choose(r row) {
	f.mu.Lock()
	now, start := f.current().String, f.start
	f.mu.Unlock()
	ask := choice{title: f.name, now: asset{r.refers, now}, take: func(name string) { f.commit(chosenValue(name, start)) }}
	if r.owner != (session.Place{}) && r.refers.table != "" {
		ask.add = func() { f.model.addReferred(r.owner, strings.Split(r.path, "/"), r.refers.table) }
	}
	f.model.picker.ask(ask)
}

// choice is what the user is asked to choose.
type choice struct {
	title string            // of what gets it
	now   asset             // what it refers to now; without a name if that is nothing
	take  func(name string) // gets the name of another asset, or nothing
	add   func()            // makes a new one and takes that; nil if it cannot be made here
}

// assetPicker is the dialog that chooses what a field or a cell refers to. It is for the UI
// thread, except for its properties.
type assetPicker struct {
	open    *fluidui.Property[bool]
	title   *fluidui.Property[string]
	canAdd  *fluidui.Property[bool]
	browser *fileBrowser
	asked   choice
}

func newAssetPicker(m *workbench) *assetPicker {
	p := &assetPicker{open: fluidui.NewProperty(false), title: fluidui.NewProperty(""), canAdd: fluidui.NewProperty(false)}
	all := fluidui.Computed(m.assets, func(all []asset) []asset { return append([]asset{pixelFont}, all...) })
	p.browser = newFileBrowser(m, "pick-asset", all, func(a asset) { p.choose(a.name) })
	p.open.Watch(func(open bool) {
		if !open && p.asked.now.kind.file == api.FileSound {
			_ = m.playSound("") // which cannot fail; nothing here could stop it any more
		}
	})
	return p
}

// ask opens the dialog.
func (p *assetPicker) ask(c choice) {
	p.asked = c
	p.title.Set("Choose " + c.title)
	p.canAdd.Set(c.add != nil)
	p.browser.start(c.now.kind, c.now.name)
	p.open.Set(true)
}

// choose ends the dialog with the name of an asset, or none if that is empty.
func (p *assetPicker) choose(name string) {
	p.open.Set(false)
	if name != p.asked.now.name {
		p.asked.take(name)
	}
}

func assetPickerDialog(m *workbench) fluidui.Element {
	const id = "asset-picker"
	p := m.picker
	return fluidui.Dialog(
		p.browser.element().Height(fluidui.Px(380)),
		fluidui.FlexRow(
			fluidui.Button("New").ID(id+"-new").Variant(fluidui.Outline).BindVisible(p.canAdd).OnClick(func() {
				p.open.Set(false)
				p.asked.add()
			}),
			fluidui.Button("None").ID(id+"-none").Variant(fluidui.Outline).OnClick(func() { p.choose("") }),
			fluidui.Button("Cancel").ID(id+"-cancel").Variant(fluidui.Outline).CloseTarget(id),
		).Gap(2*space).Justify(fluidui.JustifyEnd),
	).ID(id).BindTitle(p.title).BindOpen(p.open).Width(fluidui.Px(640))
}
