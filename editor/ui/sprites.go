package ui

import (
	"cmp"
	"image"
	"path"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

const (
	spritePickerID elementID = "sprite-picker"

	spriteRowHeight                   = 44
	spriteSide                        = 40 // of the picture in a row and on a card
	spriteCardWidth, spriteCardHeight = 64, 64
	mostSprites                       = 400 // of all sheets together; a search finds the rest
)

// spritePictures has the images of sheets, as they are drawn in small. It is for the UI thread.
type spritePictures struct {
	m    *workbench
	made map[api.ImageRef]*sheetPicture
}

// of returns an image, or nil if it cannot be shown.
func (p *spritePictures) of(image api.ImageRef) *sheetPicture {
	picture := p.made[image]
	if picture == nil {
		if p.made == nil {
			p.made = map[api.ImageRef]*sheetPicture{}
		}
		picture = &sheetPicture{}
		p.made[image] = picture
	}
	if picture.loadImage(p.m, image) != nil {
		return nil // the game says what is wrong, with more words
	}
	return picture
}

// paint draws what a Sprite shows at first. It draws nothing if there is nothing to see.
func (p *spritePictures) paint(r *fluidui.Renderer, box fluidui.Rect, sprite api.Sprite) {
	sheet := api.Sheet{Image: sprite.Image}
	inSheet := sprite.Shown().IsSet()
	if inSheet {
		sheet = p.m.sheetAt(sprite.Shown())
	}
	picture := p.of(sheet.Image)
	if picture == nil {
		return
	}
	part, ok := image.Rectangle{Max: picture.size}, true
	if inSheet {
		part, ok = sheet.Shown(&sprite, picture.size)
	}
	if ok {
		picture.drawPart(r, box, part)
	}
}

// spriteOf reads a Sprite from the value of a field.
func spriteOf(v api.Value) (sprite api.Sprite) {
	_ = value.Fill(&sprite, v.Fields) // what does not fit is as if it were not there
	return sprite
}

// nameOfSprite says what a Sprite shows, such as "things 3" or "hero/walk".
func nameOfSprite(s api.Sprite) string {
	switch {
	case s.Animation.IsSet():
		return s.Animation.String()
	case s.Sheet.IsSet():
		return s.Sheet.String() + " " + strconv.Itoa(s.Frame)
	case s.Image.IsSet():
		return path.Base(s.Image.String())
	}
	return ""
}

// What a Sprite can show.
const (
	imageField     api.FieldName = "Image"
	sheetField     api.FieldName = "Sheet"
	animationField api.FieldName = "Animation"
	frameField     api.FieldName = "Frame"
)

// spriteFields are the fields of a Sprite that a choice decides about. The others stay as
// they are.
func spriteFields(s api.Sprite) []api.Field {
	text := func(name api.FieldName, s string) api.Field {
		return api.Field{Name: name, Value: api.Value{Kind: api.KindString, String: s}}
	}
	return []api.Field{
		text(imageField, s.Image.String()), text(sheetField, s.Sheet.String()),
		text(animationField, s.Animation.String()), whole(frameField, s.Frame),
	}
}

// spriteEdits changes what a component shows, all at once.
func spriteEdits(entity api.EntityID, component int, before, after []api.Field) scene.Edit {
	var all scene.Together
	for _, f := range after {
		if !reflect.DeepEqual(f.Value, valueIn(before, f.Name)) {
			all.Edits = append(all.Edits, scene.SetField{Entity: entity, Component: component, Field: f.Name, Value: f.Value})
		}
	}
	return all
}

// spriteElement shows the picture of a Sprite. A click chooses another one.
func spriteElement(m *workbench, r row, f *field) fluidui.Element {
	picture := fluidui.NewCustom(func(renderer *fluidui.Renderer, bounds fluidui.Rect) {
		f.mu.Lock()
		sprite := spriteOf(f.current())
		f.mu.Unlock()
		m.sprites.paint(renderer, bounds, sprite)
	}).Size(spriteSide, spriteSide)
	// It only has to be painted again.
	picture = bind(picture, f.inputs[0].text, fluidui.Target[string]{
		Name: "sprite", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, string) error { return nil },
	})
	picture = bind(picture, m.tables, fluidui.Target[[]session.Table]{
		Name: "sheets", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, []session.Table) error { return nil },
	})
	button := describedAs(wideButton(r.key+"/sprite", r.label, func() { m.spritePicker.ask(f) }), r.comment)
	if r.readOnly {
		button = button.Disabled(true)
	}
	parts := []fluidui.Element{rowLabel(m, r), faded(fluidui.FlexRow(
		button, picture, fluidui.Text("").ID(string(r.key+"/name")).BindText(f.inputs[0].text).Truncate().Grow(1),
	).Gap(space).Align(fluidui.AlignCenter).Grow(1).Basis(fluidui.Px(0)).Height(fluidui.Px(spriteRowHeight)), f.missing)}
	if r.template.IsSet() {
		parts = append(parts, followButton(r, f))
	}
	return lineOf(r, parts...).Height(fluidui.Px(spriteRowHeight))
}

// spritePicker is the dialog that chooses what a Sprite shows: a frame or an animation of any
// sheet. It is for the UI thread, except for its properties.
type spritePicker struct {
	m       *workbench
	open    *fluidui.Property[bool]
	title   *fluidui.Property[string]
	search  *fluidui.Property[string]
	shown   *fluidui.Property[[]spriteGroup]
	current api.Sprite
	field   *field // what gets the picture
}

// spriteGroup is what there is to choose from one sheet.
type spriteGroup struct {
	sheet   string
	sprites []api.Sprite
	left    int // how many more there are
}

func newSpritePicker(m *workbench) *spritePicker {
	p := &spritePicker{
		m: m, open: fluidui.NewProperty(false), title: fluidui.NewProperty(""), search: fluidui.NewProperty(""),
		shown: fluidui.NewProperty([]spriteGroup(nil)),
	}
	p.search.Watch(func(string) { p.find() })
	return p
}

// ask opens the dialog for a field.
func (p *spritePicker) ask(f *field) {
	f.mu.Lock()
	p.field, p.current = f, spriteOf(f.current())
	f.mu.Unlock()
	p.title.Set("Choose " + f.name)
	p.search.Set("")
	p.find()
	p.open.Set(true)
}

// find works out what there is to choose from. The sheet that is used now comes first.
func (p *spritePicker) find() {
	table := p.m.tableNamed(api.SheetTable)
	words := strings.Fields(strings.ToLower(p.search.Get()))
	var groups []spriteGroup
	for _, e := range table.Entries {
		sheet, name := sheetIn(table, e.Key).sheet, string(e.Key)
		picture := p.m.sprites.of(sheet.Image)
		if picture == nil {
			continue
		}
		group := spriteGroup{sheet: name}
		add := func(s api.Sprite) {
			name := strings.ToLower(nameOfSprite(s))
			if !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(name, word) }) {
				group.sprites = append(group.sprites, s)
			}
		}
		for _, a := range data.Inside(table.Name, e) {
			add(api.Sprite{Animation: api.RefTo[api.AnimationRef](string(a.Name))})
		}
		columns, rows := sheet.Grid(picture.size)
		for frame := range columns * rows {
			add(api.Sprite{Sheet: api.RefTo[api.SheetRef](name), Frame: frame})
		}
		if len(group.sprites) > 0 {
			groups = append(groups, group)
		}
	}
	slices.SortStableFunc(groups, func(a, b spriteGroup) int {
		return cmp.Compare(p.isCurrent(b), p.isCurrent(a))
	})
	for i := range groups {
		if fair := mostSprites / len(groups); len(groups[i].sprites) > fair {
			groups[i].left = len(groups[i].sprites) - fair
			groups[i].sprites = groups[i].sprites[:fair]
		}
	}
	p.shown.Set(groups)
}

// isCurrent returns 1 for the sheet that is used now.
func (p *spritePicker) isCurrent(g spriteGroup) int {
	if g.sheet == p.current.Shown().String() {
		return 1
	}
	return 0
}

// choose gives the field a picture, or none.
func (p *spritePicker) choose(s api.Sprite) {
	p.open.Set(false)
	f := p.field
	if p.field = nil; f == nil {
		return
	}
	f.mu.Lock()
	v := f.current()
	f.mu.Unlock()
	fields := slices.Clone(v.Fields)
	for _, set := range spriteFields(s) {
		fields = data.WithField(fields, set.Name, set.Value)
	}
	f.commit(api.Value{Kind: api.KindStruct, Fields: fields})
}

func (p *spritePicker) chooseFirst() {
	if groups := p.shown.Get(); p.search.Get() != "" && len(groups) > 0 {
		p.choose(groups[0].sprites[0])
	}
}

func spritePickerDialog(m *workbench) fluidui.Element {
	const spriteCardsPart = string(spritePickerID + "/cards")
	p := m.spritePicker
	area := fluidui.ScrollArea().ID(string(spritePickerID + areaPart)).Grow(1).Width(fluidui.Percent(100))
	area = bind(area, p.shown, fluidui.Target[[]spriteGroup]{
		Name: "sprites", OneWay: true,
		Apply: func(ui *fluidui.UI, area *fluidui.Widget, groups []spriteGroup) error {
			if _, exists := ui.Lookup(spriteCardsPart); exists {
				if err := ui.Remove(spriteCardsPart); err != nil {
					return err
				}
			}
			return ui.AddChildTree(area.ID, p.cards(groups).ID(spriteCardsPart))
		},
	})
	return fluidui.Dialog(
		fluidui.FlexColumn(
			fluidui.Input().ID(string(spritePickerID+"/search")).AccessibleName("Search for a picture").Placeholder("Search").BindValue(p.search).
				OnCommit(func(string) { p.chooseFirst() }).Width(fluidui.Percent(100)),
			area,
		).Gap(space).Width(fluidui.Percent(100)).Height(fluidui.Px(380)),
		fluidui.FlexRow(
			fluidui.Button("None").ID(string(spritePickerID+"-none")).Variant(fluidui.Outline).OnClick(func() { p.choose(api.Sprite{}) }),
			fluidui.Button("Cancel").ID(string(spritePickerID+"-cancel")).Variant(fluidui.Outline).CloseTarget(string(spritePickerID)),
		).Gap(2*space).Justify(fluidui.JustifyEnd),
	).ID(string(spritePickerID)).BindTitle(p.title).BindOpen(p.open).Width(fluidui.Px(640))
}

func (p *spritePicker) cards(groups []spriteGroup) fluidui.Element {
	var parts []fluidui.Element
	for _, g := range groups {
		cards := make([]fluidui.Element, len(g.sprites))
		for i, s := range g.sprites {
			cards[i] = p.card(s)
		}
		parts = append(parts, fluidui.Text(g.sheet).Weight(600), fluidui.FlexRow(cards...).Wrap().Gap(space).Width(fluidui.Percent(100)))
		if g.left > 0 {
			parts = append(parts, fluidui.Text(strconv.Itoa(g.left)+" more. Search to find them.").Muted())
		}
	}
	if len(parts) == 0 {
		parts = append(parts, fluidui.Text("Nothing found.").Muted())
	}
	return fluidui.FlexColumn(parts...).Gap(space).Width(fluidui.Percent(100))
}

func (p *spritePicker) card(s api.Sprite) fluidui.Element {
	name := nameOfSprite(s)
	short := strings.TrimPrefix(name, s.Shown().String())[1:] // without what is between them
	card := fluidui.FlexColumn(
		wideButton(spritePickerID+"/"+elementID(name), name, func() { p.choose(s) }).WithTooltip(name).WithTooltipOptions(tips),
		fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) { p.m.sprites.paint(r, bounds, s) }).Size(spriteSide, spriteSide),
		fluidui.Text(short).FontSize(10).Truncate().MaxWidth(fluidui.Px(spriteCardWidth-space)),
	).Size(spriteCardWidth, spriteCardHeight).Padding(space / 2).Align(fluidui.AlignCenter).NoShrink()
	if name == nameOfSprite(p.current) {
		card = card.Background(paint(fluidui.ColorSecondary))
	}
	return card
}
